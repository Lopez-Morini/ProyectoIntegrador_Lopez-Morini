# AGENTS.md — Arquitectura y extensión de la plataforma de gestión robótica

## 1. Propósito

Este documento orienta a los agentes de programación encargados de mantener y extender el backend SALUS, desarrollado en Go como un monolito modular organizado en capas.

Utiliza esta guía para localizar responsabilidades, comprender la dirección de las dependencias y traducir una solicitud del cliente en cambios de código. Las funcionalidades, políticas de negocio, tecnologías de infraestructura y parámetros operativos vigentes deben obtenerse del repositorio y de la solicitud del cliente, no deducirse de esta guía.

## 2. Arquitectura

El backend se organiza en módulos funcionales comunes y módulos verticales de integración por modelo de robot. Cada módulo agrupa los componentes relacionados con una responsabilidad del sistema y separa sus reglas de negocio de los mecanismos utilizados para comunicarse, almacenar información o interactuar con servicios externos.

### 2.1. Responsabilidades de las capas

| Capa o componente | Responsabilidad | Ubicación de los cambios |
|---|---|---|
| Dominio | Representar entidades, tipos, estados y reglas propias del modelo de negocio. | Nuevas entidades, invariantes, transiciones y conceptos del dominio. |
| Servicio o aplicación | Implementar casos de uso, coordinar reglas de negocio, autorización, transacciones y colaboración entre módulos. | Nuevas funcionalidades y cambios de comportamiento. |
| Controlador o transporte | Recibir solicitudes o mensajes, interpretar entradas, invocar casos de uso y transformar resultados en respuestas del protocolo correspondiente. | Endpoints, mensajes, validación estructural y formatos de entrada/salida. |
| Middleware | Aplicar mecanismos transversales de una solicitud antes o después de invocar al controlador. | Autenticación, controles generales de acceso y tratamiento transversal de solicitudes. |
| Repositorio | Implementar el acceso a los datos según los contratos requeridos por la aplicación. | Consultas, persistencia, transformación de registros y operaciones de almacenamiento. |
| Adaptador de infraestructura | Integrar dependencias técnicas y sistemas externos mediante interfaces de la aplicación. | Clientes de red, almacenamiento temporal, proveedores externos y otros mecanismos técnicos. |
| Punto de composición | Construir las implementaciones concretas, inyectarlas en sus consumidores y gestionar su inicialización y cierre. | Registro de módulos, configuración, sustitución de dependencias y ensamblado del programa. |

Estas denominaciones describen responsabilidades lógicas. Localiza los paquetes, archivos y nombres efectivos en el repositorio; no crees una segunda estructura de capas si ya existe una equivalente.

#### Organización de operaciones y funciones

Cada operación CRUD o caso de uso debe contar con funciones o métodos específicos en las capas que requieran intervenir. Sus nombres deben describir explícitamente la operación y la entidad o recurso sobre el que actúan, siguiendo las convenciones del lenguaje.

Por ejemplo: `CreateUser`, `DeleteUser`, `UpdateUser`, `GetUser`, `AssignRobot` o `SuspendRobotAccess`.

- Mantener una correspondencia semántica entre las funciones de las distintas capas que participan en una misma operación.
- Cada función debe cumplir exclusivamente las responsabilidades de su capa.
- Evitar funciones genéricas que agrupen operaciones diferentes mediante parámetros, indicadores o estructuras condicionales que seleccionen el comportamiento.
- Reutilizar funciones auxiliares cuando exista lógica compartida, sin perder la identificación explícita de cada operación.
- No crear funciones, interfaces ni capas innecesarias únicamente para mantener una correspondencia estructural.
- Organizar las operaciones dentro del módulo responsable de la entidad o caso de uso, independientemente del rol autorizado para ejecutarlas.

### 2.2. Dirección de las dependencias

Flujo de ejecución habitual:

```text
Transporte / controlador
        |
        v
Servicio / caso de uso
        |
        +--> Dominio
        |
        +--> Puerto (interfaz) --> Implementación concreta
```

