"""Readiness local del bridge y del mapa Nav2."""
import asyncio
import json
import sys

import websockets


async def probe():
    async with websockets.connect("ws://127.0.0.1:8766") as ws:
        for op, expected in (("get_state", "state"), ("get_nav_snapshot", "nav_snapshot")):
            await ws.send(json.dumps({"op": op, "client_req_id": op}))
            async for raw in ws:
                msg = json.loads(raw)
                if msg.get("client_req_id") != op:
                    continue
                if msg.get("op") != expected or msg.get("ok") is False:
                    sys.exit(msg.get("error") or "Respuesta inesperada")
                print(expected, "OK")
                break
            else:
                sys.exit("Cierre prematuro")


try:
    asyncio.run(asyncio.wait_for(probe(), timeout=10))
except (OSError, asyncio.TimeoutError) as exc:
    sys.exit(str(exc) or "timeout")
