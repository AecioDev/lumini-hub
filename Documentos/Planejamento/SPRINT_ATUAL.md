# Sprint 1

- **Situação:** Publicada na versão 2026.6.7.0
- **Objetivo:** cadastros de clientes e fornecedores completos
- **Início:** 23/12/2026 (aprovada pelo usuário)
- **Data prevista do corte:** sem data, o corte é por escopo. Fechada em 27/12/2026, com todos os itens testados pelo usuário
- **Versão:** `2026.6.7.0` (versão do banco 6)

## Itens

| ID | Item | Backend | Frontend | Teste do usuário |
|---|---|---|---|---|
| VND-001 | Clientes | Concluído | Concluído | Testado em 23/12/2026, no computador, e em 26/12/2026, no celular |
| CFG-040 | Consulta de CEP, cadastro de cidades e `person_type`. Fora da sprint: `Document.StateID`, por isso o ID continua aberto no backlog | CEP: em commit. Cidades: aprovada e em commit. `person_type` do fornecedor: concluído, junto com o COM-001 | Aprovado, junto com o VND-001 | CEP e cidades testados em 23/12/2026; `person_type` do fornecedor em 26/12/2026 |
| COM-001 | Fornecedores | Concluído | Concluído | Testado em 26/12/2026, no computador e no celular |
| CFG-058 | CNPJ com letras no cadastro de Empresas e leitura do certificado A1 | Concluído | Concluído | Testado em 27/12/2026, no computador e no celular |
| CFG-061 | Executáveis fixos no `run_services.bat` | Concluído, junto com a correção T1.1 da subida dos serviços | Não tem | Testado em 26/12/2026 |
| CFG-062 | CEP pergunta antes de sobrescrever o endereço | Não tem | Concluído | Testado em 26/12/2026 |
| CFG-063 | Aviso de sistema fora do ar no login e nas demais telas | Não tem | Concluído | Testado em 26/12/2026 |
| CFG-065 | Enter avança de campo e Ctrl + Enter salva | Não tem | Concluído | Testado em 26/12/2026, no computador e no celular |
| CFG-066 | Avisos (toast) mais visíveis | Não tem | Concluído | Testado em 26/12/2026, no computador e no celular |
| CFG-067 | Título e favoritos no menu do celular | Não tem | Concluído | Testado em 26/12/2026, no computador e no celular |
| CFG-068 | Logo leva à tela inicial | Não tem | Concluído | Testado em 26/12/2026, no computador e no celular |
| VND-003 | Edição de cliente grava quem alterou | Concluído | Não tem | Testado em 27/12/2026 |
| VND-004 | E-mail repetido na lista de contatos | Concluído | Concluído | Testado em 27/12/2026 |

## Critério de corte

Todos os itens acima testados e aprovados pelo usuário. Regras em `.agent/roles/ciclo.md`.