Dirección de las dependencias de código:

```text
Controlador --------> Servicio --------> Dominio
Adaptador ----------> Puerto de aplicación o dominio
Punto de composición -> Servicios, controladores y adaptadores
```

Un servicio expresa las capacidades que necesita mediante interfaces Go. Los repositorios y adaptadores implementan esas capacidades. El punto de composición conecta las implementaciones con sus consumidores.

- Las reglas de negocio pertenecen al dominio o a los servicios, no al controlador ni a un adaptador técnico.
- Los servicios no deben depender de detalles particulares de un motor de persistencia, protocolo o proveedor cuando estos pueden encapsularse detrás de un puerto.
- Los tipos específicos de una dependencia técnica se traducen en el límite correspondiente; no se propagan innecesariamente por el dominio.
- Los módulos colaboran a través de contratos explícitos. Identifica el módulo propietario de cada dato o comportamiento antes de modificarlo desde otro módulo.
- Evita dependencias circulares. Si dos módulos necesitan coordinar una operación, analiza si corresponde un caso de uso de aplicación que componga sus capacidades.

### 2.3. Inyección de dependencias

Utiliza interfaces y constructores para conectar componentes. Define las interfaces cerca de quien consume la capacidad y con los métodos que necesita, en lugar de crear abstracciones genéricas para toda la infraestructura.

Ejemplo ilustrativo de un servicio:

```go
type RobotRepository interface {
    FindByID(ctx context.Context, id string) (Robot, error)
}

type RobotService struct {
    repository RobotRepository
}

func NewRobotService(repository RobotRepository) *RobotService {
    return &RobotService{repository: repository}
}

func (s *RobotService) Get(ctx context.Context, id string) (Robot, error) {
    return s.repository.FindByID(ctx, id)
}
```

El punto de composición crea el repositorio concreto y lo entrega a `NewRobotService`. Otra implementación que satisfaga el mismo contrato puede sustituirlo sin modificar el servicio. Los nombres del ejemplo son ilustrativos; utiliza las entidades, interfaces y convenciones reales del proyecto.

Para operaciones que involucren varios repositorios dentro de una misma transacción, utiliza el mecanismo de coordinación transaccional de la aplicación. No hagas que los casos de uso dependan del objeto de transacción de un proveedor específico.

### 2.4. Módulos comunes y módulos por modelo de robot

El monolito se extiende mediante módulos verticales independientes por modelo o familia de integración. Cada módulo contiene las capas que necesita, desde los controladores hasta sus adaptadores y repositorios. La separación por modelo no reemplaza la arquitectura en capas: es un límite funcional adicional.

| Núcleo común | Módulo por modelo |
|---|---|
| Identidad, acceso, inventario de instancias y capacidades comunes de administración | Recursos, contratos de transporte y operaciones propias |
| Servicios y reglas de negocio realmente compartidos | Dominio, casos de uso, reglas, transiciones y validaciones específicas |
| Infraestructura y coordinación común | Adaptadores de comunicación, esquema de configuración y persistencia propios cuando correspondan |

El núcleo conoce identificadores de modelos e instancias y contratos pequeños, no las implementaciones de los modelos. Un modelo puede utilizar protocolos y recursos diferentes de otros. No crear una interfaz robótica universal, una cadena de condicionales por modelo ni un repositorio que interprete datos internos de todas las integraciones. Extraer una capacidad compartida solamente cuando su comportamiento sea realmente equivalente. Localiza las reglas vigentes en sus módulos; no asumas que una regla de un modelo aplica a otro.

Cada modelo tiene un identificador estable distinto del identificador de una instancia física. Los recursos operativos públicos de una integración se agrupan en el namespace de rutas `/api/robots/{model_id}/{robot_id}/...`. Consulta el contrato real del router antes de extenderlo. El módulo registra sus rutas y controladores en la composición; los recursos y mensajes son específicos del modelo. Los servicios comunes utilizan sus contratos propios. Para otros protocolos, conserva la separación por modelo e instancia sin imponer semántica HTTP al transporte.

