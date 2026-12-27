"""Transporte de bytes entre docker exec y el bridge local."""
import os
import select
import socket

with socket.create_connection(("127.0.0.1", 8766), timeout=4) as ws:
    ws.settimeout(None)
    while True:
        for source in select.select([0, ws], [], [])[0]:
            if source == 0:
                data = os.read(0, 65536)
                if not data:
                    raise SystemExit
                ws.sendall(data)
            else:
                data = ws.recv(65536)
                if not data:
                    raise SystemExit
                while data:
                    data = data[os.write(1, data):]
