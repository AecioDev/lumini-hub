# Tarefa de backend: cidades (lista e cadastro rápido) e formato dos nomes

- **Sprint:** 1
- **Situação:** Correções do teste (rodada 2)
- **IDs:** CFG-040 (cidades), VND-001 (formato dos nomes) e, na rodada 2, CFG-061 (executáveis fixos do backend)
- **Escrita em:** 23/12/2026
- **Áreas:** `.claude/rules/backend.md` e `.claude/rules/banco.md`
- **Depende de:** consulta de CEP, em commit (`f12f81a`). A tela é o ajuste T2.1 a T2.6 da `TASK_FRONTEND.md`, feito depois

## Objetivo

Permitir escolher ou cadastrar a cidade de um endereço sem depender da consulta de CEP, que passa a ser só um auxílio. E gravar os nomes de pessoas e cidades sempre no mesmo formato ("Maria da Silva").

## Decisões fechadas

1. A cidade cadastrada à mão tem nome, UF e código IBGE **opcional**. Hoje o código é obrigatório.
2. Não existem duas cidades com o mesmo nome no mesmo estado, comparando sem acento, sem diferenciar maiúsculas e ignorando espaços a mais.
3. A consulta de CEP completa o código IBGE de uma cidade cadastrada sem ele.
4. Cidades são globais, sem empresa. Só listar e criar: sem editar nem excluir.
5. **Permissão:** basta estar logado, como na consulta de CEP, que já cria cidades.
6. **Formato dos nomes:** quem ajusta é o backend, ao salvar, com uma função única em `common/utils`. Vale para nome e sobrenome do cliente pessoa **física**, nome do contato e cidade cadastrada à mão.
7. **Razão social e nome fantasia ficam como digitados** (siglas como "JBS" e "LTDA"), só sem espaços nas pontas nem repetidos.
8. `first_name` e `last_name` continuam separados na API e no banco. Quem junta e separa é a tela.

## O que entra

### Rotas (contrato da API)

| Rota | Envio | Resposta |
|---|---|---|
| `POST /api/cities/filter` | `search`, `uf`, `page_no`, `page_size` | Lista de `ApiCity` em `data.data`, com `data.pagination`, em ordem de nome |
| `POST /api/cities` | `name` (3 a 100), `uf` (obrigatória), `ibge_code` (opcional) | `ApiCity`: 201 se criou, 200 se já existia |

- `ApiCity` é a que já existe: `id`, `name`, `ibge_code`, `state_id`, `uf`. O `ibge_code` pode vir vazio.
- `search` ignora acentos e maiúsculas ("sao paulo" acha "São Paulo"). Valores sempre por parâmetro; não depender da extensão `unaccent`.
- Erros 400 com `fieldErrors` em `name`, `uf` ou `ibge_code`.
- Registrar o prefixo `/api/cities` no `router.NoRoute` do gateway.

### Cadastro da cidade
- Gravar o nome no formato da seção "Formato dos nomes". Vale só para `POST /cities`: o nome vindo da consulta de CEP é gravado como veio.
- `uf`: uma das 27, conferida contra uma lista fixa no código (sigla, nome e código IBGE do estado). Estado e país são criados se faltarem, reaproveitando o que a consulta de CEP já faz.
- `ibge_code`, se vier: 7 números, com os 2 primeiros iguais ao código do estado, e que não seja de outra cidade.
- Cidade já existente (decisão 2): devolver a existente, completando o código se ela estiver sem e ele vier.
- Dois cadastros simultâneos da mesma cidade não podem duplicar nem dar erro. Sugestão: bloquear a linha do estado na transação e comparar os nomes em Go.

### Consulta de CEP
- Procurar a cidade pelo código IBGE. Se não achar, procurar por nome e estado: achando, gravar nela o código e o nome vindos da consulta; senão, criar.
- Se o código estiver numa cidade de **outro nome** (digitado errado à mão), a consulta prevalece: limpar o código da cidade errada e seguir a busca por nome e estado. Nunca renomeá-la, porque há endereços ligados a ela.
- Erros e respostas da rota continuam iguais.

### Formato dos nomes
- Função única em `common/utils` (sugestão: `FormatName`), com testes em tabela. Regras:
  - tira espaços das pontas e repetidos;
  - cada palavra com a primeira letra maiúscula e o resto minúsculo, com acentos ("ÉRICA" vira "Érica"), inclusive depois de hífen e apóstrofo ("ana-maria" vira "Ana-Maria", "d'ávila" vira "D'Ávila");
  - "da", "de", "do", "das", "dos" e "e" ficam minúsculas, exceto na primeira palavra do nome;
  - numerais romanos de II a XV, fora da primeira palavra, ficam em maiúsculas ("joão paulo ii" vira "João Paulo II");
  - palavra que já veio com maiúsculas e minúsculas misturadas, começando por maiúscula, é mantida ("McDonald"), assim como "d'Água";
  - aplicar duas vezes dá o mesmo resultado.
