# Tarefa de backend: Fornecedores

- **Sprint:** 1
- **Situação:** Concluída (rodada 1)
- **IDs:** COM-001 (backend) e CFG-040 (`person_type` do fornecedor)
- **Escrita em:** 23/12/2026, liberada em 26/12/2026
- **Áreas:** `.claude/rules/backend.md` e `.claude/rules/banco.md`
- **Depende de:** backend de Clientes, cidades e formato dos nomes, tudo em commit (`f12f81a`, `d2ae642` e `d63cba9`). A tela é outra tarefa, escrita depois

## Objetivo

Deixar a API de fornecedores com os mesmos recursos da de clientes: contatos e endereços gravados junto, documento conferido e busca única. A única diferença de regra é o celular, que pode repetir.

## Decisões fechadas

1. **Empresas:** fornecedor compartilhado por todas; sem `company_id` e sem tabela de vínculo.
2. **Obrigatórios:** `first_name` e pelo menos um contato.
3. **Tipo de pessoa:** física com CPF opcional; jurídica com CNPJ obrigatório, com números ou letras. Na jurídica, `first_name` é o nome fantasia e `company_name`, a razão social (opcional).
4. **Contatos e endereços:** vários, com um principal em cada lista. Endereço é opcional.
5. **Celular:** pode repetir entre fornecedores (um representante atende várias marcas) e entre fornecedor e cliente. Só não pode aparecer duas vezes na lista do mesmo fornecedor.
6. **Documento:** único entre fornecedores não excluídos. O mesmo CPF ou CNPJ pode existir em um cliente e em um fornecedor.
7. **Formato dos nomes:** igual ao de Clientes (`.claude/rules/backend.md`), com as funções de `common/utils/name.go` (`FormatName`, `FormatSurname`, `CollapseSpaces`): vale para nome e sobrenome da pessoa física e nome do contato; razão social e nome fantasia ficam como digitados. O mínimo de 3 letras vale para o nome completo. Ajuste nessas funções, que vale também para Clientes: tratar o ponto como o hífen, para "J.R. SOUZA" virar "J.R. Souza" (hoje vira "J.r. Souza").
8. **Permissões:** as `suppliers.*` existentes. Nenhuma permissão nova.

## O que entra

### Fornecedor
- `person_type` obrigatório, `oneof=F J`, em criar e editar.
- `document_number` normalizado e conferido como no cliente (`utils.NormalizeDocument`, `IsValidCPF`, `IsValidCNPJ`), com as mesmas mensagens. Vários fornecedores sem documento precisam conviver.
- `is_active`: tirar o `binding:"required"`, que recusa `false`, em criar e editar. Todo fornecedor continua nascendo ativo.
- `notes` no detalhe. Documento repetido aponta sempre `document_number` (hoje sai `document`).
- Remover da edição os campos `documents_ids`, `adresses_ids` e `contacts_ids`, que não são usados. Conferir antes que nada os lê.
- Manter a gravação de quem criou e de quem alterou.

### Contatos, endereços e gravação
- Mesmas regras do cliente: listas em `POST` e `PUT` na mesma `s.uow.Execute(...)`; no `PUT`, a lista enviada substitui a atual pelo `id`; sem `addresses` no JSON, os endereços ficam como estão; `id` de outro fornecedor ou de cliente é erro; um principal por lista.
- Excluir o fornecedor exclui (soft delete) os seus contatos e endereços.
- **Reaproveitar, sem copiar:** a normalização e a validação das listas (`customer_lists_validator.go`), a do documento, `syncContacts`, `syncAddresses`, o ajuste e o tamanho mínimo dos nomes (`NormalizeCustomerRequest` e `validateCustomerName`) e a condição de busca servem aos dois cadastros. Generalizar o que hoje depende do cliente, sem mudar o comportamento de Clientes. A regra do celular único continua só no cliente.

### Busca
- `POST /suppliers/filter` com o campo `search`, igual ao de clientes: nome, razão social, documento ou contato, com ou sem máscara, sem repetir registros. Os filtros atuais continuam.

### Banco
- Índice único de `suppliers.document_number` com a condição `deleted_at IS NULL AND document_number <> ''`, no modelo e numa migração nova `0005_*.sql` (próximo número livre em 26/12/2026), no formato da 0003 (idempotente e tolerante a tabela inexistente). **Não** editar as anteriores.
- `contact` e `address` já têm as colunas necessárias.
- **Não** alterar `dbversion.Required` nem `AppVersion`.

### Limpeza
- Remover `Backend/build.bat`: compila `./cmd/api`, que não existe mais, e o `run_services.bat compilar` já faz esse papel. Tirar as menções a ele na documentação, se houver (fora de `Arquivo/`, `Historico/` e `releases/`). Não mexer no `run_services.bat` nem apagar os `.exe` antigos, que estão fora do git.

## Contrato da API

Todas as rotas já existem, sob `/api/suppliers`. As respostas seguem o envelope padrão.

