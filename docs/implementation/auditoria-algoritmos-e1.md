# Auditoría de algoritmos del backend Go · E1

28/12/2026 · ADR-033 · rama `feature/e1-t05-t06` · base `3bb2dac` · código y pruebas hasta `06e6f82`

## Dictamen

El backend administrativo combina reglas adaptadas de Cockpit y mecanismos propios de Go. No encontré una traducción literal del servidor completo. La política de contraseñas y el formato de hash son los puntos de mayor semejanza intencionada. La gestión de secretos, la coordinación de cambios en SQLite y el ciclo de vida HTTP merecen tratamiento específico. No hay evidencia que justifique cambiar motor, criptografía, política de cuentas o reescribir el monolito.

|Prioridad de revisión|Evidencia y corrección|Commit|
|---|---|---|
|Confidencialidad|Un verbo incorrecto de formato revelaba datos sintéticos de Secret y Verified. Ahora ambos tienen representación opaca. Una ruta de entrega renombrada podía redirigir la contraseña. Se fija el directorio. Se rechazan claves JSON duplicadas.|8f2cc7a, be653f9|
|Integridad|Una copia era visible antes de validarse. Se publica cerrada y sin reemplazo. Las pruebas además verifican revocación selectiva, rollback y aislamiento por instancia.|6402fd4, 9ec804f, 06e6f82|
|Disponibilidad|Un error del listener permitía abandonar solicitudes activas. Se drenan y se evita cachear diagnósticos. Se prueba cancelación y se amplía el control de dependencias.|cc70374, 38d6d03|
|Costo de identidad|Se evita reservar escritor para una verificación de solo lectura, materializar la segunda lista al revalidar la rotación y crear vectores auxiliares UTF-16.|be653f9, 8f2cc7a|

Son defectos reproducidos en pruebas locales y riesgos de implementación. No se observó ni se presupone un incidente con datos reales.

## Fuentes y límites

- Documento Maestro v0.12 §§5.3, 5.6, 5.8 y 5.9, AGENTS v4 §§2, 3.1 y 8, plan E1 v1.0 T01–T07. Las copias locales de estas fuentes quedan fuera de los commits. Prevalecen las decisiones confirmadas y las aprobaciones específicas de [T05–T06](t05-t06.md) y [T07](t07.md). El apartado histórico de pendientes de T06 sobre Q-038 precede a T07.
- T01–T03 aportan [baseline](baseline.md) e [inventario de contratos](contracts.md). Se contrastó el árbol Go con `../cockpit` en `0d477d724fe4bb23268f30539edb0c5e318c65e5`, especialmente `server/auth/{server,store,cli,identity,crypto}.mjs` y las migraciones. Los módulos Node de control, gateway, clima y multimedia carecen de contraparte ejecutable en este backend. No se califican como migrados.
- [T04](simulation.md) es infraestructura auxiliar. En `lab/check.go`, `main` y `expose` enlazan dos listeners locales efímeros a procesos Docker por descriptor. Conservar para ese laboratorio. Dos goroutines, costo de transferencia proporcional a los bytes. El proceso externo depende de Docker y Node. Un fallo fatal termina el comprobador. No existe dependencia desde el servidor. Se compiló el paquete sin ejecutar SIL, robots físicos ni producción. Se mantienen ADR-018/029/030, sin cambios en `salus_robot`.
- Se siguió la rama de trabajo ya abierta desde main para T05–T07, con commits separados. No hubo integración, despliegue ni modificación de main. La revisión por PR y las comprobaciones de CI siguen siendo necesarias según ADR-032.

## T05 · Composición, transporte y ciclo de vida

### Configuración y ensamblado · Conservar

`cmd/salus/main.go`, `loadConfig`, `run`, `main` y `routes`. Rediseño frente a `server.mjs:95–168`. De variables de entorno y argumentos se obtiene configuración tipada o error. IP de loopback, puerto válido y ruta local. Se rechazan URI y memoria. Las comprobaciones en la entrada dan errores de configuración y el adaptador protege también a sus consumidores directos. Parseo O(L) para entradas de longitud L. Sin configuración global mutable. Se valida el comando antes de abrir la base, se cierra al retornar y se combinan errores. SIGINT y SIGTERM cancelan el contexto. Logger JSON por stdout. La CLI compone dependencias de bootstrap sin habilitar MFA ficticio.

