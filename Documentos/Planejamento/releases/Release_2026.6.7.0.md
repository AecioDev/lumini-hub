# Lumini Hub — Release 2026.6.7.0

**Versão do sistema:** 2026.6.7.0 · **Versão do banco de dados:** 6 (colunas novas em `contact` e `address`, tamanhos definidos em campos de contato, endereço e cidade, migrações `0003`, `0004` e `0005`; `dbversion.Required = 6`)
**Tema da versão:** **cadastros de clientes e fornecedores completos** (contatos, endereços, consulta de CEP e cidades), **CNPJ com letras** em todos os cadastros, **leitura do certificado A1** nos formatos atuais e **uso mais ágil das telas** (teclado, avisos e menu do celular).
*Documento gerado em 2026-12-27. Legenda:* ✅ testado · ⚠️ implementado, ainda não testado · ⏳ pendente / não incluído.

---

## 1. Banco de dados

A versão do banco sobe de **5 para 6**. Não há tabela nova; nenhuma tabela ou coluna é removida e nenhum cadastro é reescrito.

| Tabela | Mudança | Detalhe |
|---|---|---|
| `contact` | coluna ✅ | `is_primary` (contato principal da lista). |
| `contact` | tamanho ✅ | `contact` e `name` passam a ter limite de 100 caracteres. |
| `contact` | índice ✅ | Migração `0003`: o contato deixa de ser único na tabela inteira (`uni_contact_contact`), e só o **celular** é único **entre clientes** não excluídos (`idx_contact_customer_mobile`). |
| `address` | colunas ✅ | `complement` (100) e `is_primary` (endereço principal da lista). |
| `address` | tamanho ✅ | `street` (150), `number` (20) e `neighborhood` (100). |
| `customers` | índice ✅ | Migração `0003`: o documento continua único (`idx_customers_document_number`), mas vários clientes podem ficar sem documento. |
| `city` | índice ✅ | Migração `0004`: `ibge_code` aceita vazio e é único só quando preenchido (`idx_city_ibge_code`, no lugar de `uni_city_ibge_code`). |
| `city` | tamanho ✅ | `name` (100) e `ibge_code` (7). |
| `suppliers` | índice ✅ | Migração `0005`: o documento continua único (`idx_suppliers_document_number`), mas vários fornecedores podem ficar sem documento. |

- **Quem aplica o quê:** as colunas e os tamanhos são do `AutoMigrate` do `api.core`; as migrações SQL e o registro da versão 6 são do `api.auth`. **Os dois precisam subir uma vez com `DB_AUTO_MIGRATE=true`.**
- Com `DB_AUTO_MIGRATE=false`, os serviços **se recusam a subir** até o banco estar na versão 6 e sem migração pendente (ver a seção 5).
- Se já houver algum texto maior que os novos limites, o `api.core` não conclui a atualização: a seção 5 traz a consulta para conferir antes.

---

## 2. Novidades

### 2.1 Clientes (VND-001) ✅
- Telas de **Clientes**: lista com busca única (nome, razão social, documento ou contato, com ou sem máscara), filtros por tipo de pessoa e status, cartões no celular e gaveta de detalhes. Cadastro e edição em página inteira.
- O cliente é gravado junto com os **contatos** (pelo menos um) e os **endereços**, com um principal em cada lista. Excluir o cliente exclui também os contatos e os endereços.
- CPF opcional na pessoa física e CNPJ obrigatório na jurídica, com o dígito verificador conferido. O celular é único entre clientes, e o erro diz de quem ele é.
- Na pessoa física, o nome é um campo só, "Nome completo", gravado no formato "Maria da Silva"; razão social e nome fantasia ficam como digitados. Cadastros antigos se ajustam quando forem salvos de novo.

### 2.2 Fornecedores (COM-001) ✅
- Telas de **Fornecedores**, com os mesmos recursos e as mesmas regras das de Clientes. A diferença é o celular, que pode repetir entre fornecedores.
- Nas listas de Clientes e de Fornecedores, o contato principal mostra também o nome do contato.

### 2.3 CEP e cidades (CFG-040, CFG-062) ✅
- O **CEP** preenche logradouro, bairro e cidade, e cadastra país, estado e cidade quando faltam. Se o CEP não existe ou a consulta está fora do ar, a tela só avisa, e o endereço pode ser preenchido à mão.
- Se logradouro, bairro ou cidade já estiverem preenchidos com outro valor, a tela mostra o endereço encontrado e **pergunta antes de trocar**. Número e complemento nunca mudam.
- A cidade é escolhida numa lista com busca, sem diferenciar acentos, ou **cadastrada na hora**, com o código IBGE opcional. A mesma cidade não se repete no estado.

