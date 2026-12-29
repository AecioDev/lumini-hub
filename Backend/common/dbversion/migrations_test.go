package dbversion

import (
	"strings"
	"testing"
	"testing/fstest"

	"lumini-hub/common/testutil"
)

func fakeMigrations(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, sql := range files {
		fsys["migrations/"+name] = &fstest.MapFile{Data: []byte(sql)}
	}
	return fsys
}

func TestMigracoes_AplicaUmaVezEmOrdemERegistra(t *testing.T) {
	db := testutil.OpenTestDB(t)
	fsys := fakeMigrations(map[string]string{
		"0002_segunda.sql":  "INSERT INTO ordem (n) VALUES (2);",
		"0001_primeira.sql": "CREATE TABLE ordem (n int); INSERT INTO ordem (n) VALUES (1);",
	})

	pend, err := pendingMigrations(db, fsys)
	if err != nil || len(pend) != 2 {
		t.Fatalf("pendentes antes = %v, %v; esperado 2", pend, err)
	}
	applied, err := applyMigrations(db, fsys)
	if err != nil || strings.Join(applied, ",") != "0001_primeira.sql,0002_segunda.sql" {
		t.Fatalf("aplicadas = %v, %v", applied, err)
	}
	// reiniciar não repete nada
	applied, err = applyMigrations(db, fsys)
	if err != nil || len(applied) != 0 {
		t.Fatalf("segunda rodada aplicou %v, %v", applied, err)
	}
	var n int64
	db.Raw("SELECT count(*) FROM ordem").Scan(&n)
	if n != 2 {
		t.Errorf("linhas em ordem = %d, esperado 2 (cada migração roda só uma vez)", n)
	}
	if pend, _ := pendingMigrations(db, fsys); len(pend) != 0 {
		t.Errorf("pendentes depois = %v", pend)
	}
}

func TestMigracoes_FalhaDesfazTudoENaoRegistra(t *testing.T) {
	db := testutil.OpenTestDB(t)
	fsys := fakeMigrations(map[string]string{
		"0001_boa.sql":  "CREATE TABLE boa (n int);",
		"0002_ruim.sql": "CREATE TABLE meio (n int); SELECT * FROM tabela_que_nao_existe;",
	})
	applied, err := applyMigrations(db, fsys)
	if err == nil || !strings.Contains(err.Error(), "0002_ruim.sql") {
		t.Fatalf("erro = %v, esperado citar 0002_ruim.sql", err)
	}
	if len(applied) != 1 || applied[0] != "0001_boa.sql" {
		t.Errorf("aplicadas = %v, a primeira deveria ter ficado", applied)
	}
	if db.Migrator().HasTable("meio") {
		t.Error("a migração que falhou deixou a tabela 'meio' para trás: deveria ter sido desfeita")
	}
	if pend, _ := pendingMigrations(db, fsys); len(pend) != 1 || pend[0] != "0002_ruim.sql" {
		t.Errorf("pendentes = %v, esperado só a que falhou", pend)
	}
}

// As migrações de verdade precisam rodar num banco sem as tabelas dos outros serviços (o api.auth
// sobe antes do api.core num banco novo) e num banco antigo, com as constraints a derrubar.
func TestMigracoesEmbutidas_BancoNovoEBancoAntigo(t *testing.T) {
	novo := testutil.OpenTestDB(t)
	if _, err := ApplyMigrations(novo); err != nil {
		t.Fatalf("banco sem as tabelas do api.core: %v", err)
	}

	db := testutil.OpenTestDB(t)
	for _, ddl := range []string{
		`CREATE TABLE customers (id serial, document_number varchar(20), deleted_at timestamptz, CONSTRAINT uni_customers_document_number UNIQUE (document_number))`,
		`CREATE TABLE suppliers (id serial, document_number varchar(20), deleted_at timestamptz, CONSTRAINT uni_suppliers_document_number UNIQUE (document_number))`,
		`CREATE TABLE companies (id serial, cnpj varchar(20), deleted_at timestamptz)`,
		`CREATE TABLE contact (id serial, customer_id bigint, supplier_id bigint, type text NOT NULL, contact text NOT NULL, deleted_at timestamptz, CONSTRAINT uni_contact_contact UNIQUE (contact))`,
		`CREATE TABLE permissions (id serial, permission text, module text, description text, deleted_at timestamptz)`,
		`INSERT INTO permissions (permission, module, description) VALUES ('roles.view', 'Develop', 'Visualizar usuários')`,
	} {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatalf("%s: %v", ddl, err)
		}
	}
	if _, err := ApplyMigrations(db); err != nil {
		t.Fatalf("banco antigo: %v", err)
	}

	// documento de um registro excluído deixa de bloquear o recadastro; entre ativos continua único
	db.Exec(`INSERT INTO customers (document_number, deleted_at) VALUES ('1', now())`)
	if err := db.Exec(`INSERT INTO customers (document_number) VALUES ('1')`).Error; err != nil {
		t.Errorf("recadastro depois da exclusão: %v", err)
	}
	if err := db.Exec(`INSERT INTO customers (document_number) VALUES ('1')`).Error; err == nil {
		t.Error("dois clientes ativos com o mesmo documento deveriam ser recusados")
	}
	db.Exec(`INSERT INTO companies (cnpj) VALUES ('11111111000111')`)
	if err := db.Exec(`INSERT INTO companies (cnpj) VALUES ('11111111000111')`).Error; err == nil {
		t.Error("dois CNPJ ativos iguais deveriam ser recusados")
	}
	var desc string
	db.Raw(`SELECT description FROM permissions WHERE permission = 'roles.view'`).Scan(&desc)
	if desc != "Visualizar perfis" {
		t.Errorf("descrição = %q, esperado o texto corrigido do CFG-041", desc)
	}
}

