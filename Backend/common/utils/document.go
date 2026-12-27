package utils

import "strings"

// NormalizeDocument deixa um CPF ou CNPJ do jeito que ele é gravado e comparado: sem pontuação e com
// letras maiúsculas (o CNPJ alfanumérico tem letras). Não valida: ver IsValidCPF e IsValidCNPJ.
func NormalizeDocument(value string) string {
	return strings.ToUpper(RemoveMask(strings.TrimSpace(value)))
}

// IsDigits diz se o texto tem só dígitos (0 a 9). O texto vazio devolve false.
func IsDigits(value string) bool {
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return value != ""
}

// IsValidCPF confere um CPF já normalizado: 11 dígitos, não todos iguais, com os verificadores certos.
func IsValidCPF(cpf string) bool {
	if len(cpf) != 11 || !IsDigits(cpf) || allSameChar(cpf) {
		return false
	}
	// pesos: 10 a 2 no primeiro verificador, 11 a 2 no segundo
	return checkDigit(cpf[:9], 11) == cpf[9] && checkDigit(cpf[:10], 11) == cpf[10]
}

// IsValidCNPJ confere um CNPJ já normalizado, no formato numérico ou no alfanumérico: 12 letras ou
// números e 2 dígitos verificadores numéricos. O cálculo é o mesmo nos dois formatos (Receita Federal).
func IsValidCNPJ(cnpj string) bool {
	if !hasCNPJFormat(cnpj) || allSameChar(cnpj) {
		return false
	}
	// pesos: 2 a 9 da direita para a esquerda, recomeçando em 2
	return checkDigit(cnpj[:12], 9) == cnpj[12] && checkDigit(cnpj[:13], 9) == cnpj[13]
}

// hasCNPJFormat confere só o formato de um CNPJ já normalizado (12 letras ou números e 2 dígitos), sem
// calcular os dígitos verificadores.
func hasCNPJFormat(value string) bool {
	if len(value) != 14 || !IsDigits(value[12:]) {
		return false
	}
	for _, char := range value[:12] {
		if (char < '0' || char > '9') && (char < 'A' || char > 'Z') {
			return false
		}
	}
	return true
}

// checkDigit calcula o dígito verificador pelo módulo 11, com pesos a partir de 2, da direita para a
// esquerda, voltando a 2 depois de maxWeight. Cada caractere vale o seu código ASCII menos 48: '0' a
// '9' valem 0 a 9 e 'A' vale 17.
func checkDigit(base string, maxWeight int) byte {
	sum, weight := 0, 2
	for i := len(base) - 1; i >= 0; i-- {
		sum += int(base[i]-'0') * weight
		if weight++; weight > maxWeight {
			weight = 2
		}
	}
	rest := sum % 11
	if rest < 2 {
		return '0'
	}
	return byte('0' + 11 - rest)
}

func allSameChar(value string) bool {
	return value != "" && strings.Count(value, value[:1]) == len(value)
}
