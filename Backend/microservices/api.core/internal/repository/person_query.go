package repository

import (
	"strings"

	"lumini-hub/common/utils"

	"gorm.io/gorm"
)

// preloadPersonLists carrega contatos e endereços de um cliente ou fornecedor sempre na ordem de cadastro (sem ORDER BY, o
// Postgres muda a ordem a cada UPDATE).
func preloadPersonLists(db *gorm.DB) *gorm.DB {
	byID := func(db *gorm.DB) *gorm.DB { return db.Order("id") }
	return db.Preload("Addresses", byID).Preload("Addresses.City.State").Preload("Contacts", byID)
}

// likeEscaper faz %, _ e \ do texto digitado valerem como caracteres comuns no ILIKE.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// personSearchCondition monta a busca livre de clientes e de fornecedores: o texto pode estar no nome completo, na razão social, no
// documento ou num contato. O SQL é sempre fixo; o texto digitado só entra como parâmetro. Termo vazio
// não filtra nada. contactOwner é a condição, fixa no código, que liga a tabela contact ao cadastro buscado.
func personSearchCondition(search, contactOwner string) (string, []any) {
	term := strings.TrimSpace(search)
	if term == "" {
		return "", nil
	}
	like := func(value string) string { return "%" + likeEscaper.Replace(value) + "%" }

	conditions := []string{
		"concat_ws(' ', first_name, last_name) ILIKE ?",
		"company_name ILIKE ?",
	}
	args := []any{like(term), like(term)}

	document := utils.NormalizeDocument(term)
	if document != "" {
		conditions = append(conditions, "document_number LIKE ?")
		args = append(args, like(document))
	}

	contact := "contact.contact ILIKE ?"
	args = append(args, like(term))
	// Telefone: compara só os dígitos. Um termo com letras ("Loja 1") não é telefone, e comparar só o
	// "1" dele traria quase todos os registros.
	if digits := utils.RemoveMask(term); utils.IsDigits(digits) {
		contact = "(" + contact + " OR (contact.type IN ('PHONE', 'MOBILE') AND contact.contact LIKE ?))"
		args = append(args, like(digits))
	}
	// EXISTS (e não JOIN) para não repetir o registro que tem vários contatos.
	conditions = append(conditions, "EXISTS (SELECT 1 FROM contact WHERE "+contactOwner+" AND contact.deleted_at IS NULL AND "+contact+")")

	return "(" + strings.Join(conditions, " OR ") + ")", args
}