// VND-001: rodar a 0003 de novo num banco já migrado não dá erro, e as regras novas valem.
func TestMigracao0003_IdempotenteERegrasDeCliente(t *testing.T) {
	db := testutil.OpenTestDB(t)
	for _, ddl := range []string{
		`CREATE TABLE customers (id serial, document_number varchar(20), deleted_at timestamptz)`,
		`CREATE UNIQUE INDEX idx_customers_document_number ON customers (document_number) WHERE deleted_at IS NULL`,
		`CREATE TABLE contact (id serial, customer_id bigint, supplier_id bigint, type text NOT NULL, contact text NOT NULL, deleted_at timestamptz, CONSTRAINT uni_contact_contact UNIQUE (contact))`,
	} {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatalf("%s: %v", ddl, err)
		}
	}
	body, err := embeddedMigrations.ReadFile("migrations/0003_vnd001_clientes_documento_e_celular.sql")
	if err != nil {
		t.Fatal(err)
	}
	for run := 1; run <= 2; run++ {
		if err := db.Exec(string(body)).Error; err != nil {
			t.Fatalf("execução %d: %v", run, err)
		}
	}

	for _, step := range []struct {
		sql string
		ok  bool
	}{
		{`INSERT INTO customers (document_number) VALUES (''), ('')`, true},
		{`INSERT INTO customers (document_number) VALUES ('1')`, true},
		{`INSERT INTO customers (document_number) VALUES ('1')`, false},
		{`INSERT INTO contact (customer_id, type, contact) VALUES (1, 'PHONE', '6733334444'), (2, 'PHONE', '6733334444')`, true},
		{`INSERT INTO contact (customer_id, type, contact) VALUES (1, 'MOBILE', '67999998888')`, true},
		{`INSERT INTO contact (supplier_id, type, contact) VALUES (1, 'MOBILE', '67999998888')`, true},
		{`INSERT INTO contact (customer_id, type, contact) VALUES (2, 'MOBILE', '67999998888')`, false},
		{`UPDATE contact SET deleted_at = now() WHERE customer_id = 1`, true},
		{`INSERT INTO contact (customer_id, type, contact) VALUES (2, 'MOBILE', '67999998888')`, true},
	} {
		if err := db.Exec(step.sql).Error; (err == nil) != step.ok {
			t.Errorf("%s: erro = %v, quer aceito = %v", step.sql, err, step.ok)
		}
	}
}

