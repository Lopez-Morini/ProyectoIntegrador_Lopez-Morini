import { strict as assert } from "node:assert";
import { execFile } from "node:child_process";
import { setTimeout as delay } from "node:timers/promises";
import { promisify } from "node:util";
import { createSalusLink } from "../../cockpit/server/auth/salusLink.mjs";

const run = promisify(execFile);
const clients = [];
async function connect(url) {
  const link = createSalusLink(url);
  clients.push(link);
  let sequence = 0;
  const pending = new Map();
  await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(Error("Sin telemetría")), 12000);
    link.attach("sil", msg => {
      if (msg.requestId) pending.get(msg.requestId)?.(msg);
      else if (msg.op === "state" || msg.op === "nav_telemetry") {
        clearTimeout(timer);
        resolve();
      }
    }, () => reject(Error("Desconexión")));
  });
  return async (op, fields = {}) => {
    const requestId = String(++sequence);
    const reply = await new Promise(resolve => {
      pending.set(requestId, resolve);
      link.forward("sil", JSON.stringify({op, requestId, ...fields}));
    });
    pending.delete(requestId);
    assert.equal(reply.client_req_id, requestId);
    assert.notEqual(reply.ok, false, reply.error);
    assert.equal(reply.op, op === "get_state" ? "state" : "ack");
    return reply;
  };
}

try {
  const [a, b] = await Promise.all(process.argv.slice(2).map(connect));
  assert.equal((await b("get_state")).control_locked, true);
  assert.equal((await a("set_control_lock", {locked:false})).control_owner, true);
  assert.equal((await b("get_state")).control_locked, true);
  assert.equal((await a("control_heartbeat")).control_owner, true);
  assert.equal((await a("set_control_lock", {locked:true})).control_locked, true);
  console.log("Lease exclusivo A, B bloqueado");
  clients[0].close();
  await run("docker", ["compose", "-f", "compose.yaml", "restart", "a"]);
  assert.equal((await b("get_state")).control_locked, true);
  const deadline = Date.now() + 180000;
  for (;;) {
    try {
      await run("./sil", ["ready", "a"]);
      break;
    } catch (error) {
      if (Date.now() >= deadline) throw error;
      await delay(1500);
    }
  }
  assert.equal((await b("get_state")).control_locked, true);
  console.log("Mismo socket B tras recuperar A");
} finally {
  clients.forEach(link => link.close());
}
