# SALUS — Plan de implementación de la Etapa 1

**Versión del plan:** 1.0  
**Fecha:** 2026-12-27  
**Base normativa:** Documento Maestro v0.10, AGENTS v2 y requerimientos del cliente.  
**Destinatario:** agente de programación responsable de implementar la nueva Etapa 1.  
**Estado:** plan de trabajo propuesto; no convierte preguntas abiertas del Documento Maestro en decisiones confirmadas.  
**Objetivo de entrega:** backend Go completo, frontend adaptado y operación multiusuario/multirobot validada en entorno local, utilizando simulación de SALUS, sin desplegar en producción.

---

## 0. Instrucción inicial para el agente

Implementar incrementalmente el reemplazo del backend Node.js de Cockpit por un monolito modular Go. Preservar los contratos y las funcionalidades existentes aplicables, incorporar exclusivamente los requerimientos aprobados y verificar cada incremento mediante pruebas ejecutables.

Antes de escribir código, leer las fuentes normativas vigentes, inspeccionar los tres repositorios y ejecutar el relevamiento inicial de este plan. No interpretar las estructuras, nombres de paquetes, rutas HTTP ni esquemas SQL ilustrativos como especificaciones ya aprobadas.

**Reglas no negociables:**

1. El repositorio `Seguridad-Autonoma/salus_robot` es de **solo lectura**, conforme a ADR-030. No modificar código, launch files, Dockerfile, Compose, configuraciones, pruebas ni protocolos internos. No hacer commits, pushes, parches, modificaciones de archivos en bind mounts ni workarounds que cambien el contrato del rover sin autorización explícita.
2. Si para completar una tarea se requieren cambios en el rover, detener la tarea afectada. Informar requisito, contrato, archivo, evidencia, alternativa externa evaluada y cambio necesario. Esperar decisión explícita. Continuar únicamente las tareas independientes no afectadas.
3. Todo el desarrollo y las pruebas operativas de E1 se realizan en local, en un entorno aislado de los rovers físicos y de producción. No usar secretos reales ni credenciales productivas.
4. No construir una arquitectura híbrida Node–Go. Node solo se utiliza como sistema legado independiente y, cuando sea útil, referencia de compatibilidad.
5. No desplegar Go en producción ni efectuar el corte definitivo en E1. El despliegue real, integración con rovers físicos, validación de hardware y sustitución de Node pertenecen al inicio de E2.
6. No implementar MediaMTX central, fan-out multimedia, retirada de VPN de usuarios, TURN ni nuevos mecanismos de distribución de cámaras durante E1. Conservar los mecanismos multimedia existentes y sus contratos aplicables.
7. No implementar R-06 (ampliaciones de registro de rutas), R-07 (ampliaciones de logs del rover) ni R-11 (sincronización de grabaciones vía Wi-Fi). Conservar las funcionalidades preexistentes relacionadas.
8. No introducir autorización granular por operación, multiempresa, modelos robóticos ficticios de producción, una interfaz robótica universal, microservicios, colas distribuidas, locks distribuidos ni políticas nuevas de concurrencia o continuidad de misiones sin aprobación.
9. No resolver unilateralmente ambigüedades funcionales o de seguridad pendientes. Registrar decisiones abiertas con su ID Q-xxx; distinguir decisiones técnicas reversibles de decisiones que requieren aprobación. No bloquear todo el proyecto por una duda que solo afecta un incremento.
10. No afirmar que una funcionalidad funciona por compilar, por pasar un mock o por funcionar en Gazebo. Registrar nivel de evidencia y pruebas realmente ejecutadas.
11. No modificar archivos o cambios ajenos del usuario. No hacer `git reset --hard`, force-push, limpieza destructiva o reemplazos masivos. No efectuar publicaciones o despliegues productivos sin autorización.

### 0.1. Precedencia de fuentes

- Documento Maestro vigente (DM): alcance, requerimientos, ADR, reglas funcionales, riesgos y preguntas.
- Requerimientos originales: necesidades del cliente y trazabilidad.
- AGENTS vigente: organización arquitectónica, responsabilidades y procedimiento de implementación.
- Código, configuraciones y pruebas del commit base: comportamiento efectivamente implementado; no confundirlo con decisiones objetivo.
- Este plan: secuencia de trabajo, propuesta de entregables, criterios de verificación y dependencias.

Ante discrepancias, documentarlas, localizar evidencia y solicitar resolución cuando afecten al resultado. No utilizar `faltantes.md` como fuente de decisiones vigentes si el DM las sustituyó.

---

## 1. Alcance y resultado esperado

### 1.1. Arquitectura de E1

```text
Navegador / Cockpit React
          |
       HTTPS/WSS
          |
        Nginx
          |
  Monolito modular Go
  ├── Identidad, sesiones y administración
  ├── Autorización, asignaciones y suspensiones
  ├── Inventario y registro de modelos
  ├── Auditoría
  └── Integración vertical SALUS
      ├── Estado por instancia
      ├── Autoridad operativa y coordinación
      ├── Gateway HTTP/WS
      └── Adaptadores de servicios existentes
          |
    Red local de pruebas
       ├── SALUS simulado A
       └── SALUS simulado B

Persistencia administrativa: SQLite.
Caché: ttlcache local.
Multimedia: mecanismos existentes, sin rediseño centralizado.
```

El servidor Go es el único backend del sistema nuevo. No hay comunicación interna Go–Node. El navegador no debe decidir reglas de autorización, seleccionar destinos de red arbitrarios ni acceder a canales operativos que eludan el nuevo backend. Para los medios cuyo transporte legado llega directamente al navegador, inventariar y evaluar si la revocación efectiva exigida por ADR-027 es alcanzable sin anticipar E2; ver T24.

### 1.2. Trazabilidad de requerimientos

| ID | Trabajo en E1 | Verificación principal |
|---|---|---|
| R-01 | Multiusuario, multirobot, administración y acceso por rol | T09–T16, T20–T23, T26 |
| R-02 | Cuentas administradas por Seguridad Autónoma | T07–T10 |
| R-03 | Solo admin/monitor; sin multiempresa | T09–T10 |
| R-04 | Preparar integración; mantener conectividad y medios existentes | T17–T24; cumplimiento final E2 |
| R-05 | Instrumentación y medición local de latencias | T28; validación real E2 |
| R-06 | Excluido: no ampliar registro de rutas | T03, T22, regresión T27 |
| R-07 | Excluido: no ampliar logs del rover | T03, T23, regresión T27 |
| R-08 | Inventario y acceso a varios robots asignados | T11–T16, T20–T26 |
| R-09 | Empaquetar entorno reproducible Docker | T04, T25, T29; servidor real E2 |
| R-10 | Mando múltiple, conducción manual exclusiva por cuenta, monitoreo y autonomía | T18–T22 |
| R-11 | Excluido: sincronización Wi-Fi | T23, T24 |
| R-12 | Solicitar mando y gestionar solicitudes | T19–T20 |
| R-13 | Prioridad administrativa, revocación, devolución y suspensión persistente | T15, T20–T21, T24 |
| R-14 | Conservar video existente | T24; nueva distribución E2 |

### 1.3. Decisiones vigentes que condicionan la implementación

| ADR | Aplicación concreta |
|---|---|
| 001/002 | Go, monolito modular en capas, DI por constructores y composición única. |
| 003 | E1 desarrollo local integral; E2 despliegue/integración real antes de cámaras centralizadas. |
| 004 | SQLite modernc.org/sqlite, database/sql, una conexión, STRICT, UUID TEXT, migraciones SQL numeradas con PRAGMA user_version, WAL, FK ON, busy_timeout 3000, synchronous FULL, secure_delete ON. |
| 005/021/026 | RBAC fijo, admins sin asignaciones, monitor asignado y no suspendido, sin autorización por comando; conservar precondiciones y mando; selección de destino/NVR según acceso. |
| 006/017/025 | Cache-aside, TTL fijo 1 h sesiones y 5 min asignaciones, sesión absoluta 12 h e inactividad 30 min, mutex global de coherencia. |
| 007/008/029 | Nginx HTTPS/WSS, Docker Compose, GitHub Actions y GHCR, pruebas automáticas y no regresión. |
| 018 | Adaptar los mecanismos actuales de concurrencia; solicitudes, prioridad admin, mando por robot y conducción manual exclusiva por cuenta. |
| 019/020 | Contraseñas recuperables de monitores, hash para login y copia cifrada; rediseño de BD sin compatibilidad estructural obligatoria. |
| 022 | No ampliar registro de rutas o logs. |
| 023 | Mantener guía arquitectónica para agentes coherente con implementación. |
| 024 | URL WS temporal aleatoria única por (sesión, robot), reutilizable mientras vigente, un socket activo con reemplazo. |
| 027 | Suspensión persistente de todo acceso sin desasignar, levantamiento exclusivo por admin. |
| 028/031 | Configuración por modelo e instancia, módulos verticales, rutas modelo/instancia, núcleo agnóstico, sin tabla de excepciones. |
| 030 | Rover de solo lectura y detención de tarea ante modificación necesaria. |

ADR-009–012 corresponden al objetivo multimedia y conectividad de E2. No anticipar su implementación. ADR-013/014/015 y los detalles criptográficos/rollback aún propuestos no deben promoverse automáticamente a confirmados.

---

## 2. Evidencia del sistema existente y relevamiento obligatorio

Las copias adjuntas `cockpit.tar.gz` y `salus_robot.tar.gz` fueron inspeccionadas para este plan. Las referencias siguientes corresponden a esas copias, no a una comprobación del último commit remoto. Antes de implementar, revalidar cada hallazgo contra los commits realmente utilizados.