Los mecanismos compartidos de autenticación y acceso deben validar el contexto de la instancia y la correspondencia con el modelo solicitado; las reglas de negocio y precondiciones se evalúan en los servicios correspondientes. No dupliques políticas de acceso en cada integración ni confíes en una decisión previa del navegador. Si el transporte mantiene una conexión, considera todo su ciclo de vida y los cambios de autorización. Mantén separado el estado de cada instancia y utiliza los servicios comunes para las invariantes compartidas.

La composición registra las integraciones, sus identificadores, fábricas, dependencias y rutas. Un modelo nuevo requiere añadir código y registrarlo; una instancia nueva de un modelo existente se incorpora mediante el inventario. Las estructuras siguientes son ilustrativas: utiliza los paquetes reales.

```text
internal/
  identity/                # módulos comunes
  fleet/
  authorization/
  robotics/registry/       # contratos y registro de modelos
  robots/
    <model>/
      domain/
      application/
      controllers/
      repositories/
      adapters/
      config/
```

Cada integración posee su definición y validación de configuración. El inventario común trata los parámetros específicos como datos del módulo, no como columnas obligatorias de todos los modelos. Mantén versionado el contrato de configuración y encapsula su decodificación y validación en el componente responsable; adapta las configuraciones anteriores cuando cambie su estructura. Las representaciones y tecnologías de persistencia deben obtenerse de la implementación vigente. Si una integración necesita persistencia adicional, define sus propios contratos de repositorio y migraciones, evitando colisiones y accesos directos a datos privados de otros módulos.

### 2.5. Integración con la interfaz de usuario

Cuando un cambio afecta la interfaz de usuario, distingue las funciones comunes de administración y navegación de las páginas, componentes y clientes operativos específicos del modelo. Resuelve la interfaz operativa según el modelo registrado. Reutiliza componentes comunes cuando sus contratos sean equivalentes. Los formularios de configuración pueden derivarse de los esquemas de cada modelo, pero la validación autoritativa corresponde al backend. Las interfaces operativas complejas se desarrollan según las necesidades de cada integración, no a través de un generador universal de pantallas. No traslades reglas de negocio al frontend.

## 3. Procedimiento para implementar una solicitud del cliente

1. **Comprender la solicitud.** Identifica el comportamiento solicitado, las entradas, salidas, actores y condiciones de aceptación. Distingue una nueva funcionalidad, un cambio de política, un cambio de configuración y una sustitución técnica.
2. **Inspeccionar la implementación actual.** Localiza los módulos afectados, sus controladores, casos de uso, modelos, interfaces, adaptadores, configuración, pruebas y punto de composición. Consulta los contratos vigentes que sean pertinentes.
3. **Determinar el propietario del cambio.** Ubica cada regla en la capa responsable. Identifica consumidores y dependencias afectados; reutiliza los componentes existentes cuando corresponda.
4. **Diseñar el cambio.** Define qué contratos se conservan, cuáles cambian, qué datos se necesitan y qué partes del sistema deben adaptarse. Evalúa los algoritmos existentes conforme a §3.1. Si existen interpretaciones funcionales incompatibles, aclara con el cliente aquellas que impidan determinar el resultado esperado.
5. **Implementar.** Modifica las capas necesarias respetando sus responsabilidades. Conecta nuevas dependencias en el punto de composición. Si cambia un contrato consumido por otros componentes, adapta también sus consumidores.
6. **Verificar.** Actualiza o crea las pruebas correspondientes al comportamiento solicitado. Ejecuta las comprobaciones pertinentes disponibles en el repositorio y revisa efectos sobre funcionalidades relacionadas.
7. **Entregar.** Describe el comportamiento incorporado, los componentes modificados, los pasos de configuración o migración necesarios y los resultados de las pruebas. Indica cualquier comprobación que no se haya podido realizar.

