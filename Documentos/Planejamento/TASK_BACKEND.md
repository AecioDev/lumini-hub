# Tarefa de backend: CNPJ com letras no cadastro de Empresas

- **Sprint:** 1
- **Situação:** Aguardando teste do usuário (rodada 1)
- **ID:** CFG-058 (backend; a tela vem depois, em `TASK_FRONTEND.md`)
- **Escrita em:** 26/12/2026
- **Áreas:** `.claude/rules/backend.md` e `.claude/rules/banco.md`
- **Depende de:** nada; a validação já existe em `common/utils/document.go` (VND-001)

## Objetivo

Empresas aceita o novo CNPJ da Receita (12 letras ou números e 2 dígitos verificadores), além do numérico, com a mesma conferência já usada em Clientes e Fornecedores.

## Situação atual

- O CNPJ de empresa só tem a pontuação retirada (`utils.RemoveMask`). O dígito verificador **não** é conferido, e letra minúscula seria gravada como veio.
- A leitura do certificado A1 (`common/utils/certificate.go`) confere só o tamanho do documento do titular: 11 ou 14 caracteres.

## Decisões fechadas

1. **Gravação:** sem pontuação e com letras maiúsculas, por `utils.NormalizeDocument`.
2. **Validação:** `utils.IsValidCNPJ`, na criação e na edição. Mensagem "CNPJ inválido", no campo `cnpj`. CNPJ inválido não chega a consultar duplicidade.
3. **Obrigatoriedade não muda:** exigido na Matriz, opcional na vinculada, que sem CNPJ grava `NULL`.
4. **Empresa antiga com CNPJ inválido:** continua aparecendo e funcionando, mas só é salva de novo depois de corrigida, inclusive para desativar. É a mesma regra de Clientes e Fornecedores. Envio e remoção do logo não passam por essa conferência.
5. **Duplicidade:** o mesmo CNPJ com ou sem pontuação, em maiúsculas ou minúsculas, é o mesmo. Na edição, o próprio CNPJ não conta.
6. **Certificado A1:** o documento do titular é normalizado e aceito se tiver 11 dígitos (CPF) ou 12 letras ou números e 2 dígitos (CNPJ). Fora disso, como hoje: nome inteiro e documento vazio, sem recusar o certificado. **Não** conferir dígito verificador: é só informação para o usuário comparar, e o upload nunca é bloqueado por isso.
7. **Sem mudança de banco:** a coluna tem 20 caracteres e o índice único já serve. Nenhuma migração e nenhuma alteração em dados existentes.

## O que entra

- `validator/company_validator.go` e `service/company_service.go`: decisões 1 a 5, com a normalização e a conferência num lugar só para criar e editar.
- `common/utils/certificate.go`: decisão 6.
- Procurar outros usos do CNPJ de empresa que suponham só números e ajustar os que houver.
- Comentários e Swagger que ainda digam que o CNPJ tem só dígitos.
- **Testes:** os atuais usam CNPJ com dígito inválido; trocar por válidos, sem afrouxar o que cada um verifica. Novos: com letras aceito (com máscara e em minúsculas), dígito errado recusado no campo `cnpj` ao criar e ao editar, duplicidade com letras, vinculada sem CNPJ, empresa antiga com CNPJ inválido, e titular do certificado com CNPJ numérico, com letras, CPF e fora do padrão.
- **Documentação:** `CLAUDE.md` e `GEMINI.md` (menos de 24.000 bytes) dizem que Empresas ainda não aceita letras: atualizar, sem dizer que a tela já aceita.

## O que fica de fora

- Qualquer alteração em `Frontend/`: máscara, schema e a comparação do certificado na tela são a tarefa seguinte.
- Consulta de CNPJ na Receita, CNPJ com letras em outros documentos (`document`) e regras fiscais.
- Quem alterou o cliente (VND-003).

## Critérios de aceite

1. Matriz com `12.ABC.345/01DE-35`, ou o mesmo em minúsculas, é criada e grava `12ABC34501DE35`.
2. CNPJ numérico válido continua aceito, com ou sem máscara.
3. Dígito verificador errado, letra nos dois últimos caracteres e todos os caracteres iguais são recusados com erro em `cnpj`, ao criar e ao editar.
4. O mesmo CNPJ em outra empresa ativa é recusado em qualquer forma de escrita; o de empresa excluída fica livre.
5. Matriz sem CNPJ é recusada; duas vinculadas sem CNPJ são aceitas.
6. Empresa antiga com CNPJ inválido é listada e consultada; ao salvar, o erro aponta `cnpj`; com o CNPJ corrigido, salva.
7. Certificado com titular de CNPJ com letras devolve nome e documento separados; o fora do padrão continua aceito.

## Verificação

Em `Backend/`, com `TEST_DATABASE_URL` apontando para um banco terminado em `_test`, nunca o de desenvolvimento:

```powershell
go vet work
go test work
```

