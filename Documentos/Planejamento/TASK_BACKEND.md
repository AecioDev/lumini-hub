# Tarefa de backend: teto de registros por página e limite de conexões com o banco

- **Sprint:** 2
- **Situação:** Concluída (rodada 2)
- **IDs:** CFG-073 (teto por página) e CFG-076 (conexões)
- **Escrita em:** 28/12/2026
- **Área:** `Backend/`. Exceção desta tarefa: repassar as variáveis novas em `deploy/docker-compose.prod.yml` e `deploy/.env.example`. Mais as regras em `.claude/rules/` e `GEMINI.md`.
- **Depende de:** nada. Sem mudança de banco, rota, permissão ou tela.
- **Tarefa anterior (CFG-071, backup):** está em commit, no `2caf8d6`; falta só o usuário conferir a cópia das 3h, anotado em `SPRINT_ATUAL.md`.

## Objetivo

Nenhuma busca devolve mais de 100 registros por vez, e nenhum serviço abre conexões sem limite com o Postgres.

## Situação atual

- `common/utils/pagination.go`: `PaginationFromFilter` e `GetPaginationParams` aceitam qualquer tamanho, e `Paginate` usa o que receber (divide por `Limit`, então zero causaria `panic`). Algumas buscas, como as de `api.integrations`, podem montar a paginação sem passar pelas duas funções.
- As telas pedem no máximo 20 por página.
- `common/database/db.go`: `InitDB`, usado pelos três serviços com banco, não define limite. O padrão do Postgres são 100 conexões ao todo.

## Decisões fechadas: CFG-073

1. Teto de **100**, numa constante única em `common/utils`. Acima disso, usa 100, sem devolver erro.
2. A garantia fica em `Paginate`, por onde toda lista passa, e as duas funções também já devolvem o valor ajustado. Tamanho zero ou negativo vira 10, o padrão atual.
3. A resposta informa o tamanho realmente usado (`limit`) e o `total_pages` calculado com ele.
4. Listas que não são paginadas (por exemplo, a de empresas visíveis) não mudam.

## Decisões fechadas: CFG-076

1. Limites **por serviço**, aplicados em `InitDB`:

| Variável | Padrão | Significado |
|---|---|---|
| `DB_MAX_OPEN_CONNS` | 20 | Máximo de conexões abertas |
| `DB_MAX_IDLE_CONNS` | 5 | Máximo de conexões paradas, prontas para uso |
| `DB_CONN_MAX_LIFETIME_MIN` | 30 | Minutos até renovar uma conexão |
| `DB_CONN_MAX_IDLE_MIN` | 5 | Minutos até fechar uma conexão parada |

   Com os padrões, os três serviços somam no máximo 60, e sobra espaço para backup, migração e consultas à mão.
2. Sem as variáveis, valem os padrões: nenhum `.env` precisa mudar.
3. Valor que não seja número inteiro maior que zero, ou máximo de paradas acima do de abertas, impede o serviço de subir, com mensagem que diz a variável e o que é aceito (como em `DB_AUTO_MIGRATE`). Zero não é aceito, porque para o Go significa "sem limite".
4. Nenhuma conexão pode ficar esperando outra dentro da mesma operação: código que, segurando uma transação, pede outra conexão pode travar tudo quando o limite é atingido. Se existir algum caso assim, corrigir se for simples e local; se não, parar e relatar.

## Fica de fora

- Tempo limite de consultas e do servidor (CFG-077), PgBouncer e mudança na configuração do Postgres.
- Telas, inclusive opção de escolher o tamanho da página.

## Critérios de aceite

1. Pedido de 1.000 registros, por `POST .../filter` e por query string, devolve no máximo 100, com `limit` 100 e `total_pages` coerente. De 1 a 100, igual a hoje. Zero e negativo, 10.
2. Uma busca que monte a paginação à mão também respeita o teto e não causa `panic`.
3. Os três serviços usam os limites, com e sem as variáveis no ambiente.
4. Valores inválidos impedem a subida com mensagem clara, sem mostrar senha nem o endereço do banco.
5. Com muitos pedidos ao mesmo tempo, as conexões não passam do limite, todos terminam e nada trava.
6. `go build work`, `go vet work` e `go test work` sem erros.
7. Documentação: variáveis em `Backend/.env.example`, `deploy/.env.example`, compose e `banco.md`; teto em `backend.md`; `GEMINI.md` em dia, abaixo de 24.000 bytes.

## Divisão dos testes (para não repetir)

- **Executor:** `go build work`, `go vet work`, `go test work` e testes automáticos para as decisões 1 a 3 dos dois itens.
- **Revisor:** critérios 3 a 5 e a decisão 4 do CFG-076, com os testes de banco rodando em Postgres descartável, e a leitura do restante.
- **Usuário:** as listas no navegador, depois de reiniciar o backend.

