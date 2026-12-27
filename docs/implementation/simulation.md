# T04 · Laboratorio local de dos robots

## Procedimiento reproducible

Requiere Linux, Docker con Compose, imagen local salus-robot:humble-dev compatible con Nav2 1.1.20, git, Go y Node 24. Mantener repositorios hermanos del [corte](baseline.md) con ws instalado en Cockpit. Ejecutar desde proyecto_integrador. Reservar el nombre Compose salus-e1-sil. El build necesita acceso al commit público de Nav2. Las simulaciones funcionan sin red externa.

```bash
docker compose -f lab/compose.yaml config -q
./lab/sil build
./lab/sil start a
./lab/sil logs a
./lab/sil ready a
./lab/sil start b
./lab/sil ready b
./lab/sil evidence a
./lab/sil evidence b
./lab/sil frontend
./lab/sil check
./lab/sil stop
```

- Repetir ready hasta recibir state y nav_snapshot correlacionados. Si el contenedor se detuvo, consultar logs. El puerto abierto por sí solo no garantiza mapa local. Se observó MISSING_LOCAL_COSTMAP tras reinicio y luego éxito. Para empezar de cero, `./lab/sil reset a` o `b` recrea únicamente ese servicio y borra su estado de prueba. start también recrea. stop elimina ambos contenedores, conserva imágenes.
- Equivale al perfil genérico de tools/sim.sh --cockpit --headless --generic y tools/sim_operational.sh:61–93. Se evitó el helper porque usa Compose del rover con red host, nombre fijo, montaje escribible y selección de renderer. Se usan sus parámetros de lanzamiento sin rutas privadas ni RViz. Mundo empty.world (salus_empty), use_sim_time por defecto, sin semilla impuesta. No se probó GUI.
- Cada contenedor recibe solo src mediante git archive. Colcon secuencial, symlink-install bajo /ros2_ws, artefactos, mapas, historial SQLite y runtime/sim_operational en capas separadas. Sin bind mounts ni dispositivos del host, sin privilegios, shm privado 512 MiB, loopback interno, ROS_LOCALHOST_ONLY, IGN_IP 127.0.0.1, particiones salus_e1_a/b y dominios DDS 61/62. No se expone 8766. Cada bridge escucha en 0.0.0.0 dentro de su espacio de red.
- Inventario de laboratorio en lab/compose.yaml. Go (check.go) resuelve a y b por servicio y asigna un puerto efímero distinto de loopback por conexión. relay.py transmite bytes por docker compose exec al 8766 interno. No constituye backend híbrido ni API de E1. frontend.mjs usa el codec TypeScript de Cockpit en modo directo sim, sin UI. check.mjs usa su enlace Node real contra ambos bridges. No prueba el registro administrativo de T11/T12, ni el gateway de T18.
- check exige inicialmente B bloqueado. Cambia solo el lease de A, comprueba propietario, consulta B y verifica heartbeat de A, vuelve a bloquear A y reinicia su contenedor. B se consulta por el mismo socket antes y después de recuperar A. Los cierres deliberados de salusLink.close() mediante terminate generan código 1006. No se envían velocidades ni maniobras.

## Incidencias resueltas

1. `docker image ls salus-robot` identificó la base 8f534df7e993. `dpkg-query -W` mostró ros-humble-ros-base 0.10.0, Ignition Gazebo Fortress 6.18.0, Nav2 1.1.20 y tf2 0.25.24. Python websockets 10.4. La imagen local difiere del Dockerfile del SHA. Falta rmw_cyclonedds_cpp. Con Fast DDS (rmw_fastrtps_cpp), ambas compilaciones desde cero finalizaron 14 paquetes en 2 min 20 s cada una.
2. navigation_core_sim.launch.py:16–23 detuvo ambos lanzamientos por falta de libcontroller_server_core.so en /opt/salus/nav2_sim_clock. Se inició y canceló una reconstrucción completa redundante. lab/Dockerfile reutiliza la base y ejecuta sin cambios tools/nav2_sim_clock/build.sh del SHA para construir los dos núcleos de simulación. Imagen local resultante 36c6a5418f35. Ningún parche al rover.
3. Para medir el arranque se reutilizó únicamente el build previo de cada instancia con `docker cp salus-e1-sil-a-1:/ros2_ws/build -` y su equivalente B a archivos tar temporales, restaurados con `tar xf -` en cada contenedor antes de enviar src. En una ejecución limpia start recompila. Tiempos de arranque con caché, desde State.StartedAt hasta el log WebSocket listening y hasta Managed nodes are active de navegación, obtenidos con docker inspect y docker logs -t.

## Evidencia observada

|Medición|A|B|
|---|---|---|
|Inicio UTC 27/12/2026|22:31:20,158|22:31:23,480|
|Colcon con caché|21,5 s|24,2 s|
|Bridge escuchando|27,7 s|37,7 s|
|Nav2 activo|38,8 s|49,1 s|
|CPU docker stats puntual|498,88 %|483,11 %|
|RAM en esa muestra|1,526 GiB|1,713 GiB|
|RTF de /stats, primeras tres muestras|0,9377 / 0,8851 / 0,9385|0,7403 / 0,7603 / 0,7484|
|/clock en segundos simulados|31,446|18,339|
|TF y /navigate_to_pose|mensaje y acción visibles|mensaje y acción visibles|

Renderer por software LIBGL_ALWAYS_SOFTWARE=1, GPU sin asignar ni medir. A notificó pérdida de mensajes al muestrear /clock. RTF variable bajo carga. Estos datos puntuales no permiten fijar umbrales de latencia o capacidad. Q-015/045 siguen abiertas.

|Servicio|Cobertura y límite|
|---|---|
|navigation y simulation directos|SIL real en A y B. get_state, get_nav_snapshot y rechazo unknown_op de get_route_state comprobados con frontend. Transporte Node, lease e independencia comprobados. Preset gestionado pendiente Q-024/048.|
|ROS, Gazebo, rutas, parada, PTZ|SIL. Ambas listas incluyen /route_executor/set_route_mission_ll, /salus_controller/activate_remote_stop y /camara/camera_ptz_state. Descubrimiento, sin validar ejecución física ni misión.|
|rosbridge y dispatch|Sin servicio externo verificado. Pendiente T23.|
|vision, person, mjpeg, camera WHEP, recordings|Sin fuentes multimedia externas en el laboratorio. Pruebas locales de cliente, sin transmisión acreditada. T24 y E2.|
|NVR, weather, reboot|Dobles y pruebas de legado, sin proveedores, secretos ni reinicio físico. T23 y E2.|