| Archivo de referencia | Hallazgo observado | Consecuencia para el plan |
|---|---|---|
| `salus_robot/README.md`, líneas 149–178 | `tools/sim.sh --cockpit` inicia bridge operativo; frontend usa modo Simulation y localhost:8766. | Existe punto de partida de simulación real del protocolo; verificar cobertura. |
| `salus_robot/tools/sim.sh`, 13–48, 69–93 | `--headless`, `--cockpit`, `--generic`; deriva a sim_operational.sh para Cockpit; construye y ejecuta bringup. | No usar el bringup integrado mínimo como sustituto de la simulación operativa sin comprobar servicios. |
| `salus_robot/tools/sim_operational.sh`, 61–79 | Inicia Compose, selecciona renderer y lanza `sim_operational.launch.py`; anuncia WS localhost:8766. | Reutilizar launch existente; no ejecutar helper dos veces a ciegas. |
| `salus_robot/compose.yaml`, 8–17 | Imagen `salus-robot:humble-dev`, nombre fijo `salus_robot_dev`, red host, bind mount `.:/ros2_ws`, RMW Cyclone DDS por defecto. | Dos nombres de proyecto Compose no bastan. Aislar redes, nombres y archivos mutables desde configuración externa. |
| `salus_robot/compose.override.yaml`, 3–6 | Volúmenes y `IGN_IP: 127.0.0.1`. | Verificar interfaces y renderer; no copiar automáticamente configuración incompatible con redes puente. |
| `salus_robot/tools/polo/renderer.sh`, 83–113 | Helper inspecciona imágenes y crea un contenedor mediante `docker compose -f compose.yaml -f - run`. | Revisar efectiva combinación Compose y variables; replicar solo lo necesario externamente. |
| `salus_robot/src/salus_bringup/launch/sim_operational.launch.py`, 14–115 | Parámetros de tiempo simulado, headless, RViz y perfiles de sensores. | Usar parámetros existentes, sin editar launch. Verificar puertos, persistencia y servicios realmente iniciados. |
| `salus_robot/src/salus_web/README.md`, 3–12, 90–93, 160–163 | Bridge WebSocket con lease y navegación compatible; simulación habilita parada remota. | Preservar contratos; no equiparar simulación y seguridad física. |
| `cockpit/server/auth/server.mjs`, 22–96, 129–155 | Composición identidad/gateway/control, un destino operativo, NVR, weather y sweep. | Migrar responsabilidades y eliminar el supuesto de un único robot, no descartar servicios auxiliares. |
| `cockpit/server/auth/identity.mjs`, 210–288, 291–354 | Gestión de cuentas, reveal/reset, último admin, restricciones propias, endpoints de sesión, CSRF y rutas operativas acopladas. | Caracterizar identidad y separar módulos; adaptar rol legado user a monitor. |
| `cockpit/server/auth/gateway.mjs`, 8–76, 91–149, 179–283 | Mapa estático de upstreams, allowlists, seguimiento de sesiones, WHEP, WS y revocación. | Gateway específico por robot; conservar límites, filtros, correlación y ciclo de vida. |
| `cockpit/server/auth/roverControl.mjs`, 10–77, 79–157 | Coordinador por rover, propietario, phase/revision, stop-and-fence, lease, control y spectator. | Adaptar por instancia y conservar guardias. No copiar literalmente políticas sustituidas por ADR-018. |
| `cockpit/server/auth/navigationPolicy.mjs`, 1–44 | Valida JSON; distingue conductor, espectador, lectura y parada autorizada. | Preservar guardias de autoridad y seguridad, que no equivalen a permisos RBAC granulares. |
| `cockpit/server/auth/salusLink.mjs`, 10–114, 129–166 | Enlace compartido, correlación, límites de pendientes, timeouts y secuencia de retirada. | Implementar adaptador específico SALUS; mantener correlación por conexión/instancia y no cambiar el contrato. |
| `cockpit/server/auth/handoverBrake.mjs`, 4–24 | Secuencia legada de frenado y bloqueo; requiere enlace propietario del lease. | Caracterizar y conservar el mecanismo aplicable; distinguir evidencia lógica de inmovilidad física. |
| `cockpit/compose.pilot.yaml`, 28–60 | Variables de servicios, claves externas, volumen SQLite y healthcheck. | Inventariar todos los consumidores y preparar Compose local del nuevo sistema. |

Otros archivos a inspeccionar: `server/auth/crypto.mjs`, `store.mjs`, `cli.mjs`, `migrations/`, `roverControlApi.mjs`, `hostReboot.mjs`, `docker/nginx.pilot.conf`, `src/core/config/envConfig.ts`, consumidores de SessionGate, navegación, joystick, cámaras, persona, NVR, grabaciones, weather, rutas y pruebas existentes. Obtener los caminos exactos del frontend mediante búsqueda en el repositorio.

**Límite de evidencia:** no se inspeccionó aquí el estado actual del repositorio Go ni se ejecutó la simulación. El agente debe comprobar si existen ya paquetes, configuraciones, pruebas o implementaciones parciales y reutilizarlos. La compatibilidad efectiva de dos simulaciones independientes todavía no está demostrada.

---

## 3. Protocolo de trabajo y dependencias

### 3.1. Estados

Usar `PENDING`, `IN_PROGRESS`, `BLOCKED`, `VERIFIED` y `NOT_APPLICABLE` con justificación. Una tarea solo pasa a VERIFIED cuando se ejecutaron sus pruebas requeridas, se revisaron los cambios y se archivó evidencia. Una tarea que depende de una aprobación permanece BLOCKED para la parte afectada.

### 3.2. Registro de tareas y entregables

Crear un registro en el repositorio Go o en el sistema de gestión existente. Los siguientes caminos son propuestas, no una segunda arquitectura documental obligatoria:

```text
docs/
  implementation/
    e1-status.md
    baseline.md
    contracts/
    decisions-pending.md
    acceptance-matrix.md
    simulation.md
    test-results/
    benchmark.md
    e2-handoff.md
```

Cada tarea registra: ID, objetivo, ADR/R/FL/Q relacionados, commit base, dependencias, archivos modificados, pruebas, resultado, desviaciones y pendientes. Los documentos pueden consolidarse si el repositorio ya utiliza otra estructura.

### 3.3. Camino de ejecución

```text
T01 -> T02 -> T03
         |      +--> T04 (simulación)
         |      +--> T05 (arquitectura)
         |                  |
         |                 T06 (SQLite)
         |                  |
         |                 T07 -> T08 -> T09 -> T10
         |                              |       |
         |                             T11 -> T12 -> T13
         |                                         |
         |                                        T14 -> T15 -> T16
         |                                         |       |
         +-- T04 + T03 -------------------------- T17 -> T18 -> T19
                                                           |      |
                                                           +---- T20 -> T21
                                                                    |
                                                         T22/T23/T24
                                                                    |
                                                         T25/T26/T27/T28
                                                                    |
                                                               T29 -> T30
```

El diagrama es orientativo; la tabla siguiente explicita las dependencias mínimas. T04 y las tareas administrativas pueden avanzar en paralelo. No usar una dependencia para ocultar una decisión bloqueante.

| Tarea | Dependencias mínimas | Resultado |
|---|---|---|
| T01 | — | Base documental y restricciones |
| T02 | T01 | Commits, herramientas y estado inicial |
| T03 | T02 | Inventario y caracterización de contratos |
| T04 | T02, T03 para integración | Simulación local aislada de dos rovers |
| T05 | T01, T02 | Composición y límites de módulos |
| T06 | T05, aprobación DDL aplicable | Persistencia y migraciones |
| T07 | T03, T05, T06 | Credenciales y política de cuentas |
| T08 | T07 | Sesiones y etapas de autenticación |
| T09 | T08 | RBAC y administración |
| T10 | T09 | Auditoría y reautenticación |
| T11 | T05, T03 | Registro de modelos y esquema SALUS |
| T12 | T06, T09, T11 | Inventario y configuración |
| T13 | T09, T12 | Asignaciones y reglas de acceso |
| T14 | T08, T13 | Caché y coordinador de coherencia |
| T15 | T14 | Suspensiones y revocación lógica |
| T16 | T14, T15 | API administrativa y contratos definitivos |
| T17 | T03, T04, T11, T12 | Adaptador de protocolo SALUS |
| T18 | T14, T17 | Estado y gateway operativo por instancia |
| T19 | T18 | URLs temporales y sockets |
| T20 | T19, T15 | Mando, solicitudes y transferencia |
| T21 | T20, T15 | Exclusividad manual y revocación efectiva |
| T22 | T18–T21 | Navegación, telemetría y misiones |
| T23 | T18–T21 | Servicios auxiliares |
| T24 | T18–T21, T03 | Multimedia existente |
| T25 | T05; completar con T16–T24 | Compose, Nginx y entorno local |
| T26 | T16, T19–T25 | Frontend integrado |
| T27 | T04, T21–T26 | Aceptación integral y fallos |
| T28 | T27 para medición integral | Rendimiento reproducible |
| T29 | T05 desde inicio; completar T27–T28 | CI/CD y empaquetado |
| T30 | T27–T29 | Entrega E1 y preparación E2 |

---

## 4. Fase A — Descubrimiento, contratos y laboratorio local

### T01 — Alinear alcance y restricciones

**Objetivo:** evitar implementar la antigua E1 o tomar propuestas por requisitos.

- Leer DM v0.10 o una versión posterior autorizada, AGENTS vigente, requerimientos y auditoría previa.
- Confirmar que ADR-003 establece dos etapas y ADR-030 sigue vigente.
- Registrar las preguntas abiertas de la sección 10 del plan.
- Definir la ubicación de la documentación de implementación, la rama de trabajo y los límites entre repositorios.
- Identificar responsables de resolver decisiones del cliente y cuestiones de seguridad.

**Aceptación:** registro de versiones y fuentes, alcance E1/E2 explícito, lista de bloqueos y restricción de solo lectura anotada en el procedimiento de trabajo. No cambios productivos.

### T02 — Congelar baseline y preparar repositorios

**Objetivo:** reproducibilidad y conocimiento del estado real del código.

- Inspeccionar `git status`, rama, commit, remotos y archivos existentes en Go, Cockpit y rover.
- Registrar SHA de cada commit, versiones de Go, Node, npm, Docker/Compose, ROS/Gazebo y entorno de ejecución.
- Si se usan archivos comprimidos sin `.git`, registrar SHA-256 del archivo y solicitar/obtener el commit correspondiente; no inventarlo.
- No reemplazar código Go ya existente. Identificar módulos, pruebas y convenciones actuales; reconciliar AGENTS con organización efectiva.
- Ejecutar las pruebas existentes pertinentes de Cockpit y Go; distinguir fallo preexistente de regresión nueva.
- Asegurar que los repositorios del rover y del legado de referencia no serán modificados accidentalmente durante pruebas. Si se requiere trabajar con código original para compilar, utilizar copia de trabajo aislada y proteger archivos fuente.
- Inventariar dependencias necesarias y ausencia de secretos. No copiar `.env`, keyrings, rutas privadas ni credenciales productivas a fixtures.

**Aceptación:** `baseline.md` con evidencia reproducible y comandos realmente ejecutados. Estado inicial de pruebas y diferencias de versiones documentados.

### T03 — Inventario funcional y contratos de compatibilidad

**Objetivo:** saber qué debe conservarse, cambiarse o excluirse antes de reimplementar.

- Extraer rutas HTTP, métodos, parámetros, cuerpos, respuestas, errores y consumidores de identidad, gateway y frontend.
- Enumerar mensajes WS, `op`, correlación (`requestId`, `client_req_id`), notificaciones no solicitadas, estados, leases, heartbeats, límites, cierre, timeouts y tratamiento de binarios.
- Identificar reglas de autoridad y precondiciones de navegación, conducción, parada, rearme, misiones, PTZ y mantenimiento.
- Inventariar servicios auxiliares: navegación, simulación, rosbridge, dispatch, vision, person, mjpeg, camera, recordings, NVR, weather y reboot; indicar cuáles están configurados y usados.
- Revisar la política de origen/CSRF, sesión incompleta, rate limiting, MFA/TOTP, provisión de usuarios y credenciales existentes.
- Caracterizar flujos del legado con pruebas pequeñas o grabaciones sanitizadas; usar el commit base fijado. No desplegar shadow testing.
- Marcar cada contrato como `preservar`, `adaptar por requisito aprobado`, `excluido`, `requiere decisión` o `no disponible en simulación`.
- Incluir casos negativos y dependencias del frontend. No inferir funcionalidad solo por nombre de archivo.

**Entregable por contrato:**

```text
ID | archivo/líneas | consumidor | protocolo | destino
precondiciones | autorización | entrada/salida | errores
estado | efectos | timeout | casos de prueba | decisión de migración
nivel de evidencia | R/FL/Q asociados
```

**Aceptación:** inventario revisable; ninguna funcionalidad aplicable desaparece por omisión. Las incompatibilidades pendientes se asignan a tareas y Q correspondientes (Q-022, Q-024, Q-037, Q-042, Q-048).

### T04 — Laboratorio SIL local: dos simulaciones independientes

**Objetivo:** validar multirobot sin modificar `salus_robot`.

**Preferencia técnica propuesta:** ejecutar dos instancias aisladas del stack operativo existente, no insertar dos robots en un mismo mundo Gazebo. Esta topología se probará antes de adoptarla como configuración definitiva; no es una ADR adicional aprobada.

**A. Una instancia de referencia**

