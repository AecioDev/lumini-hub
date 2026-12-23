---
paths:
  - "Backend/**"
---

# Regras do backend Go

### Padrões obrigatórios do backend
- **Respostas**: todo handler responde por `utils.SuccessResponse` / `utils.ErrorResponse` / `utils.ValidationErrorResponse` ([response.go](../../Backend/common/utils/response.go)). Nunca monte payloads `gin.H` à mão. O `utils.ErrorResponse` nunca envia ao cliente o texto de erro de um 500 (ele grava o erro no log do servidor, com método e caminho, e a resposta leva só a `message`): num 500 pode passar o `err.Error()` cru. Em qualquer outro status, texto de erro do banco (`SQLSTATE`, falha de conexão) também nunca chega ao cliente: o `ErrorResponse`/`ValidationErrorResponse` o troca por "Não foi possível concluir a operação." e grava o original no log. Por isso tamanho, duplicidade e formato precisam ser validados no frontend e no backend **antes** do banco; não dependa do erro do banco para dar mensagem ao usuário. Nos erros de validação passe o **próprio erro** ao `utils.ValidationErrorResponse(c, "Dados inválidos", err)`, e não `err.Error()`: assim o erro do bind vira frases como `first_name: no máximo 100 caracteres`, com o nome do campo no JSON, em vez do texto interno do validador (`Key: 'CreateCustomerRequest.FirstName' Error:Field validation...`). Os helpers `utils.BindJsonOrSendErrorRes` e similares já fazem isso.
- **Repository**: os repositórios de cada microsserviço estendem o genérico `commonrepo.Repository[T]` e sobrescrevem métodos como `FindByID` quando é preciso `Preload` do GORM.
- **Unit of Work**: os services nunca tocam em um repository nem em um `*gorm.DB` diretamente: chamam `s.uow.Execute(func(uow repository.UnitOfWork) error { ... })` para que as escritas sejam atômicas. Cada microsserviço define a sua interface `UnitOfWork` (ver `api.core/internal/repository/repository.go`), com um método por agregado (`Customers()`, `Suppliers()`, ...). Exceções pontuais e documentadas são aceitáveis (por exemplo, `CompanyService.GetCompanies` entrega o `GetDB()` ao `utils.ResolveVisibleCompanyIDs`, compartilhado e só de leitura), mas apenas para leitura e com um comentário dizendo o motivo; nunca podem virar regra, e toda escrita passa sempre por `s.uow.Execute(...)`.
- **Busca**: consultas complexas ou paginadas são endpoints POST terminados em `/filter` (um DTO `<Entity>FilterRequest` com `page_no`, `page_size`, `order_by_column`, `is_asc`), e não GETs com query string. Os resultados passam por `utils.Paginate`.
- **Defesa contra SQL Injection**: todo valor que entra numa consulta vai como parâmetro (`?`), e o texto do SQL fica fixo: `query.Where("first_name ILIKE ?", "%"+filter.FirstName+"%")` (o `+` aqui junta o `%` ao *valor*, não ao SQL). Nunca concatene nem use `fmt.Sprintf` para pôr dado vindo do usuário dentro do texto de um `Where`/`Raw`/`Exec`/`Order`/`Joins`. A ordenação das listagens passa pelo `utils.Paginate`, que só aceita ordenar por uma coluna real do modelo e não escondida do JSON (`json:"-"`, como o `password_hash`) e cai em `id desc` com qualquer outro valor: nunca monte um `Order(...)` com texto da requisição fora dele; se precisar, confira o nome contra uma lista fixa. Isso vale também para o log: com `?` o valor não aparece no SQL.
- **Tamanho dos campos**: todo campo de texto com tamanho no banco (`gorm:"size:N"`) precisa de `max=N` na tag `binding` das requests de criar e de editar, e o mesmo máximo no schema Zod do formulário. O banco é a última barreira, não a validação: sem o `max=` o backend aceita o excesso e só o banco recusa (e o usuário vê apenas "Não foi possível concluir a operação."). O helper `testutil.AssertRequestMaxMatchesColumnSize` (`common/testutil`) confere isso, e os testes `request_size_test.go` de `api.core/internal/domain` e `api.auth/internal/domain` o aplicam a todas as entidades existentes: ao criar uma entidade nova, acrescente-a ao teste do serviço dela. Senhas também têm `max=72` (limite do bcrypt).
- **CORS**: configurado somente em `api.gateway/main.go`. Colocá-lo no `api.auth` ou no `api.core` causa cabeçalho duplicado e `AxiosError: Network Error` no navegador.
- **Rotas**: prefixos de rota novos precisam ser registrados no arquivo de rotas do próprio microsserviço **e** repassados pelo `api.gateway/main.go` (via `router.NoRoute`, com cuidado para não colidir com `/swagger/*any`).

### Adicionar uma entidade nova (microsserviço Core ou Auth)
Siga esta ordem (ver `.claude/skills/lumini_hub_entity_creation/SKILL.md` para o detalhe completo):
1. `internal/models` (ou `domain`): struct GORM + `Create<Entity>Request`/`Update<Entity>Request` com tags de validação `binding`.
2. `internal/models/<entity>_dto.go`: DTOs + mapeadores `ToDTO()`/`ToDetailDTO()`.
3. `internal/repository/<entity>_repository.go`: interface que estende `commonrepo.Repository[domain.<Entity>]` + implementação GORM, com sobrescritas de `Preload` quando necessário.
4. `internal/validator/<entity>_validator.go`: validação de regras de negócio (unicidade, itens aninhados).
5. `internal/service/<entity>_service.go`: lógica de negócio, com todas as escritas dentro de `s.uow.Execute(...)`.
6. `internal/handlers/<entity>.go`: CRUD + busca `/filter`, anotações Swagger, helpers de resposta padrão.
7. `internal/routes/<entity>_routes.go`: registro no grupo do roteador Gin, com os middlewares de autenticação/perfil.
8. Ligue repository → validator → service → handler → rotas em `internal/server/server.go` (ou equivalente de inicialização).
9. Adicione a nova struct à cadeia de `AutoMigrate` do serviço (`prepareDatabase` no `api.auth/main.go`, ou `api.core/main.go`), na ordem de dependência das chaves estrangeiras. Isso só roda quando `DB_AUTO_MIGRATE` está ligada.
10. Semeie dados padrão, se for o caso: de forma idempotente e sob a mesma flag `DB_AUTO_MIGRATE` (os seeds do auth ficam em `api.auth/seed`).
11. Registre as permissões da entidade (`<entity>.view/create/edit/delete`) no `PermissionCatalog` (`api.auth/seed/permission_catalog.go`). O próximo boot as cria e as vincula ao `ADMIN` automaticamente (tudo que estiver fora do módulo `Develop`); vínculos que já existem nunca são tocados. Toda permissão que uma rota exige com `RequirePermission("...")` precisa estar no catálogo; do contrário só o ADMIN/DEVELOP poderá usar a rota (desde 2026-10-20, CFG-10.1, o catálogo cobre todo `RequirePermission` do código: mantenha assim ao adicionar rotas).
12. Regere o Swagger (comando acima).

Os nomes de arquivo são em snake_case (`customer_supplier_repository.go`), e os controllers nunca devem ligar diretamente nos repositories: sempre Service → UoW.