Informe se os testes de banco rodaram ou foram ignorados. Confira também `.\run_services.bat compilar`, se os serviços estiverem parados; não encerre os do usuário.

**A tarefa de frontend (CFG-065 a CFG-068) pode estar em andamento na mesma pasta.** Não toque em `Frontend/` nem em `TASK_FRONTEND.md`, e em `GEMINI.md`, `PROXIMA_VERSAO.md` e `BACKLOG.md` altere só as linhas desta tarefa.

Ao terminar: linha do CFG-058 (backend) no `PROXIMA_VERSAO.md` e a nota `(backend implementado, aguardando teste)` no item do `BACKLOG.md`, mantendo `[ ]`.

## Andamento

### Resumo Executor: rodada 1 (26/12/2026)
- **Feito:** todos os itens de "O que entra". O CNPJ é normalizado no começo de `CreateCompany` e `UpdateCompany`, e uma função só (`validateCNPJ`) confere obrigatoriedade, dígito verificador e duplicidade nos dois casos. O titular do certificado é normalizado e só o formato é conferido.
- **Outros usos do CNPJ de empresa:** procurei em todo o `Backend/`; nenhum supõe só números. Nenhum comentário nem o Swagger dizia que o CNPJ de empresa tem só dígitos, por isso o Swagger não mudou.
- **Arquivos alterados:**
  - `api.core`: `validator/company_validator.go`, `service/company_service.go`, `repository/company_repository.go` (saiu `ExistsByCNPJ`, que ficou sem uso) e comentário em `domain/company.go`
  - `common/utils`: `certificate.go` e `document.go` (a conferência de formato virou uma função usada pelos dois; `IsValidCNPJ` não mudou de resultado)
  - testes: `certificate_test.go` (novo), `company_service_test.go`, e só a troca por CNPJs válidos em `company_fiscal_config_service_test.go` e `mail_config_service_test.go`
  - `CLAUDE.md`, `GEMINI.md`, `PROXIMA_VERSAO.md`, `BACKLOG.md`
- **Validação:** `go build work` e `go vet work` sem erros. Testes de todos os módulos do `go.work`, executados por módulo em paralelo em vez de `go test work`: 199 aprovados, nenhum ignorado; os de banco **rodaram** em Postgres descartável.
- **Não verificado / avisos:**
  - `run_services.bat compilar` não foi executado: os serviços do usuário estavam abertos.
  - Certificado com letras no titular foi testado pela leitura do nome do titular, não com um arquivo `.pfx` real desse tipo.
  - Empresa do banco de desenvolvimento com CNPJ fictício só poderá ser editada ou desativada depois de receber um CNPJ válido.

### Resumo Revisor: rodada 1 (26/12/2026): APROVADO
- **Conferido:** escopo, as 7 decisões e os 7 critérios de aceite. Normalização antes da validação e da gravação, e uma conferência só para criar e editar; CNPJ inválido não consulta duplicidade; vinculada sem CNPJ continua gravando `NULL`; o logo não passa pela conferência; o titular do certificado tem só o formato conferido e nunca bloqueia o upload. `IsValidCNPJ`, usada também por Clientes e Fornecedores, mantém a mesma regra.
- **Banco e API:** nenhuma migração, coluna, índice, rota ou permissão mudou. `ExistsByCNPJ` saiu sem deixar uso.
- **Testes:** nos antigos mudaram os CNPJs, agora válidos, e um deles ficou mais rigoroso (confere também a mensagem); nenhuma verificação foi afrouxada. Os novos cobrem os casos pedidos na tarefa.
- **Documentação:** `CLAUDE.md`, `GEMINI.md` (19.736 bytes), `PROXIMA_VERSAO.md` e `BACKLOG.md` corretos, sem dizer que a tela já aceita letras.
- **Validação:** `go build work` e `go vet work` sem erros; testes de todos os módulos do `go.work`, um processo por módulo em paralelo: 199 aprovados e nenhum ignorado, com os de banco **rodando** em Postgres temporário. Swagger regerado fora do projeto, igual ao do repositório.
- **Não verificado:** `run_services.bat compilar` e certificado `.pfx` real com letras no CNPJ do titular.
- **Para o roteiro do teste:** a tela de empresas ainda só aceita números; CNPJ com letras pela interface depende da tarefa de frontend. Empresa com CNPJ fictício precisa de um CNPJ válido para ser salva ou desativada.
- Há mudanças sem commit em `Frontend/` e na documentação dela, de outra tarefa; não foram revisadas.

### Resumo PO: rodada 1 (26/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos, validador, serviço, leitura do certificado e documentação. `go vet work` e `go test work` passaram aqui, com os testes de banco ignorados (sem `TEST_DATABASE_URL`); os que rodaram foram os do Executor e do Revisor.
- **O teste é junto com a tela de Empresas**, que ainda só aceita números. O roteiro sai quando ela for aprovada. Antes dele, rodar o `run_services.bat` de novo.