1. Verificar instrucciones de la rama y el commit elegidos.
2. Partir del mecanismo documentado en la copia: `./tools/sim.sh --cockpit` y la variante headless `./tools/sim.sh --cockpit --headless`. Inspeccionar qué escribe y dónde; no ejecutar sobre un checkout protegido si el helper construye o genera datos en él. Usar copia externa de trabajo con separación de fuentes y artefactos según posibilidades reales.
3. Si corresponde, usar `--generic` para evitar depender de rutas privadas. No usar coordenadas o datos de clientes.
4. Probar el bridge de navegación y el Cockpit legado en el modo de simulación compatible. El README señala localhost:8766; no asumir que es el único puerto o servicio.
5. Medir tiempo de arranque, CPU, RAM, GPU y factor de tiempo real (RTF). Registrar renderer, RMW y parámetros.

**B. Aislamiento multirobot**

La copia actual usa `network_mode: host`, `container_name: salus_robot_dev` y `.:/ros2_ws`. Por tanto, `docker compose -p A up` y `-p B up` sin adaptación no garantizan aislamiento y probablemente producen conflictos de nombre, puerto o datos.

- Crear configuración de ejecución exclusivamente en el repositorio Go o en una carpeta de laboratorio externa. Reutilizar la imagen/launch existente; no parchear el repositorio del rover.
- Verificar que el Compose externo puede reutilizar el contexto de build, dependencias y renderer. Si el build necesita escribir en el workspace, separar las copias de trabajo y los directorios build/install/log/artifacts de cada instancia; no montar el checkout canónico en escritura. Verificar symlink-install y rutas reales antes de separar volúmenes.
- Preferir espacios de red independientes, nombres de servicio únicos y red de pruebas accesible únicamente desde Go. No publicar dos puertos internos 8766 sobre el mismo puerto del host. Si el backend corre fuera de Docker, definir mapeos de loopback distintos.
- Configurar aislamiento DDS mediante `ROS_DOMAIN_ID` distinto cuando sea compatible; configurar la partición de Gazebo Transport (por ejemplo `IGN_PARTITION` si es la variable efectiva de Fortress). Verificar no solo discovery sino también tópicos, `/clock`, TF, servicios y acciones. No asumir que namespaces son necesarios si el aislamiento completo es suficiente.
- Revisar `IGN_IP`, binds del bridge, configuración de interfaces Cyclone DDS, multicast, sockets, `/dev/shm`, GPU, persistencia, mapas y rutas. No habilitar capacidades elevadas o acceso a dispositivos físicos innecesarios.
- Usar un hostname/destino por instancia, p. ej. `salus-sim-a:8766` y `salus-sim-b:8766` como nombres ilustrativos. Aplicar la configuración real del módulo SALUS una vez inventariada.
- Prohibir salida de la red de pruebas hacia rovers reales; usar credenciales exclusivamente sintéticas. No conectar interfaces de actuación real, dispositivos UART/USB ni red productiva.
- Verificar que los parámetros externos bastan. Si se requiere cambiar launch, código, Dockerfile o contrato interno del rover, activar ADR-030. Registrar la alternativa de dos simulaciones como bloqueada, no modificar el rover.
- Si no se pueden ejecutar dos simulaciones completas por consumo de recursos, evaluar dobles de protocolo ligeros para pruebas lógicas sin atribuirles evidencia física. La validación SIL multirobot sigue pendiente hasta completarse o hasta que el responsable apruebe otra estrategia.

**C. Automatización del laboratorio**

Preparar mecanismos de inicio, readiness, reset, stop y recolección de evidencias, con nombres acordes al repo. El reset debe afectar solo recursos de prueba. Usar world/seed reproducibles si el simulador lo admite; evitar `sleep` arbitrarios como criterio único de disponibilidad.

**Criterios de aceptación SIL:**

- A y B tienen procesos/estado independiente y ambos bridges responden.
- El tráfico y los cambios de estado de A no alteran B.
- Reiniciar A no detiene ni desconecta B.
- Go distingue ambas instancias mediante configuración del inventario.
- No existe acceso a hardware real ni se modifica `salus_robot`.
- Existe matriz de cobertura de cada servicio: real simulado, doble de prueba, no disponible o pendiente E2.
- Se registran recursos, RTF y comandos reales; no se inventan resultados.

**Gate G1:** la integración operativa no se declara lista hasta probar el entorno. Las tareas de identidad, persistencia y administración pueden avanzar mientras tanto.

---

## 5. Fase B — Núcleo administrativo y coherencia

### T05 — Arquitectura base y composición

**Objetivo:** construir sobre el repositorio Go vigente respetando AGENTS.

- Ubicar o inicializar módulo Go, configuración tipada, punto de composición, arranque, shutdown, logging estructurado y health/readiness.
- Definir módulos comunes de identidad, acceso, inventario, asignaciones/suspensiones, auditoría y registro de integraciones. La separación física se adapta al repo.
- Definir puertos mínimos cerca de consumidores; interfaces de reloj, repositorios, transacciones y adaptadores cuando aporten testabilidad.
- Prohibir imports de implementaciones SALUS desde el núcleo; registrar dependencias desde composición.
- Elegir librerías no decididas solo con fundamento, compatibilidad y aprobación cuando impliquen una decisión arquitectónica. No imponer framework HTTP/WS nuevo por conveniencia.
- Crear pruebas de composición, cierre, configuración inválida y ausencia de dependencias circulares.

**Aceptación:** compilación, tests base, arranque local y verificación de estructura. No dependencias de Node. No secretos en código.

### T06 — Persistencia SQLite, esquema y migraciones

**Objetivo:** un almacenamiento administrativo consistente, conforme a ADR-004/020.

**Diseño lógico vigente:** `users`, `sessions`, `robots`, `user_robots`, `audit_logs`. La representación física final de suspensiones, MFA, metadatos criptográficos, estados y auditoría sigue pendiente. No introducir tablas de roles/permisos, `robot_services` ni configuración universal por modelo.

- Proponer DDL completo con PK, FK, UNIQUE, CHECK, nulabilidad, índices, timestamps, política de borrado y retención. UUID como TEXT, tablas STRICT. Usar JSON estructurado de configuración validado por módulo; decidir con aprobación representación física y versión.
- Definir invariantes transaccionales: último admin activo; solo monitores asignados; promoción elimina asignaciones; suspensión persistente; sesiones asociadas a cuentas; auditoría preservada aunque se elimine una entidad.
- Resolver Q-038/039/051/053 y políticas administrativas necesarias antes de fijar columnas afectadas. No inventar campos ni mecanismos de claves definitivos.
- Implementar adaptador `database/sql` + `modernc.org/sqlite`; una conexión abierta. Verificar PRAGMA reales al abrir: WAL, foreign_keys ON, busy_timeout 3000, synchronous FULL, secure_delete ON. Verificar condiciones del fichero y permisos; no asumir que `:memory:` reproduce WAL de disco.
- Migraciones SQL numeradas, `PRAGMA user_version`, transacciones y error explícito ante versión incompatible. No usar Goose.
- Implementar transacciones compartidas mediante puertos de aplicación. Todos los repositorios participantes usan el mismo Tx; no llamar a `db.Query` dentro de una transacción que posee la única conexión.
- Separar persistencia administrativa de estado operativo de alta frecuencia; concretar ADR-013 con aprobación si procede.
- Implementar backup consistente y restauración de datos de prueba; comprobar integridad, versión, FK y revocaciones. La estrategia de migración de datos reales/corte queda para E2; no restaurar datos obsoletos automáticamente.

**Pruebas:** base nueva, reapertura, migración versión anterior, fallo intermedio, FK/UNIQUE/CHECK, rollback, concurrencia sin deadlock, backup/restauración y rechazo de esquema incompatible.

**Aceptación:** DDL aprobado para las partes implementadas, migraciones reproducibles y pruebas ejecutadas. Q-013/014/047 no se consideran cerradas por un backup local.

### T07 — Identidad y credenciales

**Objetivo:** administrar credenciales de forma segura sin abandonar el requisito de recuperación de contraseñas de monitores.

- Caracterizar `crypto.mjs`, `identity.mjs`, `cli.mjs` y migraciones legadas: algoritmo, parámetros, vault, AAD, claves, TOTP, provisión y restricciones.
- Implementar hash para autenticación y copia cifrada recuperable únicamente cuando corresponda a monitores, conforme a ADR-019.
- Argon2id y AES-256-GCM son propuestas del DM, no decisiones cerradas. Preparar diseño con parámetros medidos, gestión de nonces, claves externas, rotación, versión de clave y reautenticación; obtener aprobación para la implementación definitiva.
- Definir provisión inicial, credenciales temporales, cambio obligatorio, política de password, alta del primer admin y recuperación de cuenta. Mantener invariantes y comportamiento legado aplicable; resolver discrepancias.
- Evitar exponer hash, copia cifrada, secretos TOTP y contraseñas en DTOs, logs, auditoría, errores, traces y fixtures.
- Asegurar que operaciones criptográficas costosas no mantengan el mutex de coherencia; revalidar estado antes de confirmar mutaciones.

**Pruebas:** login correcto/incorrecto, formato inválido, duplicados, recuperación permitida y denegada, manipulación del ciphertext, clave incorrecta, no filtración en respuestas/logs, límites y concurrencia.

**Aceptación:** políticas aprobadas documentadas y código verificado. Si Q-038/039 o administración siguen abiertas, aislar interfaces y marcar las operaciones afectadas como bloqueadas; no habilitar modos inseguros como solución final.

### T08 — Sesiones, autenticación y MFA

**Objetivo:** sesiones válidas, revocables y coherentes con ADR-017.

- Token aleatorio seguro, digest persistido, cookie con atributos apropiados al despliegue HTTPS, protección CSRF y origen conforme al contrato aprobado.
- Diferenciar estados de autenticación incompleta, cambio obligatorio de contraseña, MFA y sesión operativa lista. Conservar las etapas aplicables del legado.
- Comprobar expiración absoluta 12 h y expiración por inactividad 30 min en cada autorización; actividad no extiende límite absoluto.
- Q-025/043: definir qué acciones constituyen actividad legítima. Telemetría/video automáticos y heartbeats no renuevan por sí mismos la sesión. No cerrar la semántica de observación pasiva o misiones sin decisión.
- Mantener MFA/TOTP y prevención de reutilización de códigos según política aprobada; no deshabilitarlo en configuración productiva por facilidad de pruebas.
- Logout, expiración, cambio de contraseña, reset, cambio de rol y suspensión deben producir revocaciones coherentes y efectos operativos posteriores.
- Separar expiración de autenticación, URL operativa, socket y lease de mando. Usar reloj de prueba controlable para vencimientos; no mezclar reloj Gazebo con autenticación.
- Implementar protección contra fuerza bruta y respuestas que no revelen indebidamente existencia de cuentas, tomando el comportamiento legado como referencia.

**Pruebas:** límites temporales exactos, actividad antes/después de vencimiento, expiración absoluta pese a actividad, logout concurrente, cookie inválida, CSRF/origen incorrectos, sesión incompleta sin acceso operativo y MFA según política.

**Aceptación:** ningún token vencido/revocado autoriza acceso; reglas abiertas explicitadas; integración con T14 y T21 prevista.

### T09 — RBAC fijo y administración de usuarios

**Objetivo:** reglas de cuentas consistentes y mantenibles.

- Definir roles `admin` y `monitor` en código. Mapear `user` legado a `monitor` en consumidores y datos cuando proceda. No crear catálogo de permisos.
- Middleware autentica y valida rol general; servicios aplican invariantes y autorización vigente para cada caso de uso.
- Implementar listado, alta, edición, suspensión, eliminación/restablecimiento de cuentas según alcance aprobado.
- Respetar invariantes del último admin activo, restricciones sobre operaciones propias y administración de otros admins; Q-018 debe resolverse. El legado prohíbe eliminarse, suspenderse y cambiarse de rol; conservar esas guardias aplicables hasta resolución explícita, sin asumir que habilitan otras operaciones.
- Promoción monitor→admin elimina asignaciones en la misma transacción y revoca sesiones/autorizaciones anteriores (ADR-021). Resolver comportamiento inverso y credenciales de rol antes de implementarlos como definitivos.
- No admitir auto-registro, login social ni gestión multiempresa.