- **Sobrenome:** é continuação do nome, então a preposição no começo dele fica minúscula: "MARIA" + "DA SILVA" vira "Maria" + "da Silva". Não formatar o sobrenome como se fosse um nome novo.
- Aplicar em criar e editar, antes da validação. Na pessoa jurídica, `first_name` e `company_name` só perdem os espaços a mais.
- **Tamanho mínimo:** na pessoa física, o mínimo de 3 letras passa a valer para o nome completo (nome, espaço e sobrenome), com o erro em `first_name`, e acaba o mínimo separado do sobrenome: "Bo Li" é aceito. Na jurídica, continua valendo para `first_name`. Contar letras, não bytes ("Jó" tem 2).
- `first_name` só com espaços é recusado como vazio.
- Registros já gravados não são alterados por migração: ajustam-se quando forem salvos de novo.

### Banco
- `city.ibge_code`: aceitar vazio, tamanho 7, e único só quando preenchido e não excluído. `city.name`: tamanho 100.
- Migração nova `0004_*.sql`, no formato da 0003 (idempotente e tolerante a tabela inexistente), trocando a unicidade atual pela parcial. Conferir o nome real da constraint num banco criado pelo `AutoMigrate`. **Não** editar a 0003.
- **Não** alterar `dbversion.Required` nem `AppVersion`.

## O que fica de fora

- Qualquer arquivo do `Frontend/`.
- Fornecedores (COM-001), que está na fila.
- Tela de cadastro de cidades, carga da lista completa do IBGE, países estrangeiros e `Document.StateID`.
- Nome dos usuários do sistema (CFG-059), logradouro, bairro e complemento.
- Regras do endereço: CEP continua obrigatório, com 8 números, e `city_id` precisa existir.

## Arquivos esperados

- `api.core/internal/domain/`: `address.go`, `request_size_test.go`
- `api.core/internal/repository/geography_repository.go`
- `api.core/internal/service/`: `cep_service.go`, serviço novo de cidades e testes
- `api.core/internal/validator/`, se fizer sentido para as regras da cidade
- `api.core/internal/handlers/` (cidades) e `routes/routes.go`
- `common/dbversion/migrations/0004_*.sql` e `migrations_test.go`
- `common/utils/`: função de formato dos nomes e testes
- `api.core/internal/validator/` (`customer_validator.go`, `customer_lists_validator.go`) e `service/customer_service.go`
- `api.gateway/main.go` e Swagger regerado
- `.claude/rules/backend.md` e `GEMINI.md`: a regra do formato dos nomes, para os próximos cadastros usarem a mesma função
- `.claude/rules/banco.md` ("Sem seed de geografia") e o trecho equivalente do `GEMINI.md`, se houver

## Critérios de aceite

1. Criar cidade só com nome e UF; várias cidades sem código convivem.
2. "São Paulo", "sao paulo" e " SÃO  PAULO " no mesmo estado são a mesma cidade: a segunda chamada devolve a existente com 200. O mesmo nome em outro estado cria outra.
3. UF inexistente e código com tamanho, estado ou dono errado são recusados no campo certo.
4. Consultar um CEP de cidade cadastrada à mão sem código completa o código, sem duplicar e sem mudar o ID.
5. Código digitado na cidade errada é corrigido pela consulta de CEP, sem renomear a cidade nem alterar endereços existentes.
6. Dois cadastros simultâneos da mesma cidade resultam em uma só, sem erro.
7. A lista busca sem acento, filtra por UF e pagina. Sem login, as duas rotas respondem 401.
8. A migração 0004 roda em banco existente, em banco vazio e duas vezes seguidas, sem perder cidades.
9. Os testes de CEP e de Clientes continuam passando; só mudam os que conferiam o mínimo de 3 letras do nome ou do sobrenome.
10. Cliente físico enviado como "MARIA" + "DA  SILVA" é gravado "Maria" + "da Silva", na criação e na edição. O nome do contato e a cidade digitada seguem a mesma função.
11. "McDonald", "D'Ávila" e "João Paulo II" são respeitados.
12. Pessoa jurídica com "JBS" e "JBS COMERCIAL LTDA" é gravada exatamente assim.
13. "Bo" + "Li" é aceito; "Jó" sem sobrenome é recusado, com erro em `first_name`.

## Verificação

Em `Backend/`:

```powershell
go build work
go test work
```

Os testes de banco são ignorados sem `TEST_DATABASE_URL`: dizer no resumo se **rodaram ou foram ignorados**.

