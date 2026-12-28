package database

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// HideQueryValues devolve uma sessão cujas consultas vão para o log sem os valores dos parâmetros,
// inclusive em development. Para consulta que leva o que o usuário digitou no login. Não vale para
// Scan() em development, que o GORM registra por outro caminho (ver newLogger).
func HideQueryValues(db *gorm.DB) *gorm.DB {
	return db.Session(&gorm.Session{Logger: valuelessLogger{db.Logger}})
}

type valuelessLogger struct{ logger.Interface }

// ParamsFilter é o gancho do GORM para o que vai ao log: sem parâmetros, o SQL sai com $1, $2...
func (valuelessLogger) ParamsFilter(_ context.Context, sql string, _ ...interface{}) (string, []interface{}) {
	return sql, nil
}
