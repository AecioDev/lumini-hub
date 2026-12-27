#!/bin/bash
# Cópia diária do banco: gera, confere, criptografa, envia, confirma e só então apaga as antigas.
# Uso: ver "ajuda" no fim do arquivo e "Backup e restauração" em deploy/README.md.
#
# A cópia sem criptografia nunca toca o disco: o pg_dump vai por pipe direto para o age.
# O endereço de aviso é segredo: vai ao curl pela entrada padrão, para não aparecer no ps nem no log.
set -uo pipefail
umask 077

readonly LOCAL_DIR=/backups
readonly KEEP=7
readonly NAME_PATTERN='^lumini_[0-9]{4}-[0-9]{2}-[0-9]{2}_[0-9]{6}\.dump\.age$'

BACKUP_TIME=${BACKUP_TIME:-03:00}
BACKUP_AGE_PUBLIC_KEY=${BACKUP_AGE_PUBLIC_KEY:-}
BACKUP_REMOTE=${BACKUP_REMOTE:-}
BACKUP_PING_URL=${BACKUP_PING_URL:-}
export TZ=${TZ:-America/Sao_Paulo}
export PGCONNECT_TIMEOUT=10

log() { printf '%s %s\n' "$(date '+%d/%m/%Y %H:%M:%S')" "$*"; }

valid_time() { [[ $BACKUP_TIME =~ ^([01][0-9]|2[0-3]):[0-5][0-9]$ ]]; }
# Fuso desconhecido não dá erro no sistema: ele vira UTC em silêncio. Por isso a conferência.
valid_zone() { [[ $TZ != /* && $TZ != *..* && -f /usr/share/zoneinfo/$TZ ]]; }
valid_ping_url() { [[ $BACKUP_PING_URL =~ ^https?://[^[:space:]\"\\]+$ ]]; }

# Uma linha por problema; nada na saída quando está tudo configurado. Nunca mostra os valores.
config_problems() {
	valid_time || echo "BACKUP_TIME inválido: use HH:MM, de 00:00 a 23:59."
	valid_zone || echo "BACKUP_TZ inválido: use um fuso como America/Sao_Paulo."

	if [[ -z $BACKUP_AGE_PUBLIC_KEY ]]; then
		echo "BACKUP_AGE_PUBLIC_KEY vazia: falta a chave pública que criptografa as cópias."
	elif [[ $BACKUP_AGE_PUBLIC_KEY == AGE-SECRET-KEY-* ]]; then
		echo "BACKUP_AGE_PUBLIC_KEY contém a chave PRIVADA. Tire-a da VM e use a pública, que começa com age1."
	elif [[ $BACKUP_AGE_PUBLIC_KEY != age1* ]] ||
		! age -r "$BACKUP_AGE_PUBLIC_KEY" </dev/null >/dev/null 2>&1; then
		echo "BACKUP_AGE_PUBLIC_KEY inválida: use a chave pública inteira, que começa com age1."
	fi

	if [[ -z $BACKUP_REMOTE ]]; then
		echo "BACKUP_REMOTE vazio: falta o destino externo, no formato nome:pasta."
	elif [[ ! $BACKUP_REMOTE =~ ^[A-Za-z0-9_][A-Za-z0-9_.-]*: ]]; then
		# Sem "nome:", o rclone gravaria dentro do próprio container, e a cópia não sairia da VM.
		echo "BACKUP_REMOTE inválido: use o formato nome:pasta, com o nome que está no rclone.conf."
	elif [[ ! -e $RCLONE_CONFIG ]]; then
		echo "Falta o arquivo deploy/backup-config/rclone.conf, com a credencial do destino externo."
	elif [[ ! -r $RCLONE_CONFIG ]]; then
		echo "Sem permissão para ler o rclone.conf: na VM, rode sudo chown -R 70:70 deploy/backup-config."
	elif ! rclone listremotes 2>/dev/null | grep -qxF "${BACKUP_REMOTE%%:*}:"; then
		echo "O destino de BACKUP_REMOTE não existe no rclone.conf."
	fi

	if [[ -z $BACKUP_PING_URL ]]; then
		echo "BACKUP_PING_URL vazio: falta o endereço do serviço que avisa quando a cópia falha."
	elif ! valid_ping_url; then
		echo "BACKUP_PING_URL inválido: use o endereço completo, começando com https://."
	fi
}

# send_signal sucesso|falha. Só chama o endereço, sem mandar dado nenhum. Nunca derruba o backup.
send_signal() {
	local url=${BACKUP_PING_URL%/} code
	if ! valid_ping_url; then
		log "AVISO: sinal de $1 não enviado, porque BACKUP_PING_URL está vazio ou inválido."
		return 0
	fi
	[[ $1 == falha ]] && url+=/fail
	printf 'url = "%s"\n' "$url" |
		curl --config - --fail --silent --max-time 15 --retry 2 --output /dev/null 2>/dev/null
	code=${PIPESTATUS[1]}
	if ((code == 0)); then
		log "Sinal de $1 enviado."
	else
		log "AVISO: o serviço de aviso não respondeu (curl, código $code); o sinal de $1 não foi entregue."
	fi
	return 0
}

remote_path() {
	case $BACKUP_REMOTE in
	*: | */) printf '%s%s' "$BACKUP_REMOTE" "$1" ;;
	*) printf '%s/%s' "$BACKUP_REMOTE" "$1" ;;
	esac
}