**Pruebas:** monitor denegado en toda administración; último admin protegido también con dos operaciones concurrentes; cambio de rol transaccional; duplicado; fallo de commit; no filtración de credenciales.

**Aceptación:** matriz de autorización administrativa verificable y coherente con DM §5.1; políticas aún abiertas bloquean únicamente las operaciones afectadas.

### T10 — Auditoría y operaciones sensibles

**Objetivo:** trazabilidad administrativa sin ampliar logs del robot.

- Definir eventos de alta, edición, borrado, suspensión, cambios de rol/asignaciones, reveal/reset, login/logout/revocación y acciones de control relevantes según política aprobada.
- Registrar actor, recurso, resultado, tiempo y correlación sin secretos ni payloads sensibles. Conservar identificación histórica aunque se elimine una cuenta.
- Reautenticar administrador antes de recuperar contraseña de monitor; validar MFA si la política lo exige. Auditar éxito y denegación.
- Definir retención, privacidad, acceso, atomicidad de eventos exitosos y registro de intentos fallidos (Q-016/046). No introducir almacenamiento de telemetría o registro de rutas por esta tarea.
- Revisar redacción de logs y errores, incluyendo fallos de adaptadores.

**Pruebas:** operación exitosa/denegada, usuario eliminado, concurrencia, fallo de persistencia, acceso monitor rechazado y ausencia de secretos.

**Aceptación:** eventos y política documentados; consulta administrativa autorizada si está aprobada; no confundir auditoría backend con R-07.

### T11 — Registro de modelos y configuración SALUS

**Objetivo:** extensibilidad por módulo vertical sin abstracción universal.

- Registrar exclusivamente SALUS en composición mediante identificador técnico estable. `model_id` no equivale al UUID de instancia.
- Definir contrato mínimo de registro/fábrica/configuración y rutas del módulo, conforme a AGENTS. Evitar `switch modelID` repartidos por servicios y modelos ficticios productivos.
- Inventariar parámetros reales del robot: navegación, alternativas de red del mismo dispositivo, simulación, rosbridge, dispatch, visión, persona, MJPEG, cámara, recordings, NVR y mantenimiento cuando aplicables.
- Distinguir defaults del módulo, datos por instancia y secretos externos. El hostname es propio de SALUS, no obligatorio para cualquier modelo.
- Preparar JSON Schema versionado, validación sintáctica y semántica, política de evolución, campos requeridos y dependencias. Resolver Q-051/055 antes de fijar contrato definitivo. No incluir parámetros inexistentes solo para hacer genérico el diseño.
- Validar destinos y prevenir SSRF, redirecciones arbitrarias, rebinding DNS y acceso a servicios internos no autorizados. No convertir un nombre de host en prueba de identidad de dispositivo. Resolver Q-001.
- Exponer información del modelo/esquema a administración sin secretos, según contrato aprobado.

**Pruebas:** modelo inexistente, schema inválido, versión no compatible, entradas malformadas, secretos no expuestos, destino no autorizado, registro duplicado y asociación modelo/instancia.

**Aceptación:** SALUS único registrado, configuración validada por su módulo y núcleo sin dependencia de particularidades. No modificar el rover.

### T12 — Inventario de robots y ciclo de vida de configuración

**Objetivo:** CRUD administrativo de instancias y destinos correctos.

- Implementar alta, consulta, listado, edición y baja/deshabilitación conforme a reglas aprobadas.
- Usar UUID de instancia, `model_id`, datos comunes y configuración específica versionada. No duplicar estado online, telemetría o mando como configuración persistente.
- Resolver si deshabilitar/eliminar robot permite conservar historial y asignaciones; definir efectos sobre conexiones, mando y cache.
- Un cambio de destino/configuración debe afectar de manera consistente a todos los servicios de la instancia; no cambiar navegación dejando cámaras/NVR de otro robot.
- Diferenciar configuración registrada de runtime aplicado; definir validación, precondiciones, resultado de cambios, fallos y retirada segura. No implementar cambios activos peligrosos por suposición.
- Separar selección de robot autorizado por un monitor de modificación administrativa de sus destinos.
- Preparar fixtures de dos robots simulados con configuración independiente.

**Pruebas:** CRUD, modelo incorrecto, configuración inválida, cambios simultáneos, destinos cruzados, acceso no autorizado, estado persistido tras reinicio y revocación de recursos afectados.

**Aceptación:** un admin registra A/B; un monitor solo descubre los robots autorizados. Cambio de configuración no permite mezclar recursos de instancias.

### T13 — Asignaciones y política de acceso a instancias

**Objetivo:** relación N:M y autorización centralizada.

- Implementar asignación/desasignación idempotente de monitores a robots existentes según contrato aprobado.
- Los admins acceden globalmente y no poseen filas de asignación.
- Una asignación es válida solo si el usuario es monitor, robot existe y acceso no está suspendido; considerar estado de cuenta/robot.
- Prevenir duplicados mediante PK/UNIQUE y transacciones; verificar rol y existencia dentro de la misma operación consistente.
- En toda ruta operativa comprobar sesión lista, robot, modelo de URL e inventario, y acceso vigente; después evaluar las guardias de mando del módulo.
- No implementar permisos por acción; las restricciones de controlador/espectador, mantenimiento y precondiciones físicas son reglas operativas, no un RBAC granular.
- Definir efecto de desasignación, baja, cambio de rol y reconfiguración en T14/T15/T21.

**Pruebas:** admin global, monitor A no accede B, model_id incorrecto, múltiples asignaciones, duplicados, carrera asignación/promoción, desasignación concurrente y error de commit.

**Aceptación:** matriz R-01/03/08/10 consistente; no existe acceso por UUID adivinado o por selección manipulada en frontend.

### T14 — Caché y mutex global de autorización

**Objetivo:** evitar reinserción de snapshots obsoletos y garantizar coherencia local conforme ADR-006/025.

- `ttlcache/v3`, cache-aside; caché de sesiones TTL fijo 1 h y asignaciones/suspensiones 5 min. Desactivar touch-on-hit. SQLite fuente de verdad.
- Snapshots inmutables; sesiones incluyen estado, rol y ambos vencimientos. No almacenar token crudo, contraseña ni secreto. No cachear permisos estáticos ni estado operativo de mando.
- Una instancia de coordinador de coherencia de aplicación inyectada desde composición; `sync.RWMutex` compartido por lectores/cargadores y todos los escritores de datos de acceso. No mutex independientes por repo.
- Hit: `RLock` → validar snapshot y expiraciones → liberar. Miss: liberar RLock, adquirir Lock, reconsultar caché, cargar SQLite, validar y publicar bajo Lock.
- Mutación: Lock → autorización vigente e invariantes → Tx → commit → invalidar entradas afectadas y marcar inadmisibles conexiones/mando según diseño de admisión → encolar efectos → Unlock. Si commit falla, no publicar cambios.
- Ejecutar cierres, notificaciones y I/O de red fuera del mutex. No esperar goroutines operativas bajo bloqueo. No introducir revisiones por usuario, locks distribuidos ni nuevas abstracciones globales no aprobadas.
- Resolver Q-049: la autorización es válida en su punto de verificación, no indefinidamente. Definir punto de admisión/despacho coordinado con el estado operativo. Distinguir comando admitido antes de revocación de comando nuevo. No considerar suficiente invalidar caché para retirar autoridad.
- Resolver capacidades de caché, índices para invalidación por usuario/robot y comportamiento ante errores; no usar snapshots vencidos como fallback autorizado.
- Medir contención; evitar trabajo criptográfico pesado dentro del bloqueo.

**Pruebas deterministas:** miss concurrente con revocación, relectura tras invalidación, dos mutaciones simultáneas, expiración con snapshot presente, fallo de commit, invalidación completa por usuario/robot, carrera de admisión y ausencia de deadlocks. Ejecutar race detector.

**Aceptación:** pruebas demuestran coherencia local para todos los escritores; no se afirma revocación física hasta T21/E2. No hay caché remota Go–Node.

### T15 — Suspensiones persistentes y revocación lógica

**Objetivo:** ADR-027 y R-13.

- Admin puede suspender todo acceso de un monitor a uno o todos sus robots asignados sin desasignarlo.
- Persistir suspensión sin vencimiento automático; sobrevive a reinicios; solo admin levanta. Representación física y alcance sobre futuras asignaciones: resolver Q-053.
- Impedir nuevos accesos en todas las sesiones del monitor, incluidas sesiones futuras; invalidar todas las URLs afectadas, incluso no utilizadas.
- Invalidar cache en la transacción coordinada y emitir los efectos de cierre de sockets, video y otros recursos. Retirar mando mediante mecanismos existentes; T21/T24 completan efectos efectivos.
- Notificar suspensión al usuario sin conceder acceso a datos del robot.
- Levantar suspensión no reactiva URLs antiguas ni concede mando.
- Distinguir suspensión de cuenta, suspensión de acceso a robot, desasignación y revocación de mando.

**Pruebas:** suspensión A no afecta B, todas las sesiones afectadas, persistencia tras reinicio, carreras con emisión de URL, restablecimiento solo admin, no reactivación automática, fallo de commit.

**Aceptación:** bloqueo lógico efectivo y verificable; integración de cierre operativo y multimedia obligatoria antes de aceptar E1, sin falsear cobertura.

### T16 — Contratos HTTP administrativos y API

**Objetivo:** cerrar interfaz consumida por frontend.

- Conservar rutas de identidad existentes cuando sea viable (ADR-014 es propuesta); inventariar `/api/session`, `/api/session/login`, `/keepalive`, `/logout`, `/password`, `/totp`, `/api/users` y acciones reveal/reset. Los sufijos anteriores pertenecen a `/api/session` cuando corresponde.
- Definir rutas, DTOs, errores, CSRF, idempotencia, filtros, límites y versionado de usuarios, inventario, modelos, asignaciones, suspensiones y auditoría.
- Las rutas operativas públicas utilizan `/api/robots/{model_id}/{robot_id}/...` según ADR-031. No confundir namespace operativo con rutas comunes de inventario.
- Proponer OpenAPI u otro contrato legible y ejecutable que respete convenios existentes. No fijar rutas nuevas sin revisar router y frontend.
- Mantener transporte delgado; mapear errores de dominio a HTTP de forma coherente. Nunca devolver errores internos con secretos.
- Pruebas de contrato positivas y negativas por endpoint; verificar consumidores y documentación.

**Aceptación:** contratos aprobados para flujos implementados, suite HTTP automatizada, administración integrada sin acceso indebido.

---

## 6. Fase C — Migración operativa y multirobot

### T17 — Adaptador del protocolo SALUS

**Objetivo:** comunicación real con un SALUS simulado a través del protocolo existente.

- Usar el contrato caracterizado en T03 y el entorno T04. No crear protocolo nuevo.
- Implementar adaptador WebSocket por instancia, con conexión/cancelación/cierre, timeouts, límites de tamaño y pendientes, control de backpressure y reconexión conforme a evidencia.
- Preservar correlación `requestId`/`client_req_id`, semántica de ack, telemetría y notificaciones; separar respuestas de peticiones concurrentes y descartar respuestas tardías cuando corresponda.
- Mantener enlace compartido por robot cuando lo exige el legado; no abrir un enlace de control al rover por cada operador de forma incompatible con el lease.
- Caracterizar `salusLink.mjs` y `salus_web`; no adoptar automáticamente todos los límites numéricos del legado como nuevos requisitos. Conservar límites relevantes o documentar cambios aprobados.
- No insertar identificadores públicos de usuario, modelo o sesión en el protocolo privado del rover.
- Cerrar goroutines, timers, pendientes y recursos cuando se pierde conexión; no reenviar comandos automáticamente si la semántica no lo autoriza.
- Integrar con interfaces específicas de SALUS, no un `RobotTransport` universal para futuros modelos.