Em `Backend/microservices/api.gateway/`:

```powershell
swag init -g main.go -d ./,../../common,../api.auth,../api.core --parseDependency
```

Ao terminar: linhas do CFG-040 (cidades, backend) e do VND-001 (formato dos nomes, backend) no `PROXIMA_VERSAO.md`, inclusive em "Mudanças que afetam o banco", e a nota `(backend das cidades implementado, aguardando teste)` em CFG-040 e `(formato dos nomes implementado no backend, aguardando teste)` em VND-001 no `BACKLOG.md`, mantendo `[ ]`.

## Andamento

### Resumo Executor: rodada 1 (23/12/2026)
- **Feito:** rotas `POST /api/cities/filter` e `POST /api/cities`; consulta de CEP completando e corrigindo o código IBGE; migração 0004; formato dos nomes em cliente físico, contato e cidade; mínimo de 3 letras no nome completo.
- **Arquivos alterados:**
  - `common`: `utils/name.go` (`FormatName`, `FormatSurname`, `CollapseSpaces`, `FoldText`), `dbversion/migrations/0004_cfg040_cidade_sem_codigo_ibge.sql`, `go.mod` (`golang.org/x/text`, que já era indireta, passou a direta)
  - `api.core`: `domain/city.go` e `address.go`, `repository/geography_repository.go`, `validator/` (`city_validator.go`, `customer_validator.go`, `customer_lists_validator.go`), `service/` (`city_service.go`, `cep_service.go`), `handlers/cities.go`, `routes/routes.go`
  - `api.gateway`: `main.go` e Swagger
  - testes das partes acima; `.claude/rules/backend.md`, `.claude/rules/banco.md`, `GEMINI.md`, `PROXIMA_VERSAO.md` e `BACKLOG.md`
- **Validação:** `go build work` e `go test work` passaram, com os testes de banco **rodando** (Postgres descartável, não o de desenvolvimento). `swag init` sem erro. Migração 0004 conferida em banco vazio, em banco com o schema do último commit (cidade preservada) e duas vezes seguidas. A constraint antiga se chama `uni_city_ibge_code`.
- **Não verificado / avisos:**
  - ViaCEP testado só com servidor falso.
  - Se a cidade existente já tem um código e vier outro diferente no cadastro à mão, ela é devolvida com o código que já tinha (200), sem erro: a tarefa não define esse caso.
  - Pela regra de manter palavra já com maiúsculas e minúsculas misturadas, "Ana-maria" e "D'ávila" ficam como digitados; "ana-maria" e "D'ÁVILA" são ajustados.
  - O nome do contato também é formatado quando é uma sigla ou setor: "SAC" vira "Sac".
  - O nome do estado agora vem da lista fixa das 27 UFs, também na consulta de CEP, e não mais da resposta do ViaCEP.

### Resumo Revisor: rodada 1 (23/12/2026): APROVADO
- **Conferido:** escopo e os 13 critérios de aceite; rotas de cidades (contrato, login, `fieldErrors`, gateway); trava do estado contra duplicidade; consulta de CEP completando e corrigindo o código; migração 0004; formato e tamanho mínimo dos nomes; SQL parametrizado; escritas na `s.uow.Execute(...)`; tamanhos coluna/`max`; documentação. `Required`, `AppVersion` e a 0003 não mudaram.
- **Validação:** `go build work` e `go vet work` sem erros; `go test work` com 181 testes aprovados e nenhum ignorado, com os de banco **rodando** em Postgres temporário. Swagger regerado fora do projeto, igual ao do repositório.
- **Não verificado:** ViaCEP real e a migração 0004 numa cópia do banco de desenvolvimento.
- **Para o PO decidir (não impede o teste):** iniciais juntas perdem a segunda maiúscula: "J.R. SOUZA" vira "J.r. Souza", e digitar de novo não corrige. Segue a regra escrita, que só prevê hífen e apóstrofo; "J. R." com espaço fica certo. Sugestão: tratar o ponto como o hífen.
- **Outra área:** há alterações em andamento no `Frontend/`, não revisadas aqui.

### Resumo PO: rodada 1 (23/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos, código, migração 0004, `PROXIMA_VERSAO.md` e `BACKLOG.md`. `go build work` e `go test work` passaram aqui, mas sem `TEST_DATABASE_URL`: os testes de banco foram ignorados nesta conferência; os que rodaram foram os do Executor e do Revisor.
- **O teste é junto com a tela** (T2.1 a T2.6 da `TASK_FRONTEND.md`). Antes dele, reiniciar o backend, para aplicar a migração 0004 e as rotas novas.
- **Decisões sobre os avisos:** iniciais juntas ("J.R. Souza") serão corrigidas na tarefa de Fornecedores, que usa a mesma função. Cidade existente com código diferente do digitado continua devolvendo o código já gravado. "SAC" virar "Sac" no nome do contato fica como está, salvo pedido do usuário.
- **Roteiro do teste:**
  1. Cadastrar cliente físico em maiúsculas ("MARIA DA SILVA"): fica "Maria da Silva". Jurídico com "JBS COMERCIAL LTDA": fica igual.
  2. Cadastrar uma cidade à mão só com nome e UF e usá-la no endereço. Tentar a mesma sem acento: é escolhida a que já existe.
  3. Consultar um CEP dessa cidade: ela continua uma só na lista.

