package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
	"lumini-hub/common/utils"
)

// ViaCepBaseURL é o endereço do serviço público de consulta de CEP
const ViaCepBaseURL = "https://viacep.com.br"

const viaCepTimeout = 5 * time.Second

// Erros da consulta de CEP
var (
	ErrCepInvalid     = errors.New("CEP inválido: informe os 8 números")
	ErrCepNotFound    = errors.New("CEP não encontrado")
	ErrCepUnavailable = errors.New("a consulta de CEP está indisponível no momento; tente de novo ou preencha o endereço manualmente")
)

// CepService consulta um CEP no ViaCEP e devolve o endereço com a cidade já cadastrada no sistema
type CepService struct {
	uow     repository.UnitOfWork
	baseURL string
	client  *http.Client
}

// NewCepService cria o serviço de CEP. baseURL é o endereço do ViaCEP (ViaCepBaseURL); os testes passam
// um servidor falso.
func NewCepService(uow repository.UnitOfWork, baseURL string) *CepService {
	return &CepService{
		uow:     uow,
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: viaCepTimeout},
	}
}

// viaCepResponse é a parte da resposta do ViaCEP que o sistema usa. Num CEP inexistente o ViaCEP
// responde 200 só com o campo "erro", como texto ("true") ou booleano.
type viaCepResponse struct {
	Erro       any    `json:"erro"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	UF         string `json:"uf"`
	Estado     string `json:"estado"`
	IBGE       string `json:"ibge"`
}

// Lookup consulta o CEP (com ou sem máscara) e cria o que faltar de país, estado e cidade
func (s *CepService) Lookup(ctx context.Context, rawCep string) (*domain.ApiCep, error) {
	cep := utils.RemoveMask(rawCep)
	if len(cep) != 8 || !utils.IsDigits(cep) {
		return nil, ErrCepInvalid
	}

	found, err := s.fetch(ctx, cep)
	if err != nil {
		return nil, err
	}

	var city *domain.City
	err = s.uow.Execute(func(uow repository.UnitOfWork) error {
		geography := uow.Geography()
		country, err := geography.EnsureCountry(domain.Country{Name: "Brasil", BacenCode: "1058", PhoneCode: "55"})
		if err != nil {
			return err
		}
		state, err := geography.EnsureState(domain.State{
			Name:      found.Estado,
			UF:        found.UF,
			IBGECode:  found.IBGE[:2], // os 2 primeiros dígitos do código da cidade são o do estado
			CountryID: country.ID,
		})
		if err != nil {
			return err
		}
		city, err = geography.EnsureCity(domain.City{Name: found.Localidade, IBGECode: found.IBGE, StateID: state.ID})
		return err
	})
	if err != nil {
		return nil, err
	}

	return &domain.ApiCep{
		ZipCode:      cep,
		Street:       found.Logradouro,
		Neighborhood: found.Bairro,
		CityID:       city.ID,
		CityName:     city.Name,
		UF:           found.UF,
	}, nil
}

// fetch chama o ViaCEP. Qualquer falha de rede, status ou formato vira ErrCepUnavailable (com o motivo
// junto, para o log).
func (s *CepService) fetch(ctx context.Context, cep string) (*viaCepResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/ws/"+cep+"/json/", nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCepUnavailable, err)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCepUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrCepUnavailable, resp.StatusCode)
	}

	var body viaCepResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&body); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCepUnavailable, err)
	}
	if body.Erro == true || body.Erro == "true" {
		return nil, ErrCepNotFound
	}
	if len(body.IBGE) != 7 || !utils.IsDigits(body.IBGE) || body.Localidade == "" || len(body.UF) != 2 {
		return nil, fmt.Errorf("%w: resposta sem cidade", ErrCepUnavailable)
	}
	if body.Estado == "" {
		body.Estado = body.UF
	}
	return &body, nil
}
