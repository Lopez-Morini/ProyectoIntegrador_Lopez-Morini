# T02 · Corte local del 27/12/2026

GitHub Flow local. Partida desde main en los tres repositorios, con seguimiento origin/main sin divergencia indicada. Sin fetch ni afirmación sobre la punta remota. Comandos por directorio antes de trabajar: `git -c core.fsmonitor=false status -sb`, `git rev-parse HEAD`, `git remote -v`, `ls`. Se evitó el daemon fsmonitor por errores de IPC.

|Repositorio en GitHub (origin)|HEAD|Estado previo|
|---|---|---|
|franco2355/ProyectoIntegrador_Lopez-Morini (SSH)|c7669fd38fa0657e3bd038bf21496534a640e5f4|Solo .gitignore y README versionados. Sin módulo, paquetes ni pruebas Go. .vscode/ y cuatro fuentes locales sin seguimiento.|
|Seguridad-Autonoma/cockpit (HTTPS)|0d477d724fe4bb23268f30539edb0c5e318c65e5|package.json y lock modificados. Sin seguimiento server/weather/preview.{js,d.ts}, src-tauri/{Cargo.lock,gen/,icons/}.|
|Seguridad-Autonoma/salus_robot (HTTPS)|a385ae3dc76d23489f1e3124ef18da3ffe196e35|compose.override.yaml sin seguimiento. Se excluyeron override, build, install, log y runtime locales.|

## Fuentes al corte

Prefijos SHA-256 obtenidos con `sha256sum *.md ../inventario_sistema_salus.md`. Precedencia del plan §0.1.

|Documento|Huella|
|---|---|
|SALUS_documento_maestro_v0.10.md|c7d62f70e263f9d2|
|requerimientos.md|be2d8721e1af820c|
|AGENTS_v2.md|0feb9b0b6bff71c6|
|SALUS_plan_implementacion_E1_v1.0.md|7b38c61c0004c104|
|../inventario_sistema_salus.md, auditoría del 23/12|0ed242c20788c10d|

## Entorno y pruebas

`uname -srmo`, `nproc`, `free -h`, `df -h .` dieron Linux 7.3.9-1-MANJARO x86_64, 12 CPU lógicas, 12 GiB RAM (3 disponibles al inicio), 14 GiB swap, 274 GiB libres. `go version` dio go1.27.5-X:nodwarf5 linux/amd64. `node -v` v24.22.3, `npm -v` 12.2.3. Dockerfile de Cockpit usa Node 24. `docker --version` 29.10.2 y `docker compose version` 5.8.1. ROS y Gazebo en [laboratorio](simulation.md).

`go test ./...` antes de cambios falló por ausencia de módulo. No hay regresión Go medible. El programa de laboratorio se compila por archivo. Se reserva la composición de módulos y capas de AGENTS_v2 para T05.

Pruebas ejecutadas en directorio temporal, desde la raíz de este proyecto. Reproducción con el mismo corte y dependencias disponibles localmente:

```bash
d=$(mktemp -d)
ref=0d477d724fe4bb23268f30539edb0c5e318c65e5
git -C ../cockpit archive "$ref" server src package.json package-lock.json vite.config.ts tsconfig.json tsconfig.node.json index.html | tar -xC "$d"
cp -a ../cockpit/node_modules "$d"
git -C ../cockpit archive "$ref" public icon2-backgroundless.png docker config | tar -xC "$d"
(cd "$d" && npm run test:auth)
(cd "$d" && npm test -- --maxWorkers=2 --minWorkers=1)
```

- Auth pasó 21/21 en 11,04 s con sockets locales habilitados. Dentro del sandbox fallaron los dos archivos. Cubre SQLite, TOTP, ciclo de cuentas, revocación, backup, confirmación de reinicio con transporte de prueba, NVR, traspasos, pérdida del enlace, rechazo de mandos y correlación entre pestañas.
- Vitest pasó 60/60 archivos en 38,10 s, 327 pruebas exitosas y una omitida. Avisos de canvas en jsdom. Primera ejecución incompleta por ausencia de icono y reader.js en la copia (19 archivos fallidos). Se completó la exportación y se repitió.
- Dependencias copiadas de instalación local, sin verificar equivalencia exacta con lock. No se usaron .env, claves, rutas de clientes ni servicios de producción. Node requiere ws y node:sqlite. Vitest usa jsdom. Se excluyó Tauri y la suite de extensión VS Code, ajenas al backend web piloto.
