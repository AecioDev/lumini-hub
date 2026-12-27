package domain

import (
	"strings"
	"testing"

	"lumini-hub/common/testutil"

	"github.com/gin-gonic/gin/binding"
)

// A coluna tem tamanho no banco, então a request precisa recusar o excesso antes do banco: todo campo
// com gorm "size:N" que aparece numa request de criar/editar deve ter binding "max=N". Ao criar uma
// entidade nova no api.core, acrescente-a aqui.
func TestRequests_MaxAlinhadoAoTamanhoDaColuna(t *testing.T) {
	testutil.AssertRequestMaxMatchesColumnSize(t, Customer{}, CreateCustomerRequest{}, UpdateCustomerRequest{})
	testutil.AssertRequestMaxMatchesColumnSize(t, Contact{}, ContactRequest{})
	testutil.AssertRequestMaxMatchesColumnSize(t, Address{}, AddressRequest{})
	testutil.AssertRequestMaxMatchesColumnSize(t, City{}, CreateCityRequest{})
	testutil.AssertRequestMaxMatchesColumnSize(t, Supplier{}, CreateSupplierRequest{}, UpdateSupplierRequest{})
	testutil.AssertRequestMaxMatchesColumnSize(t, Company{}, CreateCompanyRequest{}, UpdateCompanyRequest{})
	testutil.AssertRequestMaxMatchesColumnSize(t, CompanyFiscalConfig{}, CreateCompanyFiscalConfigRequest{}, UpdateCompanyFiscalConfigRequest{})
	// Servidor SMTP: as colunas vivem em SMTPSettings, embutida no sistema e na configuração de cada empresa.
	testutil.AssertRequestMaxMatchesColumnSize(t, SMTPSettings{}, SaveSMTPRequest{})
	testutil.AssertRequestMaxMatchesColumnSize(t, SystemSettings{}, SaveSystemEmailRequest{})
}

// Comportamento de verdade: 100 caracteres passam, 101 são recusados (conta caracteres, não bytes).
func TestRequests_ExcessoDeTamanhoEhRecusadoAntesDoBanco(t *testing.T) {
	longText := func(n int) string { return strings.Repeat("ã", n) }

	validCustomer := func() CreateCustomerRequest {
		return CreateCustomerRequest{FirstName: "Ana", PersonType: "F", DocumentNumber: "52998224725", Contacts: []ContactRequest{{Type: ContactTypeEmail, Contact: "a@b.com"}}}
	}
	validSupplier := func() CreateSupplierRequest {
		return CreateSupplierRequest{FirstName: "Ana", PersonType: "F", DocumentNumber: "52998224725", Contacts: []ContactRequest{{Type: ContactTypeEmail, Contact: "a@b.com"}}}
	}

	type fieldCase struct {
		name string
		set  func(text string) (customer any, supplier any)
		max  int
	}
	fields := []fieldCase{
		{"first_name", func(s string) (any, any) {
			c, f := validCustomer(), validSupplier()
			c.FirstName, f.FirstName = s, s
			return c, f
		}, 100},
		{"last_name", func(s string) (any, any) {
			c, f := validCustomer(), validSupplier()
			c.LastName, f.LastName = s, s
			return c, f
		}, 100},
		{"company_name", func(s string) (any, any) {
			c, f := validCustomer(), validSupplier()
			c.CompanyName, f.CompanyName = s, s
			return c, f
		}, 100},
		{"document_number", func(s string) (any, any) {
			c, f := validCustomer(), validSupplier()
			c.DocumentNumber, f.DocumentNumber = s, s
			return c, f
		}, 20},
		{"notes", func(s string) (any, any) {
			c, f := validCustomer(), validSupplier()
			c.Notes, f.Notes = s, s
			return c, f
		}, 255},
	}

	for _, fc := range fields {
		customerOK, supplierOK := fc.set(longText(fc.max))
		for name, req := range map[string]any{"cliente": customerOK, "fornecedor": supplierOK} {
			if err := binding.Validator.ValidateStruct(req); err != nil {
				t.Errorf("%s %s com %d caracteres deveria passar: %v", name, fc.name, fc.max, err)
			}
		}
		customerBad, supplierBad := fc.set(longText(fc.max + 1))
		for name, req := range map[string]any{"cliente": customerBad, "fornecedor": supplierBad} {
			if err := binding.Validator.ValidateStruct(req); err == nil {
				t.Errorf("%s %s com %d caracteres deveria ser recusado", name, fc.name, fc.max+1)
			}
		}
	}
}

// O PUT que desativa um cliente ou fornecedor precisa passar pelo bind: com binding "required" no is_active, o
// validador recusava o false. As listas também são conferidas item a item.
func TestUpdateRequests_Bind(t *testing.T) {
	base := `"first_name":"Ana","person_type":"F"`
	contacts := `"contacts":[{"type":"EMAIL","contact":"a@b.com"}]`
	cases := []struct {
		name string
		body string
		ok   bool
	}{
		{"is_active false", `{` + base + `,"is_active":false,` + contacts + `}`, true},
		{"sem documento", `{` + base + `,"document_number":"",` + contacts + `}`, true},
		{"sem contacts", `{` + base + `,"is_active":true}`, false},
		{"person_type desconhecido", `{"first_name":"Ana","person_type":"X",` + contacts + `}`, false},
		{"sem person_type", `{"first_name":"Ana",` + contacts + `}`, false},
		{"contato longo demais", `{` + base + `,"contacts":[{"type":"EMAIL","contact":"` + strings.Repeat("a", 101) + `"}]}`, false},
		{"rua longa demais", `{` + base + `,` + contacts + `,"addresses":[{"street":"` + strings.Repeat("a", 151) + `"}]}`, false},
	}
	for _, tc := range cases {
		for entity, req := range map[string]any{
			"cliente": &UpdateCustomerRequest{}, "fornecedor": &UpdateSupplierRequest{},
			"cliente novo": &CreateCustomerRequest{}, "fornecedor novo": &CreateSupplierRequest{},
		} {
			if err := binding.JSON.BindBody([]byte(tc.body), req); (err == nil) != tc.ok {
				t.Errorf("%s, %s: erro = %v, quer aceito = %v", entity, tc.name, err, tc.ok)
			}
		}
	}

	// ausente e lista vazia precisam chegar diferentes ao service
	var absent, empty UpdateCustomerRequest
	_ = binding.JSON.BindBody([]byte(`{`+base+`,`+contacts+`}`), &absent)
	_ = binding.JSON.BindBody([]byte(`{`+base+`,`+contacts+`,"addresses":[]}`), &empty)
	if absent.Addresses != nil || empty.Addresses == nil {
		t.Errorf("addresses ausente = %#v (quer nil), vazia = %#v (quer lista vazia)", absent.Addresses, empty.Addresses)
	}
}
