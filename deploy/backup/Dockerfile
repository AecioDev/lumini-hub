# Cópia diária do banco (CFG-071). A base é a mesma imagem do serviço postgres, para o pg_dump ser
# sempre da mesma versão principal e para o teste de restauração ter um Postgres próprio, descartável.
# Ao trocar a versão do postgres no docker-compose.prod.yml, troque aqui também.
FROM postgres:15-alpine
RUN apk add --no-cache age ca-certificates curl rclone tzdata \
	&& install -d -o postgres -g postgres -m 700 /backups /config /dados
COPY --chmod=755 lumini-backup.sh /usr/local/bin/lumini-backup
COPY --chmod=755 lumini-restauracao.sh /usr/local/bin/lumini-restauracao
ENV RCLONE_CONFIG=/config/rclone.conf
USER postgres
ENTRYPOINT ["lumini-backup"]
CMD ["agendar"]