El mux recibe registradores de integración y el controlador de salud consume únicamente `Ready(ctx)`. La composición conoce SQLite. Los casos de uso no lo importan. Registrar rutas cuesta en función de sus patrones y cantidad, una sola vez. Las rutas duplicadas incompatibles fallarían al registrar. No hay registros dinámicos, dependencias Node ni integraciones concretas en el binario. Un contenedor de inyección, un framework de transporte o un servicio intermediario para devolver 204 carecen de utilidad demostrada. `TestLoadConfig`, `TestComposition` y `TestInitAdmin` cubren configuración, inyección, 404/405 y entrega.

### Salud y disponibilidad · Refactorizar

`internal/health/controller/http.go`, `RegisterRoutes`, `CheckHealth` y `CheckReadiness`. Cockpit hacía SELECT 1 en GET /health e impedía almacenamiento de respuestas. Go distingue proceso vivo (204 sin E/S) de acceso al esquema en GET /ready (204 o 503 sin cuerpo). Conservamos esta separación de T05. El plazo de un segundo hereda la cancelación del cliente. Trabajo y memoria propios constantes por solicitud, sin promesa de latencia bajo cola de SQLite. La lectura de versión no equivale a verificar integridad.

Se corrigió una diferencia observable de cabeceras. El 204 puede [almacenarse heurísticamente](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.5). Antes faltaba `Cache-Control: no-store` tanto en 204 como en 503. Se recupera esa directiva del legado sin tocar rutas, cuerpos ni códigos. Un caché local de resultados introduciría obsolescencia. `TestComposition` reprodujo la omisión y comprueba el cierre real de la base. `TestReadinessRespectsDeadlineAndCancellation` usa reloj virtual y una dependencia ocupada para verificar el segundo de espera, la cancelación inmediata y la independencia de /health.

### Apagado · Refactorizar