# Lê nomes de arquivo e devolve os que passam do limite. A cópia nova ($1) nunca entra na lista,
# nem se o relógio da VM tiver voltado; ficam ela e as KEEP-1 mais recentes das outras.
excess_copies() {
	{ grep -E "$NAME_PATTERN" || true; } | { grep -vxF "$1" || true; } | sort -r | tail -n "+$KEEP"
}

local_copies() { find "$LOCAL_DIR" -maxdepth 1 -type f -exec basename {} \;; }

fail() {
	log "ERRO: $*"
	exit 1
}

work=""
part=""
signal_failure=true
on_exit() {
	local code=$?
	trap - EXIT
	[[ -n $work ]] && rm -rf "${work:?}"
	[[ -n $part ]] && rm -f "${part:?}"
	if ((code != 0)) && $signal_failure; then
		log "BACKUP FALHOU."
		send_signal falha
	fi
	exit "$code"
}

run_backup() {
	local problems name final checker checker_code list line
	local -a codes

	trap on_exit EXIT
	trap 'exit 143' TERM INT

	{ exec 9>"$LOCAL_DIR/.lock"; } 2>/dev/null || fail "sem permissão para gravar em $LOCAL_DIR."
	if ! flock -n 9; then
		signal_failure=false # quem está rodando dá o próprio sinal
		fail "já há um backup em andamento; este não foi feito."
	fi

	problems=$(config_problems)
	if [[ -n $problems ]]; then
		while IFS= read -r line; do log "CONFIGURAÇÃO: $line"; done <<<"$problems"
		fail "backup não configurado; nenhuma cópia foi feita."
	fi

	# Resto de uma execução interrompida à força (já criptografado, mas incompleto).
	rm -f "${LOCAL_DIR:?}"/lumini_*.dump.age.part

	name="lumini_$(date +%Y-%m-%d_%H%M%S).dump.age"
	final="$LOCAL_DIR/$name"
	part="$final.part"
	work=$(mktemp -d) || fail "sem espaço ou permissão na pasta temporária."
	mkfifo "$work/check" || fail "não foi possível preparar a conferência da cópia."

	log "Gerando a cópia $name."
	# A conferência lê a cópia inteira (índice e dados), não só o índice.
	(
		pg_restore -f /dev/null 2>"$work/check.log"
		code=$?
		cat >/dev/null
		exit "$code"
	) <"$work/check" &
	checker=$!
	pg_dump --format=custom --no-password --lock-wait-timeout=60000 |
		tee "$work/check" |
		age -r "$BACKUP_AGE_PUBLIC_KEY" >"$part"
	codes=("${PIPESTATUS[@]}")
	wait "$checker"
	checker_code=$?

	((codes[2] == 0)) || fail "não foi possível criptografar ou gravar a cópia (o disco pode estar cheio)."
	((codes[0] == 0)) || fail "o pg_dump não conseguiu copiar o banco."
	if ((codes[1] != 0 || checker_code != 0)); then
		cat "$work/check.log"
		fail "a cópia gerada é inválida."
	fi
	mv "$part" "$final" || fail "não foi possível gravar a cópia."
	log "Cópia conferida e criptografada ($(stat -c %s "$final") bytes)."

	rclone copyto --log-level ERROR "$final" "$(remote_path "$name")" ||
		fail "o envio ao destino externo falhou. A cópia ficou só na VM; nenhuma antiga foi apagada."
	if ! rclone check --log-level ERROR --one-way --include "/$name" "$LOCAL_DIR" "$BACKUP_REMOTE"; then
		rclone deletefile "$(remote_path "$name")" 2>/dev/null
		fail "o destino externo não confirmou a cópia. Ela ficou só na VM; nenhuma antiga foi apagada."
	fi
	log "Cópia enviada e confirmada no destino externo."

	list=$(rclone lsf --log-level ERROR --files-only "$BACKUP_REMOTE") ||
		fail "a cópia nova está salva, mas não foi possível listar o destino para apagar as antigas."
	while IFS= read -r line; do
		[[ -n $line ]] || continue
		rclone deletefile --log-level ERROR "$(remote_path "$line")" ||
			fail "a cópia nova está salva, mas não foi possível apagar uma antiga no destino."
		log "Cópia antiga apagada no destino: $line."
	done < <(excess_copies "$name" <<<"$list")
	while IFS= read -r line; do
		[[ -n $line ]] || continue
		rm -f "${LOCAL_DIR:?}/${line:?}" ||
			fail "a cópia nova está salva, mas não foi possível apagar uma antiga na VM."
		log "Cópia antiga apagada na VM: $line."
	done < <(local_copies | excess_copies "$name")

	log "BACKUP CONCLUÍDO: $name."
	send_signal sucesso
}

