package database

import (
	"testing"

	"lumini-hub/common/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Sem conectar em nenhum banco, só o máximo de abertas é observável pelo database/sql.
func TestApplyPoolLimits(t *testing.T) {
	db, err := gorm.Open(postgres.Open("host=localhost user=x dbname=x sslmode=disable"), &gorm.Config{
		DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := applyPoolLimits(db, config.DatabaseConfig{MaxOpenConns: 7, MaxIdleConns: 2}); err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if got := sqlDB.Stats().MaxOpenConnections; got != 7 {
		t.Errorf("MaxOpenConnections = %d, esperado 7", got)
	}
}
