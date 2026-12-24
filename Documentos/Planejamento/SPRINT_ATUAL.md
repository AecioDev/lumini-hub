# Sprint 1

- **Situação:** Em andamento
- **Objetivo:** cadastros de clientes e fornecedores completos
- **Início:** 23/12/2026 (aprovada pelo usuário)
- **Data prevista do corte:** sem data, o corte é por escopo
- **Versão:** definida no release (muda o banco)

## Itens

| ID | Item | Backend | Frontend | Teste do usuário |
|---|---|---|---|---|
| VND-001 | Clientes | Concluído | Concluído | Testado em 23/12/2026, no computador. Celular: junto com Fornecedores |
| CFG-040 | Consulta de CEP, cadastro de cidades e `person_type`. Fora da sprint: `Document.StateID`, por isso o ID continua aberto no backlog | CEP: em commit. Cidades: aprovada e em commit. `person_type` do fornecedor: junto com o COM-001 | Aprovado, junto com o VND-001 | CEP e cidades testados em 23/12/2026; falta o `person_type` do fornecedor |
| COM-001 | Fornecedores | Escrita e na fila (`Modulo_3_Compras/plano_fornecedores.md`), depois das cidades | A preparar | Pendente |
| CFG-058 | CNPJ com letras no cadastro de Empresas | A preparar | A preparar | Pendente |
| CFG-061 | Executáveis fixos no `run_services.bat` | Escrito (T1.2 da `TASK_BACKEND.md`), junto com a correção T1.1 da subida dos serviços | Não tem | Pendente |
| CFG-062 | CEP pergunta antes de sobrescrever o endereço | Não tem | A preparar, junto com a tela de Fornecedores | Pendente |

## Critério de corte

Todos os itens acima testados e aprovados pelo usuário. Regras em `.agent/roles/ciclo.md`.