### Resumo PO: rodada 1 (23/12/2026): CORREÇÕES DO TESTE (parcial, o usuário continua testando)
- **Quando começar:** depois que o usuário encerrar o teste. Até lá, a situação continua `Aguardando teste do usuário`.
- **T1.1** Na primeira subida depois da migração 0004, o `api.core` parou com `não existe a restrição "uni_city_ibge_code"` (SQLSTATE 42704), ao executar `ALTER TABLE "city" DROP CONSTRAINT` no `AutoMigrate` → a subida simultânea dos serviços não pode falhar.
  - **Causa provável (lida no código, não reproduzida):** o `run_services.bat` abre o `api.auth` e o `api.core` ao mesmo tempo. O `AutoMigrate` do `api.core` leu a constraint antiga, a migração 0004 do `api.auth` a removeu em seguida, e o `api.core` tentou remover o que já não existia. O `pg_advisory_xact_lock` de `common/dbversion/migrations.go` só protege as migrações SQL, não o `AutoMigrate`. No servidor, `api-auth` e `api-core` também sobem juntos.
  - **Esperado:** o `AutoMigrate` do `api.core` e as migrações SQL do `api.auth` nunca rodam ao mesmo tempo, em qualquer ordem de subida. Sugestão: uma função em `common/dbversion` que rode o `AutoMigrate` com a mesma trava. Conferir que não há deadlock com o `AutoMigrate` do `api.auth` e que o `api.core` continua subindo sozinho, em banco vazio e em banco existente.
  - **Não** editar a 0004, que já foi aplicada.
  - **Teste:** com a trava ocupada por outra conexão, o `AutoMigrate` espera; e, partindo da constraint antiga, as duas ordens terminam sem erro e com o índice parcial criado.
- **T1.2** (CFG-061, pedido novo do usuário) `run_services.bat` usa `go run main.go`, que gera o executável numa pasta temporária diferente (`%TEMP%\go-build...`): sobram pastas, e o firewall do Windows pede e grava uma exceção nova para cada caminho → o script passa a compilar cada serviço sempre no mesmo arquivo e a rodar esse arquivo.
  - **Destino:** `Backend/bin/` (já está no `.gitignore`), com nomes fixos: `api.auth.exe`, `api.core.exe`, `api.integrations.exe` e `api.gateway.exe`. Cada execução sobrescreve o anterior.
  - **Ordem:** compilar os quatro primeiro e só abrir as janelas se todos compilarem. Se algum falhar, mostrar o erro e parar, sem subir uma versão antiga.
  - **Serviço ainda aberto:** o Windows não deixa sobrescrever um executável em uso. O script avisa para fechar as janelas dos serviços e rodar de novo; ele **não** encerra processos sozinho.
  - Continua com uma janela por serviço, com os mesmos títulos e portas, aberta mesmo se o serviço cair. O serviço roda a partir da própria pasta, como hoje, para achar o `Backend/.env`. O script funciona chamado de qualquer pasta.
  - `go run main.go` continua funcionando para uso avulso, e o `TestMainCompilaSozinho` fica. Compilar pelo `main.go` (e não pela pasta) mantém a mesma regra.
  - **Documentação:** `CLAUDE.md`, `GEMINI.md`, `Backend/README.md`, e os comentários de `api.auth/main.go` e `run_test.go` que dizem que o script usa `go run`.
  - **Não apagar** os `.exe` soltos nas pastas dos serviços nem o `Backend/bin/main.exe`: são antigos e estão fora do git; só citar no resumo.
  - **Verificação:** rodar só a parte de compilação e conferir os quatro arquivos; não subir nem derrubar os serviços do usuário. Registrar o CFG-061 em "Interno" no `PROXIMA_VERSAO.md`.

### Resumo PO: rodada 1 (23/12/2026): CORREÇÕES DO TESTE (final)
- **Teste encerrado pelo usuário em 23/12/2026.** Cidades e formato dos nomes testados e aprovados.
- **Para a rodada 2, já liberada:** só T1.1 e T1.2, acima.
- **T1.1:** subir os serviços de novo resolveu, o que é compatível com a causa descrita.
