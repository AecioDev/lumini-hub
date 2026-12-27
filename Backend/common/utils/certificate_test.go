package utils

import "testing"

func TestSplitICPBrasilSubject(t *testing.T) {
	for commonName, want := range map[string][2]string{
		"EMPRESA LTDA:12345678000195":     {"EMPRESA LTDA", "12345678000195"},
		"EMPRESA LTDA:12345678000199":     {"EMPRESA LTDA", "12345678000199"}, // o dígito verificador não é conferido
		"EMPRESA LTDA:12ABC34501DE35":     {"EMPRESA LTDA", "12ABC34501DE35"},
		"EMPRESA LTDA:12abc34501de35":     {"EMPRESA LTDA", "12ABC34501DE35"},
		"EMPRESA LTDA:12.ABC.345/01DE-35": {"EMPRESA LTDA", "12ABC34501DE35"},
		"MARIA DA SILVA:52998224725":      {"MARIA DA SILVA", "52998224725"},
		"FILIAL: SUL:12345678000195":      {"FILIAL: SUL", "12345678000195"},
		// fora do padrão: nome inteiro e documento vazio
		"EMPRESA LTDA":                {"EMPRESA LTDA", ""},
		"EMPRESA LTDA:":               {"EMPRESA LTDA:", ""},
		"EMPRESA LTDA:123":            {"EMPRESA LTDA:123", ""},
		"EMPRESA LTDA:12ABC34501DEA5": {"EMPRESA LTDA:12ABC34501DEA5", ""},
		"MARIA DA SILVA:5299822472A":  {"MARIA DA SILVA:5299822472A", ""},
		"EMPRESA:HOMOLOGACAO SP":      {"EMPRESA:HOMOLOGACAO SP", ""},
	} {
		name, document := splitICPBrasilSubject(commonName)
		if name != want[0] || document != want[1] {
			t.Errorf("splitICPBrasilSubject(%q) = %q, %q; quer %q, %q", commonName, name, document, want[0], want[1])
		}
	}
}
