# Tarefa de backend: CNPJ com letras em Empresas e ajustes em Clientes e Fornecedores

- **Sprint:** 1
- **Situação:** Concluída (rodada 4)
- **IDs:** CFG-058 (rodada 1, aprovado e em commit `1257c7b`); VND-004 e VND-003 (rodada 2, na seção "Incluído na rodada 2")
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

## Incluído na rodada 2 (26/12/2026, aprovado pelo usuário)

O CFG-058 está pronto e não muda. Entram só estes dois ajustes:

### E-mail repetido na lista de contatos (VND-004)
- Em `validateContacts`, para clientes e fornecedores: o mesmo e-mail duas vezes na lista do mesmo cadastro é recusado, sem diferenciar maiúsculas nem espaços nas pontas. Erro em `contacts.N.contact` do item repetido (o segundo em diante): "este e-mail está repetido na lista de contatos".
- E-mail inválido só recebe o erro de inválido. O e-mail continua gravado como digitado.
- O telefone fixo pode repetir na lista, e o mesmo e-mail pode estar em cadastros diferentes. A regra do celular não muda.
- Cadastro antigo com e-mail repetido continua sendo consultado; só é salvo de novo depois de corrigido. Sem índice, migração ou alteração de dados.

### Quem alterou o cliente (VND-003)
- `UpdateCustomer` recebe o usuário da requisição e grava `updated_by`, como `UpdateSupplier` já faz. O `created_by` não muda na edição.

### Critérios da rodada 2
- A. Criar ou editar cliente e fornecedor com `Contato@x.com` e `contato@X.com` na lista: recusado, com o erro no segundo item.
- B. O mesmo e-mail em dois clientes, e o mesmo telefone fixo duas vezes na lista, são aceitos.
- C. Trocar o e-mail repetido por outro, na mesma edição, salva.
- D. Cliente criado por um usuário e editado por outro: `updated_by` é o segundo e `created_by` continua o primeiro.
- Testes para os quatro. Linhas do VND-004 (backend) e do VND-003 no `PROXIMA_VERSAO.md` e a nota no `BACKLOG.md`, como na rodada 1.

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

**A tarefa de frontend pode estar em andamento na mesma pasta.** Não toque em `Frontend/` nem em `TASK_FRONTEND.md`, e em `GEMINI.md`, `PROXIMA_VERSAO.md` e `BACKLOG.md` altere só as linhas desta tarefa.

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

### Resumo Executor: rodada 2 (26/12/2026)
- **VND-004:** `validateContacts` recusa o e-mail repetido na lista, para clientes e fornecedores, do segundo em diante, em `contacts.N.contact`. A comparação é em minúsculas e sem espaços nas pontas; a gravação continua como digitada. Inválido só recebe o erro de inválido.
- **VND-003:** `UpdateCustomer` recebe o usuário da requisição e grava `updated_by`; o `created_by` não muda.
- **Arquivos alterados** (`api.core`):
  - `validator/person_lists_validator.go`, `service/customer_service.go`, `handlers/customers.go`
  - testes novos: `service/person_rules_test.go` (critérios A, B e C, nos dois cadastros, com um cadastro antigo repetido) e `handlers/customers_test.go` (critério D, pela requisição)
  - `customer_service_test.go` e `customer_lists_test.go`: só o usuário acrescentado nas chamadas de `UpdateCustomer`
  - `PROXIMA_VERSAO.md` e `BACKLOG.md`
- **Validação:** `go build work` e `go vet work` sem erros. Testes de todos os módulos do `go.work`, um processo por módulo em paralelo: 201 aprovados e nenhum ignorado; os de banco **rodaram** em Postgres descartável.
- **Sem mudança** de banco, rota, Swagger ou no código do CFG-058.
- **Não verificado:** `run_services.bat compilar`, para não interferir nos serviços do usuário.