La solicitud del cliente determina qué comportamiento debe cambiar. No interpretes una configuración, política o implementación existente como una decisión inmutable.

### 3.1. Revisión y reimplementación de algoritmos existentes

Al migrar, sustituir o extender software existente, no traduzcas mecánicamente sus algoritmos ni reproduzcas su estructura interna por defecto. El código anterior constituye evidencia de comportamiento y contratos, no una especificación de la implementación interna.

- Examina el propósito, las invariantes, los contratos, la complejidad temporal y espacial cuando sea pertinente, la concurrencia, el consumo de recursos, los escenarios de fallo y las garantías de seguridad de cada algoritmo relevante.
- Evalúa también el código ya migrado: determina si conviene conservarlo, refactorizarlo, rediseñarlo, sustituirlo por una solución consolidada o reimplementarlo desde cero. No conserves una implementación deficiente únicamente por compatibilidad interna ni reescribas una adecuada sin justificación.
- Utiliza estructuras de datos, bibliotecas y mecanismos idiomáticos del lenguaje cuando aporten ventajas concretas. Respeta las responsabilidades de las capas, los contratos y la composición definidos en esta guía; evita abstracciones y optimizaciones prematuras.
- Aplica las mejoras internas justificadas dentro del alcance autorizado. Distingue los cambios de implementación de los cambios en reglas de negocio, contratos externos, arquitectura o garantías de seguridad: estos últimos requieren la aprobación correspondiente.
- Establece pruebas de caracterización antes de cambiar mecanismos críticos; comprueba invariantes, contratos, regresión, concurrencia y fallos después del cambio. Si se alega una mejora de rendimiento, susténtala con mediciones comparables.
- Registra las alternativas consideradas, la decisión, sus fundamentos, las modificaciones y la evidencia de verificación. Señala los bloqueos y las comprobaciones pendientes.

## 4. Añadir una funcionalidad a un módulo existente

- Localiza el caso de uso más cercano y el módulo responsable.
- Extiende el dominio únicamente si aparecen nuevos conceptos o reglas.
- Implementa la lógica en el servicio; incorpora los métodos de repositorio o puertos externos que necesite.
- Implementa o modifica los adaptadores concretos.
- Expón el caso de uso mediante el controlador correspondiente, si requiere una interfaz externa.
- Registra los componentes nuevos en el punto de composición y adapta los consumidores.
- Verifica el caso de uso y las interacciones modificadas.

Ejemplo: para añadir una operación de consulta de robots, examina primero el módulo de flota. Incorpora los criterios de consulta en el caso de uso, define la capacidad de búsqueda necesaria en el repositorio, implementa la consulta en el adaptador de persistencia y expón el resultado mediante el controlador. Los requisitos de acceso se obtienen de la política vigente o del cambio solicitado.

## 5. Añadir un módulo

1. Define su responsabilidad y determina qué entidades, operaciones y datos le pertenecen.
2. Identifica las capacidades de otros módulos que necesita y los contratos por los que se comunicarán.
3. Crea los componentes de dominio y aplicación necesarios, siguiendo la organización de los módulos existentes.
4. Define los puertos para persistencia e integraciones externas y proporciona sus implementaciones.
5. Añade los controladores o mecanismos de entrada requeridos por la funcionalidad.
6. Integra las dependencias, configuración y ciclo de vida del módulo en el punto de composición.
7. Incorpora las pruebas y adapta los contratos de integración afectados.

No es necesario que todos los módulos tengan todas las capas físicamente representadas. Su estructura debe responder a las responsabilidades que realmente necesitan.

### 5.1. Incorporar un nuevo modelo de robot

