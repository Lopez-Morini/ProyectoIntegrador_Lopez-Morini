dar bola al libro de tesis, es lo mas importante

hacer dioagrama de Gantt, anteproyecto

latencia casi cero

\---

donde estamos:

* sistema preparado para 1 rover, 1 monitorista y 1 admin  
* BD en SQLite (en el rover)  
* sistema conectado directamente con robot  
* <!-- gdoc_comment_begin: c1 -->utiliza tailscale para conectar usuarios (VPN)<!-- gdoc_comment_end: c1 -->

a donde vamos:

* soportar multiples monitores, robots, admins (con diferentes permisos). cada empresa solicita cuentas de monitores al admin  
* SA controla todas las cuentas (no se crearan por Google individualmente, las crea  
* no depender de una VPN (solo entre sistema o robot; los usuarios comunes no se deben conectar a la VPN)  
* conexión a tiempo real sin latencia  
* no existe gestion multiempresa. roles solamente son monitor y admin. admin crea monitories, y las empresas clientes solicitan usuarios monitores al admin/los admins. (admin es/son cuentas de la empresa que nos solicita crear este software)

bases de datos:

* registro de las rutas  
* registro de logs (dentro del robot; se visualiza en cockpit; se deben descargar a demanda)

cada monitorista:

* puede gestionar multiples robots

<!-- gdoc_comment_begin: c2 -->servidor con Windows:

* hosteando cockpit  
* Windows y docker<!-- gdoc_comment_end: c2 -->

admin:

* cada monitor revisa el estado de cada robot que tiene asignado  
* control manual (1 rover a la vez), manejo automatico y monitoreo (todos los que tenga asignados al mismo tiempo; pantalla aparte para elegir rovers asignados)

cuando llegue a un punto WIFI: subir todas las grabaciones

revisar cuestiones de latencia dada la nueva arquitectura

gestión de un rover para multiples usuarios:

* un usuario debe solicitar acceso al rover para poder manejarlo a otro usuario  
* admin puede revocar acceso (manda pantalla de aviso al monitor)

video directo a la interfaz

---
gdoc_comments:
  c1:
    status: RESOLVED
    token: AX5pRSmjqA7AOX3_zHyt-IcBZvQEs5skGov4qvFW2-uDfdltWP32kNw_r6Y_K0O2uEobqnJU5zHWnSsB05HrLVZ_nBqpawIizzQKHCZt9G1bkLciw7cEpSJziqNNgpiiybRJDjwQjeEuOzixOmKL4MHdhDhnKCQl8qYGd8xW4nNXjvHOg2bMJuxxCLjKk1zoTPgb93i2EffyFUvQgSnqFk_cqVXvNT5fz8Alw3KnXPjKYMGJwXHBkKz5_qUXOIsqY0S2-YhD__z4-4GnYqbTGvO9jgykkk0IuN6b7p44KNertsoZBEe3TZAZlQ73DXccCu0VFghTfYDd6rtXaVW7bMRqPT3BGmSypgvLQLCwoTynVHx8M_ILMbnmR0VHU8XDd4APpYKPXlSkF_jqQOnc_L7PmswgS2K3DK0f20Ca96-pkG3i255iS-3l2Dz4-foKMA
    head:
      author: franco Lopez
      time: '2026-12-26T16:00:56.561Z'
      body: solamente para los administradores verdad?
      quote: utiliza tailscale para conectar usuarios (VPN)
    replies:
    - author: franco Lopez
      time: '2026-12-26T16:01:18.744Z'
      action: RESOLVE
  c2:
    status: ACTIVE
    token: AX5pRSlhjepQcvAFpOsM9zriQ7nAaMkd6Su6EsrZ1s0Pct2J6TxFPrKz2teQBF4BhtnSAQDmDWY9LuuB2x6cH_hnhD37bOMnkeUkp2G8qCObe71BVZRWkQSu3VGGhhCtnP2NSJiGXZTXAn05nsQVge8tVVmVbpjvPXV98oBOAIRmm5Y1xy84VA0tl4JnJ0sRqjx8Vl9GBjgKpxcNI3hUYPm8mNRYkhKvn094556Fgu6UPdTq55GaHssY5QELgfN0lhk59dAth4GVTvWJ-icJppi9w0Nxv_3o-suZp0pcPR9QjzQjdbLi5RnYHYXW
    head:
      author: franco Lopez
      time: '2026-12-26T16:16:11.701Z'
      body: creo que tiene linux
      quote: |-
        servidor con Windows:
        hosteando cockpit
        Windows y docker
---