### 2.4 CNPJ com letras (CFG-058) ✅
- Clientes, Fornecedores e **Empresas** aceitam o novo formato de CNPJ da Receita, além do numérico, com máscara e conferência do dígito verificador na tela e no servidor.
- Em Empresas, CNPJ já usado aparece no próprio campo, e a busca acha o CNPJ com ou sem pontuação. O titular do certificado A1 com CNPJ com letras também é reconhecido.
- Uma empresa antiga com CNPJ inválido continua funcionando, mas só é salva de novo depois de corrigida.

### 2.5 Uso das telas ✅
- **Teclado nos formulários (CFG-065):** Enter vai para o próximo campo e, do último, para o botão Salvar; Ctrl + Enter salva de qualquer campo. A barra de status mostra a dica no computador.
- **Avisos mais visíveis (CFG-066):** borda e leve tom na cor do tipo, nos temas claro e escuro, com o tipo novo "Atenção".
- **Menu do celular (CFG-067):** favoritos em bloco próprio, com a tela atual destacada.
- **Logo (CFG-068):** leva à tela inicial.
- **Listas:** a primeira carga mostra o formato das linhas até os dados chegarem, em vez de "Não há dados".

---

## 3. Correções

- **Certificado A1 (CFG-058)** ✅: o envio do certificado digital era recusado, mesmo com a senha certa, quando o arquivo estava no formato atual ou trazia os certificados da autoridade. Agora os formatos antigo e atual são lidos, e os dados exibidos são sempre os do titular. Senha incorreta e arquivo inválido têm mensagens separadas.
- **Sistema fora do ar (CFG-063)** ✅: o login mostrava "Usuário ou senha inválidos."; agora avisa que o sistema está indisponível, assim como as telas que exibem o erro da API.
- **Subida simultânea dos serviços (CFG-040)** ✅: o `api.core` podia parar na subida enquanto o `api.auth` aplicava uma migração. Agora um espera o outro, em qualquer ordem.
- **Desativar cliente ou fornecedor pela API (VND-001, COM-001)** ✅: era recusado; agora funciona. A observação volta na consulta, e documento repetido aponta o campo certo.
- **E-mail repetido nos contatos (VND-004)** ✅: o mesmo e-mail não é aceito duas vezes na lista de contatos do mesmo cliente ou fornecedor, sem diferenciar maiúsculas, com o erro no item repetido. O telefone fixo pode repetir.
- **Quem alterou o cliente (VND-003)** ✅: a edição de cliente passa a gravar o usuário, como a de fornecedor.
- **Iniciais nos nomes (COM-001)** ✅: "J.R. SOUZA" vira "J.R. Souza", e não mais "J.r. Souza".

---

## 4. Infraestrutura

- **Rotas novas no gateway**, para o `api.core`: `/api/cep` e `/api/cities`, que exigem só o login. Swagger regerado.
- O `api.core` passa a consultar um **serviço externo de CEP** (`viacep.com.br`, por HTTPS), com limite de 5 segundos por consulta.
- O `AutoMigrate` do `api.core` usa a mesma trava das migrações SQL do `api.auth`.
- Pacote novo `common/pkcs12` (leitura do certificado A1), cópia adaptada da `go-pkcs12` v0.8.0, com licença própria. Conferido em 2026-12-27: a v0.8.0 ainda é a versão mais recente da original (CFG-069).
- Desenvolvimento: `run_services.bat` compila os serviços sempre nos mesmos arquivos e só os abre se todos compilarem (CFG-061) ✅; removido o `Backend/build.bat`, que não era mais usado.
- Nenhuma mudança nos Dockerfiles, no `docker-compose.prod.yml` nem no Caddy.

---

## 5. Configuração necessária no servidor

- **Antes de atualizar:** faça uma cópia do banco (ainda não há backup automático, CFG-071) e confira se algum texto passa dos novos limites. A consulta deve devolver **zero em todas as colunas**; se não, ajuste os cadastros antes:

```sql
SELECT
  (SELECT count(*) FROM contact WHERE length(contact) > 100 OR length(name) > 100) AS contatos,
  (SELECT count(*) FROM address WHERE length(street) > 150 OR length(number) > 20 OR length(neighborhood) > 100) AS enderecos,
  (SELECT count(*) FROM city WHERE length(name) > 100 OR length(ibge_code) > 7) AS cidades;
```

- **Atualizar o código, reconstruir as imagens e reiniciar** `gateway`, `api-auth`, `api-core` e `web`. Sem recriar o banco: os dados são mantidos.
- **Banco:** com `DB_AUTO_MIGRATE=true`, tudo é aplicado no boot. Com `DB_AUTO_MIGRATE=false`, suba o `api-auth` **e** o `api-core` uma vez com a variável ligada, confira os logs dos dois e volte a variável para `false`. Subir só o `api-auth` não basta: ele registra a versão 6, mas as colunas novas são criadas pelo `api-core`.
- **Rede:** o `api-core` precisa de saída para a internet (HTTPS) até `viacep.com.br`. Sem ela, só a consulta de CEP falha, com aviso ao usuário.
- **Variáveis de ambiente:** nenhuma nova.
- Depois de subir, a barra de status deve mostrar "Versão 2026.6.7.0 - BD v6".

---

## 6. Arquivos principais alterados / criados

**Biblioteca comum (`Backend/common`):** `dbversion/` (`dbversion.go`, `migrations.go`, `migrations/0003_vnd001_clientes_documento_e_celular.sql`, `migrations/0004_cfg040_cidade_sem_codigo_ibge.sql`, `migrations/0005_com001_fornecedor_sem_documento.sql`), `pkcs12/` (novo), `utils/` (`certificate.go`, `document.go`, `name.go`).
**api.core:** `main.go`, `internal/domain/` (`address.go`, `city.go`, `company.go`, `contact.go`, `customer.go`, `person.go`, `supplier.go`), `internal/service/` (`cep_service.go`, `city_service.go`, `customer_service.go`, `supplier_service.go`, `person_lists.go`, `company_service.go`, `company_fiscal_config_service.go`), `internal/repository/` (`geography_repository.go`, `address_repository.go`, `contact_repository.go`, `person_query.go`, `customer_repository.go`, `supplier_repository.go`, `company_repository.go`), `internal/handlers/` (`cep.go`, `cities.go`, `customers.go`, `suppliers.go`), `internal/validator/`, `internal/routes/routes.go`.
**api.gateway:** `main.go`, `docs/` (Swagger regerado).
**Frontend:** `pages/customers/`, `pages/suppliers/`, `pages/auth/LoginPage.tsx`, `pages/settings/`, `components/person/`, `components/address-contact/`, `components/common/` (`KeyboardForm.tsx`, `MaskedInput.tsx`, `ResponsiveTable.tsx`), `components/companies/`, `components/layout/`, `hooks/useFeedback.ts`, `schemas/`, `services/` (`cep`, `cities`, `customers`, `suppliers`), `theme/antd-theme.ts`, `types/`, `utils/`, `routes/router.tsx`.
**Desenvolvimento e deploy:** `Backend/run_services.bat`, `deploy/.env.example` (só o texto de exemplo); removido `Backend/build.bat`.

---

## 7. Pendências conhecidas (próximas versões)

| Item | Situação |
|---|---|
| **CFG-071** Backup automático do banco, criptografado e guardado fora do servidor | ⏳ |
| **CFG-043** HTTPS e domínio no ambiente de testes | ⏳ Hoje o acesso é por IP, em HTTP |
| **CFG-073** Limite de registros por página no servidor | ⏳ |
| **CFG-072** Registro de acessos (login, falha de login e saída) na Auditoria | ⏳ |
| **CFG-064** Aviso "Sistema indisponível" também nos carregamentos com texto fixo (Usuários, Perfis, Empresas e outras telas) | ⏳ |
| **CFG-040** Estado do documento (`Document.StateID`) opcional; o restante do item está nesta versão | ⏳ |
| **CFG-074 / CFG-075** Carregar cada tela só quando aberta e cache dos arquivos no navegador | ⏳ |
| **CFG-069** Acompanhar as correções de segurança da biblioteca do certificado A1 | ⏳ Conferir a cada release |
| **CFG-055** Bloqueio de conta por tentativas de login | ⏳ a decidir |
| **INT-001** Integrações, Fase 2 | ⏳ pausado |