## Andamento

### Resumo Executor: rodada 1 (28/12/2026)
- **Feito:** CFG-073: `utils.MaxPageSize` = 100, aplicado em `Paginate`, `PaginationFromFilter` e `GetPaginationParams` (zero ou negativo vira 10). CFG-076: quatro variáveis no `config.Load()` (em branco = padrão) e limites aplicados em `InitDB`; variáveis documentadas e repassadas no compose.
- **Arquivos alterados:** `Backend/common/{utils/pagination.go,config/config.go,database/db.go}`, testes novos (`pagination_limit_test.go`, `config_pool_test.go`, `db_test.go`), `Backend/.env.example`, `deploy/.env.example`, `deploy/docker-compose.prod.yml`, `.claude/rules/{backend,banco}.md`, `GEMINI.md`, `PROXIMA_VERSAO.md`, `BACKLOG.md`.
- **Validação:** `go build work`, `go vet work` e `go test work` sem erros (sem `TEST_DATABASE_URL`: testes de Postgres ignorados).
- **Decisão 4 (CFG-076):** nenhum caso achado. Os blocos `uow.Execute` usam só o `uow` recebido (inclusive nos validadores), os `db.Transaction` usam só o `tx`, e a migração com trava roda tudo na mesma conexão (`db.Connection`). Nada corrigido.
- **Não verificado / avisos:** nada testado contra Postgres (carga, subida com pool pequeno). `DB_MAX_OPEN_CONNS` abaixo de 5 sem `DB_MAX_IDLE_CONNS` impede a subida, porque o padrão de paradas passa do máximo de abertas (leitura literal da decisão 3).

### Resumo Revisor: rodada 1 (28/12/2026): CORREÇÕES
- **Conferido:** `go test work` com Postgres 15 descartável (334 PASS, 0 FAIL, 0 SKIP). `api.auth` e `api.core` em containers, banco vazio e pool 1/1: migração, seed e carga sem travar. Com pool 3/2, todos os pedidos terminaram e o pico foi de 3 conexões por serviço, com a auditoria gravando o antes e o depois. Valores inválidos impedem a subida, sem senha nem endereço. Compose válido, `GEMINI.md` com 20.580 bytes, nenhum caso da decisão 4.
- **R1.1** `Backend/microservices/api.auth/internal/domain/user.go:78`, `permission.go:65` e `audit_log.go:21`: o `binding:"omitempty,max=100"` de `PageSize` faz `POST /users/filter`, `/permissions/filter` e `/audit-logs/filter` com 1.000 responderem 400 ("page_size: valor máximo 100"). A decisão 1 do CFG-073 e o critério 1 pedem usar 100 sem erro → tirar o `max=100` desses três campos, cobrir com teste e regerar o Swagger se o `maximum` sair dele.
- **R1.2** `Backend/common/config/config.go` (conferência de paradas x abertas): com só `DB_MAX_OPEN_CONNS=3`, a mensagem é "DB_MAX_IDLE_CONNS (5) não pode ser maior que DB_MAX_OPEN_CONNS (3)". Ela não diz que 5 é o padrão nem o que fazer → completar, por exemplo: "defina DB_MAX_IDLE_CONNS com até 3 (sem a variável, vale 5) ou aumente DB_MAX_OPEN_CONNS".

### Resumo Executor: rodada 2 (28/12/2026)
- **R1.1:** corrigido. `max=100` retirado do `page_size` de usuários, permissões e auditoria; não há outro `max=`/`min=` de paginação em `Backend/`. Teste novo `filter_page_size_test.go` e Swagger regerado (só saiu o `maximum`).
- **R1.2:** corrigido. A mensagem diz quando o 5 é o padrão e manda definir `DB_MAX_IDLE_CONNS` com até o máximo de abertas; teste ajustado.
- **Validação:** `go build work`, `go vet work` e testes de `common` e `api.auth` sem erros, sem banco.

### Resumo PO: rodada 2 (28/12/2026): LIBERADA PARA TESTE
- **R1.1 e R1.2 conferidos pelo PO, sem nova passagem pelo Revisor:** mudança pequena (três `binding`, uma mensagem e o Swagger). Testes dos pacotes alterados passaram.
- **Roteiro:**
  1. Fechar as janelas dos serviços e rodar o `run_services.bat`: os serviços sobem sem mudar o `.env`.
  2. Listas de Clientes, Fornecedores, Usuários, Permissões e Auditoria: abrir, buscar, filtrar e trocar de página.
  3. Cadastrar e editar um cliente, e escolher cidade.
  4. Pedir 1.000 registros direto na API da Auditoria: volta sem erro, com `limit` 100.

### Resumo PO: rodada 2 (28/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 28/12/2026. Pedido de 1.000 registros na Auditoria, que tinha 143: voltaram 100, sem erro.
