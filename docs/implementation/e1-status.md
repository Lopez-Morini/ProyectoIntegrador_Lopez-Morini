# E1 · Fase A

Rama `feature/e1-fase-a` desde main. Revisar mediante PR antes de integrar. Sin publicación ni despliegue. Todos los archivos documentales viven en docs/implementation. [Corte común y pruebas](baseline.md).

ADR-003 confirmado. E1 abarca identidad, administración, inventario, asignaciones y operación multirobot en Go local. Node permanece como referencia independiente. E2 comienza con integración real, validación física y corte. Luego se centraliza multimedia y se limita VPN a servidor y rovers. Se conservan medios e históricos actuales. Quedan excluidas ampliaciones R-06/07 y sincronización R-11. ADR-031 reserva módulos verticales por modelo e inyección desde composición. Solo SALUS en E1.

ADR-030 confirmado. Usar git archive para el rover y mantener Cockpit de referencia intacto. Ante un cambio necesario en salus_robot, detener la tarea y elevar requisito, evidencia, contrato, archivo, alternativa externa y cambio al responsable antes de intervenir.

|Tarea y dependencia|Estado y entregables|Verificación y pendientes|
|---|---|---|
|T01 alcance, sin dependencia|VERIFIED · este registro, ADR-003/030/031, R-01–14|Contraste de versiones, exclusiones y preguntas con el plan y ADR vigentes. Falta nominación personal de responsables.|
|T02 corte, T01|VERIFIED · baseline.md, R-09, FL-026|Tres SHA locales, pruebas y limitaciones registradas.|
|T03 compatibilidad, T02|VERIFIED · contracts.md, FL-001–029 aplicables|Revisión estática y caracterización parcial en suites del corte. G0 documental. Diferencias abiertas indicadas por familia.|
|T04 SIL, T02/T03|VERIFIED · simulation.md y lab/, ADR-029/030, R-05/09/10, FL-009/014/017/024, Q-017/024|G1 verificado para SIL local con dos bridges y reinicio aislado. Integración de inventario productivo depende de T11/T12.|

## Registro de decisiones del plan §10

Asignación por función propuesta, sin atribuir aprobaciones. Seguridad Autónoma valida reglas de negocio. Responsables de seguridad y operación del rover validan credenciales, acceso, autoridad, parada y continuidad. Equipo técnico presenta pruebas, alternativas y riesgos. Dirección del proyecto coordina pendientes y aceptación SIL. Registrar resolución en DM antes de aplicar decisiones funcionales.

| Q | Pendiente | Bloquea o condiciona |
|---|---|---|
| Q-001 | Enrolamiento/identidad del robot, destinos confiables y SSRF | T11/T12/T18 |
| Q-002 | Revocación lógica y efectiva de acceso, sesiones, asignaciones, mando | T14/T15/T21/T24 |
| Q-003/004 | Sustituidas: no coherencia/indisponibilidad Go–Node | No implementar |
| Q-005/007 | Reinicio/pérdida de enlace durante movimiento o misión | T20/T21/T27, físico E2 |
| Q-006 | Ciclo de vida de enlaces y aislamiento por robot | T17/T18 |
| Q-008 | Cierre de video activo y revocación | T24, nueva arquitectura E2 |
| Q-009/010 | Rutas MediaMTX central y dimensionamiento de red | E2 |
| Q-011 | Prioridad control frente a video y colas | T17/T22/T28, completar E2 |
| Q-012 | Cerrada por exclusión Wi-Fi | No implementar |
| Q-013/014/047 | Importación, rollback, backups y restauración segura | T06/T29/T30, corte E2 |
| Q-015 | Umbrales de latencia y seguridad operacional | T28, validación física E2 |
| Q-016/046 | Auditoría, retención, privacidad y correlación | T10 |
| Q-017/024 | Cobertura simulación, concurrencia, fallos y criterios de aceptación | T03/T04/T27 |
| Q-018 | Creación de admins, límites de rol y equivalencia con R-01 | T07/T09 |
| Q-019/023/026 | Interpretación de video directo, H.264/TURN y WHEP objetivo | E2, compatibilidad actual T24 |
| Q-020 | Windows/VM Linux, Tailscale, firewall y servidor real | E2, preparación T25 |
| Q-021 | Detalles de sesión operativa y reconexión | T19–T21 |
| Q-022/037/048 | Contratos, namespace, consumidores y compatibilidad | T03/T16–T24 |
| Q-025/043 | Actividad legítima, renovación y expiración activa | T08/T14/T21 |
| Q-027 | Resuelta: E1 multirobot local, sin destino único Node | No implementar arquitectura transitoria |
| Q-028 | Registro frontend y estado por instancia | T26 |
| Q-029 | Expiración de solicitudes, devolución, desconexión y avisos | T20 |
| Q-030 | Resuelta regla de exclusividad, transiciones y pruebas pendientes | T21 |
| Q-031 | Coordinación de autoridad y lease del rover | T17/T20/T21 |
| Q-032/033 | Evidencia de detención y capacidades físicas | T20/T21/T27, validar E2 |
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

## Cierre local

Se cotejaron las 44 operaciones de KNOWN_OPERATIONS de W/protocol.py mediante AST con el inventario. Todas figuran en contracts.md. El contraste por nombre complementa la revisión de permisos y consumidores. No implica prueba dinámica de 44 operaciones. Evidencias seleccionadas de [Cockpit](test-results/cockpit.txt), [A](test-results/sil-a.txt) y [B](test-results/sil-b.txt).

La secuencia final `./lab/sil ready a && ./lab/sil ready b && timeout 30 ./lab/sil frontend && ./lab/sil check` terminó con código 0. La primera sonda directa quedó esperando el cierre y se terminó manualmente. Se corrigió el paso del descriptor en Go y se repitió la secuencia. `./lab/sil stop` dejó vacío el proyecto Compose. También pasaron bash -n, node --check, go vet por archivo y docker compose config -q. Los estados Git de las referencias conservaron sus cambios previos. Fases B–D sin iniciar.

## Fase B · T05 y T06

Rama `feature/e1-t05-t06` desde main, base `1b0a7df599cc0641e7a5833ef584ddc2bead79f8`. [Procedimiento, decisiones y resultados](t05-t06.md).

|Tarea|Dependencia|Estado|
|---|---|---|
|T05 composición|T01–03|VERIFIED. Configuración, HTTP local, salud, cierre, puertos y límites de dependencias.|
|T06 almacenamiento|T05 y aprobación parcial del DDL|VERIFIED para las cinco tablas aprobadas y PA-01–04. BLOCKED para campos y políticas pendientes Q-038/039/051/053. Se retiró la relación de suspensiones a pedido del usuario.|

El cierre de fase A anterior es histórico. T07 y siguientes quedan fuera de este incremento.

### T07 · Identidad y credenciales

Misma rama feature/e1-t05-t06, base a278b19. [Alcance, aprobaciones y pruebas](t07.md). VERIFIED para el núcleo de credenciales aprobado, migración 003, alta inicial y pruebas de recuperación con segundo factor simulado. Q-038 resuelta para este alcance local. BLOCKED para reautenticación pública con TOTP real (Q-039) y administración adicional (Q-018). Las decisiones anteriores sobre T06 reflejan su corte previo a esta migración. T08 y posteriores sin iniciar.