### Resumo Revisor: rodada 2 (26/12/2026): APROVADO
- **VND-004:** a regra está no validador comum e vale para clientes e fornecedores, ao criar e ao editar. O erro sai em `contacts.N.contact` do segundo em diante, com a mensagem pedida; e-mail inválido só recebe o erro de inválido, e a gravação continua como digitada. As regras do celular e do telefone fixo não mudaram.
- **VND-003:** o usuário vem da sessão, não do corpo da requisição, e é gravado em `updated_by` na mesma transação; `created_by` não muda. Igual ao fornecedor.
- **Critérios A a D:** atendidos e cobertos por testes que passaram. Nos testes antigos só entrou o usuário nas chamadas de `UpdateCustomer`.
- **Escopo:** sem mudança de banco, rota, permissão ou Swagger, e nada alterado no código do CFG-058. `PROXIMA_VERSAO.md` e `BACKLOG.md` corretos, com os itens em `[ ]`.
- **Validação:** `go build work` e `go vet work` sem erros; testes de todos os módulos do `go.work`, um processo por módulo em paralelo: 201 aprovados e nenhum ignorado, com os de banco **rodando** em Postgres temporário. Swagger regerado fora do projeto, igual ao do repositório.
- **Não verificado:** `run_services.bat compilar`.
- **Para o roteiro do teste:** cadastro antigo com e-mail repetido só é salvo depois de corrigido. Cliente editado antes desta versão continua sem `updated_by` até a próxima edição.
- Há mudanças sem commit em `Frontend/` e na documentação dela, de outra tarefa; não foram revisadas.

### Resumo PO: rodada 2 (27/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos e código do VND-004 e do VND-003. `go vet work` e `go test work` passaram aqui, com os testes de banco ignorados (sem `TEST_DATABASE_URL`); os que rodaram foram os do Executor e do Revisor.
- **Roteiro:** o mesmo da `TASK_FRONTEND.md`, que inclui o CFG-058 e o VND-004. O VND-003 não aparece em nenhuma tela: fica pelo teste automático (critério D).

### Resumo PO: rodada 2 (27/12/2026): CORREÇÕES DO TESTE
- **Testado pelo usuário e certo, no computador e no celular:** CFG-058 (fora o certificado) e VND-004. O VND-003 fica pelo teste automático.
- **T2.1** Enviar um certificado A1 com a senha certa devolve 400, "senha incorreta ou arquivo inválido" → o certificado deve ser lido e gravado.
  - **Causa provável, reproduzida pelo PO com certificados fictícios:** `golang.org/x/crypto/pkcs12` (`Decode`) só lê o formato antigo e com um certificado só. Com a senha certa, recusou o arquivo que traz também a cadeia da autoridade ("expected exactly two safe bags") e o do formato atual, com SHA-256 e AES ("unknown digest algorithm"). O arquivo do usuário não foi examinado. É defeito antigo, de antes do CFG-058.
  - **Correção:** em `common/utils/certificate.go`, ler os dois formatos, com ou sem a cadeia. Sugestão: `software.sslmate.com/src/go-pkcs12` (`DecodeChain`), que o PO não testou; confira a licença e a manutenção antes de adotar. Sem uso, a biblioteca atual sai do código.
  - **Titular:** com cadeia, usar o certificado que corresponde à chave privada, não supor que é o primeiro. Vencimento, nome e documento saem dele, nunca da autoridade.
  - **Mensagens separadas:** senha errada, em `password`: "senha do certificado incorreta". Arquivo que não é certificado, sem chave privada ou em formato não aceito, em `certificate`: "arquivo de certificado inválido ou em formato não aceito".
  - **Log do servidor:** nas falhas de leitura, registrar o motivo técnico, sem a senha nem o conteúdo do arquivo. Conferir que a senha também não vai para o `system_logs`.
  - **Testes:** com certificados fictícios, gerados no próprio teste ou em `testdata`: formato antigo e atual, cada um com e sem cadeia; cadeia com a autoridade antes do titular; senha errada nos dois formatos; arquivo que não é certificado. Nunca usar certificado ou senha reais.
  - Sem mudança de banco, rota ou tela. Linha no `PROXIMA_VERSAO.md`, em correções.

### Resumo Executor: rodada 3 (27/12/2026)
- **T2.1, feito:** o certificado A1 é lido nos formatos antigo e atual, com ou sem a cadeia.
  - **Titular:** é o certificado que corresponde à chave privada, em qualquer posição do arquivo. Se nenhum corresponder, o arquivo é recusado.
  - **Mensagens:** as duas pedidas, em `password` e em `certificate`. A tela já mostra o texto que a API devolve.
  - **Log:** cada falha grava `[certificado] configuração fiscal N:` com o motivo técnico, sem a senha nem o conteúdo do arquivo.
  - **`system_logs`:** conferido, sem alteração no código. A rota do certificado não guarda conteúdo; entrou um teste que garante isso.
