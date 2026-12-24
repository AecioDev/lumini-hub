package handlers

import (
	"net/http"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
	"lumini-hub/api.core/internal/service"
	"lumini-hub/api.core/internal/validator"
	"lumini-hub/common/utils"

	"github.com/gin-gonic/gin"
)

// CityHandler gerencia as requisições relacionadas a cidades
type CityHandler struct {
	cityService *service.CityService
}

// NewCityHandler cria um novo handler de cidades recebendo o Unit of Work
func NewCityHandler(uow repository.UnitOfWork) *CityHandler {
	return &CityHandler{cityService: service.NewCityService(uow)}
}

// PostCityFilter busca cidades
// @Summary      Filtra cidades com paginação (PostFilter)
// @Description  Busca cidades por parte do nome (sem diferenciar acentos nem maiúsculas) e por UF, em ordem de nome
// @Tags         Cidades
// @Accept       json
// @Produce      json
// @Param        filter  body      domain.CityFilterRequest  true  "Filtros e Dados de Paginação"
// @Success      200     {object}  utils.Response{data=domain.ApiCityListPaginated}
// @Failure      400     {object}  utils.Response
// @Failure      401     {object}  utils.Response
// @Failure      500     {object}  utils.Response
// @Router       /cities/filter [post]
// @Security     ApiKeyAuth
func (h *CityHandler) PostCityFilter(c *gin.Context) {
	var req domain.CityFilterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, "Parâmetros de filtro inválidos", err)
		return
	}

	cities, err := h.cityService.GetCitiesByFilter(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Erro ao buscar cidades", err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Cidades encontradas", cities, nil)
}

// CreateCity cadastra uma cidade
// @Summary      Cadastra cidade
// @Description  Cadastra uma cidade com nome, UF e código IBGE opcional. Se ela já existir no estado, devolve a existente com status 200, completando o código IBGE que faltar
// @Tags         Cidades
// @Accept       json
// @Produce      json
// @Param        city  body      domain.CreateCityRequest  true  "Dados da Cidade"
// @Success      200   {object}  utils.Response{data=domain.ApiCity}
// @Success      201   {object}  utils.Response{data=domain.ApiCity}
// @Failure      400   {object}  utils.Response
// @Failure      401   {object}  utils.Response
// @Failure      500   {object}  utils.Response
// @Router       /cities [post]
// @Security     ApiKeyAuth
func (h *CityHandler) CreateCity(c *gin.Context) {
	var req domain.CreateCityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, "Dados inválidos", err)
		return
	}

	city, created, err := h.cityService.CreateCity(req)
	switch {
	case validator.IsValidationError(err):
		utils.ValidationErrorResponse(c, "Dados inválidos", err)
	case err != nil:
		utils.ErrorResponse(c, http.StatusInternalServerError, "Erro ao cadastrar cidade", err.Error())
	case created:
		utils.SuccessResponse(c, http.StatusCreated, "Cidade cadastrada com sucesso", city, nil)
	default:
		utils.SuccessResponse(c, http.StatusOK, "Cidade já cadastrada", city, nil)
	}
}
