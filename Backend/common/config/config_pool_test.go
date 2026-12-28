package config

import (
	"strings"
	"testing"
	"time"
)

var poolVars = []string{"DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS", "DB_CONN_MAX_LIFETIME_MIN", "DB_CONN_MAX_IDLE_MIN"}

// setPoolEnv define as quatro variáveis (em branco = padrão), para o Backend/.env não interferir.
func setPoolEnv(t *testing.T, values map[string]string) {
	t.Helper()
	for _, key := range poolVars {
		t.Setenv(key, values[key])
	}
}

func TestLoad_LimitesDeConexao(t *testing.T) {
	setPoolEnv(t, nil)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	db := cfg.Database
	if db.MaxOpenConns != 20 || db.MaxIdleConns != 5 || db.ConnMaxLifetime != 30*time.Minute || db.ConnMaxIdleTime != 5*time.Minute {
		t.Errorf("padrões errados: %d %d %s %s", db.MaxOpenConns, db.MaxIdleConns, db.ConnMaxLifetime, db.ConnMaxIdleTime)
	}

	setPoolEnv(t, map[string]string{
		"DB_MAX_OPEN_CONNS": "8", "DB_MAX_IDLE_CONNS": "8",
		"DB_CONN_MAX_LIFETIME_MIN": "10", "DB_CONN_MAX_IDLE_MIN": "2",
	})
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	db = cfg.Database
	if db.MaxOpenConns != 8 || db.MaxIdleConns != 8 || db.ConnMaxLifetime != 10*time.Minute || db.ConnMaxIdleTime != 2*time.Minute {
		t.Errorf("valores do ambiente ignorados: %d %d %s %s", db.MaxOpenConns, db.MaxIdleConns, db.ConnMaxLifetime, db.ConnMaxIdleTime)
	}
}

func TestLoad_LimitesDeConexaoInvalidos(t *testing.T) {
	for _, key := range poolVars {
		for _, value := range []string{"0", "-1", "abc", "1.5"} {
			setPoolEnv(t, map[string]string{key: value})
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), key) || !strings.Contains(err.Error(), "maior que zero") {
				t.Errorf("%s=%s: erro = %v", key, value, err)
			}
		}
	}

	// paradas acima das abertas: com a variável definida e com o padrão (5)
	cases := []struct {
		idle      string
		isDefault bool
	}{{"5", false}, {"", true}}
	for _, c := range cases {
		setPoolEnv(t, map[string]string{"DB_MAX_OPEN_CONNS": "4", "DB_MAX_IDLE_CONNS": c.idle})
		_, err := Load()
		if err == nil || !strings.Contains(err.Error(), "defina DB_MAX_IDLE_CONNS com um valor até 4") ||
			strings.Contains(err.Error(), "o padrão") != c.isDefault {
			t.Errorf("DB_MAX_IDLE_CONNS=%q: erro = %v", c.idle, err)
		}
	}
}
