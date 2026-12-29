package config

import (
	"os"
	"strings"
	"testing"
)

func TestLoad_CookieSecure(t *testing.T) {
	const absent = "(ausente)"
	cases := []struct {
		value               string
		staging, production bool
		wantErr             bool
	}{
		{value: absent, staging: false, production: true},
		{value: "", staging: false, production: true},
		{value: "true", staging: true, production: true},
		{value: "false", staging: false, production: false},
		{value: "sim", wantErr: true},
	}
	for _, tc := range cases {
		for env, want := range map[string]bool{"staging": tc.staging, "production": tc.production} {
			t.Run("APP_ENV="+env+"/COOKIE_SECURE="+tc.value, func(t *testing.T) {
				t.Setenv("APP_ENV", env)
				t.Setenv("COOKIE_SECURE", tc.value) // o Setenv restaura o valor anterior no fim
				if tc.value == absent {
					os.Unsetenv("COOKIE_SECURE")
				}
				cfg, err := Load()
				if tc.wantErr {
					if err == nil || !strings.Contains(err.Error(), "COOKIE_SECURE") {
						t.Fatalf("erro = %v, esperava erro citando COOKIE_SECURE", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if cfg.Security.CookieSecure != want {
					t.Errorf("CookieSecure = %v, esperado %v", cfg.Security.CookieSecure, want)
				}
			})
		}
	}
}
