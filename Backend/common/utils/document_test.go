package utils

import "testing"

func TestNormalizeDocument(t *testing.T) {
	for in, want := range map[string]string{
		"529.982.247-25":     "52998224725",
		"12.abc.345/01de-35": "12ABC34501DE35",
		" 12ABC34501DE35 ":   "12ABC34501DE35",
		"":                   "",
	} {
		if got := NormalizeDocument(in); got != want {
			t.Errorf("NormalizeDocument(%q) = %q, quer %q", in, got, want)
		}
	}
}

func TestIsValidCPF(t *testing.T) {
	for cpf, want := range map[string]bool{
		"52998224725":    true,
		"12345678909":    true,
		"52998224724":    false, // segundo verificador errado
		"52998224735":    false, // primeiro verificador errado
		"11111111111":    false, // sequência repetida
		"5299822472":     false,
		"5299822472A":    false,
		"11222333000181": false,
		"":               false,
	} {
		if got := IsValidCPF(cpf); got != want {
			t.Errorf("IsValidCPF(%q) = %v, quer %v", cpf, got, want)
		}
	}
}

func TestIsValidCNPJ(t *testing.T) {
	for cnpj, want := range map[string]bool{
		"11222333000181": true,
		"12ABC34501DE35": true, // exemplo da Receita Federal
		"12ABC34501DE36": false,
		"12ABC34501DE45": false,
		"12abc34501de35": false, // precisa vir normalizado
		"12ABC34501DEA5": false, // verificador é sempre numérico
		"12ABÇ4501DE35":  false,
		"11222333000182": false,
		"00000000000000": false,
		"52998224725":    false,
		"":               false,
	} {
		if got := IsValidCNPJ(cnpj); got != want {
			t.Errorf("IsValidCNPJ(%q) = %v, quer %v", cnpj, got, want)
		}
	}
}
