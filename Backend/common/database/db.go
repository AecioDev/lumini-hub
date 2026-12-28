package database

import (
	"lumini-hub/common/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// InitDB inicializa e retorna a conexão GORM com o banco de dados.
// O nível do log depende de APP_ENV (ver newLogger).
func InitDB(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN()), &gorm.Config{
		Logger: newLogger(cfg.App.Env, nil),
	})
	if err != nil {
		return nil, err
	}
	if err := applyPoolLimits(db, cfg.Database); err != nil {
		return nil, err
	}

	return db, nil
}

// applyPoolLimits limita as conexões do serviço com o Postgres. Os limites são por processo:
// quem, segurando uma transação, pede outra conexão pode travar tudo quando o pool enche.
func applyPoolLimits(db *gorm.DB, cfg config.DatabaseConfig) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	return nil
}
