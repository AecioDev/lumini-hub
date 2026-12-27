package utils

import "testing"

func TestFormatName(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"MARIA DA SILVA", "Maria da Silva"},
		{"  maria   dos  santos e souza ", "Maria dos Santos e Souza"},
		{"Maria Da Silva", "Maria da Silva"},
		{"ÉRICA", "Érica"},
		{"e\u0301rica", "Érica"}, // acento em caractere separado
		{"ana-maria", "Ana-Maria"},
		{"ANA-MARIA", "Ana-Maria"},
		{"d'ávila", "D'Ávila"},
		{"JOANA D'ÁVILA", "Joana D'Ávila"},
		{"joana d’ávila", "Joana D’Ávila"},
		{"joão paulo ii", "João Paulo II"},
		{"João Paulo Ii", "João Paulo II"},
		{"JOSÉ XV", "José XV"},
		{"ii guerra", "Ii Guerra"}, // só fora da primeira palavra
		{"DA SILVA", "Da Silva"},   // primeira palavra do nome
		{"Ronald McDonald", "Ronald McDonald"},
		{"Olho d'Água", "Olho d'Água"},
		{"d'Água", "d'Água"},
		{"Olho-d'Água do Borges", "Olho-d'Água do Borges"},
		{"mARIA", "Maria"},
		{"j. r. SOUZA", "J. R. Souza"},
		{"J.R. SOUZA", "J.R. Souza"},
		{"j.r. souza", "J.R. Souza"},
		{"SOUZA JR.", "Souza Jr."},
		{"JÓ", "Jó"},
		{"   ", ""},
		{"", ""},
	} {
		got := FormatName(tc.in)
		if got != tc.want {
			t.Errorf("FormatName(%q) = %q, quer %q", tc.in, got, tc.want)
		}
		if again := FormatName(got); again != got {
			t.Errorf("FormatName(%q) aplicado de novo = %q, deveria não mudar", got, again)
		}
	}
}

func TestFormatSurname(t *testing.T) {
	for in, want := range map[string]string{
		"DA  SILVA":  "da Silva",
		"e souza":    "e Souza",
		"ii":         "II",
		"SILVA":      "Silva",
		"McDonald":   "McDonald",
		"D'ÁVILA":    "D'Ávila",
		"SILVA E SÁ": "Silva e Sá",
		"  ":         "",
	} {
		got := FormatSurname(in)
		if got != want || FormatSurname(got) != got {
			t.Errorf("FormatSurname(%q) = %q (de novo: %q), quer %q", in, got, FormatSurname(got), want)
		}
	}
}

func TestFoldText(t *testing.T) {
	for in, want := range map[string]string{
		" SÃO  PAULO ": "sao paulo",
		"sao paulo":    "sao paulo",
		"Conceição":    "conceicao",
		"Olho d'Água":  "olho d'agua",
		"Mogi-Guaçu":   "mogi-guacu",
	} {
		if got := FoldText(in); got != want {
			t.Errorf("FoldText(%q) = %q, quer %q", in, got, want)
		}
	}
}
