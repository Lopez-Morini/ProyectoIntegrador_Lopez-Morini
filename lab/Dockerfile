# Imagen local compatible con Nav2 1.1.20 pero anterior al overlay de simulación.
FROM salus-robot:humble-dev
USER root
COPY tools/nav2_sim_clock/ /tmp/nav2_sim_clock/
RUN bash /tmp/nav2_sim_clock/build.sh /opt/salus/nav2_sim_clock
USER ros