**Pruebas:** conexión real simulada, ack correcto, respuesta fuera de orden, timeout, payload inválido, desconexión, cierre limpio, mensajes de otra instancia no correlacionados. Dobles de prueba para casos difíciles y grabaciones sanitizadas selectivas.

**Aceptación:** Go intercambia mensajes con SALUS simulado según contrato, sin depender de Node ni alterar el rover. Q-031/035/036/048 quedan con evidencia y pendientes claramente separados.

### T18 — Runtime por robot y gateway operativo

**Objetivo:** aislamiento de recursos y conexiones por UUID de instancia.

- Crear runtime por robot configurado, con ciclo de vida, enlace, estado y cancelación independientes. Determinar creación bajo demanda/arranque conforme a contratos aprobados.
- Separar estado mutable por instancia; una caída o reconexión no debe alterar otro robot. No usar singleton global de destino o control.
- Registrar rutas específicas de SALUS en composición: namespace confirmado, recursos definidos por inventario T03. No proxy universal arbitrario ni routing por URL enviada desde cliente.
- Resolver upstream exclusivamente desde configuración validada del robot; aplicar allowlists de recursos/métodos, tamaños, timeout, tipos de contenido, headers y sanitización de rutas.
- Preservar controles de origen, CSRF, cookies y restricciones del gateway anterior; controlar redirecciones y respuestas `Location`.
- Identificar y administrar recursos persistentes por usuario/sesión/robot; evitar fugas de goroutines/sockets. Coordinar con T14/T15 y T19.
- Definir disponibilidad/estado online como información de runtime, sin afirmar que estar conectado concede autoridad.

**Pruebas:** dos runtimes simultáneos; destino A/B inequívoco; modelo incorrecto; intento de traversal/SSRF; conexión no autorizada; cierre individual; reinicio A sin afectar B.

**Aceptación:** gateway protegido y runtime multirobot probado en local; no destinos cruzados.

### T19 — URL operativa temporal y reemplazo de socket

**Objetivo:** ADR-024 y §5.4.

- Registrar URL aleatoria criptográficamente segura por par `(sessionID, robotID)`. Un solo identificador vigente por par, búsqueda/creación atómica; reutilizarlo mientras siga vigente.
- Diferentes sesiones de la misma cuenta tienen accesos independientes; diferentes robots también.
- Vincular identificador a sesión propietaria y robot/modelo. Conocer la URL no autoriza. Verificar cookie/sesión, origen y acceso al Upgrade.
- Asegurar una sola conexión activa por URL. Reemplazar de forma atómica: la antigua pierde admisión antes de que la nueva pueda enviar comandos; su cierre tardío no elimina el registro nuevo ni renueva autoridad.
- Resolver vigencia exacta, caducidad, reconexión y semántica de mando preservado (Q-050/054). No confundir TTL de caché con duración de URL.
- Ante logout, expiración, desasignación, suspensión y baja, invalidar los accesos afectados. La emisión concurrente no puede escapar de la revocación.
- No utilizar este mecanismo para video (ADR-012 es de E2).

**Pruebas:** dos emisiones concurrentes devuelven mismo identificador, sesión ajena rechazada, robot/modelo alterado rechazado, reemplazo rápido de socket, cierre tardío, carrera revocación/emisión, URLs revocadas no restauradas.

**Aceptación:** invariantes de unicidad y pertenencia comprobadas mediante pruebas concurrentes y conexión real simulada.

### T20 — Autoridad de mando, solicitudes y prioridad administrativa

**Objetivo:** adaptar el arbitraje existente por robot conforme ADR-018.

- Caracterizar el coordinador legado: propietario, fases idle/owned/stopping/fault, revision, lease, stopAndFence y guardias de transferencia. Los nombres de estado definitivos se obtienen del contrato aprobado.
- Un robot admite como máximo un propietario efectivo del mando. Diferenciar acceso, espectador, solicitud, mando y capacidad de conducir.
- Si el robot está disponible, ambos roles adquieren mando directamente conforme a guardias existentes.
- Si está ocupado, monitor solicita mando; el propietario gestiona lista y puede aceptar/denegar una solicitud. Denegar elimina solo esa solicitud y notifica.
- Aceptar transfiere con mecanismos seguros existentes; no conceder nuevo mando hasta satisfacer la evidencia lógica exigida por contrato. Conservar solicitudes restantes y asignar su gestión al nuevo propietario.
- Admin puede tomar mando sin aprobación previa, conservando transferencia segura. Notificar al desplazado; implementar devolución opcional al anterior según política aprobada. No otorgar arbitrariamente mando a terceros.
- Si transferencia falla, conservar estado de bloqueo/fallo correspondiente; no promover nuevo controlador porque expiró una espera.
- Resolver Q-021/029/031/032/034: expiración de solicitudes, desconexiones, retorno administrativo, continuidad de misiones, semántica de keepRoute y lease. No agregar política nueva unilateral.
- Usar secuencias y estados del legado para construir pruebas; no igualar automáticamente las políticas viejas a las nuevas reglas confirmadas.

**Pruebas:** adquisición simultánea, robot libre, solicitud aceptada/denegada, conservación de pendientes, prioridad admin, notificaciones, transferencia fallida, respuesta tardía, propietario desconectado, revocación durante transferencia.

**Aceptación:** exclusividad por robot demostrada; lista de solicitudes y prioridad cumplen ADR-018; el comportamiento de seguridad mantiene guardias existentes y divergencias justificadas.

### T21 — Exclusividad manual por cuenta y revocación operativa efectiva

**Objetivo:** coordinar invariantes globales y retirada segura.

- Un monitor puede poseer mando de varios robots y monitorear/ejecutar operaciones autónomas de los asignados, pero solo conducir manualmente uno por cuenta, incluso con varias sesiones/pestañas.
- La comprobación al habilitar la conducción manual debe ser atómica y vincularse al estado efectivo del mecanismo existente. Definir cuándo se adquiere/libera la exclusividad y qué sucede ante transferencia, expiración, desconexión y fallo.
- No introducir un coordinador global independiente de concurrencia ni un nuevo mecanismo distribuido. Utilizar límites de aplicación aprobados y las invariantes del DM.
- Conservar guardias de `navigationPolicy.mjs`: lector/espectador, controlador, validación de mensajes y operaciones de parada autorizadas. No confundir la capacidad de parada con una autorización por comando basada en RBAC.
- Integrar T14/T15/T19: invalidación lógica debe impedir admisiones nuevas y encolar cierres/retiro seguro. La retirada no es equivalente a cerrar el socket ni a confirmar inmovilidad.
- Mantener mecanismos del lease del rover y precedencia de control local. No modificar timeout, frenado, guardias, parada/rearme o políticas de recuperación sin evidencia y decisión correspondiente.
- Caracterizar la secuencia existente de stop-and-fence, incluyendo evidencia de bloqueo, quiescencia de misión y frenado. No tratar `brakeSequenceComplete` como prueba de velocidad física cero.
- En caso de desconexión, expiración o reinicio, verificar comportamiento existente; no recuperar automáticamente autoridad obsoleta ni diseñar una reconciliación nueva no aprobada.
- Registrar estados observables de revocación y errores. Cualquier divergencia insegura bloquea la aceptación del flujo.

**Pruebas:** dos sesiones de M1 intentan conducción manual sobre A/B; una sola habilitación; mando múltiple sigue permitido. M2 controla B independientemente. Revocación durante admisión, logout con mando, suspensión A, cierre de socket viejo, pérdida de lease, timeout de retirada y fallo de backend.

**Aceptación:** invariantes lógicas y comunicación verificadas en simulación. Evidencia física pendiente E2 señalada expresamente (Q-005/007/032/033/044/049).

### T22 — Navegación, telemetría, modos y misiones

**Objetivo:** preservar capacidades existentes y adaptarlas a instancias.

- Migrar las operaciones de navegación y control manual identificadas en T03; no rediseñar la navegación autónoma.
- Conservar snapshots, estado, mapas/rutas existentes, misiones, patrulla, telemetría, notificaciones, correlación y validaciones pertinentes.
- Preservar guardias de autoridad, estado seguro, parada y rearme existentes. Diferenciar acceso de espectador y control.
- Aislar suscripciones y datos por robot; un mensaje de A no aparece como B en frontend.
- Medir efecto de telemetría sobre colas de control y backpressure; no permitir acumulación ilimitada. Resolver clasificación/prioridad/caducidad mediante evidencia y aprobación cuando cambie política.
- No desarrollar nuevas funcionalidades de registro de rutas o logs del rover.
- Realizar pruebas de paridad selectivas con Node usando la misma simulación y reset entre ejecuciones. Comparar resultados semánticos, no igualdad exacta de UUID, tiempo o trayectoria física no determinista.

**Aceptación:** casos de navegación/control/telemetría aplicables funcionan en A y B, y divergencias del legado están explicadas por nuevos requisitos o pendientes.

### T23 — Servicios auxiliares y mantenimiento

**Objetivo:** no perder recursos existentes durante la migración.

- Migrar únicamente servicios inventariados y utilizados: rosbridge, simulación, dispatch, vision, person, MJPEG, recordings, NVR, weather, reboot y otros hallados en T03, respetando disponibilidad real y dependencias.
- Reutilizar servicios comunes solo si su semántica es realmente común; configuración y destinos particulares dentro del módulo SALUS.
- Mantener restricciones del gateway; por ejemplo el dispatch directo no debe eludir el canal de navegación autorizado cuando control gestionado esté habilitado.
- NVR: acceso según ADR-026, no restricción granular por rol una vez autorizado al robot; conservar precondiciones, validación de respuesta y secreto técnico externo.
- Reinicio de robot: conservar confirmaciones y precondiciones reales; en E1 probar únicamente adaptadores de prueba y simulación. No ejecutar reinicio de host físico.
- Grabaciones: conservar consulta/descarga aplicable; no implementar sincronización Wi-Fi ni nuevo almacenamiento.
- Weather: inventariar contrato y uso, probar mediante dependencia de prueba cuando no haya proveedor local; no usar claves productivas.

**Pruebas:** servicio configurado/no disponible, acceso no autorizado, error/timeout, destino incorrecto, respuesta inválida, recurso cruzado, cierre de acceso y no filtración de tokens.

**Aceptación:** inventario T03 cubierto por pruebas de contrato/integración o pendiente explícito; no se presenta un mock como integración real.

### T24 — Preservación de multimedia existente

**Objetivo:** mantener las cámaras existentes sin desarrollar la nueva arquitectura de E2.

