package repository

import (
	"lumini-hub/api.core/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GeographyRepository dá acesso a país, estado e cidade, criados sob demanda na consulta de CEP
type GeographyRepository interface {
	EnsureCountry(country domain.Country) (*domain.Country, error)
	EnsureState(state domain.State) (*domain.State, error)
	EnsureCity(city domain.City) (*domain.City, error)
	FindExistingCityIDs(ids []uint) (map[uint]bool, error)
}

// GormGeographyRepository implementa GeographyRepository usando GORM
type GormGeographyRepository struct {
	db *gorm.DB
}

// NewGeographyRepository cria um novo repository de geografia
func NewGeographyRepository(db *gorm.DB) GeographyRepository {
	return &GormGeographyRepository{db: db}
}

// ensure devolve o registro com aquele código, criando-o se faltar. Duas consultas simultâneas não
// duplicam nem falham: quem perde a corrida não insere nada (ON CONFLICT DO NOTHING, que espera a outra
// transação terminar) e lê o registro criado pela outra.
func ensure[T any](db *gorm.DB, codeColumn clause.Column, code string, record *T) (*T, error) {
	byCode := clause.Eq{Column: codeColumn, Value: code}

	var found []T
	if err := db.Where(byCode).Limit(1).Find(&found).Error; err != nil {
		return nil, err
	}
	if len(found) > 0 {
		return &found[0], nil
	}
	if err := db.Omit(clause.Associations).Clauses(clause.OnConflict{DoNothing: true}).Create(record).Error; err != nil {
		return nil, err
	}
	var saved T
	if err := db.Where(byCode).First(&saved).Error; err != nil {
		return nil, err
	}
	return &saved, nil
}

// EnsureCountry devolve o país com o código Bacen informado, criando-o se ainda não existir
func (r *GormGeographyRepository) EnsureCountry(country domain.Country) (*domain.Country, error) {
	return ensure(r.db, clause.Column{Name: "bacen_code"}, country.BacenCode, &country)
}

// EnsureState devolve o estado com o código IBGE informado, criando-o se ainda não existir
func (r *GormGeographyRepository) EnsureState(state domain.State) (*domain.State, error) {
	return ensure(r.db, clause.Column{Name: "ibge_code"}, state.IBGECode, &state)
}

// EnsureCity devolve a cidade com o código IBGE informado, criando-a se ainda não existir
func (r *GormGeographyRepository) EnsureCity(city domain.City) (*domain.City, error) {
	return ensure(r.db, clause.Column{Name: "ibge_code"}, city.IBGECode, &city)
}

// FindExistingCityIDs diz quais dos IDs informados são de cidades cadastradas
func (r *GormGeographyRepository) FindExistingCityIDs(ids []uint) (map[uint]bool, error) {
	existing := map[uint]bool{}
	if len(ids) == 0 {
		return existing, nil
	}
	var found []uint
	if err := r.db.Model(&domain.City{}).Where("id IN ?", ids).Pluck("id", &found).Error; err != nil {
		return nil, err
	}
	for _, id := range found {
		existing[id] = true
	}
	return existing, nil
}