| Rota | Permissão | Observação |
|---|---|---|
| `POST /filter` | `suppliers.view` | Lista em `data.data`, com `data.pagination` |
| `GET /:id` | `suppliers.view` | Detalhe |
| `POST /` | `suppliers.create` | Devolve o detalhe, 201 |
| `PUT /:id` | `suppliers.edit` | Devolve o detalhe |
| `DELETE /:id` | `suppliers.delete` | |

- **Envio (criar e editar):** `first_name`, `last_name`, `person_type`, `document_number`, `company_name`, `is_active`, `notes`, `contacts` (`ContactRequest`) e `addresses` (`AddressRequest`), com os mesmos tamanhos do cliente.
- **Detalhe:** os mesmos campos de `ApiCustomerDetail`. Lista: os de `ApiCustomer`.
- **Erros de validação:** 400 com `fieldErrors` por caminho (`document_number`, `contacts`, `contacts.0.contact`, `addresses.1.street`). Fornecedor inexistente: 404 na consulta e na exclusão; na edição, igual ao cliente.
- **CEP:** `GET /api/cep/:cep`, já pronto.

## O que fica de fora

- Qualquer arquivo do `Frontend/`.
- Mudança de regra em Clientes, fora o ajuste das iniciais (decisão 7). Se achar defeito lá, avisar no resumo.
- Parte fiscal, tabela `document`, `Document.StateID`, CNPJ com letras em Empresas (CFG-058).
- Condições de pagamento, categorias de fornecedor e vínculo com produtos.

## Arquivos esperados

- `api.core/internal/domain/`: `supplier.go`, `request_size_test.go`
- `api.core/internal/repository/`: `supplier_repository.go`, `customer_repository.go`, `contact_repository.go`, `address_repository.go`
- `api.core/internal/validator/`: `supplier_validator.go`, `customer_validator.go`, `customer_lists_validator.go` (pode ser renomeado)
- `api.core/internal/service/`: `supplier_service.go`, `customer_service.go`, um arquivo comum para contatos e endereços e os testes
- `api.core/internal/handlers/suppliers.go`
- `common/dbversion/migrations/0005_*.sql` e `migrations_test.go`
- `Backend/build.bat` (removido)
- Swagger regerado
- `CLAUDE.md` e `GEMINI.md`: em "Campos com máscara", registrar que fornecedores também aceitam o CNPJ com letras

## Critérios de aceite

1. Fornecedor pessoa física só com nome e um contato é criado; sem contato é recusado, com erro em `contacts`.
2. Pessoa jurídica sem CNPJ é recusada; com CNPJ numérico ou `12.ABC.345/01DE-35` é aceita e gravada sem pontuação.
3. Dois fornecedores sem documento convivem; dois com o mesmo documento não; um cliente e um fornecedor podem ter o mesmo.
4. Dois fornecedores podem ter o mesmo celular, e um fornecedor pode ter o de um cliente. Repetido na mesma lista é recusado.
5. `PUT` com `is_active: false` desativa, provado passando pelo bind da requisição.
6. `PUT` cria, altera e remove contatos e endereços; `id` de outro fornecedor ou de cliente é recusado; falha no meio desfaz tudo.
7. Excluir o fornecedor exclui os seus contatos e endereços e não toca nos de clientes.
8. `notes` volta no detalhe; criação e edição gravam o autor.
9. `search` acha por nome, razão social, documento e telefone com máscara.
10. A migração nova roda em banco existente, em banco vazio e duas vezes seguidas.
11. "MARIA" + "DA SILVA" é gravado "Maria" + "da Silva"; "JBS" em pessoa jurídica continua "JBS".
12. "J.R. SOUZA" é gravado "J.R. Souza", em fornecedor e em cliente.
13. Os testes de Clientes passam **sem alteração nas regras que verificam**.

## Verificação

Em `Backend/`:

```powershell
go build work
go test work
```

Os testes de banco são ignorados sem `TEST_DATABASE_URL`: dizer no resumo se **rodaram ou foram ignorados**. Como a tarefa mexe em código comum a Clientes, eles precisam rodar antes da aprovação; sem a variável, pedir ao usuário que a configure.

Em `Backend/microservices/api.gateway/`:

```powershell
swag init -g main.go -d ./,../../common,../api.auth,../api.core --parseDependency
```

Ao terminar: linha do COM-001 (backend) no `PROXIMA_VERSAO.md`, inclusive em "Mudanças que afetam o banco", e a nota `(backend implementado, aguardando teste)` em COM-001 no `BACKLOG.md`, mantendo `[ ]`.

## Andamento