- **Biblioteca:** `software.sslmate.com/src/go-pkcs12` v0.8.0 no lugar de `golang.org/x/crypto/pkcs12`. Licença BSD de 3 cláusulas; é a continuação da anterior, que está congelada, e só depende do `golang.org/x/crypto`, já usado.
- **Arquivos alterados:** `common/utils/certificate.go`, `common/go.mod` e `go.sum`, `api.core/internal/service/company_fiscal_config_service.go`; testes em `certificate_test.go`, `company_fiscal_config_service_test.go` (arquivo inválido passa a apontar `certificate`) e `common/middlewares/logger_test.go`; `PROXIMA_VERSAO.md` e `BACKLOG.md`.
- **Validação:** `go build work` e `go vet work` sem erros. Testes de todos os módulos do `go.work`, um processo por módulo em paralelo: 203 aprovados e nenhum ignorado; os de banco **rodaram** em Postgres descartável. O `main.go` dos quatro serviços compila sozinho, em pasta temporária.
- **Conferência extra, fora do repositório:** lidos também arquivos fictícios gerados pelo OpenSSL (antigo e atual, com e sem cadeia) e pelo Windows, porque nos testes a mesma biblioteca gera e lê.
- **Não verificado / avisos:**
  - O arquivo real do usuário não foi examinado. Se ainda for recusado, a linha `[certificado]` na janela do `api.core` diz o motivo.
  - Limite da biblioteca: arquivo em codificação BER, incomum, continua recusado, agora como formato não aceito.
  - `run_services.bat compilar` não foi executado, para não interferir nos serviços do usuário.
  - Dependência nova: a primeira compilação em outra máquina, inclusive no servidor, precisa de internet para baixá-la.

### Resumo Revisor: rodada 3 (27/12/2026): APROVADO
- **Titular com cadeia:** o certificado é escolhido pela chave pública igual à da chave privada do arquivo, em qualquer posição. Nome, documento e vencimento saem só dele; sem correspondência, o arquivo é recusado, e nunca se usa o da autoridade.
- **Mensagens:** as duas pedidas, em `password` e em `certificate`, sem detalhe técnico na resposta. A tela atual mostra o texto da API sem precisar mudar.
- **Log:** só o ID da configuração e o motivo técnico. Li as mensagens de erro da biblioteca: nenhuma inclui a senha. A rota não guarda conteúdo no `system_logs`, e há teste para isso.
- **Biblioteca:** licença BSD de 3 cláusulas confirmada. Exige Go 1.26, que o `go.work` e o `Dockerfile.backend` já usam. A anterior saiu do código.
- **Conferência própria, fora do projeto:** arquivos fictícios do OpenSSL com chave RSA (os testes usam só ECDSA), nos formatos antigo e atual, com e sem cadeia: titular certo nos quatro, senha errada reconhecida em todos e arquivo sem chave privada recusado.
- **Validação:** `go build work` e `go vet work` sem erros; o `main.go` dos quatro serviços compila sozinho; 203 testes aprovados e nenhum ignorado, um processo por módulo em paralelo, com os de banco **rodando** em Postgres temporário. Swagger regerado fora do projeto, igual ao do repositório.
- **Escopo:** sem mudança de banco, rota ou tela; `PROXIMA_VERSAO.md` e `BACKLOG.md` corretos.
- **Não verificado:** o arquivo real do usuário, `run_services.bat compilar` e a imagem Docker.
- **Para o roteiro do teste:** rodar o `run_services.bat` de novo e reenviar o certificado A1. Se for recusado, a linha `[certificado]` na janela do `api.core` traz o motivo, sem a senha.

### Resumo PO: rodada 3 (27/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos, leitura do certificado, mensagens e log. `go vet work` e `go test work` passaram aqui, com os testes de banco ignorados (sem `TEST_DATABASE_URL`); os de certificado rodaram e passaram.
- **Para o release:** a dependência nova é baixada na primeira compilação do servidor, que precisa de internet.
- **Roteiro:**
  1. Fechar as janelas dos serviços e rodar o `run_services.bat`.
  2. Empresas, editar, aba fiscal: enviar o certificado com a senha certa. Grava e mostra titular, documento e vencimento da empresa, não da autoridade.
  3. A tela diz "Confere" se o documento for o CNPJ da empresa, ou "Diverge" se não for.
  4. Enviar de novo com a senha errada: "senha do certificado incorreta", e o certificado gravado continua.
  5. Enviar outro arquivo qualquer renomeado para `.pfx`: "arquivo de certificado inválido ou em formato não aceito".
  6. Se o certificado certo ainda for recusado: copiar a linha `[certificado]` da janela do `api.core`, que não traz a senha.

