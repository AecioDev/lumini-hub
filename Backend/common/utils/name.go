package utils

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Palavras que ficam minúsculas no meio de um nome.
var nameParticles = map[string]bool{"da": true, "de": true, "do": true, "das": true, "dos": true, "e": true}

// Numerais romanos de II a XV, que ficam em maiúsculas no meio de um nome.
var nameNumerals = map[string]bool{
	"ii": true, "iii": true, "iv": true, "v": true, "vi": true, "vii": true, "viii": true, "ix": true,
	"x": true, "xi": true, "xii": true, "xiii": true, "xiv": true, "xv": true,
}

// CollapseSpaces tira os espaços das pontas e deixa um só entre as palavras.
func CollapseSpaces(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// FormatName deixa o nome de uma pessoa ou cidade no formato em que é gravado ("MARIA  DA SILVA" vira
// "Maria da Silva"). Aplicar de novo não muda o resultado. Não use em razão social nem nome fantasia,
// que têm siglas ("JBS"): para eles, CollapseSpaces.
func FormatName(value string) string {
	return formatNameWords(value, true)
}

// FormatSurname formata um sobrenome gravado separado do nome. Ele é a continuação do nome, e não um nome
// novo: a preposição no começo fica minúscula ("DA SILVA" vira "da Silva").
func FormatSurname(value string) string {
	return formatNameWords(value, false)
}

func formatNameWords(value string, startsName bool) string {
	// NFC junta letra e acento num caractere só, para o mesmo nome ser gravado sempre igual.
	words := strings.Fields(norm.NFC.String(value))
	for i, word := range words {
		words[i] = formatNameWord(word, startsName && i == 0)
	}
	return strings.Join(words, " ")
}

func formatNameWord(word string, isFirst bool) string {
	lower := strings.ToLower(word)
	if !isFirst {
		if nameParticles[lower] {
			return lower
		}
		if nameNumerals[lower] {
			return strings.ToUpper(word)
		}
	}
	// Quem digitou "McDonald" ou "d'Água" escolheu as maiúsculas: fica como está.
	afterD := strings.TrimPrefix(strings.TrimPrefix(word, "d'"), "d’")
	if isMixedCase(word) || (afterD != word && isMixedCase(afterD)) {
		return word
	}

	runes := []rune(lower)
	atStart := true
	for i, char := range runes {
		switch {
		case char == '-' || char == '\'' || char == '’' || char == '.': // "J.R." são duas iniciais
			atStart = true
		case atStart && (unicode.IsLetter(char) || unicode.IsDigit(char)):
			runes[i] = unicode.ToUpper(char)
			atStart = false
		}
	}
	return string(runes)
}

// isMixedCase diz se a palavra começa por maiúscula e tem também alguma minúscula.
func isMixedCase(word string) bool {
	for i, char := range word {
		if i == 0 && !unicode.IsUpper(char) {
			return false
		}
		if unicode.IsLower(char) {
			return true
		}
	}
	return false
}

// FoldText deixa um texto pronto para comparar ou buscar: sem acentos, em minúsculas e sem espaços a
// mais. "São Paulo" e " SAO  PAULO " dão o mesmo resultado.
func FoldText(value string) string {
	withoutMarks := strings.Map(func(char rune) rune {
		if unicode.Is(unicode.Mn, char) {
			return -1
		}
		return char
	}, norm.NFD.String(value))
	return CollapseSpaces(strings.ToLower(withoutMarks))
}