// CFG-040: a 0004 troca a unicidade do código IBGE sem perder cidades, e rodar de novo não dá erro.
func TestMigracao0004_CidadeSemCodigoIBGE(t *testing.T) {
	db := testutil.OpenTestDB(t)
	for _, ddl := range []string{
		`CREATE TABLE city (id serial, name text NOT NULL, ibge_code text NOT NULL, state_id bigint NOT NULL, deleted_at timestamptz, CONSTRAINT uni_city_ibge_code UNIQUE (ibge_code))`,
		`INSERT INTO city (name, ibge_code, state_id) VALUES ('Campo Grande', '5002704', 1), ('Dourados', '5003702', 1)`,
	} {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatalf("%s: %v", ddl, err)
		}
	}
	body, err := embeddedMigrations.ReadFile("migrations/0004_cfg040_cidade_sem_codigo_ibge.sql")
	if err != nil {
		t.Fatal(err)
	}
	for run := 1; run <= 2; run++ {
		if err := db.Exec(string(body)).Error; err != nil {
			t.Fatalf("execução %d: %v", run, err)
		}
	}
	var n int64
	db.Raw("SELECT count(*) FROM city").Scan(&n)
	if n != 2 {
		t.Errorf("cidades depois da migração = %d, quer 2", n)
	}
	for _, step := range []struct {
		sql string
		ok  bool
	}{
		{`INSERT INTO city (name, ibge_code, state_id) VALUES ('A', '', 1), ('B', '', 1)`, true},
		{`INSERT INTO city (name, ibge_code, state_id) VALUES ('C', '5002704', 1)`, false},
		{`UPDATE city SET deleted_at = now() WHERE ibge_code = '5002704'`, true},
		{`INSERT INTO city (name, ibge_code, state_id) VALUES ('C', '5002704', 1)`, true},
	} {
		if err := db.Exec(step.sql).Error; (err == nil) != step.ok {
			t.Errorf("%s: erro = %v, quer aceito = %v", step.sql, err, step.ok)
		}
	}
}

// COM-001: a 0005 libera vários fornecedores sem documento, e rodar de novo não dá erro.
func TestMigracao0005_FornecedorSemDocumento(t *testing.T) {
	body, err := embeddedMigrations.ReadFile("migrations/0005_com001_fornecedor_sem_documento.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err := testutil.OpenTestDB(t).Exec(string(body)).Error; err != nil {
		t.Fatalf("banco vazio: %v", err)
	}

	db := testutil.OpenTestDB(t)
	for _, ddl := range []string{
		`CREATE TABLE suppliers (id serial, document_number varchar(20), deleted_at timestamptz)`,
		`CREATE UNIQUE INDEX idx_suppliers_document_number ON suppliers (document_number) WHERE deleted_at IS NULL`,
		`INSERT INTO suppliers (document_number) VALUES ('1'), ('')`,
		string(body),
		string(body),
	} {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatalf("%s: %v", ddl, err)
		}
	}
	for _, step := range []struct {
		sql string
		ok  bool
	}{
		{`INSERT INTO suppliers (document_number) VALUES (''), ('')`, true},
		{`INSERT INTO suppliers (document_number) VALUES ('1')`, false},
		{`UPDATE suppliers SET deleted_at = now() WHERE document_number = '1'`, true},
		{`INSERT INTO suppliers (document_number) VALUES ('1')`, true},
	} {
		if err := db.Exec(step.sql).Error; (err == nil) != step.ok {
			t.Errorf("%s: erro = %v, quer aceito = %v", step.sql, err, step.ok)
		}
	}
	var n int64
	db.Raw("SELECT count(*) FROM suppliers").Scan(&n)
	if n != 5 {
		t.Errorf("fornecedores = %d, quer 5 (nenhum perdido na migração)", n)
	}
}

// CFG-088: num banco v6, com usuários já excluídos, a migração troca o UNIQUE comum pelo índice parcial.
func TestMigracoesEmbutidas_UsuariosDeBancoAntigo(t *testing.T) {
	db := testutil.OpenTestDB(t)
	exec := func(sql string) error { return db.Exec(sql).Error }
	for _, sql := range []string{
		`CREATE TABLE users (id serial, username varchar(50), email varchar(100), deleted_at timestamptz,
			CONSTRAINT uni_users_username UNIQUE (username), CONSTRAINT uni_users_email UNIQUE (email))`,
		`INSERT INTO users (username, email, deleted_at) VALUES ('ana', 'ana@x.com', now())`,
	} {
		if err := exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ApplyMigrations(db); err != nil {
		t.Fatalf("aplicar: %v", err)
	}
	if applied, err := ApplyMigrations(db); err != nil || len(applied) != 0 {
		t.Fatalf("subir de novo aplicou %v, %v", applied, err)
	}
	if err := exec(`INSERT INTO users (username, email) VALUES ('ana', 'ana@x.com')`); err != nil {
		t.Errorf("o excluído não deveria ocupar o nome: %v", err)
	}
	if exec(`INSERT INTO users (username, email) VALUES ('ana', 'b@x.com')`) == nil {
		t.Error("dois não excluídos com o mesmo nome")
	}
	if exec(`INSERT INTO users (username, email) VALUES ('bia', 'ana@x.com')`) == nil {
		t.Error("dois não excluídos com o mesmo e-mail")
	}
}
