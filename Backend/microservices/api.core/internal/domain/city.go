package domain

import (
	"lumini-hub/common/utils"
)

// BrazilianState é um estado da lista fixa do país: sigla, nome e código IBGE
type BrazilianState struct {
	UF       string
	Name     string
	IBGECode string
}

// brazilianStates são as 27 unidades da federação, com os códigos do IBGE.
var brazilianStates = []BrazilianState{
	{"RO", "Rondônia", "11"},
	{"AC", "Acre", "12"},
	{"AM", "Amazonas", "13"},
	{"RR", "Roraima", "14"},
	{"PA", "Pará", "15"},
	{"AP", "Amapá", "16"},
	{"TO", "Tocantins", "17"},
	{"MA", "Maranhão", "21"},
	{"PI", "Piauí", "22"},
	{"CE", "Ceará", "23"},
	{"RN", "Rio Grande do Norte", "24"},
	{"PB", "Paraíba", "25"},
	{"PE", "Pernambuco", "26"},
	{"AL", "Alagoas", "27"},
	{"SE", "Sergipe", "28"},
	{"BA", "Bahia", "29"},
	{"MG", "Minas Gerais", "31"},
	{"ES", "Espírito Santo", "32"},
	{"RJ", "Rio de Janeiro", "33"},
	{"SP", "São Paulo", "35"},
	{"PR", "Paraná", "41"},
	{"SC", "Santa Catarina", "42"},
	{"RS", "Rio Grande do Sul", "43"},
	{"MS", "Mato Grosso do Sul", "50"},
	{"MT", "Mato Grosso", "51"},
	{"GO", "Goiás", "52"},
	{"DF", "Distrito Federal", "53"},
}

// FindBrazilianState busca um estado pela sigla, em maiúsculas
func FindBrazilianState(uf string) (BrazilianState, bool) {
	for _, state := range brazilianStates {
		if state.UF == uf {
			return state, true
		}
	}
	return BrazilianState{}, false
}

// IsCityCodeOfUF diz se o texto é um código IBGE de cidade daquele estado: 7 números, com os 2 primeiros
// iguais ao código do estado
func IsCityCodeOfUF(code, uf string) bool {
	state, ok := FindBrazilianState(uf)
	return ok && len(code) == 7 && utils.IsDigits(code) && code[:2] == state.IBGECode
}

// CreateCityRequest representa os dados para cadastrar uma cidade à mão
type CreateCityRequest struct {
	Name     string `json:"name" binding:"required,min=3,max=100"`
	UF       string `json:"uf" binding:"required"`
	IBGECode string `json:"ibge_code" binding:"omitempty,max=7"` // opcional: a consulta de CEP completa depois
}

// CityFilterRequest define os parâmetros da busca paginada de cidades
type CityFilterRequest struct {
	Search   string `json:"search"` // parte do nome, sem diferenciar acentos nem maiúsculas
	UF       string `json:"uf"`
	PageNo   *int   `json:"page_no"`
	PageSize *int   `json:"page_size"`
}

// ApiCityListPaginated representa uma lista paginada de cidades
type ApiCityListPaginated struct {
	City       []ApiCity           `json:"data"`
	Pagination utils.ApiPagination `json:"pagination"`
}
