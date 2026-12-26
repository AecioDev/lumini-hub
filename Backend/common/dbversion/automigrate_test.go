package dbversion

import (
	"testing"
	"time"

	"lumini-hub/common/testutil"
)

type coisa struct {
	ID   uint
	Nome string `gorm:"size:20"`
}

// CFG-040 (T1.1): com a trava ocupada por outra conexão, o AutoMigrate espera; depois a solta.
func TestAutoMigrate_EsperaATravaDasMigracoes(t *testing.T) {
	db := testutil.OpenTestDB(t)

	outra := db.Begin() // faz o papel do api.auth no meio de uma migração
	defer outra.Rollback()
	if err := outra.Exec("SELECT pg_advisory_xact_lock(?)", lockKey).Error; err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() { done <- AutoMigrate(db, &coisa{}) }()
	select {
	case err := <-done:
		t.Fatalf("o AutoMigrate não esperou a trava (erro = %v)", err)
	case <-time.After(500 * time.Millisecond):
	}
	if db.Migrator().HasTable(&coisa{}) {
		t.Error("a tabela foi criada antes de a trava ser liberada")
	}

	outra.Rollback()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("depois de liberada a trava: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("o AutoMigrate continuou parado depois de a trava ser liberada")
	}
	if !db.Migrator().HasTable(&coisa{}) {
		t.Error("a tabela não foi criada")
	}
}

// Depois de um AutoMigrate, com sucesso ou com erro, a trava não pode ficar presa na conexão do pool.
func TestAutoMigrate_SoltaATrava(t *testing.T) {
	db := testutil.OpenTestDB(t)
	conferir := func(caso string) {
		t.Helper()
		done := make(chan error, 1)
		// Conexão nova, com o pool ocupado: a trava é reentrante na mesma sessão e esconderia o problema.
		go func() {
			outra := db.Begin()
			defer outra.Rollback()
			segunda := db.Begin()
			defer segunda.Rollback()
			if err := outra.Exec("SELECT pg_advisory_xact_lock(?)", lockKey).Error; err != nil {
				done <- err
				return
			}
			outra.Rollback()
			done <- segunda.Exec("SELECT pg_advisory_xact_lock(?)", lockKey).Error
		}()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("%s: %v", caso, err)
			}
		case <-time.After(20 * time.Second):
			t.Fatalf("%s: a trava ficou presa", caso)
		}
	}

	if err := AutoMigrate(db, &coisa{}); err != nil {
		t.Fatal(err)
	}
	conferir("sucesso")

	// view com o nome da tabela: o GORM tenta criar a tabela e falha
	if err := db.Exec(`CREATE VIEW ruims AS SELECT 1 AS id`).Error; err != nil {
		t.Fatal(err)
	}
	type ruim struct{ ID uint }
	if err := AutoMigrate(db, &ruim{}); err == nil {
		t.Fatal("o AutoMigrate deveria falhar")
	}
	conferir("erro")
}
