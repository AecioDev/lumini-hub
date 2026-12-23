package repository

import (
	"gorm.io/gorm"
)

// UnitOfWork gerencia a persistência atômica e transações no microsserviço Core
type UnitOfWork interface {
	Customers() CustomerRepository
	Contacts() ContactRepository
	Addresses() AddressRepository
	Geography() GeographyRepository
	Suppliers() SupplierRepository
	Companies() CompanyRepository
	CompanyFiscalConfigs() CompanyFiscalConfigRepository
	CompanyEmailConfigs() CompanyEmailConfigRepository
	SystemSettings() SystemSettingsRepository
	Execute(fn func(uow UnitOfWork) error) error
	GetDB() *gorm.DB
}

// GormUnitOfWork implementa a interface UnitOfWork usando o GORM
type GormUnitOfWork struct {
	db *gorm.DB
}

// NewUnitOfWork cria uma nova instância de Unit of Work
func NewUnitOfWork(db *gorm.DB) UnitOfWork {
	return &GormUnitOfWork{db: db}
}

// Customers fornece acesso ao repositório de clientes sob o escopo atual (banco ou transação ativa)
func (u *GormUnitOfWork) Customers() CustomerRepository {
	return NewCustomerRepository(u.db)
}

// Contacts fornece acesso ao repositório de contatos sob o escopo atual (banco ou transação ativa)
func (u *GormUnitOfWork) Contacts() ContactRepository {
	return NewContactRepository(u.db)
}

// Addresses fornece acesso ao repositório de endereços sob o escopo atual (banco ou transação ativa)
func (u *GormUnitOfWork) Addresses() AddressRepository {
	return NewAddressRepository(u.db)
}

// Geography fornece acesso a país, estado e cidade sob o escopo atual (banco ou transação ativa)
func (u *GormUnitOfWork) Geography() GeographyRepository {
	return NewGeographyRepository(u.db)
}

// Suppliers fornece acesso ao repositório de fornecedores sob o escopo atual (banco ou transação ativa)
func (u *GormUnitOfWork) Suppliers() SupplierRepository {
	return NewSupplierRepository(u.db)
}

// Companies fornece acesso ao repositório de empresas sob o escopo atual (banco ou transação ativa)
func (u *GormUnitOfWork) Companies() CompanyRepository {
	return NewCompanyRepository(u.db)
}

// CompanyFiscalConfigs fornece acesso ao repositório de configuração fiscal de empresas sob o escopo atual (banco ou transação ativa)
func (u *GormUnitOfWork) CompanyFiscalConfigs() CompanyFiscalConfigRepository {
	return NewCompanyFiscalConfigRepository(u.db)
}

// CompanyEmailConfigs fornece acesso ao repositório de configuração de e-mail de empresas sob o escopo atual (banco ou transação ativa)
func (u *GormUnitOfWork) CompanyEmailConfigs() CompanyEmailConfigRepository {
	return NewCompanyEmailConfigRepository(u.db)
}

// SystemSettings fornece acesso aos parâmetros globais do sistema sob o escopo atual (banco ou transação ativa)
func (u *GormUnitOfWork) SystemSettings() SystemSettingsRepository {
	return NewSystemSettingsRepository(u.db)
}

// GetDB expõe a conexão ativa com o banco de dados GORM
func (u *GormUnitOfWork) GetDB() *gorm.DB {
	return u.db
}

// Execute encapsula a execução de operações em bloco sob uma transação física no banco.
// Realiza Rollback se a função retornar erro e Commit caso ocorra sucesso.
func (u *GormUnitOfWork) Execute(fn func(uow UnitOfWork) error) error {
	return u.db.Transaction(func(tx *gorm.DB) error {
		txUow := &GormUnitOfWork{db: tx}
		return fn(txUow)
	})
}