### Resumo PO: rodada 3 (27/12/2026): CORREÇÕES DO TESTE
- **Testado pelo usuário:** um certificado real foi enviado e gravado. Um segundo, também real, é recusado.
- **T3.1** O segundo certificado devolve "arquivo de certificado inválido ou em formato não aceito" → deve ser lido e gravado. Motivo no log: `pkcs12: error reading P12 data: asn1: syntax error: indefinite length found (not DER)`. O arquivo está em codificação BER, o limite avisado na rodada 3; não é incomum na prática, porque já apareceu no segundo certificado testado.
  - **Cuidado, visto pelo PO no código da biblioteca (`getSafeContents`):** a senha é conferida por um resumo (MAC) calculado sobre os bytes originais da parte interna, e só depois essa parte é interpretada, também em DER. Converter só a parte de fora pode falhar de novo na de dentro; converter tudo antes muda os bytes e faz a senha certa parecer errada. O conteúdo já decifrado também pode vir em BER.
  - **Caminho sugerido, não testado:** converter BER em DER em cada etapa da leitura, depois de conferir o MAC sobre os bytes originais. Isso pede uma cópia pequena da parte de leitura da biblioteca dentro de `common/`, com a licença BSD e o aviso de origem, ou outra biblioteca que já leia BER. O Executor escolhe e justifica; se a cópia for o caminho, a dependência sai do `go.mod`, se ficar sem uso.
  - **Conversor seguro:** o arquivo vem de fora. Limitar a profundidade e o tamanho, e devolver erro, nunca `panic` nem laço sem fim, com arquivo truncado ou malformado.
  - **O arquivo gravado continua o original**, sem conversão.
  - **Não muda:** DER como hoje, escolha do titular pela chave privada, as duas mensagens e o log sem a senha.
  - **Testes, com certificados fictícios:** BER só por fora, por dentro também e no conteúdo decifrado, com o texto binário dividido em pedaços; formatos antigo e atual; com e sem cadeia; senha errada em BER dá "senha do certificado incorreta"; truncado e malformado dão arquivo inválido. Conferir ao menos um arquivo BER com um programa independente, como o OpenSSL, para provar que é válido.
  - Se não for viável com segurança, parar e explicar no resumo, em vez de entregar uma leitura parcial.

### Resumo Executor: rodada 4 (27/12/2026)
- **T3.1, feito:** o certificado em BER é lido, com o BER por fora, na parte interna e no conteúdo decifrado, inclusive com o texto binário em pedaços.
- **Caminho escolhido:** cópia só da parte de leitura da `go-pkcs12` v0.8.0 em `common/pkcs12`, com a licença BSD e a origem. A biblioteca só lê DER e não oferece separados a conferência da senha e o resto da leitura; não achei motivo para trocar por outra. As diferenças estão listadas no topo de `pkcs12.go`.
- **Cuidado do MAC:** a conversão acontece por camada, no momento de interpretar cada uma, e nunca mexe no conteúdo de um texto binário, só junta os pedaços. Por isso a senha é conferida sobre os bytes originais da parte interna, e só depois ela é convertida.
- **Segurança:** no máximo 1 MB por arquivo, 32 níveis e 5 milhões de iterações da senha. O último limite não foi pedido: sem ele, um arquivo malformado podia prender o servidor por minutos, também na versão anterior.
- **Arquivo gravado:** continua o original, com teste.
- **Dependência:** `go-pkcs12` continua no `go.mod`, usada só nos testes, para gerar os arquivos e comparar. Não entra mais nos executáveis.
- **Arquivos:** novos em `common/pkcs12/` (`ber.go` e `ber_test.go` são nossos; o resto é a cópia) e `testdata/certificado_ber.pfx` (fictício); alterados `common/utils/certificate.go`, `company_fiscal_config_service_test.go`, `CLAUDE.md`, `GEMINI.md` e `PROXIMA_VERSAO.md`. O `BACKLOG.md` já trazia a nota do T3.1.
- **Testes novos:** 40 arquivos (4 formatos, com e sem cadeia, 5 combinações de DER e BER), cada um com senha certa e errada; truncamento em todos os pontos; malformados; iterações demais; e o serviço com um BER.
- **Validação:** `go build work` e `go vet work` sem erros; 209 testes aprovados e nenhum ignorado, um processo por módulo em paralelo, com os de banco **rodando** em Postgres descartável; o `main.go` dos quatro serviços compila sozinho. Teste com entradas aleatórias no conversor: 1,6 milhão de execuções em 30 s, sem falha.
- **OpenSSL, como programa independente:** leu os 30 arquivos dos formatos que a versão instalada (3.2) conhece, 24 deles em BER. Os outros 10 usam PBMAC1, que ela não lê nem em DER.
- **Não verificado / avisos:**
  - O certificado real recusado não foi examinado. Se ainda falhar, a linha `[certificado]` na janela do `api.core` traz o motivo.
  - O certificado em si e a chave RSA dentro do envelope PKCS#8 precisam estar em DER, como é o usual.
  - Correção de segurança na biblioteca original não chega sozinha à cópia: precisa ser trazida à mão.
  - `run_services.bat compilar` não foi executado, para não interferir nos serviços do usuário.

