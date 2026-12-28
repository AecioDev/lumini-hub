package database

import (
	"bytes"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Mesmo em development (que loga os valores), a sessão do HideQueryValues não os escreve.
func TestHideQueryValues(t *testing.T) {
	var out bytes.Buffer
	db, err := gorm.Open(postgres.Open("host=localhost user=x dbname=x sslmode=disable"), &gorm.Config{
		DisableAutomaticPing: true,
		DryRun:               true,
		Logger:               newLogger("development", &out),
	})
	if err != nil {
		t.Fatal(err)
	}

	var rows []SystemLog
	HideQueryValues(db).Where("LOWER(action) = LOWER(?)", "texto-digitado").Find(&rows)

	if got := out.String(); !strings.Contains(got, "LOWER($1") || strings.Contains(got, "texto-digitado") {
		t.Errorf("o log deveria trazer a consulta sem o valor: %s", got)
	}
}
