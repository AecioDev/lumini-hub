package domain

import (
	"testing"

	"lumini-hub/common/dbversion"
	"lumini-hub/common/testutil"
)

// CFG-088: o AutoMigrate e a migração, num banco que ainda tem o UNIQUE comum (precisa de Postgres).
func TestUsuarios_AutoMigrateDeBancoAntigo(t *testing.T) {
	db := testutil.OpenTestDB(t)
	if err := db.AutoMigrate(&Permission{}, &Role{}, &User{}); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`DROP INDEX idx_users_username`, `DROP INDEX idx_users_email`,
		`ALTER TABLE users ADD CONSTRAINT uni_users_username UNIQUE (username)`,
		`ALTER TABLE users ADD CONSTRAINT uni_users_email UNIQUE (email)`,
	} {
		if err := db.Exec(sql).Error; err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := db.AutoMigrate(&Permission{}, &Role{}, &User{}); err != nil {
			t.Fatalf("AutoMigrate %d: %v", i, err)
		}
		if _, err := dbversion.ApplyMigrations(db); err != nil {
			t.Fatalf("migrações %d: %v", i, err)
		}
	}
	var unique int64
	db.Raw(`SELECT count(*) FROM pg_constraint WHERE conrelid = 'users'::regclass AND contype = 'u'`).Scan(&unique)
	if unique != 0 || !db.Migrator().HasIndex(&User{}, "idx_users_username") || !db.Migrator().HasIndex(&User{}, "idx_users_email") {
		t.Errorf("esquema inesperado: %d constraints", unique)
	}
}
