package handlers

import (
	"errors"
	"log"
	"net/http"

	"lumini-hub/api.core/internal/repository"
	"lumini-hub/api.core/internal/service"
	"lumini-hub/common/utils"

	"github.com/gin-gonic/gin"
)

// CepHandler gerencia a consulta de CEP
type CepHandler struct {
	cepService *service.CepService
}

// NewCepHandler cria o handler de CEP. viaCepURL é o endereço do serviço consultado (service.ViaCepBaseURL).
func NewCepHandler(uow repository.UnitOfWork, viaCepURL string) *CepHandler {
	return &CepHandler{cepService: service.NewCepService(uow, viaCepURL)}
}

// GetCep consulta um CEP
// @Summary      Consulta CEP
// @Description  Devolve o endereço de um CEP e o ID da cidade, cadastrada sob demanda. Em cidade de CEP único, logradouro e bairro vêm vazios
// @Tags         CEP
// @Produce      json
// @Param        cep  path      string  true  "CEP, com ou sem máscara"
// @Success      200  {object}  utils.Response{data=domain.ApiCep}
// @Failure      400  {object}  utils.Response
// @Failure      401  {object}  utils.Response
// @Failure      404  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Failure      502  {object}  utils.Response
// @Router       /cep/{cep} [get]
// @Security     ApiKeyAuth
func (h *CepHandler) GetCep(c *gin.Context) {
	address, err := h.cepService.Lookup(c.Request.Context(), c.Param("cep"))
	switch {
	case err == nil:
		utils.SuccessResponse(c, http.StatusOK, "CEP encontrado", address, nil)
	case errors.Is(err, service.ErrCepInvalid):
		utils.ErrorResponse(c, http.StatusBadRequest, "CEP inválido", service.ErrCepInvalid.Error())
	case errors.Is(err, service.ErrCepNotFound):
		utils.ErrorResponse(c, http.StatusNotFound, "CEP não encontrado", service.ErrCepNotFound.Error())
	case errors.Is(err, service.ErrCepUnavailable):
		log.Printf("[cep] %v", err) // o motivo técnico fica só no log
		utils.ErrorResponse(c, http.StatusBadGateway, "Consulta de CEP indisponível", service.ErrCepUnavailable.Error())
	default:
		utils.ErrorResponse(c, http.StatusInternalServerError, "Erro ao consultar CEP", err.Error())
	}
}