### Resumo Revisor: rodada 4 (27/12/2026): APROVADO
- **Senha em BER:** o MAC é calculado sobre os bytes originais da parte interna; a conversão só junta os pedaços do texto binário, sem interpretar o conteúdo, e a parte interna só é convertida depois da conferência. Senha certa lê, e senha errada ou vazia dá "senha do certificado incorreta".
- **Truncado ou malformado:** tamanhos conferidos antes de cada corte, sem estouro de inteiro, com limite de 1 MB, 32 níveis e 5 milhões de iterações. Em teste próprio, cerca de 890 mil arquivos alterados ao acaso não causaram `panic`, e o mais lento levou 10 ms. Aninhamento sem fim, tamanho gigante e 1 MB de elementos vazios são recusados em até 13 ms. No limite de iterações, a leitura leva de 2 a 3 s.
- **Cópia e licença:** comparei com a `go-pkcs12` v0.8.0 original: `LICENSE` idêntico, avisos de autoria mantidos e origem e mudanças descritas em `pkcs12.go`. Além do descrito ali, só saiu código de gravação ou sem uso. A biblioteca original ficou só nos testes e não entra no executável do `api.core`.
- **OpenSSL:** leu o `certificado_ber.pfx` do projeto e confirmou que ele usa tamanho indefinido e binário em pedaços. A biblioteca original recusa esse arquivo com o mesmo erro do log do usuário.
- **Não mudou:** arquivos DER, titular pela chave privada, mensagens e log. O arquivo gravado continua o original, com teste.
- **Validação:** `go build work` e `go vet work` sem erros; o `main.go` dos quatro serviços compila sozinho; 209 testes aprovados e nenhum ignorado, um processo por módulo em paralelo, com os de banco **rodando** em Postgres temporário. Swagger regerado fora do projeto, igual ao do repositório. Documentação correta (`GEMINI.md` com 19.708 bytes).
- **Não verificado:** o segundo certificado real, `run_services.bat compilar` e a imagem Docker.
- **Para o PO decidir (não impede o teste):**
  - a cópia não recebe sozinha as correções de segurança da original; sugiro um item no `BACKLOG.md` para conferi-la de tempos em tempos;
  - a licença BSD pede o aviso junto também na distribuição do executável. Só importa se o programa compilado for entregue a terceiros.
- **Para o roteiro do teste:** rodar o `run_services.bat` de novo, enviar o certificado que era recusado e reenviar o que já era aceito.

### Resumo PO: rodada 4 (27/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos e o conversor de BER, com os limites. `go vet work` e `go test work` passaram aqui, com os testes de banco ignorados (sem `TEST_DATABASE_URL`).
- **Decisão sobre o aviso:** acompanhar as correções de segurança da biblioteca original virou o CFG-069 no `BACKLOG.md`.
- **Roteiro:**
  1. Fechar as janelas dos serviços e rodar o `run_services.bat`.
  2. Enviar o certificado original que era recusado: grava e mostra titular, documento e vencimento da empresa.
  3. Reenviar o que já era aceito: continua funcionando.
  4. Senha errada com o segundo certificado: "senha do certificado incorreta", e o gravado continua.
  5. Arquivo qualquer renomeado para `.pfx`: "arquivo de certificado inválido ou em formato não aceito".
  6. Se ainda for recusado: copiar a linha `[certificado]` da janela do `api.core`.

### Resumo PO: rodada 4 (27/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 27/12/2026, com os dois certificados reais.
