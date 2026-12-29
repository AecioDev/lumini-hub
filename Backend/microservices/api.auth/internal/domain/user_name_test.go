package domain

import "testing"

func TestNomeDoUsuario_NormalizadoNoCadastroENaEdicao(t *testing.T) {
	create := CreateUserRequest{Username: "arthur", Name: "  arthur  DA silva pires "}
	create.Normalize()
	update := UpdateUserRequest{Name: "ARTHUR DA SILVA PIRES"}
	update.Normalize()
	if create.Name != "Arthur da Silva Pires" || update.Name != create.Name || create.Username != "arthur" {
		t.Errorf("normalização inesperada: %q, %q, %q", create.Name, update.Name, create.Username)
	}
	empty := UpdateUserRequest{}
	empty.Normalize()
	if empty.Name != "" {
		t.Errorf("nome ausente continua ausente: %q", empty.Name)
	}
}