list_copies() {
	local problems
	echo "Na VM:"
	local_copies | { grep -E "$NAME_PATTERN" || echo "(nenhuma)"; } | sort -r
	echo "No destino externo:"
	problems=$(config_problems)
	if [[ -n $problems ]]; then
		echo "(não consultado, falta configuração)"
		echo "$problems"
		return 1
	fi
	rclone lsf --log-level ERROR --files-only "$BACKUP_REMOTE" |
		{ grep -E "$NAME_PATTERN" || echo "(nenhuma)"; } | sort -r
}

schedule() {
	local problems line time=$BACKUP_TIME now target tomorrow
	trap 'exit 0' TERM INT

	# Com horário inválido, segue no padrão só para a falha ser avisada todo dia.
	valid_time || time=03:00
	problems=$(config_problems)
	if [[ -n $problems ]]; then
		log "BACKUP DESLIGADO: nenhuma cópia será feita até corrigir o que está abaixo (ver deploy/README.md)."
		while IFS= read -r line; do log "CONFIGURAÇÃO: $line"; done <<<"$problems"
	fi

	while true; do
		now=$(date +%s)
		target=$(date -d "$(date +%F) $time" +%s)
		if ((target <= now)); then
			# Meio-dia de hoje mais 24 h cai sempre em amanhã, mesmo com mudança de horário de verão.
			tomorrow=$(date -d "@$(($(date -d "$(date +%F) 12:00" +%s) + 86400))" +%F)
			target=$(date -d "$tomorrow $time" +%s)
		fi
		log "Próxima execução: $(date -d "@$target" '+%d/%m/%Y %H:%M') ($TZ)."
		# Espera em passos curtos, para acertar o horário mesmo se o relógio for ajustado.
		while now=$(date +%s) && ((now < target)); do
			sleep $((target - now < 30 ? target - now : 30)) &
			wait $!
		done
		"$0" agora &
		wait $!
	done
}

case ${1:-ajuda} in
agendar) schedule ;;
agora) run_backup ;;
listar) list_copies ;;
gerar-chave | testar-restauracao | abrir) exec lumini-restauracao "$@" ;;
*)
	cat <<'AJUDA'
Na VM:
  agendar             fica no ar e faz uma cópia por dia (padrão do container)
  agora               faz uma cópia na hora
  listar              mostra as cópias da VM e do destino externo
No PC, com a pasta de trabalho montada em /dados:
  gerar-chave         cria o par de chaves
  testar-restauracao  restaura uma cópia num Postgres descartável e mostra as contagens
  abrir               descriptografa uma cópia para uma restauração de verdade
AJUDA
	;;
esac
