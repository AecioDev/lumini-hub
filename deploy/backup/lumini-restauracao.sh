#!/bin/bash
# Parte do backup que usa a chave PRIVADA: roda no PC do usuário, nunca na VM.
# Trabalha só com a pasta montada em /dados e não se conecta a nenhum banco existente.
set -uo pipefail
umask 077

readonly DATA_DIR=/dados
readonly KEY_FILE=$DATA_DIR/lumini-backup-chave-privada.txt

fail() {
	echo "ERRO: $*" >&2
	exit 1
}

generate_key() {
	[[ ! -e $KEY_FILE ]] || fail "já existe uma chave nesta pasta. Ela não foi alterada."
	age-keygen -o "$KEY_FILE" 2>/dev/null || fail "não foi possível gravar a chave. A pasta foi montada em /dados?"
	echo "Chave privada gravada em $(basename "$KEY_FILE"). Guarde-a em local seguro, fora da VM e da conta das cópias."
	echo "Chave pública, para BACKUP_AGE_PUBLIC_KEY no deploy/.env da VM:"
	age-keygen -y "$KEY_FILE"
}

# Define "copy": o arquivo pedido ou, sem nome, a cópia mais recente da pasta.
choose_copy() {
	copy=${1:-}
	if [[ -z $copy ]]; then
		copy=$(find "$DATA_DIR" -maxdepth 1 -type f -name 'lumini_*.dump.age' -exec basename {} \; | sort | tail -n 1)
		[[ -n $copy ]] || fail "nenhuma cópia lumini_*.dump.age na pasta montada em /dados."
	fi
	[[ $copy == *.age && -r $DATA_DIR/$copy ]] || fail "a cópia $copy não está na pasta montada em /dados."
	[[ -r $KEY_FILE ]] || fail "falta $(basename "$KEY_FILE") na pasta montada em /dados."
	echo "Cópia: $copy"
}

test_restore() {
	local -a codes
	choose_copy "${1:-}"
	# Nada do ambiente pode apontar para outro banco.
	unset PGHOST PGHOSTADDR PGPORT PGUSER PGPASSWORD PGDATABASE PGSERVICE PGDATA

	# Postgres deste container, sem rede (só socket local). Some junto com ele.
	dir=$(mktemp -d) || fail "sem espaço na pasta temporária."
	trap 'pg_ctl -D "$dir/data" -m immediate stop >/dev/null 2>&1; rm -rf "${dir:?}"' EXIT
	trap 'exit 143' TERM INT
	if ! initdb -D "$dir/data" -U postgres -E UTF8 --locale=C --auth=trust >"$dir/log" 2>&1 ||
		! pg_ctl -D "$dir/data" -w -l "$dir/log" -o "-c listen_addresses='' -c fsync=off -k $dir" start >/dev/null; then
		cat "$dir/log" >&2
		fail "o Postgres descartável não subiu."
	fi
	export PGHOST=$dir PGUSER=postgres
	createdb restauracao || fail "não foi possível criar o banco descartável."

	age -d -i "$KEY_FILE" "$DATA_DIR/$copy" |
		pg_restore --exit-on-error --no-owner --no-privileges -d restauracao
	codes=("${PIPESTATUS[@]}")
	((codes[0] == 0)) || fail "a cópia não abriu: a chave privada não é a dela, ou o arquivo está danificado."
	((codes[1] == 0)) || fail "a cópia abriu, mas não restaurou."

	export PGDATABASE=restauracao
	echo
	echo "Versão do banco (schema_versions):"
	psql -X -v ON_ERROR_STOP=1 -P footer=off -c 'SELECT db_version AS banco, app_version AS sistema, applied_at AS aplicada_em
		FROM schema_versions ORDER BY id DESC LIMIT 1' ||
		fail "a cópia restaurou, mas não tem a tabela schema_versions."
	echo "Registros por tabela:"
	psql -X -v ON_ERROR_STOP=1 -P footer=off -c "SELECT table_name AS tabela,
		(xpath('/row/n/text()', query_to_xml(format('SELECT count(*) AS n FROM %I.%I', table_schema, table_name), false, true, '')))[1]::text::bigint AS registros
		FROM information_schema.tables
		WHERE table_schema NOT IN ('pg_catalog', 'information_schema') AND table_type = 'BASE TABLE'
		ORDER BY 1" || fail "não foi possível contar os registros."
	echo "RESTAURAÇÃO DE TESTE CONCLUÍDA. O banco descartável foi apagado."
}

open_copy() {
	local out
	choose_copy "${1:-}"
	out=$DATA_DIR/${copy%.age}
	[[ ! -e $out ]] || fail "$(basename "$out") já existe. Apague-o antes."
	if ! age -d -i "$KEY_FILE" "$DATA_DIR/$copy" >"$out"; then
		rm -f "${out:?}"
		fail "a cópia não abriu: a chave privada não é a dela, ou o arquivo está danificado."
	fi
	echo "Gravado $(basename "$out"), SEM criptografia. Apague-o assim que terminar a restauração."
}

case ${1:-} in
gerar-chave) generate_key ;;
testar-restauracao) test_restore "${2:-}" ;;
abrir) open_copy "${2:-}" ;;
*) fail "comando desconhecido." ;;
esac