### Resumo Executor: rodada 1 (26/12/2026)
- **Feito:** todos os itens de "O que entra": fornecedor com contatos e endereços na mesma transação, documento e tipo de pessoa conferidos, `notes` no detalhe, desativação pelo `PUT`, busca única, exclusão com as listas, migração 0005, iniciais com ponto ("J.R. Souza") e remoção do `Backend/build.bat`. Nenhuma documentação o citava. `documents_ids`, `adresses_ids` e `contacts_ids` só existiam na declaração e saíram.
- **Código comum:** as regras de Clientes foram movidas para arquivos usados pelos dois cadastros. O que muda entre eles é um parâmetro: o celular único, só do cliente.
- **Arquivos alterados:**
  - `api.core`, novos: `domain/person.go`, `validator/person_validator.go`, `validator/person_lists_validator.go` (era `customer_lists_validator.go`), `service/person_lists.go`, `repository/person_query.go`
  - `api.core`, alterados: `domain/` (`supplier.go`; comentários em `contact.go` e `address.go`), `repository/` (`supplier`, `customer`, `contact`, `address`), `validator/` e `service/` de cliente e fornecedor, `handlers/suppliers.go`
  - `common`: `utils/name.go` e `dbversion/migrations/0005_com001_fornecedor_sem_documento.sql`
  - testes: `supplier_lists_test.go` e `suppliers_test.go` (novos), `supplier_service_test.go`, `request_size_test.go`, `migrations_test.go`, `name_test.go`
  - Swagger; `CLAUDE.md`, `GEMINI.md`, `.claude/rules/backend.md` e `banco.md`, `PROXIMA_VERSAO.md`, `BACKLOG.md`
- **Validação:** `go build work` e `go vet work` sem erros; `go test work` com 195 testes aprovados e nenhum ignorado, com os de banco **rodando** em Postgres descartável. Os testes de service e de rota de Clientes passaram sem nenhuma alteração; o de bind (`request_size_test.go`) manteve os mesmos casos e passou a cobrir também o fornecedor. `swag init` sem erro.
- **Testes de fornecedor ajustados à regra nova:** passaram a enviar um contato e CNPJs com dígito verificador válido.
- **Não verificado / avisos:**
  - A migração 0005 não foi rodada numa cópia do banco de desenvolvimento.
  - Fornecedor antigo sem contato, ou com documento inválido, só pode ser editado depois de corrigido, porque a regra nova vale na edição.
  - Nome já gravado como "J.r. Souza" não se corrige só ao salvar de novo: a palavra tem maiúsculas e minúsculas misturadas e é mantida. É preciso digitar "J.R.".
  - Os tipos e o service de fornecedores do `Frontend/` ainda seguem o contrato antigo: ficam para a tarefa da tela.
  - Defeito antigo em Clientes, não alterado: a edição não grava quem alterou (`updated_by`); a do fornecedor grava.

### Resumo Revisor: rodada 1 (26/12/2026): APROVADO
- **Conferido:** escopo e os 13 critérios de aceite; contrato da API; escritas na `s.uow.Execute(...)`; SQL parametrizado (o trecho que liga `contact` ao cadastro é fixo no código); tamanhos coluna/`max`; migração 0005 (mesmo nome de índice da 0002); remoção do `build.bat`; documentação. Migrações anteriores, `Required`, `AppVersion`, rotas, permissões e `run_services.bat` não mudaram.
- **Clientes:** o código comum foi movido sem mudar as regras; a única mudança de comportamento é a das iniciais ("J.R. Souza"), prevista na decisão 7. O celular único continua só no cliente. Os testes de service e de rota de Clientes não foram alterados e passaram.
- **Validação:** `go build work` e `go vet work` sem erros; `go test work` com 195 testes aprovados e nenhum ignorado, com os de banco **rodando** em Postgres temporário. Swagger regerado fora do projeto, igual ao do repositório.
- **Não verificado:** a migração 0005 numa cópia do banco de desenvolvimento.
- **Para o PO decidir (não impede o teste):** confirmei no código que a edição de cliente não grava quem alterou (`updated_by`). É defeito antigo, fora desta tarefa; sugiro um item no `BACKLOG.md`.
- **Para o roteiro do teste:** fornecedor antigo sem contato, ou com documento inválido, só é salvo depois de corrigido. A tela ainda não existe: o teste pela interface depende da tarefa de frontend.

### Resumo PO: rodada 1 (26/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos, código, código comum a Clientes, migração 0005, `PROXIMA_VERSAO.md` e `BACKLOG.md`. `go vet work` e `go test work` passaram aqui, com os testes de banco ignorados (sem `TEST_DATABASE_URL`); os que rodaram foram os do Executor e do Revisor.
- **O teste é junto com a tela** (`TASK_FRONTEND.md`). Antes dele, rodar o `run_services.bat` de novo, para aplicar a migração 0005. O roteiro sai quando a tela for aprovada.
- **Para o roteiro:** fornecedor antigo sem contato, ou com documento inválido, só é salvo depois de corrigido; "J.R. SOUZA" vira "J.R. Souza" em fornecedor e em cliente.
- **Item novo:** a edição de cliente não grava quem alterou. Virou o VND-003 no `BACKLOG.md`.

### Resumo PO: rodada 1 (26/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 26/12/2026, junto com a tela.
