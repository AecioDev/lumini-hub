package service

import (
	"strings"
	"sync"
	"testing"
	"time"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/common/dbversion"
	"lumini-hub/common/testutil"

	"gorm.io/gorm"
)

// newOldCityDB monta o banco como era antes da migração 0004: city com a constraint uni_city_ibge_code.
func newOldCityDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.OpenTestDB(t)
	if err := db.AutoMigrate(&domain.Country{}, &domain.State{}, &domain.City{}); err != nil {
		t.Fatal(err)
	}
	for _, ddl := range []string{
		`DROP INDEX idx_city_ibge_code`,
		`ALTER TABLE city ADD CONSTRAINT uni_city_ibge_code UNIQUE (ibge_code)`,
	} {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatalf("%s: %v", ddl, err)
		}
	}
	return db
}

func migrateCity(db *gorm.DB) error {
	return dbversion.AutoMigrate(db, &domain.Country{}, &domain.State{}, &domain.City{})
}

func applySQL(db *gorm.DB) error {
	_, err := dbversion.ApplyMigrations(db)
	return err
}

func assertCityIndex(t *testing.T, db *gorm.DB) {
	t.Helper()
	var constraints, indexes int64
	db.Raw(`SELECT count(*) FROM pg_constraint WHERE conrelid = 'city'::regclass AND conname = 'uni_city_ibge_code'`).Scan(&constraints)
	db.Raw(`SELECT count(*) FROM pg_indexes WHERE schemaname = current_schema() AND indexname = 'idx_city_ibge_code' AND indexdef LIKE '%WHERE%'`).Scan(&indexes)
	if constraints != 0 || indexes != 1 {
		t.Errorf("constraint antiga = %d (quer 0), índice parcial = %d (quer 1)", constraints, indexes)
	}
}

// T1.1: qualquer que seja o primeiro (AutoMigrate do api.core ou migrações do api.auth), os dois terminam.
func TestSubida_AutoMigrateEMigracoesNasDuasOrdens(t *testing.T) {
	for name, steps := range map[string][]func(*gorm.DB) error{
		"api.core primeiro": {migrateCity, applySQL},
		"api.auth primeiro": {applySQL, migrateCity},
	} {
		t.Run(name, func(t *testing.T) {
			db := newOldCityDB(t)
			for i, step := range steps {
				if err := step(db); err != nil {
					t.Fatalf("passo %d: %v", i+1, err)
				}
			}
			assertCityIndex(t, db)
		})
	}
	t.Run("ao mesmo tempo", func(t *testing.T) {
		db := newOldCityDB(t)
		var wg sync.WaitGroup
		for _, step := range []func(*gorm.DB) error{migrateCity, applySQL} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := step(db); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		assertCityIndex(t, db)
	})
}

// T1.1, a falha vista no teste: a migração 0004 chega depois de o AutoMigrate ler a constraint antiga e antes
// de ele a remover. Com a trava, ela espera o AutoMigrate terminar.
func TestSubida_MigracaoNoMeioDoAutoMigrateEspera(t *testing.T) {
	db := newOldCityDB(t)
	migrations := make(chan error, 1)
	var once sync.Once

	core := db.Session(&gorm.Session{})
	err := core.Callback().Raw().Before("gorm:raw").Register("teste:migracao_no_meio", func(tx *gorm.DB) {
		if !strings.Contains(tx.Statement.SQL.String(), "DROP CONSTRAINT") || !strings.Contains(tx.Statement.SQL.String(), "city") {
			return
		}
		once.Do(func() {
			finished := make(chan struct{})
			go func() {
				migrations <- applySQL(db)
				close(finished)
			}()
			select {
			case <-finished: // sem a trava, a 0004 termina aqui, e o DROP seguinte falha
			case <-time.After(time.Second):
			}
		})
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := migrateCity(core); err != nil {
		t.Fatalf("AutoMigrate do api.core: %v", err)
	}
	select {
	case err := <-migrations:
		if err != nil {
			t.Fatalf("migrações do api.auth: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("as migrações não terminaram (ou o AutoMigrate não removeu a constraint antiga)")
	}
	assertCityIndex(t, db)
}
