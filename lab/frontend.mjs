// Conexión directa del preset sim con el codec del frontend al SHA verificado.
import { strict as assert } from "node:assert";
import { encodeNav2Outgoing, decodeNav2Incoming } from "../../cockpit/src/packages/nav2/protocol/messages.ts";

async function probe(url) {
  const socket = new WebSocket(url);
  try {
    for (const [op, expected] of [["get_state", "state"], ["get_nav_snapshot", "nav_snapshot"], ["get_route_state", "ack"]]) {
      const requestId = "sil-" + op;
      const reply = await new Promise((resolve, reject) => {
        const timer = setTimeout(() => reject(Error("Timeout " + op)), 7000);
        const send = () => socket.send(JSON.stringify(encodeNav2Outgoing({ op, requestId, payload: {} })));
        socket.onmessage = event => {
          const msg = decodeNav2Incoming(JSON.parse(event.data));
          if (msg?.requestId === requestId) {
            clearTimeout(timer);
            resolve(msg);
          }
        };
        socket.onerror = () => reject(Error("Fallo de transporte"));
        if (socket.readyState === WebSocket.OPEN) send();
        else socket.onopen = send;
      });
      assert.equal(reply.op, expected);
      if (op === "get_route_state") assert.equal(reply.error_code, "unknown_op");
      if (op === "get_nav_snapshot") assert.equal(reply.ok, true, reply.error);
      console.log(url, op, expected, reply.error_code ?? "OK");
    }
  } finally {
    socket.close();
  }
}

await Promise.all(process.argv.slice(2).map(probe));