1. Identifica los casos de uso, recursos, reglas y contratos reales del modelo. Distingue qué capacidades pertenecen al núcleo común y cuáles son particulares.
2. Define un identificador estable de integración y su contrato de configuración. Localiza el registro de modelos, inventario y punto de composición existentes.
3. Crea el módulo con sus capas necesarias: dominio y servicios para reglas propias, controladores para sus recursos, puertos y adaptadores para sus protocolos, repositorios si necesita persistencia.
4. Registra su fábrica, configuración, dependencias y rutas en el punto de composición. Reutiliza autenticación, acceso, auditoría y demás servicios comunes mediante sus interfaces. No dependas de implementaciones de otros modelos.
5. Si necesita persistencia específica, integra las migraciones y repositorios respetando la propiedad de los datos y la coordinación transaccional de la aplicación.
6. Integra su interfaz de usuario y clientes específicos, y reutiliza componentes comunes compatibles.
7. Verifica contratos de transporte, configuración, casos de uso, aislamiento entre modelos e instancias, autorización, ciclo de vida de conexiones y no regresión de módulos existentes.

Para extender un modelo existente, modifica su módulo y sus consumidores. Si el cambio realmente afecta a todos los modelos, evoluciona el contrato común de manera explícita y prueba los módulos afectados. Evita generalizar funcionalidades a partir de un único caso antes de conocer otras integraciones reales.

## 6. Sustituir una dependencia técnica

Este procedimiento es aplicable a motores de persistencia, mecanismos de caché, clientes de comunicación y otros proveedores.

1. Localiza la interfaz consumida, la implementación actual y el lugar donde se construye e inyecta.
2. Examina la semántica del contrato: entradas, resultados, errores y efectos observables. Para persistencia, analiza además transacciones, integridad y comportamiento concurrente.
3. Implementa el nuevo adaptador de modo que satisfaga dicho contrato. Encapsula las diferencias técnicas dentro de la nueva implementación.
4. Adapta el punto de composición y la configuración para utilizar la nueva dependencia. Si ambas implementaciones deben coexistir, resuelve la selección en la composición.
5. Si existe información persistente que deba conservarse, prepara la transformación o migración de datos y verifica su integridad.
6. Ejecuta pruebas de contrato y de integración con la nueva implementación, además de las pruebas de los servicios consumidores.
7. Si el contrato existente no representa una capacidad que exige el nuevo requerimiento, evoluciona la interfaz y adapta sus consumidores de forma explícita.
8. Retira la implementación anterior cuando corresponda y actualiza la documentación de uso de la nueva dependencia.

Ejemplo: al sustituir un motor de base de datos, los cambios deberían concentrarse en repositorios, coordinación transaccional, esquema, migraciones, configuración y composición. El dominio y los casos de uso deberían mantenerse si sus contratos y comportamiento no cambian. Verifica que las diferencias entre motores no alteren inadvertidamente las reglas de negocio.

## 7. Cambiar una política o un parámetro del sistema

Localiza primero dónde se define el valor o la regla y quién lo consume.

- Si cambia un parámetro de funcionamiento, modifica su fuente de configuración y verifica los componentes que lo utilizan.
- Si cambia una regla de negocio, modifica el dominio o servicio responsable y adapta las pruebas de comportamiento.
- Si cambia el contrato externo, modifica el controlador o adaptador y los consumidores correspondientes.
- Si cambia una tecnología, sigue el procedimiento de sustitución de dependencias.

No introduzcas reglas nuevas en middleware, controladores o repositorios solamente porque allí resulte más fácil acceder a los datos de una solicitud.

## 8. Verificación y mantenimiento de esta guía

Selecciona las pruebas según las responsabilidades modificadas: dominio y servicios mediante pruebas unitarias; adaptadores mediante pruebas de integración y contrato; controladores mediante pruebas de sus interfaces; colaboración entre módulos mediante pruebas de casos de uso completos. Utiliza los comandos y herramientas que realmente existan en el repositorio Go.

Actualiza esta guía cuando cambien la organización arquitectónica, las responsabilidades de las capas o el mecanismo de composición. Los valores de configuración, las tecnologías concretas y las políticas funcionales no necesitan reproducirse aquí.

