# SALUS — Documento maestro de decisiones y diseño

**Versión:** 0.12 · **Fecha:** 2026-12-28  
**Estado:** vivo, en etapa de descubrimiento y diseño. No constituye todavía una especificación de implementación aprobada.

## 0\. Cómo mantener este documento

Este archivo consolida las decisiones, propuestas, flujos, riesgos y preguntas de las conversaciones del proyecto SALUS. Es la referencia de continuidad entre conversaciones, complementaria a `requerimientos.md` y al código fuente. Ante discrepancias, señalar la contradicción y resolverla explícitamente; no convertir una sugerencia en requisito.

Al actualizarlo:

1. Leer la versión vigente y los materiales relevantes.  
2. Incorporar nuevos hallazgos, decisiones y preguntas, conservando los identificadores.  
3. Marcar las decisiones como confirmadas únicamente con aprobación explícita.  
4. Registrar evidencia, incertidumbres y flujos afectados; conservar el historial de cambios.  
5. Mantener separados el estado actual, el diseño objetivo y la validación en simulación/hardware.  
6. Entregar una versión completa actualizada para sustituir a la anterior en los archivos del proyecto.

Estados: **confirmada** (acuerdo explícito), **propuesta** (por validar), **abierta** (sin resolución), **sustituida** (decisión anterior reemplazada). Los requisitos del cliente se registran aparte.

## 1\. Objetivo y alcance

Evolucionar Cockpit hacia una plataforma centralizada de gestión multiusuario y multirobot extensible a distintos modelos de robots de Seguridad Autónoma, inicialmente para SALUS, conservando los mecanismos robóticos existentes cuando sea posible. Desarrollar incrementalmente el reemplazo del backend actual Node.js por un monolito modular Go, validarlo en local y realizar su sustitución controlada en E2, sin comprometer seguridad operacional ni aumentar innecesariamente la latencia.

Repositorios de referencia:

- Robot: [https\://github.com/Seguridad-Autonoma/salus\_robot](https://github.com/Seguridad-Autonoma/salus_robot)  
- Cockpit: [https\://github.com/Seguridad-Autonoma/cockpit](https://github.com/Seguridad-Autonoma/cockpit)  
- Nuevo backend Go: [https\://github.com/franco2355/ProyectoIntegrador\_Lopez-Morini](https://github.com/franco2355/ProyectoIntegrador_Lopez-Morini)

**Condición obligatoria para los agentes de implementación (E1 y E2):** el repositorio `salus_robot` se considera de solo lectura durante el desarrollo del nuevo backend. Si el agente detecta que para cumplir un requisito o completar una tarea se requieren cambios en ese repositorio, debe detener la implementación antes de realizar dichos cambios e informar al responsable del proyecto: qué requisito o tarea está bloqueado, qué contratos o componentes del rover están implicados, qué inconvenientes impiden resolverlo desde Cockpit o el backend y qué cambios serían necesarios. No debe modificar el repositorio del rover ni continuar por su cuenta con soluciones que alteren sus contratos; debe esperar una decisión explícita del responsable.

## 2\. Requerimientos del cliente

Fuente: `requerimientos.md` del proyecto (consultado el 2026-12-25). Identificadores asignados para trazabilidad.

| ID | Requerimiento | Aclaración pendiente |
| :---- | :---- | :---- |
| R-01 | Múltiples monitoristas, robots y administradores con diferentes permisos | RBAC estático con dos roles; todos los admins tienen iguales facultades. Confirmar con cliente que satisface la expresión original «diferentes permisos». |
| R-02 | Seguridad Autónoma crea y administra las cuentas | Política de altas, recuperación y MFA |
| R-03 | Solo roles monitor y admin; sin gestión multiempresa | Límites de cada rol |
| R-04 | VPN solo entre sistema y robots; usuarios sin VPN | E2: acceso de monitoristas a todos los servicios a través del backend/gateway y canal multimedia autorizado; validar conectividad y aislamiento. |
| R-05 | Comunicación en tiempo real con latencia cercana a cero | Umbrales medibles por flujo y red |
| R-06 | Registro de rutas | **Excluido de ambas etapas**; no desarrollar ampliaciones. No implica retirar las operaciones de navegación existentes. |
| R-07 | Logs en robot, visibles en Cockpit, descarga a demanda | **Excluido de ambas etapas**; distinto de auditoría de seguridad del backend. |
| R-08 | Monitorista gestiona varios robots asignados | Política de asignación y revocación |
| R-09 | Cockpit en servidor Windows con Docker | Edición de Windows, red, soporte de contenedores |
| R-10 | Control manual de un rover a la vez; automático y monitoreo de todos los asignados | Mando de varios robots permitido; exclusividad de conducción manual por cuenta, incluso entre sesiones. Acceso sujeto a suspensión. |
| R-11 | Subir grabaciones al llegar a un punto Wi-Fi | **Fuera del alcance de la solución**, por decisión explícita del usuario; conservar el requisito original para trazabilidad y acordar la exclusión con el cliente. |
| R-12 | Solicitar acceso al usuario que maneja un rover | E1: lista de solicitudes, aceptación/denegación por propietario; conservar solicitudes restantes al transferir el mando; toma directa si disponible. |
| R-13 | Admin puede revocar acceso y avisar al monitorista | E1: admin toma/revoca mando en cualquier momento; puede devolverlo al anterior. Suspensión persistente de todo acceso a uno o todos los robots asignados sin desasignar, hasta levantamiento por admin, con avisos. |
| R-14 | Video directo a la interfaz | E2: distribución centralizada sin transcodificación ni paso de los paquetes de video por Go; confirmar con el cliente que satisface la interpretación requerida (no es P2P robot-navegador). |

## 3\. Registro de decisiones

| ID | Estado | Decisión o propuesta | Motivación / límites |
| :---- | :---- | :---- | :---- |
| ADR-001 | Confirmada | Backend Go | Concurrencia, despliegue como binario, mantenibilidad. |
| ADR-002 | Confirmada | Monolito modular en capas con inyección de dependencias | Interfaces pequeñas, composición en un único punto, repositorios intercambiables; evitar acoplamiento a motores o librerías en servicios/dominio. |
| ADR-003 | Confirmada (actualizada; sustituye planificación anterior) | Migración en dos etapas, con desarrollo y pruebas locales en simulación | E1: unifica las antiguas E1 y E2: identidad, administración, inventario, asignaciones y operación multirobot en Go, desarrollados y probados localmente. E2: desplegar e integrar primero el nuevo backend con el sistema real y validar su funcionamiento antes de desarrollar cámaras centralizadas; después completar multimedia y dejar VPN exclusivamente entre servidor y rovers. No se implementará arquitectura híbrida Go–Node. |
| ADR-004 | Confirmada | SQLite, `modernc.org/sqlite`, `database/sql`, una conexión, tablas STRICT, UUID TEXT, volumen persistente | WAL, FK ON, busy\_timeout 3000, synchronous FULL, secure\_delete ON; migraciones SQL numeradas con PRAGMA user\_version como en Cockpit, no Goose. Backup consistente externo y restauración probada. |
| ADR-005 | Confirmada | RBAC estático (admin/monitor) para administración y acceso al robot; sin autorización granular por operación robótica | Middleware de sesión/rol en endpoints administrativos y de acceso; servicio verifica asignación y suspensión. Una vez autorizado al robot, no hay permisos por operación. Se mantienen arbitraje de mando y guardias de seguridad actuales; ver §5.1–5.2. |
| ADR-006 | Confirmada (actualizada) | `ttlcache/v3`, Cache-Aside, TTL fijo, sesiones 1 h, asignaciones 5 min | Política por rol en código: sin caché separada de permisos ni catálogo. Invalidación explícita; SQLite fuente de verdad; estado operativo fuera de caché. Mutex global confirmado en §5.3. |
| ADR-007 | Confirmada | Nginx como punto de entrada HTTPS/WSS y router de APIs | Conservar rutas y contratos existentes donde sea viable; evitar exponer backends internos. |
| ADR-008 | Confirmada | GitHub Actions \+ GHCR \+ Docker Compose | Tecnologías definitivas; pruebas automatizadas en CI/CD. Estrategia de rollback mediante imágenes anteriores en GHCR propuesta por el usuario; detalles de datos y releases por aprobar (§5.6). |
| ADR-009 | Confirmada | VPN Tailscale exclusivamente entre servidor y robots en E2 | Implementa R-04; los usuarios de Cockpit no necesitan VPN. Los servicios de aplicación se alcanzan mediante el backend/gateway autenticado y el video mediante el canal WebRTC autorizado de MediaMTX central. No exponer servicios privados de los robots. |
| ADR-010 | Confirmada | MediaMTX central para distribución de video bajo demanda en E2 | Una transmisión de origen por robot/cámara/perfil activo, compartida entre espectadores. Robot permanece en VPN; no crear una ruta multimedia de origen por usuario. |
| ADR-011 | Confirmada | Retransmisión sin decodificación ni transcodificación central | Propuesta técnica: RTSP/RTP sobre VPN hacia MediaMTX central, WebRTC hacia navegador. MediaMTX gestiona empaquetado, cifrado y conexiones; verificar compatibilidad H.264 y latencia. |
| ADR-012 | Confirmada | URLs deterministas para video, sin generación de URLs aleatorias de acceso | Go autoriza la señalización WHEP (sesión y acceso vigente al robot, incluida la suspensión), la reenvía a MediaMTX privado y administra las sesiones resultantes. ICE/DTLS-SRTP protegen el canal multimedia negociado. Compartir una URL no concede permisos. Los identificadores internos de sesiones WebRTC siguen siendo necesarios. |
| ADR-013 | Propuesta | Estado operativo de alta frecuencia en memoria | Separar persistencia administrativa de autoridad de mando; no recuperar control automáticamente tras reinicio. |
| ADR-014 | Propuesta | Preservar contratos públicos de identidad durante E1 cuando sea viable | Conservar formato y rutas no obliga a preservar comportamientos incompatibles; E1 adapta el control. No se exige compatibilidad del esquema de BD legado. |
| ADR-015 | Propuesta | Coturn solo si las redes de los espectadores lo requieren | Relay WebRTC no sustituye fan-out; no obligatorio si MediaMTX central es alcanzable. |
| ADR-016 | Sustituida parcialmente / fuera de alcance | Sincronización de grabaciones mediante Wi-Fi excluida | No implementar la sincronización diferida. El almacenamiento y acceso a grabaciones existentes se conserva como asunto separado, sin aprobar un nuevo diseño de persistencia. |
| ADR-017 | Confirmada | Sesiones de autenticación con expiración absoluta de 12 h y por inactividad de 30 min | Renovación por actividad legítima, sin extender el límite absoluto. Revocación explícita y verificación de ambos vencimientos en cada autorización. |
| ADR-018 | Confirmada | Reutilizar reglas y mecanismos actuales de concurrencia, adaptados a multiusuario/multirobot; lista de solicitudes y prioridad administrativa en E1 | Reglas en §5.2. Admin puede tomar mando en cualquier momento sin aprobación del propietario, respetando transferencia segura. Un monitor puede tener varios mandos, pero conducir manualmente un único robot por cuenta; las solicitudes restantes sobreviven a la transferencia. No añadir otros mecanismos nuevos de concurrencia no aprobados. |
| ADR-019 | Confirmada | Conservar contraseñas recuperables de monitoristas | Requisito del cliente. Hash para login y copia cifrada; propuesta de Argon2id/AES-256-GCM, secretos externos, reautenticación y auditoría. MFA y gestión de claves por cerrar. |
| ADR-020 | Confirmada | Rediseñar BD sin exigir compatibilidad estructural | Importador posterior si se requiere migrar datos; formatos de credenciales y estrategia de corte pendientes. No se aprueba migración automática de sesiones. |
| ADR-021 | Confirmada | Admins sin robots asignados | Acceso global por rol; promoción monitor→admin elimina todas sus asignaciones; garantizar transacción atómica y revocar autorizaciones obsoletas. |
| ADR-022 | Confirmada | Excluir R-06 y R-07 de las dos etapas | Mantener trazabilidad y capacidades operativas existentes, no desarrollar ampliaciones de registro de rutas o logs. |
| ADR-023 | Confirmada | Entregar guía de extensión dirigida a agentes de IA | Instrucciones de módulos, adaptadores, DI, contratos, migraciones, pruebas y límites. Guía independiente `AGENTS.md`, agnóstica a tecnologías sustituibles, políticas y etapas; actualizar contra implementación real. |
| <!-- gdoc_comment_begin: c1 -->ADR-024 | Confirmada (sustituye propuesta determinista) | URL WebSocket aleatoria temporal única por par (sesión autenticada, robot) | Reutilizar URL vigente para el mismo par; vincular a sesión, una sola conexión WebSocket activa por URL (la nueva reemplaza a la anterior), revocar por robot o conjunto de robots. Conservar protocolo SALUS; ver §5.4.<!-- gdoc_comment_end: c1 --> |
| ADR-025 | Confirmada | Mutex global de coherencia de autorización | Servicio de aplicación compartido; lectura/carga y mutación/invalidez bajo el mismo bloqueo, sin I/O de red; ver §5.3. |
| ADR-026 | Confirmada (actualizada) | Selección de destino y NVR conforme al acceso al robot | Seleccionar destino autorizado: admin todos, monitor asignados no suspendidos; editar configuración de inventario solo admin. Sin restricción granular de NVR por rol una vez autorizado al robot. Mantener precondiciones existentes. |
| ADR-027 | Confirmada (actualizada) | Suspensión persistente de todo acceso al robot sin desasignar | Guardar en BD, sin vencimiento automático; solo admin levanta. Invalidar URLs y cerrar accesos activos (control, video, telemetría y otros servicios) de todas las sesiones; bloquear nuevos y advertir al monitor. |
| ADR-028 | Sustituida parcialmente por ADR-031 | Configuración común y específica de conexión por modelo e instancia | El hostname privado sigue siendo un parámetro del módulo SALUS, no una propiedad universal. La configuración y sus esquemas pertenecen al módulo; no implementar una tabla de excepciones `robot_services`. Ver §5.5 y §5.8. |
| ADR-029 | Confirmada | Pruebas automatizadas en el pipeline CI/CD; aceptación por nuevas funcionalidades y regresión | Cada etapa debe cumplir sus funcionalidades nuevas y conservar las existentes aplicables, sin desarrollar requisitos excluidos. Umbrales de latencia pendientes de mediciones; validar garantías físicas por separado. |
| ADR-030 | Confirmada | Detención obligatoria ante necesidad de modificar el repositorio del rover | Aplicable a las dos etapas: detener la implementación, explicar los inconvenientes y esperar decisión explícita antes de modificar `salus_robot`. Ver §1. |
| ADR-031 | Confirmada | Monolito modular con módulos verticales independientes por modelo de robot, separados por namespace de URL | Cada modelo registra sus propios contratos HTTP/WS y recursos bajo `/api/robots/{model_id}/{robot_id}/...`; dispone de sus capas, reglas, adaptadores y persistencia cuando corresponda. Núcleo común reutilizable mediante DI; inventario agnóstico al modelo, configuración estructurada y UI específica por modelo. Desarrollar inicialmente solo SALUS, sin alterar ADR-030. Ver §5.8. |
| ADR-032 | Confirmada | GitHub Flow como modelo de branching | `main` como única rama permanente estable; ramas de trabajo cortas, integración mediante Pull Requests, protección de `main`, pruebas automatizadas obligatorias antes del merge, eliminación de ramas integradas y tags para releases. Aplicable al código desarrollado por el proyecto; no modifica ADR-030. Integrar en `main` no implica desplegar en producción durante E1. Ver §5.6. |
| ADR-033 | Confirmada | Revisión crítica y reimplementación selectiva de algoritmos | No realizar una traducción mecánica del backend legado ni conservar algoritmos por defecto. Evaluar también lo ya implementado en Go; conservar, refactorizar, rediseñar, sustituir o reimplementar desde cero según evidencia. Preservar requisitos, contratos y garantías operativas aprobados; respetar ADR-018, ADR-029 y ADR-030. Ver §5.9 y AGENTS. |

**Criterio:** «propuesta avanzada» indica preferencia expresada o ampliamente discutida, no aprobación definitiva. Las decisiones confirmadas en la tabla prevalecen sobre propuestas históricas; las exclusiones R-06, R-07 y R-11 se conservan para trazabilidad.

## 4\. Estado actual y límites de evidencia

Hallazgos de análisis previos del código (referencias a volver a comprobar contra el commit base antes de implementar):

- Cockpit: Nginx \+ frontend React/TypeScript \+ backend Node.js. `compose.pilot.yaml` y `docker/nginx.pilot.conf` componen el piloto web.  
- `server/auth/identity.mjs` concentra identidad, sesiones y algunas rutas operativas; `store.mjs` usa SQLite con WAL y migraciones. Tablas actuales: `accounts`, `sessions`, `audit`, `rover_destination`.  
- `server/auth/server.mjs` inyecta identidad al gateway. `gateway.mjs` usa `operational()`, `isLive()` y `checkOrigin()`; las comprobaciones síncronas de sesión son sensibles al sustituirlas por HTTP remoto.  
- `roverControl.mjs`, `roverControlApi.mjs`, `navigationPolicy.mjs` y `salusLink.mjs` contienen responsabilidades de autoridad operativa, políticas y comunicación. No confundir autoridad de control con rol o permiso de aplicación.  
- Frontend usa API relativa `/api/` y rutas operativas; el rol legado `user` aparece en tipos y lógica. Traducir a `monitor` requiere conservar semántica operativa.  
- SALUS ya cuenta con MediaMTX local, perfiles H.264, rutas WHEP/RTSP, grabaciones y acceso bajo demanda; Cockpit contiene reproductor WebRTC y gateway de señalización.  
- La señalización WHEP no retransmite automáticamente paquetes WebRTC. El video sin VPN, la distribución central y las garantías de revocación requieren pruebas específicas.  
- No se ha implementado ni validado experimentalmente el nuevo backend. No atribuir al diseño objetivo validaciones realizadas sobre el sistema existente.

## 5\. Arquitectura objetivo preliminar

### Etapa 1 — Desarrollo integral y validación local (confirmada)

Desarrollar conjuntamente las antiguas E1 y E2, de manera incremental, íntegramente en un entorno local de pruebas. Utilizar la simulación existente de SALUS como entorno operativo principal, complementada por pruebas unitarias, de integración, contratos, concurrencia y regresión (ADR-029). Verificar previamente cobertura de servicios, equivalencia de protocolos, ejecución multirobot y aislamiento de instancias; respetar ADR-030. Node.js permanece como sistema existente independiente y referencia de compatibilidad cuando sea necesario. No se desarrolla una arquitectura híbrida, API interna Go–Node, caché remota ni mecanismo de revocación entre ambos backends; no se requiere shadow testing productivo. La simulación no sustituye la validación física, de red y del servidor objetivo, que se realiza en E2.

#### Alcance funcional de E1

Backend Go único (identidad, autorización, flota, control y gateway). SQLite y caché local. Desarrollar CRUD de usuarios y robots, asignaciones y registro de modelos conforme a ADR-031. Mantener Node en producción sin integración con Go hasta la sustitución controlada y validada en E2. Reimplementar mecanismos actuales de concurrencia adaptados a multiusuario/multirobot, con lista de solicitudes conservada entre transferencias y prioridad administrativa; mando de varios robots con exclusividad de conducción manual por monitorista. Autorizar acceso al robot sin permisos por operación, usar URL temporal única por sesión/robot con un solo socket activo y suspensión persistente de todo acceso sin desasignar. Conservar los mecanismos multimedia existentes durante E1 y el despliegue inicial de E2. La eliminación definitiva de VPN para usuarios y la distribución central de video se validan al finalizar E2. Las operaciones de SALUS se implementan en su módulo vertical, con rutas específicas de modelo e instancia, no en un controlador universal; el núcleo preserva las reglas globales acordadas. Adaptar los consumidores del frontend y mantener compatibilidad durante la transición según los contratos inventariados.

### Etapa 2 — Despliegue, integración real, conectividad y multimedia (confirmada)

**Fase inicial obligatoria — despliegue e integración:** desplegar el nuevo backend y frontend de E1 en el servidor objetivo, integrar con los rovers reales y comprobar regresiones, conectividad, autorización y seguridad operacional. Efectuar la sustitución controlada de Node únicamente cuando los contratos y funciones aplicables estén validados, sin autoridad simultánea sobre un mismo rover. Conservar inicialmente el acceso a cámaras y VPN existentes. La integración satisfactoria del backend es una precondición para iniciar el desarrollo de cámaras centralizadas. El procedimiento de corte, migración, rollback y criterios físicos detallados permanecen pendientes de especificación.

**Fase posterior — cámaras y conectividad:**
- Al finalizar E2, VPN Tailscale solo entre servidor y rovers. Los monitoristas y administradores de Cockpit acceden a los servicios mediante el backend/gateway público autenticado (HTTPS/WSS), sin VPN ni acceso directo a servicios privados de los robots.  
- MediaMTX central recibe una transmisión por cámara/perfil activo desde MediaMTX del robot a través de la VPN (RTSP/RTP como transporte inicial propuesto) y la distribuye bajo demanda a múltiples navegadores mediante WebRTC, sin decodificación ni recodificación. No se distribuyen permisos de usuarios ni sesiones de espectadores a los robots.  
- Go administra el acceso a recursos multimedia y el ciclo de vida de las sesiones. Se descartan URLs aleatorias de acceso, autorizaciones temporales asociadas a esas URLs y su almacenamiento en SQLite o ttlcache. Las sesiones WebRTC sí conservan identificadores internos y una asociación con sesión autenticada, robot y cámara/perfil para control y revocación.  
- La sincronización de grabaciones mediante Wi-Fi no se implementará.

#### Separación de señalización y transporte

```
Señalización:
Navegador -- HTTPS/WHEP --> Nginx --> Go -- WHEP interno --> MediaMTX central

Video:
MediaMTX robot -- RTSP/RTP sobre VPN --> MediaMTX central -- WebRTC/SRTP --> Navegador
```

Ejemplo de contrato preliminar (ruta exacta pendiente): `POST /api/robots/salus/{robot_id}/video/front/whep`. Go valida cookie, estado de sesión y acceso al robot, incluidas las suspensiones persistentes; obtiene la ruta interna a partir de un registro de destinos confiables y reenvía el SDP al MediaMTX central. MediaMTX negocia una conexión individual con el navegador mediante ICE y DTLS-SRTP. Los paquetes multimedia no pasan por Go ni por el proxy HTTP de Nginx. La URL es un identificador de recurso, no una credencial ni un secreto.

Go debe proteger las operaciones de señalización y administración posteriores (incluidas las URLs de sesión devueltas en `Location`, `PATCH` y `DELETE` cuando procedan); verificar pertenencia de la sesión, evitar accesos cruzados y aplicar protección de origen/CSRF según corresponda. El endpoint HTTP de MediaMTX y su API de control permanecen privados; se expone únicamente el transporte multimedia necesario, además del punto de entrada HTTPS. El puerto multimedia no permite iniciar por sí solo una sesión autorizada. TURN sigue siendo una alternativa opcional para redes restrictivas del espectador.

La revocación de acceso debe terminar las sesiones activas en MediaMTX central y no solo impedir nuevas negociaciones. Diseñar confirmación de cierre, reintentos, reconciliación tras reinicios y tratamiento de negociaciones concurrentes con revocaciones. La expulsión de una entrada de caché no sustituye el cierre efectivo de la sesión multimedia.

**Límite de validación:** arquitectura acordada, todavía no implementada ni validada en hardware/redes reales. Deben comprobarse conectividad pública, compatibilidad del códec, latencia, capacidad de red y comportamiento ante fallos. La aceptación por el cliente de video centralizado como cumplimiento de R-14 sigue pendiente.

Modelo lógico preliminar: `users` (role CHECK admin/monitor), `robots`, `user_robots`, `sessions`, `audit_logs`. Inventario común agnóstico al modelo: `robots` identifica la instancia y el `model_id`; propuesta física: configuración estructurada JSON validada por el módulo, sin tabla `robot_services` de excepciones. Cada módulo puede definir persistencia propia si una funcionalidad lo exige. Ver §5.5 y §5.8. No existen tablas de roles/permisos ni excepciones de permisos. Las suspensiones por monitor/robot se guardan en BD como estado independiente de la vigencia de la asignación y de la existencia de URLs; representación física pendiente (campo de bloqueo en asignación o relación separada). Conservar contraseñas recuperables; revisar TOTP, metadatos y campos de seguridad en modelo físico. Rediseño sin compatibilidad estructural obligatoria; importador posterior si se requiere.

### Política de sesiones y caché (ADR-006, ADR-017)

Decisión confirmada en conversación del 2026-12-25. Distinguir la vigencia de autenticación de la residencia de una entrada en caché.

| Elemento | Duración | Política |
| :---- | :---- | :---- |
| Sesión de autenticación | 12 h | Límite absoluto desde el inicio de sesión |
| Inactividad de sesión | 30 min | Renovable por actividad legítima, sin superar el límite absoluto |
| Caché de sesiones Go | 1 h | TTL desde escritura |
| Caché de asignaciones usuario-robot Go | 5 min | TTL desde escritura |
| Política de permisos por rol | No aplica | Definida estáticamente en código |

- Biblioteca: `github.com/jellydator/ttlcache/v3`. Desactivar la renovación por lectura mediante `WithDisableTouchOnHit`. El rol forma parte de la sesión o snapshot; no cachear un catálogo inexistente.  
- Mantener cachés independientes; ante ausencia o vencimiento, revalidar contra SQLite antes de reconstruir la entrada (Cache-Aside).  
- La entrada de sesión debe contener los vencimientos absoluto y por inactividad. Comprobar ambos, además del estado de revocación, en cada autorización; una entrada presente no implica una sesión válida. Actualizar coherentemente el vencimiento por inactividad cuando corresponda.  
- Invalidar las entradas afectadas inmediatamente al cerrar una sesión, suspender una cuenta, cambiar credenciales, roles, asignaciones o suspender/restablecer acceso operativo. La expiración de caché es un respaldo, no la garantía principal de revocación.  
- No tratar la mera recepción automática de telemetría o video como actividad legítima. La definición precisa de actividad y el comportamiento durante misiones autónomas se mantienen pendientes.  
- No almacenar la autoridad de mando ni el registro de conexiones activas en cachés sujetas a expulsión. Su ciclo de vida y sus leases son independientes.  
- E1: autorización y caché exclusivamente locales al proceso Go; no se requiere autorización remota ni revocación Go–Node. Permanece la obligación de retirar accesos, conexiones y mando de forma efectiva.
- Mutex global confirmado para sincronización entre escrituras, invalidaciones y cargas concurrentes (§5.3). Pendiente: definir capacidad de cada caché, expiración y revocación de conexiones WebSocket/WebRTC activas, y pruebas de carreras y fallos. No interpretar los TTL como plazos de revocación operativa aceptados.

### 5.1. Matriz de autorización (aprobada, con pendientes expresos)

Todos los admins tienen alcance global, nunca filas de asignación; los monitores solo sus robots asignados y no suspendidos. Un cambio monitor→admin borra sus asignaciones en la misma transacción y revoca las sesiones/autorizaciones previas. Propuesta: el cambio inverso no recupera asignaciones. El servicio comprueba que el destinatario sea monitor antes de asignar; las reglas deben ser atómicas, también ante altas concurrentes y cambios de rol. El middleware autentica, valida etapa de sesión y rol requerido para administración/acceso; el servicio comprueba acceso al robot (asignación y suspensión), mando y precondiciones existentes. No existe una política de permisos por comando robótico. No confiar en rol, robot o usuario declarados por el navegador.

| Operación | Admin | Monitor |
| :---- | :---- | :---- |
| Iniciar/cerrar sesión; cambiar contraseña propia | Sí | Sí |
| Crear monitoristas | Sí | No |
| Crear otros administradores | A confirmar | No |
| Modificar/suspender/eliminar cuentas | Sí, con invariantes | No |
| Consultar contraseña recuperable de monitor | Sí, con reautenticación | No |
| Restablecer contraseñas ajenas | Sí | No |
| Cambiar roles | Sí, con restricciones | No |
| Registrar/editar/eliminar robots y configuración | Sí | No |
| Asignar/desasignar robots a monitores | Sí | No |
| Consultar robots, telemetría, estado, cámaras | Todos | Asignados y no suspendidos (puede visualizarse el aviso de suspensión sin acceder a servicios del robot) |
| Operaciones robóticas (PTZ, conducción, misiones, etc.) | Todas, con arbitraje y guardias existentes | Todas en robots asignados con acceso vigente, con arbitraje y guardias existentes |
| Solicitar/adquirir mando | Todos; prioridad administrativa sin aprobación | Asignados con acceso vigente; aprobación si ocupado |
| Aceptar/denegar solicitudes | Propietario | Propietario |
| Parada remota de seguridad | Todos, según capacidad real | Asignados y no suspendidos, según capacidad real |
| Rearme | Con mando y estado seguro | Asignados y no suspendidos, con mando y estado seguro |
| Revocación administrativa de mando y devolución al anterior | Sí | No |
| Suspender/restablecer acceso operativo sin desasignar | Sí (uno o todos los robots asignados al monitor) | No |
| Reiniciar computadora del robot | Todos, condiciones de seguridad | Asignados y no suspendidos, condiciones de seguridad |
| Seleccionar destino operativo autorizado | Todos | Asignados y no suspendidos |
| Editar destino registrado | Sí | No |
| Consultar estado NVR / activar NVR | Todos | Asignados y no suspendidos |
| Pausar NVR | Todos | Asignados con acceso vigente |
| Consultar grabaciones existentes | Todos (alcance a confirmar) | Asignados y no suspendidos (alcance a confirmar) |
| Consultar auditoría administrativa | Sí | No |

No desarrollar R-06/R-07 ni sincronización Wi-Fi. Pendientes: alcance de administración de admins, política MFA, acceso a grabaciones existentes, reglas de seguridad/estados existentes. Las operaciones de emergencia no deben depender de ser propietario del mando, pero requieren acceso vigente para el usuario; la capacidad real y política de seguridad deben validarse. La suspensión no anula los mecanismos locales de seguridad del robot ni las acciones técnicas necesarias para retirar el mando.

### 5.2. Autoridad operativa E1 (decisiones confirmadas)

Reimplementar las reglas y mecanismos de concurrencia actuales de Cockpit y SALUS en Go, adaptados al contexto multiusuario y multirobot y a los cambios expresamente aprobados. Tomar como referencia `roverControl.mjs`, `salusLink.mjs`, `navigationPolicy.mjs`, `gateway.mjs` y el lease de `salus_web`.

- Conservar mando exclusivo por robot, modo espectador, identificación de acceso/conexiones, leases y heartbeats, transferencia segura, bloqueo ante transferencia fallida, correlación de solicitudes/respuestas y enlace compartido con el robot. Mantener las protecciones locales y el contrato de comunicación SALUS; generalizar el enlace y el arbitraje por robot.  
- No implementar autorización granular por operación robótica: cualquier usuario autenticado y autorizado a usar el robot puede efectuar todas sus operaciones, respetando el mando exclusivo para las operaciones que lo requieren y las guardias, validaciones y estados del sistema actual. No confundir autorización de acceso con posesión del mando; validar mensajes y conservar la separación espectador/controlador existente. Los permisos administrativos de cuentas, inventario y asignaciones siguen dependiendo del rol.  
- Operar comprende acciones que alteran movimiento, misión o posición de cámaras, no solo conducción manual. Un monitorista puede poseer el mando de varios robots simultáneamente (incluidas misiones y PTZ), pero solo puede conducir manualmente uno a la vez. La exclusividad manual es global por cuenta (userID), no por sesión ni pestaña; debe comprobarse atómicamente al habilitar la conducción manual y liberarse según los mecanismos existentes. No requiere un coordinador global independiente ni permisos granulares. Las transiciones y condiciones de liberación se especificarán al adaptar los mecanismos actuales.  
- Ambos roles adquieren un robot libre sin pedir confirmación. Si está ocupado, un monitor puede solicitar mando: lista de solicitudes pendientes del robot, visible al propietario actual; este elige cualquiera, acepta o deniega. Denegar elimina la solicitud y notifica; aceptar transfiere el mando mediante los mecanismos existentes y notifica al solicitante. Una vez confirmada la transferencia, se retira la solicitud aceptada y se conservan las demás solicitudes pendientes del mismo robot; el nuevo propietario pasa a gestionarlas. No se obliga a solicitarlas nuevamente ni se concede mando automáticamente a los restantes.  
- Admin puede tomar el mando de cualquier robot en cualquier momento sin aprobación del propietario; conservar mecanismos de transferencia segura (prioridad administrativa no implica omitir la seguridad). Notificar al operario desplazado. Se conserva la decisión previa de revocación/devolución opcional al anterior y aviso de no devolución; no habilita asignar directamente el mando a terceros.  
- La revocación de mando es distinta de la suspensión temporal de acceso operativo (ADR-027): la primera retira autoridad sin necesidad de invalidar el acceso de monitoreo; la segunda bloquea todo acceso al robot, incluidas telemetría, video y emisión de URLs. Ver §5.4.

Límite explícito: no se aprueban otros mecanismos nuevos de concurrencia propuestos en análisis anteriores (autorización por operación, nuevo coordinador global como componente separado, reconciliación nueva tras reinicio o nueva política de continuidad de misiones). Reutilizar los comportamientos existentes en lo que no contradigan los requisitos confirmados; los riesgos y pruebas pendientes no constituyen funcionalidades adicionales. La conservación de solicitudes tras transferencia está confirmada; su semántica ante desconexiones, expiraciones y el ciclo de devolución administrativa y la verificación de las garantías existentes se deben precisar sin ampliar el alcance por iniciativa del agente.

### 5.3. Coherencia de caché: mutex global (confirmado)

Ubicación: capa de servicios de identidad/autorización (coordinador de coherencia compartido por los casos de uso que leen o mutan sesiones, roles, estado, asignaciones y suspensiones de acceso). Instancia única inyectada desde composición; no mutex independiente por repositorio, no lógica HTTP ni SQL en el coordinador. Infraestructura implementa puertos para repositorios transaccionales y cachés ttlcache. Todo escritor de estos datos pasa por el mismo coordinador; no escrituras externas concurrentes. No se agrega una capa transversal ni se propaga el mutex a controladores, middleware o repositorios: estos consumen los servicios/puertos correspondientes. La composición inyecta las dependencias en la única instancia del servicio de coherencia. El mecanismo no depende de SQLite, pero su garantía es local a un único proceso y a la disciplina de acceso compartida; otra instancia o escritor externo requeriría revisar el diseño. No existe coherencia distribuida Go–Node en la estrategia aprobada; los efectos externos de revocación siguen requiriendo coordinación.

Datos: sesiones por digest del token (id interno, userID, rol, estado/etapa, vencimientos absoluto e inactividad); asignaciones y suspensiones por userID (snapshot inmutable); índice o método seguro para invalidar sesiones por usuario y asignaciones por robot; reloj; política por rol estática; `sync.RWMutex`; repositorios/UnitOfWork; registro de efectos de revocación. No guardar token crudo, contraseña ni secreto en snapshots.

Algoritmo de autorización:

1. RLock, comprobar sesión y asignaciones vigentes en cachés, validar expiraciones y acceso al recurso (incluida suspensión). En hit producir snapshot inmutable, RUnlock. En miss RUnlock (nunca escalar RLock a Lock).  
2. Lock, volver a consultar cachés, cargar faltantes en SQLite bajo el mismo Lock, verificar sesión, cuenta, asignaciones y suspensión; publicar solo datos válidos, TTL fijo. Desbloquear. En error denegar; no usar datos vencidos.  
3. El resultado autoriza en ese instante; no garantiza autorización de un comando futuro. En admisión/despacho, coordinar con autoridad operativa y revalidar estado/revisión o establecer un punto de admisión común. No mantener mutex durante I/O hacia robot. Los comandos ya admitidos/enviados requieren protocolo de retirada segura.

Algoritmo de mutación:

1. Lock exclusivo; verificar autorización administrativa vigente mediante helpers que no reacquieren el mutex; iniciar transacción SQLite y revalidar invariantes (p.ej. último admin, destino monitor).  
2. Mutar y confirmar; si falla rollback, no publicar estado nuevo. Tras commit y antes de unlock invalidar todas las entradas afectadas, marcar conexiones/mando no autorizados localmente y encolar efectos de revocación. No usar red dentro del mutex. Ante imposibilidad de garantizar coherencia, negar accesos afectados hasta reconstruir estado.  
3. Unlock; ejecutar cierres/notificaciones/retirada segura fuera del bloqueo, reintentar hasta confirmar. Diferenciar revocación lógica inmediata de cierre remoto/físico. En E2 se añade la coordinación con MediaMTX; no se requiere contrato transitorio Go–Node. Evitar ciclos de locks: no esperar goroutines operativas bajo mutex.  
4. Renovación de actividad pasa por el coordinador; comprobar vencimientos y actualización coherente de DB/caché, no resucitar sesiones. TTL no sustituye vencimientos. Política de actividad pendiente del cliente.

Costos: misses y escrituras serializados; Argon2id y trabajo pesado fuera del bloqueo, validar nuevamente antes de commit. Medir contención y latencia p95/p99 con 20 Hz de comandos y operaciones administrativas. Una conexión SQL: utilizar el mismo Tx en todos los repositorios dentro de la transacción; no volver a db.Query mientras Tx posee única conexión. Pruebas deterministas de carga/revocación concurrente, cambio de rol, expiración, eliminación de robot, falla de commit y race detector. Mutex global aprobado; no se aprueba una estrategia adicional de revisiones por usuario o locks distribuidos. Medir antes de considerar cambios futuros.

### 5.4. Conexión operativa mediante URL temporal (ADR-024, ADR-027, confirmadas)

Generar bajo demanda una URL pública WebSocket aleatoria temporal para cada par **(sesión autenticada, robot)**, con unicidad de acceso vigente para dicho par. Ejemplo ilustrativo: `wss://cockpit.example.com/api/robots/salus/{robot_id}/operation/navigation?instance=<id-aleatorio>`. Se reutiliza el concepto de instancia operativa actual; la forma exacta de la ruta queda por definir. Una sesión puede tener URLs de distintos robots, pero nunca varias URLs vigentes para el mismo robot. Distintas sesiones del mismo usuario pueden tener sus propias URLs para ese robot.

Al solicitar acceso o control:

1. Autenticar la sesión y verificar acceso actual al robot: admin con alcance global, monitor con asignación vigente y sin suspensión de acceso operativo. La solicitud de mando mantiene el arbitraje de §5.2.  
2. Buscar el par (sessionID, robotID). Si existe una URL vigente y no revocada, devolver la misma; no generar otra por pestaña, reconexión o nueva solicitud de control.  
3. Si no existe, generar identificador aleatorio seguro y registrar su asociación. Buscar/crear debe ser atómico para impedir duplicados ante solicitudes concurrentes.  
4. En el Upgrade WebSocket verificar sesión propietaria, origen y vigencia del acceso. Conocer la URL no concede acceso; no utilizarla como sustituto de la cookie de sesión. El backend sigue intermediando hacia el enlace privado compartido por robot, conservando protocolo y lease SALUS.  
5. Admitir como máximo una conexión WebSocket activa por URL. Si llega una conexión nueva válida, reemplazar la anterior de forma atómica: retirar primero su capacidad de admitir mensajes y cerrar el socket anterior; los comandos ya enviados se tratan con los mecanismos actuales de seguridad. Una conexión antigua no puede renovar el lease ni eliminar el registro de la nueva al cerrarse. La URL se mantiene; no se concede mando adicional ni se transfiere a otro usuario por reconectar. El detalle de conservación del mando en la reconexión se definirá respetando el mecanismo existente.  
6. Mientras esté conectada, aplicar las comprobaciones de sesión/acceso y los mecanismos de concurrencia actuales; no crear una matriz de permisos por mensaje. La URL identifica el acceso, no concede por sí misma el mando.

Suspensión temporal sin desasignar:

- Admin puede suspender todo acceso de un monitor a un robot asignado o a todos sus robots asignados. Las filas de asignación no se eliminan. El bloqueo se persiste en BD, permanece tras reinicios y no caduca por tiempo: solo una intervención administrativa puede levantarlo.  
- Registrar el bloqueo independiente de la existencia de URLs; invalidar las URLs afectadas de **todas** las sesiones del monitor, incluidas las que no llegaron a conectarse. Denegar nuevas solicitudes de URL mientras dure la suspensión, también desde nuevas sesiones.  
- Impedir nuevos comandos y cerrar o invalidar las conexiones operativas establecidas; eliminar una URL por sí sola no termina un WebSocket abierto. Si el monitor tiene mando, retirarlo con los mecanismos actuales y avisarle de la suspensión. El backend debe impedir carreras entre suspensión y emisión/reutilización de URL.  
- Al restablecer el acceso, volver a permitir solicitudes de URL; no reactivar URLs revocadas. El restablecimiento no concede automáticamente el mando.  
- La suspensión impide todo acceso del monitor al robot (control, telemetría, video, PTZ y demás servicios incluidos en el alcance); se aplica a nuevas solicitudes y conexiones existentes, en todas sus sesiones. Cerrar las sesiones multimedia afectadas y bloquear nuevas negociaciones WHEP; la URL de video sigue siendo determinista (ADR-012). Invalidar la caché correspondiente tras confirmar el cambio en BD (§5.3). El aviso de suspensión puede mostrarse sin conceder acceso al robot. No desactivar los servicios del robot para otros usuarios autorizados.

Modelo lógico: registro indexado por (sessionID, robotID) y por identificador aleatorio; relación con userID para localizar los accesos de todas sus sesiones. La persistencia del bloqueo en BD, su levantamiento exclusivamente administrativo y la exclusividad de socket por URL están confirmados. Quedan por definir el esquema físico del bloqueo, la duración de las URLs y detalles de reconexión/reinicio, así como si una suspensión de todos los robots asignados abarca futuras asignaciones. El TTL de caché de sesión no establece la vigencia de la URL. Propuesta previa de URL determinista o tickets de un solo uso sustituida. No modificar el protocolo del robot para transmitir el identificador público.

### 5.5. Registro de robots: evidencia y configuración por modelo

Evidencia de la revisión de archivos adjuntos registrada en versiones anteriores (no commit remoto):

- `cockpit/compose.pilot.yaml` configura `COCKPIT_NAVIGATION_URL`, `COCKPIT_NAVIGATION_ALTERNATIVES`, `COCKPIT_SIMULATION_URL`, `COCKPIT_ROSBRIDGE_URL`, `COCKPIT_DISPATCH_URL`, `COCKPIT_VISION_URL`, `COCKPIT_PERSON_URL`, `COCKPIT_MJPEG_URL`, `COCKPIT_CAMERA_URL`, `COCKPIT_RECORDINGS_URL`, `COCKPIT_NVR_CONTROL_URL` y token técnico.  
- `server/auth/gateway.mjs` construye mapa de upstreams estático a partir de esos destinos; restringe esquemas y rutas. `server/auth/server.mjs` cambia solamente `salus.setDestination(next)` y persiste URL en `rover_destination` id=1; no reconstruye mapa de cámaras/otros servicios. Las alternativas son para el destino del mismo rover, no un registro de flota. Si hay reinicio remoto configurado, exige un destino fijo; SSH debe coincidir con host de navegación.  
- `src/core/config/envConfig.ts` modo administrado usa rutas relativas; directas tienen valores por defecto 8766 (navegación), 9090 (rosbridge), 8080 (HTTP). `src/salus_web/launch/web_bridge.launch.py` configura bind y puerto 8766, configurables. `cameraStreamConfig.ts` usa WHEP cam3/4/5 y variantes \_normal. `deploy/mediamtx/quality-paths.example.yaml` contiene direcciones privadas de cámaras físicas, que no deben convertirse en destinos directos centrales. `src/salus_web/config/recordings.example.json` puerto 8790 de ejemplo; API/playback MediaMTX locales, no asumir accesibilidad remota.

Decisión actualizada (ADR-031 sustituye parcialmente ADR-028): cada integración define su esquema de configuración, valores comunes y validaciones. Para SALUS, el hostname privado, puertos, rutas y parámetros técnicos que necesite pertenecen al módulo SALUS. No imponer hostname ni tipos de servicios universales. No almacenar excepciones de configuración en una tabla de BD. Propuesta física: `robots` (id UUID TEXT, model\_id TEXT, name, description, config TEXT con JSON válido, enabled, created\_at, updated\_at); el JSON representa los parámetros de conexión de la instancia según el esquema de su modelo, no un conjunto de filas de overrides. Los valores comunes pertenecen al módulo; la validación semántica y el versionado del esquema se definen allí. Si no se requiere configuración particular, no duplicar los valores comunes. Los secretos técnicos permanecen externos; solo se almacenan referencias cuando corresponda. No persistir el estado online, mando ni telemetría como configuración; derivarlos del runtime. Para E2 SALUS define el origen RTSP por cámara/perfil desde MediaMTX del robot, no URL de video aleatoria por usuario. No incluir rutas/archivos de logs de R-06/R-07. El DDL y la política de evolución de esquemas quedan pendientes de especificación.

Validar destinos administrativos con esquema, host permitido por inventario/tailnet, puertos/rutas por tipo, sin redirecciones arbitrarias ni acceso a metadatos/localhost del servidor; validar DNS y conexión para evitar SSRF, proteger secretos. Host de registro no demuestra identidad de dispositivo; enrolamiento y autenticación pendientes. No se requiere asociación transitoria `operational_robot_id` con Node. Cada destino operativo pertenece a una instancia inventariada en Go; no confundir alternativas de red del mismo dispositivo con cambiar de robot. La aplicación de cambios debe preservar la correspondencia entre todos sus servicios, con autorización y retirada segura de conexiones y mando. La separación de configuración por modelo está confirmada; quedan pendientes los parámetros reales de SALUS, la representación física, la evolución de esquemas y la aplicación segura de cambios de configuración.

### 5.6. Despliegue, rollback y criterios de aceptación

**Confirmado:** Go, Nginx, GitHub Actions, GHCR y Docker Compose son decisiones definitivas. Las pruebas automatizadas se ejecutarán en el pipeline CI/CD. Cada etapa se acepta cuando cumple las nuevas funcionalidades de su alcance y conserva el funcionamiento de las funcionalidades anteriores aplicables, además de las nuevas. No se dispone todavía de mediciones para fijar umbrales de latencia; quedan pendientes, sin inventar objetivos numéricos. Las pruebas automatizadas no sustituyen la validación física de las garantías operativas.

**Modelo de branching (ADR-032, confirmado):** utilizar GitHub Flow en los repositorios donde el proyecto esté autorizado a desarrollar código. Mantener `main` como única rama permanente estable; crear ramas de corta duración desde `main` para funcionalidades, correcciones y refactorizaciones, asociadas a tareas. Integrar mediante Pull Requests con revisión y verificaciones automatizadas obligatorias antes del merge; proteger `main` contra pushes directos y eliminar las ramas de trabajo una vez integradas. Identificar releases mediante tags y mantener su trazabilidad con commit y artefactos. La integración continua no implica despliegue productivo en E1; el corte real sigue reservado a E2 conforme a ADR-003. No se modifica el repositorio `salus_robot` ni su estrategia de ramas (ADR-030). La convención exacta de nombres, modalidad de merge, número de aprobaciones y configuración efectiva de protección se especificarán durante la implementación, sin dar por configurados los repositorios.

**Propuesta del usuario para rollback:** publicar y conservar en GHCR la imagen del backend anterior y la nueva para recuperar la versión anterior ante errores. Análisis técnico por confirmar:

- Publicar una vez cada imagen probada, identificada por versión, commit y digest SHA-256; conservar los digests de releases anteriores sin recompilarlos ni depender de latest. Conservar y descargar previamente el conjunto anterior cuando sea necesario.  
- Versionar un manifiesto por release con imágenes del backend Go y referencias al despliegue legado Node para el corte y rollback, frontend, Nginx/Compose, configuración compatible y versión de esquema; no limitar el rollback al binario Go si cambian contratos o topología. Conservar referencias a secretos, no sus valores.  
- CI ejecuta pruebas y publica las imágenes aprobadas; CD serializa despliegues, guarda la release estable, descarga las imágenes candidatas, realiza la transición operativa segura con los mecanismos existentes y ejecuta comprobaciones de salud e integración. Solo una instancia activa con autoridad de mando y una sola propietaria de cada BD; no operar dos backends concurrentes sobre el mismo robot. Si falla el candidato, recuperar manifiesto e imágenes anteriores cuando sea compatible; volver a verificar y no recuperar mando automáticamente.  
- Compose conserva volúmenes: revertir imagen no revierte esquema ni datos. Probar compatibilidad descendente real (incluido PRAGMA user\_version del código anterior); preferir migraciones retrocompatibles o definir migración inversa validada. Antes de migrar, backup consistente de SQLite (API Backup o VACUUM INTO), verificación y restauración probada. Para Node→Go, conservar datos y configuración del sistema legado separados; definir importación y compatibilidad.  
- No restaurar automáticamente una BD anterior si puede perder cuentas, cambios de asignaciones o reactivar accesos suspendidos/revocados. Si la reversión implica pérdida de datos o seguridad, bloquear accesos afectados y requerir decisión administrativa; definir recuperación de cambios posteriores. Resolver Q-014/047 antes de habilitar rollback automático para migraciones incompatibles.  
- Pendientes de decisión: disparadores de rollback, política de retención de releases, estrategia ante migración incompatible y cambios posteriores, procedimiento de corte Node/Go y compatibilidad con robot. Pruebas de hardware y red siguen pendientes.

Referencias técnicas del análisis: [https\://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry) ; [https\://docs.docker.com/reference/cli/docker/compose/up/](https://docs.docker.com/reference/cli/docker/compose/up/) ; [https\://www\.sqlite.org/backup.html](https://www.sqlite.org/backup.html) ; [https\://www\.sqlite.org/lang\_vacuum.html](https://www.sqlite.org/lang_vacuum.html) .

### 5.7. Garantías operativas: revisión pendiente (sin nuevas funcionalidades aprobadas)

Conservar y verificar los mecanismos actuales, no sustituirlos por una nueva política de concurrencia. Según ADR 0005 de salus\_robot (lease exclusivo por conexión), una reconexión no hereda el lease; desconexión, bloqueo y vencimiento de heartbeat retiran la autoridad. La capa local conserva precedencia; el lease no equivale a autenticación ni a inmovilidad física. Según la auditoría previa faltantes.md (§4.3–4.8), Cockpit admite evidencia lógica de secuencia de frenado completada, que no garantiza velocidad física cero, y el perfil físico presenta diferencias con simulación en parada remota y pérdida de enlace. Verificar configuración efectiva, contrato y pruebas en hardware antes de afirmar garantías. Las fuentes comprimidas disponibles están truncadas; no se revalidó íntegramente el código.

Revisar desconexiones navegador/backend/robot, pérdida de Tailscale, vencimientos de lease y sesión, transferencias fallidas, comandos tardíos y reinicios/rollback, conservación de autoridad exclusiva y comportamiento actual de misiones autónomas. Distinguir comprobaciones automatizadas y evidencia física. No aprobar por esta revisión nuevos mecanismos de reconciliación ni nuevas políticas de continuidad de misiones. Q-005/007/031–036/044 permanecen abiertos.

### 5.8. Módulos verticales por modelo de robot (ADR-031, confirmada)

**Principio:** conservar el monolito modular Go en capas y DI, pero tratar cada modelo o familia de integración como un módulo vertical independiente. No diseñar una interfaz robótica universal que obligue a todos los modelos a tener las mismas operaciones, reglas o tecnologías de comunicación. Reutilizar contratos de capacidad únicamente cuando exista equivalencia semántica real.

**Identificación y rutas.** Distinguir el identificador estable del modelo (`model_id`, texto legible como `salus`, elegido durante el desarrollo) del UUID de la instancia física (`robot_id`). Los recursos operativos de cada modelo se exponen bajo el namespace:

```
/api/robots/{model_id}/{robot_id}/{resource}
```

Ejemplos ilustrativos, no catálogo de endpoints aprobado: `/api/robots/salus/{robot_id}/missions`, `/api/robots/salus/{robot_id}/cameras`, `/api/robots/salus/{robot_id}/nvr`. Otro modelo puede tener recursos, contratos y métodos completamente diferentes. El prefijo selecciona el módulo; no utilizar un controlador universal ni un proxy de operaciones arbitrarias. Las APIs comunes de administración de usuarios, sesiones, inventario y asignaciones conservan su propio namespace. Reservar rutas sin colisiones. Los contratos HTTP, WebSocket y otros transportes se definen por modelo; aplicar el namespace a las rutas HTTP/WS públicas, no imponerlo a protocolos privados de robot que no usen URL. Durante E1 implementar el namespace operativo objetivo en Go y validar la compatibilidad con los contratos existentes mediante pruebas locales. Las URLs de operación temporal mantienen ADR-024 (unicidad sesión/robot, aleatoriedad, un socket activo por URL); video conserva ADR-012 (rutas deterministas y ciclo de vida autorizado), no confundir ambos mecanismos.

**Límites de módulos y capas:**

| Núcleo común | Módulo de integración por modelo |
| :---- | :---- |
| Identidad, autenticación, sesiones y autorización general | Controladores y contratos de sus recursos operativos |
| Inventario agnóstico al modelo, asignaciones y suspensiones | Dominio, casos de uso, precondiciones y reglas de negocio particulares |
| Infraestructura de auditoría y notificaciones | Eventos propios y uso de los servicios comunes |
| Invariantes de concurrencia globales aprobadas | Arbitraje particular y adaptación al mecanismo técnico de control del robot |
| Coordinación de transacciones y adaptadores técnicos compartidos cuando proceda | Configuración y validación, protocolos, clientes y repositorios propios si son necesarios |

Cada módulo implementa solo las capas requeridas (controladores, servicios, dominio, repositorios y adaptadores). Los módulos comunes no importan implementaciones particulares; reciben interfaces pequeñas mediante DI. La composición registra los módulos, sus identificadores, fábricas, rutas y dependencias al arrancar; no cargar plugins binarios dinámicamente ni registrar código a través del CRUD. Las instancias de conexión y estado operativo se aíslan por `robot_id`. Añadir modelos mediante desarrollo, revisión y despliegue de código; registrar nuevas instancias de modelos ya soportados mediante administración. No crear módulos ficticios ni implementar funcionalidades de otros modelos durante las etapas actuales.

**Autorización y concurrencia.** La entrada común valida sesión, existencia del robot, coincidencia entre `model_id` en la ruta y el inventario, y acceso vigente (asignación/suspensión según ADR-005/027). Los servicios aplican las reglas de negocio y las precondiciones del modelo. Las comprobaciones de acceso y revocación también alcanzan las conexiones persistentes y sus mensajes; una validación del Upgrade no basta. No se introducen permisos por operación robótica para SALUS. Conservar el mando exclusivo y las reglas globales vigentes (incluida exclusividad de conducción manual por cuenta), separándolos de las transiciones, comandos y leases específicos. El robot mantiene sus protecciones locales. El contrato de SALUS no recibe identificadores de modelo, usuario ni sesión de Cockpit.

**Configuración e información persistente.** El inventario común guarda el identificador de modelo y la información necesaria para instanciar su integración. Cada módulo define su esquema de configuración versionado y valida sus parámetros; JSON Schema y configuración estructurada JSON por instancia son el mecanismo de diseño previsto, sin tabla de excepciones. El frontend obtiene el esquema del modelo para representar formularios de registro/configuración; el backend valida de forma autoritativa. No exponer secretos ni parámetros internos del rover indiscriminadamente. Los módulos pueden incorporar tablas propias (nombres sin colisión, migraciones ordenadas y transacciones compartidas cuando corresponda); otros módulos consumen sus contratos, no sus tablas o repositorios internos. DDL, nombres de campos y contratos de descubrimiento de esquemas/versiones quedan por especificar.

**Frontend.** Conservar navegación general, identidad, administración de flota y componentes comunes. Resolver el módulo de interfaz mediante el modelo registrado; cada integración dispone de sus páginas, componentes y clientes de API específicos y puede reutilizar componentes equivalentes. Generar formularios de configuración a partir del esquema y utilizar interfaces operativas específicas para mapas, cámaras y controles complejos. El frontend no decide la autorización ni las invariantes de negocio.

**Extensión y validación.** Para añadir un modelo, definir identificador y contratos, configuración, módulo backend con sus capas necesarias, registrar composición y rutas, implementar módulo frontend y pruebas de contrato/integración/regresión en CI/CD. Probar que una URL con un modelo incorrecto se rechaza, que no existe acceso cruzado por instancia, que los accesos persistentes respetan las revocaciones y que la incorporación no exige modificar los módulos de modelos existentes salvo contratos comunes justificados. No se aprueba un diseño técnico específico para modelos futuros. ADR-030 sigue siendo obligatorio: detener e informar si se necesita modificar `salus_robot`.

### 5.9. Revisión de algoritmos y reimplementación selectiva (ADR-033, confirmada)

En ambas etapas, el agente debe revisar críticamente los algoritmos del backend original de Cockpit y los ya implementados en Go. El objetivo es una implementación adecuada a los requisitos y arquitectura objetivo, no una traducción literal de JavaScript a Go. Se autoriza conservar, refactorizar, rediseñar, sustituir o reimplementar desde cero algoritmos internos cuando exista una justificación técnica; no se exige reescribir componentes correctos y adecuados. La evaluación debe considerar corrección, escalabilidad multiusuario/multirobot, concurrencia, complejidad, seguridad, mantenibilidad y rendimiento según corresponda.

Esta autorización no modifica ADR-018: se conservan las reglas de negocio y mecanismos operativos aprobados, incluidos arbitraje, lease, transferencia segura y guardias aplicables, aunque su implementación interna pueda mejorarse. Se preservan los contratos externos exigidos y las decisiones arquitectónicas confirmadas. Si una mejora requiere alterar dichos mecanismos, contratos, políticas o arquitectura, informar el impedimento y solicitar aprobación antes de proceder. ADR-030 mantiene el repositorio `salus_robot` de solo lectura. Durante E1, las pruebas se limitan al entorno local y simulado.

Aplicar la revisión también al código migrado antes de esta decisión; registrar por componente los problemas comprobados, alternativas, decisión y cambios. Verificar mediante pruebas de caracterización, contratos, invariantes, regresión, concurrencia y fallos según corresponda (ADR-029). Las mejoras de rendimiento deben respaldarse con benchmarks comparables y profiling cuando proceda. No atribuir mejoras no medidas ni incorporar requisitos fuera de alcance. AGENTS establece el procedimiento general de revisión e implementación.

## 6\. Inventario de flujos

Estado del diseño objetivo, no de la implementación actual. P \= parcialmente discutido; A \= abierto; X \= fuera de alcance.

| ID | Flujo | Estado | Requisitos |
| :---- | :---- | :---- | :---- |
| FL-001 | Inicio de sesión y MFA | P | R-02 |
| FL-002 | Cierre, expiración y renovación de sesión | P | R-02 |
| FL-003 | Recuperación y rotación de credenciales | A | R-02 |
| FL-004 | Alta, modificación y suspensión de monitoristas | P | R-01–03 |
| FL-005 | Administración de administradores | P | R-01–03 |
| FL-006 | Modificación de roles; eliminación de asignaciones al promover | P | R-01–03 |
| FL-007 | Registro, configuración y baja de robot | P | R-08 |
| FL-008 | Asignación/desasignación de robots | P | R-08 |
| FL-009 | Conexión y autenticación servidor-robot | P | R-04 |
| FL-010 | Monitoreo simultáneo de flota | P | R-08, R-10 |
| FL-011 | Solicitud/adquisición de mando, toma directa si libre | P | R-10, R-12 |
| FL-012 | Lista de solicitudes, aceptación/denegación, conservación de restantes tras transferencia segura y avisos | P | R-12 |
| FL-013 | Liberación, toma prioritaria por admin, revocación de mando y devolución opcional al anterior | P | R-13 |
| FL-014 | Comandos manuales, exclusividad por cuenta y heartbeats | P | R-05, R-10 |
| FL-015 | Misiones autónomas y cambio de trayectoria; no ampliar registro de rutas | A | R-10 |
| FL-016 | Parada remota y condiciones de seguridad | A | R-05, R-10 |
| FL-017 | Suscripción a telemetría y reconexión | A | R-05, R-10 |
| FL-018 | Apertura y distribución de video | P | R-04, R-14 |
| FL-019 | Cierre y revocación de sesiones de video | P | R-08, R-14 |
| FL-020 | PTZ con mando y configuración de cámaras | P | R-14 |
| FL-021 | Consulta/descarga de grabaciones | A | R-11 |
| FL-022 | Sincronización por Wi-Fi | X | R-11 |
| FL-023 | Pérdida de conexión del monitorista | A | R-05, R-10 |
| FL-024 | Pérdida de conexión del robot | A | R-05, R-10 |
| FL-025 | Reinicio/fallo del backend | A | R-05, R-10 |
| FL-026 | Actualización y rollback | P | R-09 |
| FL-027 | Backup y restauración | A | R-02, R-09 |
| FL-028 | Consulta y descarga de logs (ampliaciones) | X | R-07 |
| FL-029 | Reinicio de computadora del robot y precondiciones | P | R-08 |
| FL-030 | Selección de destino y configuración de servicios | P | R-08 |
| FL-031 | Consultar/activar/pausar NVR | P | R-14 |
| FL-032 | Emitir/reutilizar URL operativa única por sesión y robot; reemplazar socket anterior | P | R-08, R-10 |
| FL-033 | Suspender todo acceso de forma persistente a uno o todos los robots asignados; revocar URLs y sesiones, avisar y restablecer solo por admin | P | R-13 |

Para completar cada flujo: actores, precondiciones, secuencia normal y alternativas, contratos, permisos, estados, invariantes, errores, timeouts, carreras, fallos, rendimiento, pruebas y criterios de aceptación.

## 7\. Cuestiones pendientes y riesgos

| ID | Pregunta | Prioridad | Flujos |
| :---- | :---- | :---- | :---- |
| Q-001 | Registro y autenticación de robots; evitar destinos arbitrarios/SSRF | Alta | FL-007/009 |
| Q-002 | Revocar acceso, sesión o asignación con conexiones y mando activos | Crítica | FL-006/008/013/019/033 |
| Q-003 | Sustituida por ADR-003 v0.10: no aplica coherencia remota Node-Go. Permanecen coherencia local y revocación efectiva (ADR-025, Q-002). | — | FL-002/014 |
| Q-004 | Sustituida por ADR-003 v0.10: no aplica indisponibilidad de Go desde Node. Permanecen escenarios de fallo del backend único y del enlace al robot. | — | FL-014/025 |
| Q-005 | Verificar comportamiento existente ante reinicio durante movimiento (sin aprobar mecanismo nuevo) | Crítica | FL-014/025 |
| Q-006 | Conexiones persistentes y aislamiento del estado por robot | Alta | FL-009/010/017 |
| Q-007 | Pérdida de Tailscale durante misión o control manual | Crítica | FL-015/024 |
| Q-008 | Revocación de video activo, reintentos y reconciliación tras reinicios | Alta | FL-019/025 |
| Q-009 | Alta/baja dinámica de rutas MediaMTX y secretos RTSP | Alta | FL-007/018 |
| Q-010 | Dimensionamiento de red y espectadores, disponibilidad pública del servidor | Alta | FL-018 |
| Q-011 | Priorizar control frente a video en vivo; evitar colas excesivas | Crítica | FL-014/018 |
| Q-012 | Cerrada por exclusión de alcance: sincronización Wi-Fi | — | FL-022 |
| Q-013 | Importador eventual de cuentas y credenciales; compatibilidad del esquema no requerida | Alta | FL-001/003/026 |
| Q-014 | Rollback por imágenes GHCR propuesto; compatibilidad de migraciones SQLite, backups, manifiesto de release y política ante pérdida de datos pendientes | Alta | FL-026/027 |
| Q-015 | Umbrales de latencia pendientes de mediciones (no hay valores disponibles); garantías de seguridad operacional por validar | Crítica | FL-014/016/018 |
| Q-016 | Auditoría administrativa y operativa, retención y privacidad | Alta | FL-004/006/013 |
| Q-017 | Confirmado: desarrollo y pruebas locales en simulación durante E1, CI/CD y validación real en E2 antes de cámaras. Pendiente comprobar cobertura de servicios, ejecución multirobot, concurrencia/fallos y criterios de aceptación físicos. | Alta | FL-011–025 |
| Q-018 | RBAC fijo acordado; confirmar equivalencia con R-01, creación de admins, límites de delegación | Alta | FL-004–008 |
| Q-019 | Confirmar con cliente que el fan-out centralizado sin transcodificación satisface «video directo»; arquitectura elegida por el usuario | Alta | FL-018 |
| Q-020 | Windows/VM Linux, rutas Docker-Tailscale, IP pública y firewall | Alta | FL-009/026 |
| Q-021 | Mando múltiple permitido; conducción manual exclusiva por cuenta y un socket por URL confirmados; detalles de sesiones y reconexión | Crítica | FL-011–014 |
| Q-022 | Conservar contratos operativos durante E1 y verificar integración real en E2: rutas con robot ID, WHEP Location, CSRF y revocación | Alta | FL-009/018 |
| Q-023 | Compatibilidad H.264, latencia cámara-pantalla y necesidad real de TURN | Alta | FL-018 |
| Q-024 | Criterio de aceptación confirmado: nuevas funcionalidades y no regresión de las existentes aplicables; falta inventario y pruebas de aceptación por etapa | Alta | Todos |
| Q-025 | Actividad legítima pendiente del cliente; renovación, expiración activa; coherencia local mediante mutex global confirmado | Crítica | FL-001/002/014/015/019/025 |
| Q-026 | Definir contrato WHEP determinista y asociación inequívoca entre sesión autenticada y sesión MediaMTX; proteger Location/PATCH/DELETE y carreras entre negociación y revocación | Alta | FL-018/019 |
| Q-027 | Resuelta por ADR-003 v0.10: E1 incluye administración y operación multirobot local; E2 despliega e integra Go antes de cámaras. No aplica asociación de único robot operativo Node. | — | FL-007/009 |
| Q-028 | Arquitectura frontend por modelo confirmada (ADR-031); precisar registro de módulos, navegación, estado aislado por instancia y contratos de configuración | Alta | FL-010 |
| Q-029 | Conservar solicitudes restantes al transferir: resuelto. Pendientes expiración, desconexión, reserva administrativa y detalles de notificaciones | Crítica | FL-011–013 |
| Q-030 | Resuelta: mando múltiple y conducción manual exclusiva por cuenta. Transiciones y pruebas en FL-014/Q-017 | — | FL-011–015 |
| Q-031 | Coordinar autoridad Go y lease del robot | Crítica | FL-011–014 |
| Q-032 | Evidencia de detención física | Crítica | FL-012/016 |
| Q-033 | Capacidades reales de parada remota y pérdida de enlace | Crítica | FL-016/024 |
| Q-034 | Verificar comportamiento existente de misiones sin operador autenticado; no diseñar nueva política | Crítica | FL-015 |
| Q-035 | Clasificación, prioridad y caducidad de mensajes | Crítica | FL-014 |
| Q-036 | Respuestas tardías y reintentos | Alta | FL-014 |
| Q-037 | Inventario REST/WS y compatibilidad de contratos; namespace por modelo confirmado, rutas y transición de consumidores pendientes; sin política de permisos por operación robótica | Alta | Todos |
| Q-038 | Conservar contraseña recuperable decidido; diseño criptográfico, rotación y reautenticación | Alta | FL-003 |
| Q-039 | Política MFA pública | Alta | FL-001 |
| Q-040 | Preservar fuentes existentes de rutas/históricos; R-06/R-07 excluidos | Media | FL-015 |
| Q-041 | PTZ requiere mando según regla operativa; conservar guardias existentes | Media | FL-020 |
| Q-042 | Servicios auxiliares legado y precondiciones de mantenimiento | Alta | FL-029–031 |
| Q-043 | Actividad humana vs sesión vs conectividad; consultar cliente | Crítica | FL-002/023 |
| Q-044 | No incorporar mecanismo nuevo de reconciliación tras reinicio; verificar comportamiento existente | Crítica | FL-025 |
| Q-045 | Capacidad máxima flota/espectadores | Alta | FL-010/018 |
| Q-046 | Auditoría central correlacionada | Alta | FL-013 |
| Q-047 | Restauración de cuentas y revocaciones | Alta | FL-027 |
| Q-048 | Compatibilidad backend y software robot | Alta | FL-009/026 |
| Q-049 | Mutex global confirmado; precisar límites de admisión y efectos postcommit; medir contención | Crítica | FL-002/006/008/014 |
| Q-050 | URL única por sesión/robot y un socket activo con reemplazo confirmados; precisar vigencia, origen y detalles de reconexión | Alta | FL-009/014/032 |
| Q-051 | Configuración y recursos por modelo confirmados (ADR-031), sin tabla de excepciones; esquema físico, parámetros SALUS, contrato y versionado de configuración y aplicación segura de cambios de configuración pendientes | Alta | FL-007/030 |
| Q-052 | Guía para agentes: mantener DI y pruebas de sustitución, actualizar contra implementación | Media | FL-026 |
| Q-053 | BD, hasta intervención admin, todo acceso: confirmado. Pendientes esquema físico, flujo de restablecimiento y alcance sobre robots asignados posteriormente | Alta | FL-033 |
| Q-054 | Unicidad atómica de URL por sesión/robot y carrera emisión/suspensión; revocar todas las sesiones afectadas | Alta | FL-032/033 |
| Q-055 | Precisar contrato común de registro/composición de modelos, asociación inequívoca modelo-instancia y frontera entre reglas globales y reglas particulares; validar aislamiento y compatibilidad | Alta | FL-007/009/010/011–014/032 |

## 8\. Próximos análisis prioritarios

1. Detallar pruebas de aceptación por etapa conforme al criterio aprobado (nuevas funcionalidades y no regresión); acordar con cliente interpretación de video directo y exclusión de sincronización Wi-Fi.  
2. Congelar commit base y levantar inventario de endpoints, protocolos y contratos actuales.  
3. Completar contratos existentes y reglas de acceso con RBAC fijo, invariantes, coherencia local de caché y revocación efectiva de conexiones y mando; sin catálogo de permisos por operación.  
4. Diseñar ciclo de vida de robots y validar simulación local en E1; en E2 desplegar e integrar primero Go con hardware real y solo después desarrollar MediaMTX central sin transcodificación y conectividad sin VPN para usuarios.  
5. Adaptar autoridad y mecanismos de concurrencia actuales a E1 y verificar fallos críticos; sin incorporar funcionalidades no aprobadas.  
6. Especificar migraciones, despliegue y pruebas reproducibles.

## 9\. Preparación para Spec Kit

Este archivo es una entrada para Spec Kit, no lo reemplaza ni depende de tenerlo instalado. Cuando el diseño madure:

- Constitución: solo principios y restricciones aprobados.  
- Especificaciones: requerimientos y flujos con criterios de aceptación.  
- Plan técnico: ADR aprobados, interfaces, modelo de datos y estrategias de fallo.  
- Tareas: dependencias, archivos, pruebas, criterios de terminado y límites de alcance.  
- Análisis: consistencia y cobertura de requerimientos y riesgos antes de implementar.

No iniciar implementación automática con cuestiones críticas sin resolver.

## 10\. Historial de cambios

| Versión | Fecha | Cambio |
| :---- | :---- | :---- |
| 0.1 | 2026-12-25 | Consolidación inicial de conversaciones de diseño y requerimientos; 16 decisiones, 28 flujos, 24 cuestiones pendientes. |
| 0.2 | 2026-12-25 | Confirmación de ADR-006 y alta de ADR-017: ttlcache, TTL desde escritura, caché de sesiones 1 h, permisos y asignaciones 5 min, catálogo sin TTL, sesión absoluta 12 h e inactividad 30 min. Precisiones de revocación y nueva cuestión Q-025. |
| 0.3 | 2026-12-25 | Confirmada etapa 3 (ADR-003, 009–012): VPN solo servidor-rovers, MediaMTX central, fan-out sin transcodificación y acceso multimedia mediante WHEP autorizado por Go, con URLs deterministas. Excluida sincronización Wi-Fi (R-11, ADR-016, FL-022, Q-012). Actualizado alcance de etapas, seguridad multimedia y Q-026. |
| 0.4 | 2026-12-25 | E1 un único robot operativo; R-06/R-07 excluidos; RBAC fijo, matriz, admins sin asignaciones y promoción atómica; reglas de mando E2 y avisos; contraseñas recuperables; rediseño BD, modernc/database/sql/una conexión/migraciones actuales; DI y guía para agentes. Propuestas de mutex, WS determinista y registro de servicios. Incorporados Q-027–052 y FL-029–031. |
| 0.5 | 2026-12-25 | Confirmada reutilización de concurrencia existente adaptada a multiusuario/multirobot (ADR-018); sin autorización granular (ADR-005/026); admin con prioridad de mando y lista de solicitudes; ADR-024 sustituye URL determinista operativa por URL aleatoria única por sesión/robot; ADR-027 suspensión temporal sin desasignar y revocación de URLs; FL-032/033, Q-053/054. Se limita el alcance a las ampliaciones expresamente aprobadas. |
| 0.6 | 2026-12-26 | Confirmados mando múltiple con conducción manual exclusiva por cuenta (Q-030/ADR-018), conservación de solicitudes pendientes tras transferencia (Q-029/ADR-018), mutex global de servicios (Q-049/ADR-025), un socket activo por URL con reemplazo (Q-050/ADR-024), hostname \+ perfil común \+ overrides (Q-051/ADR-028) y suspensión persistente de todo acceso hasta intervención admin (Q-053/ADR-027). Actualizados requisitos, matriz, flujos y cuestiones. Q-003 sin decisión. |
| 0.7 | 2026-12-26 | Confirmadas tecnologías Go/Nginx/GitHub Actions/GHCR/Compose, pruebas automáticas CI/CD y criterio funcional sin regresiones (ADR-001/007/008/029). Latencia pendiente de mediciones. Registrada propuesta de rollback por imágenes previas y análisis de compatibilidad/BD (§5.6); revisión de garantías existentes pendiente (§5.7). |
| 0.8 | 2026-12-26 | Confirmado ADR-030: detener la implementación e informar los inconvenientes si se requieren cambios en el repositorio del rover; esperar decisión explícita. |
| 0.9 | 2026-12-26 | Confirmado ADR-031: módulos verticales por modelo en monolito Go, namespace de rutas modelo/instancia, núcleo común y capas propias, configuración estructurada por integración sin tabla de excepciones y UI modular. Actualizados §5.5/5.8, etapas, referencias y pendientes. Se mantiene ADR-030. |
| 0.10 | 2026-12-26 | Actualizado ADR-003 por decisión explícita: dos etapas. E1 unifica desarrollo administrativo y operativo multirobot en Go, con pruebas locales y simulación; sin arquitectura híbrida. E2 comienza con despliegue e integración real y validación del backend, antes de desarrollar cámaras centralizadas y dejar VPN únicamente servidor-rover. Actualizadas referencias, criterios de aceptación, Q-003/Q-004 sustituidas, Q-027 resuelta; Q-017 y Q-051 precisadas. Se conserva ADR-030 y el historial anterior. |
| 0.11 | 2026-12-27 | Confirmado ADR-032: GitHub Flow, main estable, ramas cortas, Pull Requests, protección de rama, pruebas obligatorias, eliminación de ramas integradas y tags de release. Actualizado §5.6; integración continua sin despliegue productivo durante E1. Se conserva ADR-030. |
| 0.12 | 2026-12-28 | Confirmado ADR-033: revisión crítica de algoritmos originales y migrados, autorización de rediseño y reimplementación interna justificada, evidencia de pruebas y mediciones. Añadido §5.9 y coordinado con AGENTS v4; se preservan ADR-018, ADR-029 y ADR-030. |

&nbsp;

---
gdoc_comments:
  c1:
    status: RESOLVED
    token: AX5pRSnBJK_jeR5HSFrAiSjiOvnXg2ziedvpBJFJBccMUqlEc9NZCDQE_HO6VQSSYa4r1cHgloO6YOinhCRusiPR4g3Qoqr0LAHrwpcYJSM8Qp6gbeXsfKSnvZuWDRV9m5agVUT-u1YnobV62ppMFtvux64LiCQtFVLI06Q6-5ZP4nWgLO23zOlDEZ8GHa4wotCrEBKLN6QsRX48_r0R5hiijmdRJkJc2MJs-nqYFBHQ2-jYeWcehMv9vWSdvPGEl0b5w7G8x8r7ahh_oDkuyMWO0vWyG289ntDI1w1DdN1FXZAoF2_3AQyrsAigK4DvI_TJuYLImF7fGmtONu84zyum6Mv52_Qxz7WQYebQ9Qm5jFdo2IurpaRRgQmuBGQVj1vY9crY2dv4fRInSms_3vXnBXGt9o8fv2LP8emCccQElupcQuo_6F7xRyindl9mkWsstg1Q-ovj94BAyKOuCY2CXIB5qMRWwpohKA2j6nwVA7-gmJ1pFKbyiKCfvdgxHdRu_l-wrL3hMRLXxptZ8_GjLGacd34p5tRuz42HAAowo533HY8bddech647VuGEElTQArW9dMDIqLrSxOQmOKB2xwb71Rvhwqp5uBGm0DNoFjd-z85YjTaP2EnePNe0Ews1ZbGiUDDhvBNrJ-HbJQaxEzALhd-FIEAOkq8ZHr1E1nqgsAg7SvWmVA6WxhofcEf5rvDRSiMggXoAZnRTD3WN-807gQBdhY9tBNd8PMDHoy9Jo9qXxgyO79-YkrEYCma7bzzkYTDQ
    head:
      author: franco Lopez
      time: '2026-12-26T16:04:03.731Z'
      body: pregunta, te referis que no sea una url fija para los videos?
      quote: |-
        ADR-024
        Confirmada (sustituye propuesta determinista)
        URL WebSocket aleatoria temporal &#250;nica por par (sesi&#243;n autenticada, robot)
        Reutilizar URL vigente para el mismo par; vincular a sesi&#243;n, una sola conexi&#243;n WebSocket activa por URL (la nueva reemplaza a la anterior), revocar por robot o conjunto de robots. Conservar protocolo SALUS; ver &#167;5.4.
    replies:
    - author: franco Lopez
      time: '2026-12-26T16:32:57.707Z'
      action: RESOLVE
---