- Inventariar WHEP, PTZ, perfiles, MJPEG, negociación, sesiones, `Location`, PATCH/DELETE, headers, origen y revocación del sistema legado.
- Adaptar señalización y selección de cámara al robot correcto conforme a contratos aplicables; respetar guardias de PTZ y acceso por instancia.
- Mantener transporte multimedia legado y no introducir MediaMTX central, retranscodificación, distribución nueva o retiro de VPN.
- Validar pertenencia de recursos de sesión y negar accesos cruzados. Tratar cambios de autorización y cierre de video existente conforme ADR-027.
- **Riesgo a resolver:** si el medio legado llega directamente al navegador o un servicio no permite finalizar sesiones activas, comprobar el mecanismo existente y si puede cumplir revocación efectiva sin alterar el rover ni anticipar E2. No afirmar cierre de video por bloquear solamente una URL de señalización.
- Ante incompatibilidad entre alcance E1, revocación total y capacidades legadas, registrar Q-008/Q-022/Q-026, evidencia y decisión requerida. No introducir MediaMTX central ni modificar el rover como solución unilateral. El responsable debe aprobar cualquier ajuste de secuencia o alcance; no aprobar E1 como completa si el requisito aplicable sigue incumplido.
- Probar servicios que existan en simulación. Para cámaras físicas no disponibles, utilizar fixtures/dobles de señalización para contratos y registrar validación real E2 pendiente.

**Pruebas:** negociación autorizada, robot incorrecto, sesión de cámara ajena, rewriting seguro de Location, PATCH/DELETE según contrato, suspensión, cierre y fallos. Si no se dispone de medios reales, separar la evidencia de señalización de reproducción efectiva.

**Aceptación:** compatibilidad multimedia existente comprobada en el nivel posible, ausencia de regresiones conocidas y pendientes físicos explícitos. Cualquier falta de revocación efectiva se trata como bloqueo, no como éxito.

---

## 7. Fase D — Integración, pruebas y entrega

### T25 — Nginx, Compose y configuración local

**Objetivo:** entorno reproducible del sistema nuevo sin convivencia productiva con Node.

- Usar Nginx como único punto de entrada de aplicación HTTPS/WSS; revisar configuración piloto existente y frontend.
- Contenedores Go, frontend/Nginx, volumen SQLite y red de simulación. Reutilizar estructura existente; no exponer directamente puertos internos operativos al navegador salvo contratos multimedia legados evaluados en T24.
- TLS local con confianza controlada, origen correcto, forwarded headers solo de proxy confiable, Upgrade WS, límites de cuerpos, timeouts, buffering y streaming coherentes con contratos.
- Secrets externos, `.env.example` sin datos reales, permisos de volúmenes, health/readiness, cierre ordenado, no montar socket Docker innecesariamente.
- Configuración de desarrollo con una o dos simulaciones, reset y pruebas aisladas; no ejecutar producción.
- Validar compilación e imagen Go, persistencia ante reinicio y reproducción desde un checkout limpio. Preparar artefactos para futuro servidor Windows/Docker sin afirmar compatibilidad real no comprobada.

**Aceptación:** comandos de arranque local documentados y verificados; acceso HTTPS/WSS, BD persistente, dos destinos de prueba, no backend Node en el stack nuevo. Q-020 sigue pendiente para servidor real.

### T26 — Frontend modular e integración completa

**Objetivo:** Cockpit funcional con el backend Go y flota multirobot.

- Identificar consumidores actuales de identidad, SessionGate, roles, CSRF, APIs operativas, destino y configuración.
- Migrar autenticación y estados de sesión; conservar UX y funcionalidades aplicables. `user` legado pasa a `monitor` conforme contrato.
- Administración de usuarios, roles, robots, asignaciones, suspensión/restablecimiento y auditoría según permisos.
- Registro de modelos frontend y formularios derivados de esquema cuando corresponda; validación autoritativa backend.
- Interfaz de selección de robots autorizados y acceso simultáneo a varios. Aislar estado y conexiones por robot, sesión y contexto de vista; evitar que cambiar de robot reasigne accidentalmente joystick, cámara, mapa o misión.
- Interfaz SALUS específica de navegación, telemetría, control, solicitudes, notificaciones y multimedia existente.
- Mostrar claramente propietario, espectador, solicitud pendiente, transición, estado no disponible, suspensión y errores. No conceder control por estado optimista antes de respuesta confirmada.
- Manejar revocación y expiración sin conservar acceso visual/operativo obsoleto; cerrar recursos afectados; mantener los otros robots cuando siga autorizado.
- Verificar que frontend no contiene destinos privados arbitrarios ni reglas de negocio duplicadas. Revisar modo directo/managed para evitar bypass no aprobado.
- Adaptar contratos de NVR y servicios auxiliares.

**Pruebas:** dos usuarios simultáneos, dos robots, cambios de selección, sockets independientes, dos pestañas de una cuenta, aviso de desplazamiento/suspensión, expiración y regresión de controles existentes.

**Aceptación:** E2E local con Go, Nginx y simulación; no dependencia funcional de Node. No se confunde frontend compilado con flujo validado.

### T27 — Suite integral, pruebas diferenciales y fallos

**Objetivo:** evidencia de cumplimiento y no regresión.

- Ejecutar matriz de la sección 9 y catálogo T03.
- Unitarias e integración rápidas sin Gazebo cuando no aporta evidencia; SIL para operación real de software robótico simulado.
- Caracterización/Golden Master y comparación diferencial selectiva con Node cuando exista contrato comparable. Ejecutar secuencialmente contra simulación restablecida o instancias aisladas. No duplicar comandos productivos.
- Registrar diferencias de contrato como regresión, cambio esperado por requisito, defecto legado, no determinismo, pendiente o caso no comparable.
- Fuzzing selectivo de parsers/configuración/WS y pruebas de carrera en Go. Verificar limpieza de recursos.
- Inyectar fallos en red de pruebas, por ejemplo desconexión o retardo controlado; no modificar red productiva. Registrar condiciones reproducibles.
- Revisar seguridad de administración, SSRF, CSRF, secretos, cookies, sesión y acceso cruzado; validar invariantes de mando y revocación.
- Toda prueba fallida se registra y se corrige o se marca bloqueada con responsable y decisión. No eliminar pruebas para obtener pipeline verde.

**Aceptación:** matriz trazable, cero divergencias inseguras conocidas aceptadas y regresiones aplicables resueltas. Hardware real/servidor objetivo quedan pendientes E2.

### T28 — Rendimiento y experimentos reproducibles

**Objetivo:** medir R-05 sin inventar latencia cero ni superioridad tecnológica.

- Medir tiempo de procesamiento del backend y latencia de ida/vuelta de mensajes, distinguiéndolos del tiempo de actuación física y latencia cámara-pantalla.
- Usar baseline Node y Go con versiones, misma carga, recursos, escenario, servicios y estado inicial equivalentes. Si los contratos nuevos no son comparables, medirlos por separado.
- Escenarios: una y dos instancias, tráfico de control representativo (20 Hz según DM §5.3 para el benchmark), telemetría, operaciones administrativas concurrentes, hits/misses de caché, revocaciones y reconexión.
- Registrar p50/p95/p99, cantidad de muestras, errores/timeouts, throughput, CPU/RAM, goroutines, contención mutex, estado de caché y RTF de cada simulación.
- Evitar medir rendimiento con race detector activo como si fuera representativo de release. Registrar warmup, repeticiones, configuración y limitaciones. Separar reloj monotónico del backend y tiempo simulado.
- Evaluar sobrecarga de dos simulaciones independientes; si el RTF impide comparaciones, ajustar el experimento o declarar limitación.
- No imponer umbrales numéricos sin mediciones y aprobación Q-015. No declarar que Go supera Node sin evidencia comparable.

**Aceptación:** informe con procedimiento reproducible, datos brutos sanitizados, métricas y conclusiones limitadas a lo observado. Propuesta de umbrales pendiente de validación.

### T29 — CI/CD, calidad y empaquetado

**Objetivo:** automatizar las verificaciones y preparar releases sin despliegue productivo E1.

- Inspeccionar workflows existentes y reutilizar convenciones.
- Configurar GitHub Actions para formato, build, `go vet`, pruebas unitarias/integración, race detector y controles de dependencias/seguridad pertinentes. Fuzzing acotado para entradas críticas.
- Ejecutar pruebas frontend según scripts reales (`package.json`, lockfile y framework). No inventar comandos inexistentes.
- Ejecutar SIL en runner compatible o localmente de forma reproducible. Si GitHub hosted no soporta GPU/ROS/recursos necesarios, registrar limitación y alternativa; no declarar cobertura automática inexistente.
- Separar verificaciones rápidas y costosas. Ejecutar suites relevantes con condiciones de CI que realmente estén disponibles.
- Construir imágenes reproducibles, versión/commit/digest, manifiesto de release, configuración y versión de esquema. GHCR conforme ADR-008, sujeto a permisos/credenciales y autorización de publicación.
- No activar CD hacia servidores o rovers físicos en E1. Preparar procedimiento de despliegue y rollback para E2; no diseñar rollback automático que restaure datos obsoletos o reabra accesos revocados.
- Gestionar secretos mediante mecanismos del repositorio y del CI; evitar exposición en logs.

**Aceptación:** workflow verificable, artefactos locales reproducibles, pruebas fallidas bloquean integración. Publicación GHCR o ejecución remota no se afirma si no se realizó.

### T30 — Cierre de E1 y entrega a E2

**Objetivo:** entregar software verificable y lista de integración real pendiente.

- Consolidar documentación, commits, configuración local, scripts, contratos, DDL, diagramas necesarios, evidencia de pruebas y benchmarks.
- Revisar cobertura R/ADR/FL/Q, exclusiones y diferencias del legado. Actualizar AGENTS solo si cambió organización arquitectónica efectiva, no duplicar reglas funcionales del DM.
- Registrar nuevos hallazgos y propuestas en DM conforme a su procedimiento; no editar decisiones confirmadas sin aprobación.
- Preparar paquete de transición E2: imágenes/versions, configuración por robot, checklist de hardware/red, migración de cuentas si corresponde, backup/rollback y guardias de corte.
- E2 empieza desplegando e integrando el backend Go y frontend con rovers reales; no comenzar cámaras centralizadas hasta aceptación satisfactoria de esa integración.
- No presentar la ejecución en simulación como verificación física ni declarar reemplazado Node.

**Aceptación:** Definition of Done completa, bloqueos y pruebas pendientes visibles, entrega reproducible desde entorno limpio y revisión del responsable.

---

## 8. Contratos e invariantes transversales

### 8.1. Invariantes de identidad, acceso y datos

| ID | Invariante | Tareas |
|---|---|---|
| INV-01 | Solo admin/monitor; el monitor no administra cuentas o inventario. | T09 |
| INV-02 | Admin global, sin asignaciones explícitas; último admin activo protegido según regla aprobada. | T06, T09, T13 |
| INV-03 | Promoción elimina asignaciones atómicamente y revoca autorizaciones anteriores. | T09, T14 |
| INV-04 | Sesión vencida, revocada o no lista no autoriza operación. | T08, T14 |
| INV-05 | La URL no concede acceso; sesión, robot y modelo deben corresponder. | T13, T19 |
| INV-06 | Monitor accede solo a instancias asignadas no suspendidas y con cuenta/robot habilitados según política. | T12–T15 |
| INV-07 | Suspensión persistente bloquea nuevas sesiones/accesos y recursos activos; solo admin levanta. | T15, T21, T24 |
| INV-08 | Commit fallido no publica cambios ni deja caché incoherente; no reinserción obsoleta. | T06, T14 |
| INV-09 | Datos de A no se mezclan con B, incluidos destino, telemetría y respuestas. | T12, T17, T18, T22 |
| INV-10 | Ninguna credencial recuperable, token crudo o secreto aparece en logs/DTOs no autorizados. | T07, T10 |

### 8.2. Invariantes operativas

