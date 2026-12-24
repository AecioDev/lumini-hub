package validator

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/common/utils"
)

// NormalizeCityRequest deixa a requisição do jeito que ela é validada, comparada e gravada
func NormalizeCityRequest(req domain.CreateCityRequest) domain.CreateCityRequest {
	req.Name = utils.FormatName(req.Name)
	req.UF = strings.ToUpper(strings.TrimSpace(req.UF))
	req.IBGECode = strings.TrimSpace(req.IBGECode)
	return req
}

// ValidateCity confere os dados de uma cidade nova, já normalizados, sem consultar o banco
func ValidateCity(req domain.CreateCityRequest) error {
	var errors ValidationErrors
	if utf8.RuneCountInString(req.Name) < 3 {
		errors.AddError("name", "o nome da cidade deve ter pelo menos 3 letras")
	}
	if _, ok := domain.FindBrazilianState(req.UF); !ok {
		errors.AddError("uf", "UF inválida")
	} else if req.IBGECode != "" && !domain.IsCityCodeOfUF(req.IBGECode, req.UF) {
		errors.AddError("ibge_code", fmt.Sprintf("código IBGE inválido: informe os 7 números do código de uma cidade de %s", req.UF))
	}
	if errors.HasErrors() {
		return errors
	}
	return nil
}

// ValidateCityCodeOwner recusa o código IBGE que já é de outra cidade. `owner` é a cidade que tem o código
// (nil se nenhuma).
func ValidateCityCodeOwner(req domain.CreateCityRequest, owner *domain.City) error {
	if owner == nil || utils.FoldText(owner.Name) == utils.FoldText(req.Name) {
		return nil
	}
	var errors ValidationErrors
	errors.AddError("ibge_code", fmt.Sprintf("este código IBGE já é da cidade %s/%s", owner.Name, owner.State.UF))
	return errors
}