`serve` recibe listener, handler, contexto y logger. Go atiende con net/http y comunica la terminación de Serve por un canal de capacidad uno. El código inicial retornaba inmediatamente ante fallo de Accept. La base podía cerrarse mientras una solicitud aceptada aún la necesitaba. `TestServeDrainsAfterAcceptFailure` lo reprodujo con net.Pipe y [testing/synctest](https://pkg.go.dev/testing/synctest). Ahora ambas causas de salida pasan por [Server.Shutdown](https://pkg.go.dev/net/http#Server.Shutdown), con plazo propio de cinco segundos, cierre forzado al fallar, espera de Serve y conservación de errores. `TestServeShutdown` usa TCP local. Se evitó implementar un contador manual de solicitudes.

Una goroutine y un canal propios, más conexiones y goroutines de net/http. El drenaje recorre conexiones y depende del tiempo de las solicitudes. Se conservan cinco segundos para cabeceras y un minuto de inactividad. El cierre forzado no garantiza detener código que ignore su contexto. Las conexiones secuestradas por futuros WebSockets necesitarán gestión explícita. Antes de exponer rutas con cuerpos o tráfico externo habrá que revisar plazos de lectura, límites y el registro de errores del transporte.

### Dependencias · Refactorizar prueba

`internal/unitofwork/architecture_test.go:TestCoreImports` es propio de Go. Antes consultaba tres paquetes y un nombre concreto de SALUS que omitía la ubicación ilustrada en AGENTS §2.4. Ahora go list recorre todos los paquetes internos y sus dependencias transitivas de producción. Se separan modelos bajo robots/ del código común y se detecta dependencia de SQL, driver o capas externas desde dominio, servicio y unidad de trabajo. Costo proporcional a la salida de go list más resolución del grafo. También falla ante ciclos. Depende de las convenciones de rutas actuales. No valida semántica, aislamiento en ejecución ni todas las direcciones posibles. T11 deberá revisar la prueba al fijar ubicaciones.

## T06 · Persistencia administrativa

### Coordinación transaccional y repositorios · Conservar

`internal/unitofwork/ports.go`, `internal/sqlite/transactions.go` y repositorios funcionales. Adaptación de `store.mjs:transaction`, que ejecutaba SQL explícito. El servicio entrega un callback con contexto, recibe puertos ligados a la misma transacción y obtiene éxito tras commit o un error. `transaction` usa [BeginTx, rollback diferido y Commit](https://go.dev/doc/database/execute-transactions). Combina el error de rollback salvo ErrTxDone. `Within` proporciona puertos para operaciones entre módulos y `Credentials` construye el puerto que necesita identidad. Comparten una implementación de la transacción. El primer grupo sirve hoy a pruebas de integración. Revisar sus consumidores reales en T09–T13 antes de ampliarlo. Exponer sql.Tx al servicio o un repositorio CRUD universal acoplaría los casos de uso al proveedor.

Tiempo y memoria propios constantes por transacción, más espera, SQL y sincronización. Con [una conexión](https://go.dev/doc/database/manage-connections) reentrar por el pool desde un callback puede bloquearlo. Revisé los caminos activos. Usan objetos de la misma Tx y propagan errores y contexto. `TestTransactionScope` cubre uso fuera del callback, cancelación antes del commit y reutilización posterior del pool. `TestTransactionRollback` y `TestCommitFailure` incluyen aborto conjunto y FK diferida.

|Código en internal/|Origen, operación e invariantes|Costo y verificación|
|---|---|---|
|identity/repository/users.go · CreateUser|Rediseña accounts del legado. UUID, rol y tiempo producen usuario activo. La credencial se incorpora por separado en el mismo cambio cuando corresponde.|Inserción indexada O(log N). TestConstraints, TestCredentialsUpgradeAndRevocation.|
|fleet/repository/robots.go · CreateRobot y AssignRobot|Rediseña inventario en lugar del destino único. UUID de instancia separado del modelo. Relación única entre monitor y robot sin datos operativos ni decisión de acceso implícita.|Búsquedas e inserciones indexadas O(log N) por tabla. TestAssignmentIsolation combina dos monitores y dos instancias de igual modelo. El borrado de una preserva la otra, sesiones y auditoría.|
|access/repository/sessions.go · CreateSession, RevokeUserSessions y RevokeAllSessions|Adapta borrado del legado a marca de revocación. Se protege la fecha de creación con max y se preservan revocaciones anteriores. La tabla no otorga autoridad por sí misma.|Índice por usuario y estado, más escrituras sobre k filas e índices. Revocación global recorre S sesiones. TestPasswordChangeRevocationIsAtomic fuerza fallo de auditoría mediante trigger temporal, reintenta con la misma prueba y comprueba selectividad y revocaciones previas.|
|audit/repository/events.go · RecordAuditEvent|Adapta store.mjs:audit. Recibe ID, actor, evento y hora. Conserva historia sin cascada y sin contraseña. Acción y actor proceden del servicio.|Inserción indexada O(log N) más tamaño del evento. Sin purga. TestConstraints y TestRecoveryRequiresAuditCommit. Destino, resultado y retención pendientes de T10 y Q-016/046.|

N representa filas de la tabla correspondiente. Cada escritura utiliza parámetros y memoria auxiliar acotada para datos de tamaño acotado. Se conserva la separación entre datos y autorización. Los triggers no sustituyen los controles de servicio. INV-02/03 se probaron solo en su parte persistente.

### T06 · Apertura y conexión única · PA-01

**Refactorizar.** En `internal/sqlite/store.go`, `Open(ctx, path)` devuelve un `Store` migrado o un error. Adapta `server/auth/store.mjs:openStore` de Cockpit. Reemplaza `DatabaseSync` por `database/sql` y `modernc.org/sqlite`. `connect` configura cada conexión mediante URI escapada. `verifyPragmas` comprueba al abrir WAL, FK, espera de 3000 ms, FULL, borrado seguro y disparadores recursivos. Los nombres de PRAGMA son constantes internas. `Ready` consulta la versión, sin recorrer tablas. `Close` libera el pool.

Se separaron `privatePath` e `inspectFiles` de `prepare` para validar directorio y archivos sin crear el destino de una copia. Directorio inmediato privado, base y auxiliares regulares 0600. La restauración ahora comprueba también los auxiliares del origen. Costo proporcional a la longitud de la ruta y cantidad fija de comprobaciones, independiente del número de robots. Las consultas concurrentes esperan la conexión, incluso para disponibilidad. Aumentar el pool contradice ADR-004. Mantener fuera de la base administrativa la telemetría de alta frecuencia. `TestOpenAndReopen` y `TestUnsafeFiles` verifican permisos, URI con caracteres reservados y reapertura en disco. Un directorio privado sigue presuponiendo procesos de confianza bajo el mismo usuario.

### T06–T07 · Migraciones y restricciones · PA-02/03

**Conservar.** `internal/sqlite/migrate.go:migrate` recibe scripts SQL embebidos y lee `user_version` dentro de una transacción inmediata. A diferencia del bucle de Cockpit con una transacción por archivo, confirma todas las pendientes juntas. `checkSchema` contrasta el SQL de los objetos con los bloques esperados antes y después de migrar. Cierra las filas y comprueba `Rows.Err`. La versión interpolada procede del índice entero de migración. Tiempo y memoria auxiliar esperados O(D) para comparar D bytes de DDL, más el costo de ejecutar las migraciones. Comparar solo versiones perdería detección de disparadores ausentes. Mantener scripts aditivos inmutables con separación por línea vacía. Una migración con ALTER o DROP requerirá verificar el esquema resultante por versión. Reproducir todas las migraciones en otra base a cada arranque agregaría trabajo sin resolver hoy un defecto probado.

`internal/sqlite/migrations/001.sql`, `002.sql` y `003.sql` rediseñan las tablas de Cockpit según ADR-020. Las claves e índices permiten búsquedas por usuario, robot y nombre en O(log N) por árbol. Los disparadores protegen al último administrador activo, restringen asignaciones a monitores y revocan sesiones. Cada cambio masivo agrega el costo de actualizar filas e índices afectados. La promoción elimina asignaciones y la auditoría sobrevive al borrado del actor. Con credenciales presentes, cambiar rol exige reemplazarlas en la operación futura. La prueba de promoción sin credenciales no demuestra el flujo administrativo completo. No se añadió almacenamiento de suspensiones (Q-053). `TestMigrations`, `TestIncompatible`, `TestConstraints`, `TestConcurrentAdmins`, `TestCommitFailure` y `TestTransactionRollback` cubren migración interrumpida, rechazo de incompatibilidades, integridad, contención y atomicidad. La concurrencia probada es intraproceso.

### T06 · Copia y restauración sintéticas · PA-04

**Rediseñar la publicación.** `internal/sqlite/backup.go:Backup`, `RestoreForTest`, `snapshot` y `verifySnapshot` adaptan la finalidad del comando `backup` de `server/auth/cli.mjs`. Cockpit delega en `node:sqlite`. Go conserva [VACUUM INTO](https://sqlite.org/lang_vacuum.html) parametrizado para producir una instantánea consistente. SQLite advierte que una interrupción durante la escritura puede dejar una copia incompleta. Se valida la versión, el DDL, la integridad y las referencias, porque [integrity_check no cubre FK](https://sqlite.org/pragma.html#pragma_integrity_check).

La prueba nueva `TestBackupPublication` retuvo la única conexión y observó la espera mediante `DB.Stats`. Antes del cambio, el destino vacío ya existía en ambas variantes. Si aparecía un archivo WAL mientras esperaba, la operación devolvía éxito junto al WAL ajeno. Ahora se escribe en un temporal privado del mismo directorio. Tras verificar y cerrar la copia se comprueban de nuevo destino, auxiliares y cancelación. [os.Link](https://pkg.go.dev/os#Link) publica la copia validada [sin reemplazar un nombre existente en Linux](https://man7.org/linux/man-pages/man2/link.2.html). Un renombrado convencional podría sobrescribir otra copia. Se retira el temporal al retornar y se propagan errores de limpieza. Se preservan firma, versión y restauración exclusivamente de prueba.

La copia recorre los datos y reconstruye índices, con espacio de disco O(B) para B bytes de base y trabajo adicional de integridad y búsquedas FK. Go no carga la base completa en memoria. La conexión de origen queda ocupada durante VACUUM. Se conservan los costos de la validación del origen y del resultado al restaurar. No se atribuye una mejora de velocidad. El sistema de archivos debe admitir enlaces duros. Una caída puede dejar temporales y no se garantiza persistencia de la entrada de directorio ante pérdida de energía. Los auxiliares se reinspeccionan, pero no hay bloqueo contra procesos externos que alteren el directorio entre inspección y enlace. Q-013/014/047 siguen abiertas.

`TestBackupPublication`, `TestConcurrentBackupSamePath` y `TestRestoreRejectsUnsafeSidecar` pasaron junto a `TestBackup` y `TestRejectInvalidBackup`. Se probaron cancelación, conflicto por WAL, dos copias al mismo destino con una sola publicación válida, enlace simbólico auxiliar, revocación conservada y FK inválida. Se usaron archivos aislados de `t.TempDir()`. Pasaron `go test -count=1 ./internal/sqlite` y `go test -race -count=3 ./internal/sqlite`.

## T07 · Validación, adaptadores y entrega privada

R-02, INV-10, FL-001/003, ADR-019/020/033. Rutas relativas a `internal/identity`. Se aplican las decisiones locales de [T07](t07.md) para Q-038. Q-039 y los endpoints de sesiones quedan fuera de este cambio.

### Refactorizar validación y representación

- `domain/account.go` (`NewAccount`, `ValidUsername`) adapta `store.mjs:identity`. Recibe usuario ASCII, nombre y rol asignado por servicio. Recorta el nombre y produce cuenta activa con UUID o error. El permiso para elegir rol corresponde al servicio. `domain/password.go` (`NormalizePassword`, `ValidatePassword`) adapta `identity.mjs:validatePassword` y `crypto.mjs:matchesPassword`. Comprueba UTF-8 y hasta 256 unidades UTF-16 antes de NFC. La política de alta cuenta 15–128 puntos de código tras normalizar y excluye usuario y cuatro cadenas comunes. Permanece fuera el modo reducido de Cockpit. Las bibliotecas Go y JavaScript pueden diferir en casos marginales de conversión de mayúsculas y normalización Unicode. No se promete identidad para todo Unicode.
- Ambos validadores materializaban dos copias auxiliares del texto para medirlo. Contar solo runas rompe el límite ante caracteres suplementarios. `fitsUTF16` descuenta [utf16.RuneLen](https://pkg.go.dev/unicode/utf16#RuneLen) por carácter válido. Tiempo lineal, memoria auxiliar constante para contar. NFC y conversión a minúsculas pueden aún asignar espacio lineal. Sin estado compartido. `TestPolicy` y `TestUTF16Limits` pasaron antes y después, con descomposición canónica, UTF-8 inválido y límites 100/101 y 256/257.
- `domain/secret.go` (`NewSecret`, `Reveal`, `String`, `Format`) es propio de Go. Solo la entrega deliberada debe exponer el valor. `TestSecretFormatting` reprodujo tres veces la exposición de un secreto sintético vía `%d` antes del cambio. `String` y `GoString` cubrían solo parte de los verbos. Se sustituyó el segundo por [fmt.Formatter](https://pkg.go.dev/fmt#Formatter), con salida fija O(1). Se verificaron Secret y Account, además de JSON y slog en `TestPassword`. Sigue siendo necesario evitar registrar el resultado de `Reveal` o confiar en reflexión sobre campos privados de otros tipos. Go no garantiza borrado de cadenas en memoria.

### Conservar derivación y generación

`adapter/password.go` (`NewPasswords`, `derive`, `HashPassword`, `VerifyPassword`, `DummyVerification`, `GeneratePassword`) adapta `crypto.mjs`. Recibe contraseña ya normalizada para alta o secreto y hash para verificación. Devuelve hash versión 1 con sal aleatoria de 16 bytes y salida de 32, rechazo o cancelación. Usa crypto/rand también para temporales de 32 bytes. Se mantiene el [perfil de Argon2id recomendado por OWASP](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html#argon2id), dos pasadas, 19 MiB y paralelismo uno. Se conservan el formato estricto y la comparación de tiempo constante. Cambiar parámetros exigiría política de versión y decisión adicional. Duplicar la implementación de la biblioteca carece de ventaja.

El costo dominante es proporcional a memoria por pasadas. El canal acota a dos derivaciones por instancia, unos 38 MiB de matrices activas además del resto del proceso y la memoria pendiente de recolección. La cola de solicitantes queda fuera del límite. Compartir instancia en composición es importante. La cancelación se respeta durante la espera y al regresar de Argon2id, sin interrupción de la primitiva. Se añadió `TestCanceledDerivation` con cupos completos. `TestPassword` comprueba sales distintas, rechazo de contraseña incorrecta y formatos malformados. Se mantuvo el perfil aprobado.

### Refactorizar carga de claves y conservar cifrado

`adapter/vault.go` (`LoadVault`, `readKeys`) adapta `crypto.mjs:openVault`. Archivo externo privado → mapa de claves y clave activa o error genérico. La decodificación directa, como JSON.parse, aceptaba configuraciones ambiguas. `TestAmbiguousKeyFile` detectó tres casos antes del cambio, incluidos identificadores equivalentes tras decodificar escapes y objetos `keys` repetidos. [encoding/json](https://pkg.go.dev/encoding/json) puede fusionar objetos y sobrescribir campos. [RFC 8259 §4](https://www.rfc-editor.org/rfc/rfc8259#section-4) recomienda nombres únicos. Se usa Decoder.Token para detectar duplicados antes de perder información, sin biblioteca nueva. Se preservan nombres de campos válidos, orden libre y claves anteriores. Los archivos ambiguos ahora producen ErrVault. Se comprueban identidad y permisos del descriptor abierto y el límite real de 64 KiB. Un directorio y un escritor confiables siguen siendo necesarios. Tiempo lineal en bytes y espacio para claves y buffer acotado.

`SealPassword`, `OpenPassword` y `aad` rediseñan el sobre de Cockpit. Secreto de monitor y UUID → versión, identificador y bloque autenticado. La apertura requiere coincidencia de propósito, versión, clave y usuario. Se conserva [NewGCMWithRandomNonce](https://pkg.go.dev/crypto/cipher#NewGCMWithRandomNonce) con AES-256, sin administrar nonces manualmente. Costo lineal en bytes, mapa solo de lectura tras construcción. Mantener rotación antes de 2³² cifrados por clave, sin contador distribuido. `TestVault` comprueba lectura con clave anterior, alteración, nonce y usuario. `TestKeyFile` y `TestAmbiguousKeyFile` cubren permisos, tamaño y errores. No hay importación de sobres legados.

### Refactorizar entrega inicial

`controller/bootstrap.go:CreateFirstAdmin` rediseña `cli.mjs:init-admin`. Recibe servicio, ruta y perfil. Entrega por archivo exclusivo 0600 en directorio privado, nunca por stdout. `TestDeliveryDirectoryRenamed` reprodujo que un cambio de nombre entre validación y entrega desviaba la escritura. En Linux [os.Root](https://pkg.go.dev/os#Root) mantiene abierto el directorio comprobado para crear y compensar tras error. Revalidar por nombre antes de escribir dejaba otra carrera. Costo constante para la contraseña de tamaño fijo, más E/S, sincronización y trabajo del servicio. `TestInitAdmin` y la prueba nueva pasaron con detector de carreras, incluidos conflicto y limpieza. El directorio debe quedar bajo control del operador. Archivo y transacción no son atómicos frente a caída abrupta. Puede quedar una entrega sin alta confirmada.

## T07 · Servicio de identidad y repositorio

Trazabilidad con R-02, FL-001/003, ADR-019/020/033, INV-10 y PA-10. Se respetan las aprobaciones locales de T07. Código bajo `internal/identity/`. Comparación con `server/auth/` de Cockpit. N cuenta usuarios, C cuentas con credencial, M monitores con copia y S sesiones. Costes para campos de longitud acotada. Las consultas puntuales usan índices de clave o nombre. Se contabiliza aparte el coste de Argon2 y del segundo factor.

### Alta y preparación de credenciales · Conservar

- `service/provision.go` contiene `CreateFirstAdmin` y `CreateMonitor`. En `service/service.go`, `preparePassword` y `prepareTemporaryPassword` coordinan validación, derivación, cifrado según rol y vencimiento según reloj inyectado. Se adaptan `store.mjs:57–73`, `cli.mjs:12–22` e `identity.mjs:206–221`. La credencial elegida queda definitiva y nunca se devuelve. La generada exige cambio y vence a las 24 horas.
- Se conserva la entrega local provisional antes del alta inicial. El primer administrador solo se confirma con `HasUsers` negativo dentro de la transacción, incluso si existen usuarios de T06 sin credenciales. La exclusión por índice y la auditoría transaccional evitan duplicados y altas parciales. Un intento rechazado puede pagar una derivación y producir una entrega provisional. Una consulta previa tampoco resolvería la carrera.
- El alta de monitor exige `Proof`, nombre de usuario y nombre visible. Revalida al actor antes de insertar. Coste O(log N) más índices de auditoría, una derivación y, para el monitor, reautenticación. Espacio auxiliar acotado por operación. Evidencia en `TestIdentityLifecycle`, `TestCredentialsUpgradeAndRevocation` y `TestAdminChangedDuringMFA`.

### Verificación y cambio · Refactorizar

- `service/password.go` adapta `identity.mjs:130–169`. `VerifyPassword` recibe usuario y secreto, normaliza el identificador, rechaza formatos inválidos y realiza una derivación ficticia para cuentas válidas inexistentes. El legado truncaba el usuario a 64 caracteres. Go rechaza el exceso. No hay garantía de tiempos idénticos para toda entrada inválida.
- Antes, toda coincidencia solicitaba `BEGIN IMMEDIATE`, incluso para una clave definitiva. [SQLite documenta que IMMEDIATE inicia una transacción de escritura](https://www.sqlite.org/lang_transaction.html). Ahora `recheck` consume un lector mínimo y compara la cuenta completa mediante una segunda lectura después de la derivación. Es el punto de verificación. Reutilizar la primera lectura aceptaría cambios concurrentes. Una temporal mantiene comparación, vencimiento y consumo único en transacción. Dos búsquedas O(log N) y memoria adicional constante. La única conexión sigue serializando consultas.
- `Verified` representa solo ese paso. Antes de corregirlo, `TestIdentityLifecycle` detectó material de credencial en la salida de `%d` sobre el campo privado, incluso con el formateador de `Secret`. Se incorporó [fmt.Formatter](https://pkg.go.dev/fmt#Formatter) y se exige salida opaca con cuatro verbos. Esta protección cubre el formateo directo. Se mantiene la prohibición de registrar credenciales.
- `ChangePassword` y `savePassword` conservan prueba opaca, TOTP para admin con clave definitiva, rechazo de reutilización, revalidación, actualización, revocación del destinatario y auditoría atómicas. Se pagan hasta dos derivaciones más las escrituras de sesiones afectadas. La prueba opaca carece de expiración propia y contiene una cuenta privada. No debe almacenarse como sesión. T08 debe volver a validar estado al emitir autoridad. Una caída tras consumir la temporal puede requerir recuperación.
- Pruebas de conflicto determinista durante la verificación en `TestPermanentPasswordRejectsConcurrentChange`, doble consumo en `TestConcurrentTemporary` y clave reutilizada, cambio inicial y prueba obsoleta en `TestIdentityLifecycle`.

### Reautenticación, recuperación y restablecimiento · Conservar

`authorize` y `recheck` en `service/service.go`, puertos en `service/ports.go`, `RevealPassword` y `ResetPassword` en `service/recovery.go`. Adaptan `identity.mjs:224–253`. Un administrador activo con clave definitiva acredita contraseña y TOTP. Sin segundo factor se deniega. Se rechaza el propio usuario como objetivo. La consulta descifra únicamente para monitor. El reset genera una temporal ajena y revoca sesiones. Las dos operaciones retienen el resultado hasta confirmar auditoría y revalidar actor y destino. Dos cuentas implican O(log N) más una o dos derivaciones, TOTP, auditoría y, en el reset, revocación. No se mueve la reautenticación dentro de SQLite para evitar retener el escritor durante la derivación. El factor consumido puede perderse ante un fallo posterior, a considerar en T08. El doble de prueba valida el código y no acredita TOTP real ni antirrepetición. Auditoría de denegaciones y destino ampliado corresponde a T10, pendiente de PA-15. `TestAdminProofAndRotation` y `TestRecoveryRequiresAuditCommit` cubren denegación, ausencia de factor y fallo inyectado de auditoría sin entrega ni cambio persistido.

### Rotación y persistencia · Refactorizar

- `RotatePasswordKeys` recibe prueba de administrador y utiliza la bóveda inyectada. Cockpit en `cli.mjs:38–50` recifraba también TOTP dentro del escritor y borraba sesiones. Go prepara copias fuera del escritor, valida el conjunto completo, cambia las copias de monitor y revoca todas las sesiones junto con el evento. Una bóveda debe proceder de LoadVault con error comprobado. Un puntero de bóveda nulo dentro de una interfaz Go no equivale a la interfaz nil y puede causar un fallo si se inyecta incorrectamente. La composición actual usa nil explícito para bootstrap. La rotación sigue requiriendo coordinación de escritores y custodia de claves históricas.
- Antes se retenían tres listas de cuentas. Ahora se conservan una instantánea y un vector de secretos cifrados por posición. Se consulta la cancelación entre cuentas. `CheckAccountsUnchanged` compara por UUID ordenado durante la segunda lectura, detecta altas, bajas y cambios de cualquier campo y corta en la primera diferencia. Comparar solo cantidad y copia omitiría cambios de rol, actividad o perfil. Recifrar por lotes independientes perdería atomicidad. Se descartan ambas alternativas.
- `repository/credentials.go` implementa `NewCredentials`, `WithinTransaction`, `FindAccountByUsername`, `scanAccount`, `ListAccounts`, `visitAccounts` y las escrituras específicas `CreateAccount`, `UpdatePassword`, `ConsumeTemporaryPassword`, `UpdatePasswordCopy` y `RecordAuditEvent`. `repository/users.go` aporta `CreateUser`. Se mantienen parámetros SQL, contextos, control de filas modificadas y [cierre y comprobación de filas](https://go.dev/doc/database/querying). Una única transacción compone sesiones y eventos sin exponer SQL al servicio. Las lecturas siguen trayendo perfil y hash para preservar la comparación íntegra.
- Trabajo en Go O(C) y memoria O(C), con menos copias. Dos recorridos SQL ordenados con unión indexada, potencial O(N log N), M actualizaciones indexadas y recorrido de S para revocación, más mantenimiento de índices. El escritor sigue ocupado durante validación y confirmación masivas. La escala depende de cuentas y sesiones locales, sin multiplicación por robots. `TestRotationRejectsConcurrentChanges` intercala alta y reset antes de confirmar. `TestRecoveryRequiresAuditCommit` comprueba rollback y lectura posterior con clave previa.

## Verificación experimental

### Comparación reproducible

Go 1.27.5 linux/amd64, AMD Ryzen 5 7535HS. Se extrajo `3bb2dac` a un directorio temporal y se copiaron únicamente los archivos de prueba actuales `domain/password_test.go`, `service/service_test.go` y `service/consistency_test.go` de identidad. Se corrieron los mismos benchmarks por paquete en procesos separados. Tres mediciones por versión en orden base, actual, actual, base, base, actual. Medianas de cada métrica, con 500 ms por benchmark. Se descartó para esta tabla la primera serie exploratoria con carga de otras pruebas.

```sh
go test -run '^$' -bench BenchmarkNormalizePassword -benchmem -benchtime=500ms ./internal/identity/domain
go test -run '^$' -bench BenchmarkCredentialStorage -benchmem -benchtime=500ms ./internal/identity/service
```

|Operación|Tiempo base → actual|B/op base → actual|Asignaciones/op base → actual|
|---|---:|---:|---:|
|Normalizar 43 ASCII|240,5 → 89,69 ns|272 → 0|2 → 0|
|Normalizar 128 caracteres suplementarios|4 568 → 3 621 ns|1 024 → 0|2 → 0|
|Verificar definitiva, solo coordinación y almacenamiento|78,24 → 66,32 µs|4 827 → 3 702|117 → 95|
|Rotar 128 copias|3,65 → 3,52 ms|390 517 → 344 060|6 265 → 6 257|

Las entradas de normalización ya estaban en NFC. Los benchmarks de almacenamiento usan SQLite temporal en disco, un administrador y 128 monitores. Sustituyen la verificación Argon2 y el segundo factor por dobles. La rotación ejecuta AES real con la misma clave activa. El cambio entre claves se ejercita en pruebas funcionales. Las duraciones de rotación se solapan (3,60–3,89 frente a 3,49–3,61 ms). La conclusión más sólida es la reducción de bytes asignados. No se estima el tiempo de login, rendimiento multicliente ni capacidad de producción a partir de estas muestras. No se usó profiling adicional. Los recorridos y asignaciones redundantes se aislaron directamente con las pruebas de almacenamiento y benchmem.

### Regresión y contratos

- La suite inicial pasó con detector de carreras sobre 24 pruebas principales. Se caracterizaron los fallos antes de sustituir las implementaciones. Se agregaron 16 pruebas principales. Las 40 finales pasaron en la ejecución con cobertura y en tres pasadas con orden aleatorio y detector de carreras. Cobertura agregada de sentencias del backend de 85,2 %. Los repositorios se prueban desde los consumidores y SQLite. Las ejecuciones no demuestran ausencia universal de carreras.
- Con Node v24.22.3, la CLI Go compilada creó una base sintética en directorio privado. Se confirmó salida vacía, copia del administrador NULL y compatibilidad con `crypto.mjs:matchesPassword` del checkout indicado. Se pasaron temporal y hash por stdin de un proceso efímero. Aceptó el valor correcto y rechazó una variante. La comprobación no demuestra interoperabilidad de sobres, esquemas, sesiones ni MFA.
- Pasaron compilación, verificación de módulos, vet y formato. govulncheck v1.8.0 informó cero símbolos alcanzables y cuatro avisos en módulos sin paquetes importados afectados. Resultado limitado a la base consultada y al grafo analizado. No se actualizaron dependencias por avisos sin alcance comprobado.

```sh
go build -o /tmp/salus-audit-bin/salus ./cmd/salus
go mod verify
go vet ./...
gofmt -l cmd internal
go test -count=1 -coverpkg=./cmd/...,./internal/... -coverprofile=/tmp/salus-audit-cover.out ./...
go tool cover -func /tmp/salus-audit-cover.out
go test -count=3 -shuffle=on -race -timeout=90s ./...
govulncheck ./...
```

## Decisiones pendientes y límites de aceptación

- PA-01–04 cubiertas localmente. PA-10 parcial para revocación. PA-05/06 y PA-15 pendientes de transporte, etapas, MFA real y auditoría. `Verified` no concede acceso operativo. La composición pública sigue limitada a salud. Q-018/039 bloquean completar recuperación administrativa y segundo factor. No se activa passwordOnly.
- ADR-025 exige coordinación al introducir caché y autoridad en vivo en T14. La serialización SQLite no sustituye el mutex global, las invalidaciones ni los cierres. No se crearon locks por repositorio. Se conserva la derivación fuera del escritor. Los servicios de T07 deberán integrarse con esa coordinación antes de autorizar operaciones.
- Q-051/055 mantienen fuera del esquema común la configuración específica. Q-053 sigue pendiente tras retirar la relación independiente de suspensiones. Sin cambios al DDL, reglas operativas, prioridad, arbitraje ni mecanismos de parada.
- Se mantiene una conexión por base según ADR-004. Una copia o rotación grande puede retrasar solicitudes y provocar 503. No hay evidencia suficiente para solicitar otro motor o pool. La prueba de dos instancias verifica integridad relacional. Quedan para las tareas operativas la carga sostenida, los percentiles, la simulación integrada y los fallos de red.