| ID | Invariante | Tareas |
|---|---|---|
| INV-11 | Un único mando efectivo por robot. | T20 |
| INV-12 | Un monitor puede tener varios mandos, pero una sola conducción manual por cuenta. | T21 |
| INV-13 | Una URL vigente por (sesión, robot), un socket activo por URL. | T19 |
| INV-14 | La conexión reemplazada no puede seguir admitiendo comandos ni borrar la nueva. | T19, T21 |
| INV-15 | Transferencia segura antes de habilitar mando nuevo; fallo no concede autoridad por defecto. | T20 |
| INV-16 | Prioridad admin no elimina guardias de seguridad. | T20 |
| INV-17 | Solicitudes restantes permanecen después de transferir; no se otorga mando automático. | T20 |
| INV-18 | Revocación lógica impide nuevas admisiones; efectos externos se verifican aparte. | T14, T15, T21 |
| INV-19 | No se recupera autoridad obsoleta automáticamente tras reinicio; verificar mecanismos existentes. | T21 |
| INV-20 | Software del rover original y contrato privado no se alteran sin aprobación. | Todas |

### 8.3. Especificación de flujos concurrentes

Para cada transición crítica de mando, suspensión, reconexión o expiración, documentar:

```text
Estado inicial y actores autorizados
Evento y precondiciones
Punto de linealización / decisión atómica
Cambios de estado y datos
Efectos externos y orden
Timeout, error y estado resultante
Eventos concurrentes que pueden intercalarse
Prueba determinista de cada carrera relevante
```

No mantener mutex durante I/O de red ni esperar workers bajo un lock que dichos workers necesitan. Definir orden de adquisición de locks existentes; evitar deadlocks. No introducir nuevas políticas de control para resolver solo una dificultad técnica.

---

## 9. Matriz mínima de aceptación

Esta matriz no reemplaza el inventario completo T03. Cada caso tendrá fixture, pasos automatizados cuando sea viable, resultado esperado, evidencia y nivel de prueba. Las expectativas con política abierta se precisan antes de declarar el caso aprobado.

| ID | Escenario | Resultado esperado | Nivel |
|---|---|---|---|
| PA-01 | Arranque con BD vacía | Migraciones y configuración verificadas | Integración |
| PA-02 | Reabrir BD existente | Datos y esquema preservados | Integración |
| PA-03 | Fallo de migración/Tx | Rollback, sin estado parcial | Integración |
| PA-04 | Restaurar backup local | Integridad y datos comprobados | Integración |
| PA-05 | Login válido/inválido | Solo credencial válida autoriza según etapa MFA | HTTP |
| PA-06 | Sesión incompleta | No acceso operativo | HTTP/WS |
| PA-07 | 12 h absolutas | Expira aun con actividad | Reloj de prueba |
| PA-08 | 30 min de inactividad | Expira según política aprobada | Reloj de prueba |
| PA-09 | Heartbeat/telemetría automática | No renueva por sí sola | Integración |
| PA-10 | Logout/cambio de contraseña | Sesiones afectadas revocadas | Integración |
| PA-11 | CSRF/origen incorrecto | Rechazo | HTTP/WS |
| PA-12 | Monitor administra cuentas | Rechazo | HTTP |
| PA-13 | Dos acciones sobre último admin | Invariante preservada | Concurrencia |
| PA-14 | Promoción monitor→admin | Elimina asignaciones y revoca acceso anterior | Tx |
| PA-15 | Recuperar contraseña sin reauth | Rechazo y auditoría | HTTP |
| PA-16 | Recuperación autorizada monitor | Solo respuesta autorizada, sin filtración en logs | HTTP |
| PA-17 | Modelo/configuración inválidos | Rechazo | HTTP |
| PA-18 | URL modelo no coincide con instancia | Rechazo | HTTP/WS |
| PA-19 | Monitor A intenta acceder B | Rechazo en todos los servicios | Integración |
| PA-20 | Admin accede A/B sin asignaciones | Acceso conforme a guardias | Integración |
| PA-21 | Asignación duplicada/concurrente | Sin duplicados | Tx/concurrencia |
| PA-22 | Revocación durante cache miss | No se publica snapshot obsoleto | Concurrencia |
| PA-23 | Commit de desasignación falla | Estado previo coherente | Integración |
| PA-24 | Suspensión de A | Bloqueo de A, B conserva acceso | Integración/SIL |
| PA-25 | Reinicio con suspensión | Suspensión persiste | Integración |
| PA-26 | Restablecimiento por monitor | Rechazo | HTTP |
| PA-27 | Restablecimiento por admin | Acceso nuevo permitido; URL vieja no revive | HTTP/WS |
| PA-28 | Dos solicitudes de URL mismo par | Una URL vigente | Concurrencia |
| PA-29 | URL de otra sesión | Rechazo | WS |
| PA-30 | Reemplazo socket | Antiguo pierde admisión; cierre tardío no afecta nuevo | WS |
| PA-31 | Emisión de URL concurrente con suspensión | No queda URL utilizable | Concurrencia |
| PA-32 | Dos robots simulados | Ambos responden independientemente | SIL |
| PA-33 | Comando autorizado A | No modifica B | SIL |
| PA-34 | Telemetría A/B | Sin contaminación de datos | SIL/E2E |
| PA-35 | Dos usuarios solicitan robot libre | Un solo propietario | Concurrencia/SIL |
| PA-36 | Solicitar mando ocupado | Solicitud pendiente, no control anticipado | SIL |
| PA-37 | Denegar solicitud | Elimina solo la solicitada y avisa | Integración |
| PA-38 | Aceptar solicitud | Transferencia segura, solicitudes restantes conservadas | SIL |
| PA-39 | Prioridad admin | Toma conforme guardias; avisa desplazado | SIL |
| PA-40 | Falla la transferencia | No habilita nuevo mando sin evidencia | SIL/doble |
| PA-41 | Devolución administrativa | Conforme a política aprobada; no autoridad arbitraria | SIL |
| PA-42 | Un monitor posee mando A/B | Permitido conforme reglas | SIL |
| PA-43 | Dos sesiones misma cuenta intentan conducir A/B | Solo una habilitación manual | Concurrencia/SIL |
| PA-44 | Dos cuentas operan robots distintos | Independencia de autoridad | SIL |
| PA-45 | Espectador intenta control manual | Rechazo por guardia de autoridad | WS |
| PA-46 | Revocación durante conducción | Cierre/admisión y retirada conforme contrato | SIL |
| PA-47 | Se pierde enlace A | B continúa; A sigue política existente | SIL |
| PA-48 | Reinicio del backend | No autoridad obsoleta; persistencia administrativa | SIL |
| PA-49 | Lease/heartbeat vencido | Retirada conforme contrato existente | SIL |
| PA-50 | Ack tardío/de otro robot | No se asigna a operación equivocada | WS |
| PA-51 | Mensaje malformado/tamaño excesivo | Rechazo controlado | Fuzz/WS |
| PA-52 | Destino/ruta manipulados | SSRF/traversal/cross-instance rechazados | Integración |
| PA-53 | NVR autorizado/no autorizado | Respeta acceso, guardias y respuesta válida | Contrato |
| PA-54 | Reinicio remoto sin precondición | Rechazo; sin acción física | Doble |
| PA-55 | Servicios auxiliares no disponibles | Error explícito, sin falsear éxito | Integración |
| PA-56 | WHEP de otro robot/sesión | Rechazo y Location seguro | Contrato |
| PA-57 | Suspensión con multimedia activa | Cierre efectivo o bloqueo documentado | Integración |
| PA-58 | Selección de robot en frontend | Estado y recursos corresponden a instancia | E2E |
| PA-59 | Expiración/suspensión en frontend | Aviso y retirada de accesos afectados | E2E |
| PA-60 | Escenario de paridad Node/Go | Sin regresiones inesperadas en contratos conservados | Diferencial |
| PA-61 | Carga 20 Hz + administración | Métricas reproducibles y sin violar invariantes | Benchmark |
| PA-62 | Dos simulaciones, reinicio individual | A/B aislados, recursos medidos | SIL |
| PA-63 | Build limpio y pipeline | Verificaciones reales y artefacto reproducible | CI |
| PA-64 | Revisión de repositorio rover | Sin modificaciones no autorizadas | Auditoría |
| PA-65 | Revisión de alcance | No híbrido, no MediaMTX central, no VPN final ni requisitos excluidos | Revisión |

### 9.1. Estrategia de pruebas por nivel

| Nivel | Qué verifica | Ejecución |
|---|---|---|
| Unitario | Dominio, reglas, estados, relojes y errores | Cada cambio |
| Integración | SQLite real, repositorios, caché, API, transacciones | CI y local |
| Contrato | HTTP/WS, mensajes y adaptadores | Cada cambio relevante |
| Concurrencia | Intercalados controlados, locks, revocación, race detector | CI/local |
| SIL | Software SALUS real sobre física simulada | Hitos operativos y release E1 |
| E2E | Navegador, Nginx, Go y recursos simulados | Hitos y aceptación |
| Diferencial selectivo | Comportamientos legados preservados | Cuando sea útil |
| Hardware real | Garantías físicas, red y servidor objetivo | E2, no E1 |

Pruebas Go típicas, solo si corresponden al repo:

```bash
go test ./...
go vet ./...
go test -race ./...
# Ejecutar benchmarks y fuzz targets existentes con parámetros documentados.
```

No utilizar la ausencia de data races como prueba suficiente de ausencia de carreras lógicas. No crear sleeps largos para esconder problemas de sincronización; preferir barreras, relojes inyectados y eventos observables.

---

## 10. Decisiones pendientes y bloqueos

El DM v0.10 sigue indicando que no es una especificación de implementación aprobada en su totalidad. Resolver las cuestiones críticas antes de implementar la funcionalidad afectada. Las propuestas de solución deben distinguirse de las decisiones confirmadas.

| Q | Pendiente | Bloquea o condiciona |
|---|---|---|
| Q-001 | Enrolamiento/identidad del robot, destinos confiables y SSRF | T11/T12/T18 |
| Q-002 | Revocación lógica y efectiva de acceso, sesiones, asignaciones, mando | T14/T15/T21/T24 |
| Q-003/004 | Sustituidas: no coherencia/indisponibilidad Go–Node | No implementar |
| Q-005/007 | Reinicio/pérdida de enlace durante movimiento o misión | T20/T21/T27; físico E2 |
| Q-006 | Ciclo de vida de enlaces y aislamiento por robot | T17/T18 |
| Q-008 | Cierre de video activo y revocación | T24; nueva arquitectura E2 |
| Q-009/010 | Rutas MediaMTX central y dimensionamiento de red | E2 |
| Q-011 | Prioridad control frente a video y colas | T17/T22/T28; completar E2 |
| Q-012 | Cerrada por exclusión Wi-Fi | No implementar |
| Q-013/014/047 | Importación, rollback, backups y restauración segura | T06/T29/T30; corte E2 |
| Q-015 | Umbrales de latencia y seguridad operacional | T28; validación física E2 |
| Q-016/046 | Auditoría, retención, privacidad y correlación | T10 |
| Q-017/024 | Cobertura simulación, concurrencia, fallos y criterios de aceptación | T03/T04/T27 |
| Q-018 | Creación de admins, límites de rol y equivalencia con R-01 | T07/T09 |
| Q-019/023/026 | Interpretación de video directo, H.264/TURN y WHEP objetivo | E2; compatibilidad actual T24 |
| Q-020 | Windows/VM Linux, Tailscale, firewall y servidor real | E2; preparación T25 |
| Q-021 | Detalles de sesión operativa y reconexión | T19–T21 |
| Q-022/037/048 | Contratos, namespace, consumidores y compatibilidad | T03/T16–T24 |
| Q-025/043 | Actividad legítima, renovación y expiración activa | T08/T14/T21 |
| Q-027 | Resuelta: E1 multirobot local; sin destino único Node | No implementar arquitectura transitoria |
| Q-028 | Registro frontend y estado por instancia | T26 |
| Q-029 | Expiración de solicitudes, devolución, desconexión y avisos | T20 |
| Q-030 | Resuelta regla de exclusividad; transiciones y pruebas pendientes | T21 |
| Q-031 | Coordinación de autoridad y lease del rover | T17/T20/T21 |
| Q-032/033 | Evidencia de detención y capacidades físicas | T20/T21/T27; validar E2 |
| Q-034 | Misiones sin operador autenticado, sin nueva política | T20/T22 |
| Q-035/036 | Prioridades, caducidad, respuestas tardías y reintentos | T17/T22 |
| Q-038/039 | Criptografía, claves, reauth y MFA | T07/T08/T10 |
| Q-040 | Preservar históricos existentes sin ampliar R-06/R-07 | T22/T23 |
| Q-041/042 | PTZ, mantenimiento y auxiliares | T23/T24 |
| Q-044 | Reinicio sin nuevo mecanismo de reconciliación | T21/T27 |
| Q-045 | Capacidad máxima flota/espectadores | T28/E2 |
| Q-049 | Punto de admisión, efectos postcommit y contención | T14/T21 |
| Q-050/054 | Vigencia/reemplazo/atomicidad de URL y socket | T19/T21 |
| Q-051 | Parámetros, DDL y cambios seguros de configuración | T06/T11/T12 |
| Q-052 | Guía de extensión contra implementación real | T30 |
| Q-053 | Representación y alcance de suspensión persistente | T06/T15 |
| Q-055 | Registro de modelos, fronteras e instancias | T05/T11/T18 |

### 10.1. Formato para solicitar decisión

```text
Bloqueo: B-xxx
Tarea / requisito / ADR / Q relacionados:
Descripción y evidencia (archivo, commit, líneas o prueba):
Decisión necesaria:
Alternativas evaluadas:
Impacto funcional, de seguridad, tiempo y mantenibilidad:
Recomendación técnica (no aprobada):
Tareas independientes que pueden continuar:
Estado: pendiente de aprobación
```

En caso ADR-030, añadir archivos del rover que serían afectados, contrato implicado y por qué no basta una solución externa. No realizar el cambio mientras espera aprobación.

---

## 11. Hitos y gates de aceptación

| Gate | Condición | Evidencia mínima |
|---|---|---|
| G0 — Baseline | T01–T03 completos | Commits, pruebas iniciales, inventario y decisiones abiertas |
| G1 — Laboratorio | T04 verificada | Dos simulaciones aisladas o bloqueo explícito; cobertura real de servicios |
| G2 — Núcleo | T05–T16 aplicables verificadas | DDL, identidad, acceso, asignaciones, suspensión lógica, caché y contratos |
| G3 — Paridad operativa | T17–T19, T22–T24 aplicables | Un SALUS simulado con contratos conservados y servicios inventariados |
| G4 — Multirobot y seguridad lógica | T20–T21 y pruebas de dos instancias | Exclusividad, solicitudes, revocación y ausencia de cruces |
| G5 — Sistema integrado | T25–T27 | Cockpit Go local E2E, matriz de aceptación y regresión |
| G6 — Release E1 | T28–T30 | Benchmarks, CI, artefactos, documentación y handoff E2 |

G3 puede alcanzarse para un subconjunto caracterizado mientras T20/T21 avanzan; no equivale a paridad completa hasta verificar sus guardias. Ningún gate aprueba automáticamente funcionalidades bloqueadas. Los gates son hitos internos de desarrollo, no etapas productivas nuevas.

### 11.1. Paralelización

- Línea de laboratorio: T02–T04 y preparación de pruebas T27.
- Línea administrativa: T05–T16.
- Línea operativa: caracterización T03, luego T17–T24 con interfaces acordadas.
- Línea frontend: inventario T03 y componentes comunes; integración T26 conforme se estabilicen contratos.
- Línea calidad/infraestructura: T25/T29 desde temprano, completar con evidencia real T27/T28.

Si trabaja un único agente, priorizar camino crítico y un incremento vertical verificable por vez. Si trabajan varios, evitar cambios simultáneos sobre composición, contratos y migraciones sin coordinación. No crear módulos futuros como placeholders productivos.

---

## 12. Definition of Done de cada tarea

- [ ] Alcance y decisiones aplicables identificados.
- [ ] Código existente inspeccionado y reutilizado donde corresponde.
- [ ] Contrato y criterios de aceptación definidos antes de modificarlo.
- [ ] Responsabilidades y dirección de dependencias respetan AGENTS.
- [ ] Implementación no introduce nuevas reglas ni dependencias arquitectónicas sin aprobación.
- [ ] Casos positivos, negativos, carreras y fallos pertinentes probados.
- [ ] Efectos sobre consumidores y funcionalidades existentes revisados.
- [ ] Documentación, configuración y migraciones actualizadas si corresponde.
- [ ] Evidencia de comandos y resultados registrada; no pruebas inventadas.
- [ ] Secretos y datos privados protegidos.
- [ ] ADR-030 respetada; sin modificación no autorizada del rover.
- [ ] Bloqueos o limitaciones identificados con responsable y Q correspondiente.

## 13. Definition of Done de la Etapa 1

E1 puede presentarse como completada únicamente cuando:

1. El sistema nuevo arranca de manera reproducible en local con Go como único backend.
2. Identidad, administración, RBAC, sesiones, inventario, asignaciones y suspensiones funcionan conforme a reglas aprobadas.
3. SQLite, migraciones, backup/restauración local y caché coordinada tienen pruebas reproducibles.
4. SALUS posee su módulo vertical, esquema de configuración y rutas por modelo/instancia.
5. Dos instancias simuladas independientes, o una alternativa aprobada explícitamente, permiten verificar la operación multirobot con evidencia suficiente. Una alternativa de menor fidelidad no se declara equivalente sin validación.
6. Se conservan las funcionalidades operativas existentes aplicables y se cumplen nuevas reglas de mando, solicitudes, prioridad y exclusividad manual.
7. Las revocaciones de sesión/acceso, URLs y sockets y la retirada de mando se verifican en el nivel local correspondiente. La revocación de multimedia existente no se declara implementada si solo se bloqueó señalización.
8. No hay divergencias inseguras conocidas sin resolver. Los requisitos locales incumplidos son bloqueos, no simples pendientes de hardware.
9. Frontend, Nginx y backend están integrados y las pruebas de aceptación están trazadas.
10. CI y artefactos de release son reproducibles según las herramientas disponibles; las limitaciones de ejecución están documentadas.
11. Se registraron métricas de rendimiento y límites de la simulación sin afirmar resultados físicos.
12. El rover original no fue modificado; no se desplegó en producción; no se implementaron arquitectura híbrida, distribución central de video ni eliminación definitiva de VPN de usuarios.
13. La entrega E2 contiene instrucciones de integración, validación física, migración y rollback pendientes. La aceptación del backend real precede obligatoriamente al desarrollo de cámaras centralizadas.

---

## 14. Entregables mínimos

| Entregable | Contenido |
|---|---|
| Código backend | Go, módulos, composición, adaptadores y pruebas |
| Código frontend | Adaptación Cockpit y módulos de interfaz |
| Persistencia | DDL, migraciones, pruebas, backup/restauración local |
| Laboratorio | Compose/configuración externa, scripts y documentación de simulación |
| Contratos | HTTP, WS, modelo SALUS, configuración y errores |
| Evidencia | Inventario baseline, casos de aceptación, resultados, divergencias |
| Seguridad | Invariantes, revocación, límites de evidencia física, bloqueos |
| Rendimiento | Procedimiento, datos y resultados reproducibles |
| CI y release | Workflows, build, imágenes/manifiestos cuando corresponda |
| Documentación | AGENTS actualizado si procede, guía de desarrollo y handoff E2 |
| Registro de decisiones | Preguntas y decisiones aprobadas, propuestas y riesgos pendientes |

No producir documentos duplicados si ya existe un lugar normativo. Mantener identificadores de DM y trazabilidad de commits.

---

## 15. Fuentes y registro bibliográfico

Fuentes consultadas para este plan (27 de diciembre de 2026):

1. Seguridad Autónoma / equipo del Proyecto Integrador. (2026, 26 de diciembre). *SALUS — Documento maestro de decisiones y diseño* (v0.10). Documento interno. [Drive](https://drive.google.com/file/d/16IBjJoU2FZx7B7pOzzvclCMP4S4UWOxm/view). Base normativa principal: ADR-003, 004–008, 017–031; §5–§8.
2. Equipo del Proyecto Integrador. (2026). *AGENTS.md — Arquitectura y extensión de la plataforma de gestión robótica* (v2). Documento interno. [Drive](https://drive.google.com/file/d/13N5tVK4PIX9aSxP6Iaxecx7SWe6EnZit/view). Responsabilidades, DI, módulos y procedimiento.
3. Seguridad Autónoma / equipo del Proyecto Integrador. (2026). *requerimientos.md*. Documento interno. [Drive](https://drive.google.com/file/d/1suwfdCpmMQv1J7Rq8t_hdtlqHw122WnO/view). Requerimientos originales; identificación R según DM.
4. Seguridad Autónoma. (s. f.). *salus_robot* [Repositorio de código]. [GitHub](https://github.com/Seguridad-Autonoma/salus_robot). Copia local `salus_robot.tar.gz` inspeccionada, rutas y líneas en §2. Commit exacto pendiente de congelar.
5. Seguridad Autónoma. (s. f.). *cockpit* [Repositorio de código]. [GitHub](https://github.com/Seguridad-Autonoma/cockpit). Copia local `cockpit.tar.gz` inspeccionada, rutas y líneas en §2. Commit exacto pendiente de congelar.
6. [ProyectoIntegrador_Lopez-Morini](https://github.com/franco2355/ProyectoIntegrador_Lopez-Morini): repositorio objetivo identificado por DM, pendiente de inspección efectiva en T02; no constituye evidencia de implementación actual.

Las autorías y metadatos de documentos internos deberán comprobarse antes de incluir estas referencias en la bibliografía APA definitiva. El agente registrará nuevas fuentes externas efectivamente consultadas, con fecha, título, autor/organización, URL/DOI, versión/commit, hallazgo, referencia APA y tareas/ADR relacionados. No inventar citas ni afirmar que una fuente fue consultada cuando solo se recomienda verificarla. Para decisiones de implementación, priorizar documentación oficial de Go, SQLite, Docker, ROS 2, Gazebo y las librerías efectivamente elegidas.

---

## 16. Límites y decisiones de planificación

- El plan se basa en DM v0.10 y AGENTS v2 consultados en Drive y en inspección estática de las copias adjuntas de Cockpit y SALUS. No se ejecutó el stack ni se verificó el commit remoto vigente de esos repositorios.
- No se inspeccionó el código actual del nuevo backend Go; T02 es requisito inicial.
- Los nombres de tareas, organización de documentación, gates, IDs de invariantes/casos de prueba y preferencia por dos simulaciones independientes son propuestas de planificación. No sustituyen ADR ni contratos aprobados.
- El plan no especifica unilateralmente campos SQL definitivos, rutas HTTP nuevas, algoritmos criptográficos pendientes, semántica de actividad, vigencias operativas, nuevas políticas de mando o límites cuantitativos.
- La cobertura efectiva de simulación, servicios multimedia legados y revocación de video requieren experimentación. Si la restricción del rover bloquea una prueba, aplicar ADR-030 y elevar la decisión.
- No se ha modificado el Documento Maestro ni AGENTS ni los repositorios al redactar este plan.

**Comenzar por T01–T03. Ejecutar T04 en paralelo con el diseño del núcleo cuando sea viable. No iniciar cambios que dependan de decisiones críticas abiertas sin resolverlas.**
