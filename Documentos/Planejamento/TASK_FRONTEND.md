# Tarefa de frontend: CNPJ com letras em Empresas e e-mail repetido nos contatos

- **Sprint:** 1
- **Situação:** Concluída (rodada 1)
- **IDs:** CFG-058 (tela de Empresas) e VND-004 (tela)
- **Escrita em:** 26/12/2026
- **Áreas:** `.claude/rules/frontend.md`
- **Depende de:** backend do CFG-058, aprovado e em commit (`1257c7b`). O backend do VND-004 está em `TASK_BACKEND.md` e pode andar ao mesmo tempo; a tela não precisa esperar por ele

## Objetivo

Cadastrar empresas com o novo CNPJ da Receita, com máscara e validação iguais às de Clientes e Fornecedores, e não aceitar o mesmo e-mail duas vezes na lista de contatos de um cadastro.

## Situação atual

- O CNPJ de empresa é um campo de texto sem máscara, e a tela só confere se está preenchido na Matriz.
- A lista de empresas mostra o CNPJ sem pontuação, e a busca só o acha digitado do mesmo jeito.
- A comparação do certificado com o CNPJ da empresa usa só os números: ignora as letras e pode dizer que confere quando não confere.
- Na lista de contatos, só o celular repetido é recusado.

## O que entra

### Empresas (CFG-058)
- **Campo CNPJ:** `MaskedInput` com `maskCNPJ` e `normalizeDocument`, como em `PersonForm`. O formulário guarda e envia sem pontuação, com letras maiúsculas. O texto de ajuda da vinculada ("Deixe em branco...") continua.
- **Validação:** `isValidCNPJ` no `company-schema.ts`, com "CNPJ inválido". Continua obrigatório só na Matriz; vazio é aceito na vinculada.
- **Erro da API** no cadastro e na edição (ex.: "CNPJ já está em uso"): aparece no campo certo, por `getApiFieldErrors`, além do aviso. Se a gravação falhar, o logo pendente continua sem ser enviado, como hoje.
- **Empresa antiga com CNPJ inválido:** a tela abre com o valor atual, e ao salvar o erro aparece no CNPJ.
- **Lista:** CNPJ com máscara na tabela e nos cartões. A busca acha o CNPJ com ou sem pontuação, em maiúsculas ou minúsculas, inteiro ou em parte. Busca só com pontuação não pode trazer tudo.
- **Certificado:** a comparação com o CNPJ da empresa usa `normalizeDocument`, com as letras.
- Vale também para o cadastro da primeira empresa (`CompanySelectionGate`), que usa o mesmo formulário.

### E-mail repetido (VND-004), em Clientes e Fornecedores
- No `contactsSchema`: o mesmo e-mail duas vezes na lista é recusado, sem diferenciar maiúsculas nem espaços nas pontas, com "Este e-mail está repetido na lista de contatos" no item repetido (o segundo em diante).
- O telefone fixo pode repetir na lista. O e-mail repetido em outro cadastro continua aceito.

### Documentação
- `CLAUDE.md` e `GEMINI.md` (menos de 24.000 bytes) dizem que a tela de Empresas ainda só aceita números: atualizar. Regra do e-mail em `frontend.md`, se houver onde.

## O que fica de fora

- `Backend/`, dados fiscais da empresa e consulta de CNPJ na Receita.
- Outras mudanças no layout de Empresas.

## Arquivos esperados

- `schemas/company-schema.ts` e `schemas/address-contact-schema.ts`
- `components/companies/CompaniesTable.tsx`, `forms/CompanyForm.tsx`, `forms/CompanyFiscalConfigForm.tsx`
- `hooks/useCreateCompany.ts` e `pages/settings/companies/EditCompanyPage.tsx`, para o erro no campo

## Critérios de aceite

1. Matriz com `12.ABC.345/01DE-35`, digitado em minúsculas ou colado com pontuação, é salva e aparece com máscara na lista.
2. CNPJ com dígito errado é barrado na tela, no campo. Matriz sem CNPJ também; vinculada sem CNPJ é salva.
3. CNPJ de outra empresa: a mensagem da API aparece no campo do CNPJ, ao criar e ao editar.
4. A busca acha a empresa por `12.ABC`, `12abc` e pelo nome.
5. Certificado com CNPJ de letras diferentes das da empresa aparece como divergente; com o mesmo, confere.
6. Enter, Ctrl + Enter, logo e vínculo continuam funcionando no formulário de Empresas.
7. `Contato@x.com` e `contato@X.com` na mesma lista: erro no segundo. Trocando um deles, salva. O mesmo telefone fixo duas vezes é aceito.
8. Tudo funciona no celular, sem nada rolando de lado.

## Verificação

Em `Frontend/`:

```powershell
pnpm build
pnpm lint
```

O uso no navegador é conferido pelo usuário; o Executor informa o que não pôde verificar.

**A tarefa de backend pode estar em andamento na mesma pasta.** Não toque em `Backend/` nem em `TASK_BACKEND.md`, e nos arquivos comuns altere só as linhas desta tarefa.

Ao terminar: linhas do CFG-058 (frontend) e do VND-004 (frontend) no `PROXIMA_VERSAO.md` e a nota `(frontend implementado, aguardando teste)` nos dois itens do `BACKLOG.md`, mantendo `[ ]`.

## Andamento

### Resumo Executor: rodada 1 (26/12/2026)
- **CFG-058, campo:** CNPJ com `MaskedInput` e `isValidCNPJ`; guarda e envia sem pontuação, em maiúsculas. Obrigatório só na Matriz. Vale para o cadastro, a edição e a primeira empresa.
- **CFG-058, erro da API:** o `CompanyForm` marca o campo que a API apontar (CNPJ, razão social, nome fantasia ou vínculo), além do aviso. Para isso, o `useCreateCompany` passou a repassar o erro. O logo pendente continua sem ser enviado quando a gravação falha.
- **CFG-058, lista e certificado:** CNPJ com máscara na tabela e nos cartões; a busca o acha com ou sem pontuação, em maiúsculas ou minúsculas, e só pontuação não acha CNPJ nenhum. A comparação do certificado usa as letras.
- **VND-004:** e-mail repetido recusado no `contactsSchema`, do segundo em diante; ao corrigir qualquer um dos dois, o erro sai. O telefone fixo pode repetir.
- **Corrigido junto:** as duas telas que criam empresa não devolviam a promessa da gravação, então a proteção do `KeyboardForm` contra gravar duas vezes (CFG-065) não valia por completo nelas. Agora vale.
- **Arquivos alterados:** `company-schema.ts`, `address-contact-schema.ts`, `CompaniesTable.tsx`, `CompanyForm.tsx`, `CompanyFiscalConfigForm.tsx`, `CompanySelectionGate.tsx`, `ContactsFields.tsx` (só comentário), `useCreateCompany.ts`, `CreateCompanyPage.tsx`, `EditCompanyPage.tsx`, `CLAUDE.md`, `GEMINI.md`, `frontend.md`, `PROXIMA_VERSAO.md`, `BACKLOG.md` e este arquivo.
- **Validação:** `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. 53 testes temporários (jsdom, API simulada, fora do repositório) passaram: os 45 anteriores e 8 novos, de criar, editar, primeira empresa, logo, lista e busca (tabela e cartões), certificado e contatos.
- **Não verificado / avisos:**
  - Nada foi visto no navegador nem com a API real, inclusive o celular.
  - Se a Matriz sem CNPJ der erro e a pessoa escolher um vínculo, a mensagem "CNPJ é obrigatório" continua no campo até salvar de novo ou mexer no CNPJ. Não impede salvar, e já era assim.

### Resumo Revisor: rodada 1 (27/12/2026): APROVADO
- **CFG-058, campo e validação:** de acordo. Máscara e regra iguais às de Clientes e Fornecedores; digitado em minúsculas ou colado com pontuação, vai sem pontuação e em maiúsculas. Dígito errado e Matriz sem CNPJ são barrados no campo; vinculada sem CNPJ passa. Empresa antiga com CNPJ inválido abre com o valor atual e dá o erro ao salvar.
- **CFG-058, erro da API:** "CNPJ já está em uso" aparece no campo ao criar, ao editar e na primeira empresa; os nomes dos campos conferem com os do backend. Com a gravação recusada, o logo pendente não é enviado e continua selecionado.
- **CFG-058, lista e certificado:** CNPJ com máscara na tabela e nos cartões; a busca acha com ou sem pontuação, em minúsculas, em parte e pelo nome, e só pontuação não traz nada. Certificado com letras diferentes diverge; com o mesmo CNPJ, confere.
- **VND-004:** de acordo em Clientes e em Fornecedores. O erro fica do segundo e-mail em diante, sem diferenciar maiúsculas nem espaços nas pontas; trocar qualquer um dos dois resolve, e os IDs dos contatos se mantêm. Telefone fixo repetido é aceito, e celular repetido continua barrado.
- **Corrigido junto pelo Executor:** devolver a promessa da gravação nas duas telas que criam empresa. É necessário para o erro no campo e cabe na tarefa; o envio repetido durante a gravação cria uma empresa só.
- **Conferido também:** escopo, `BACKLOG.md` em `[ ]` com as notas, `PROXIMA_VERSAO.md`, `CLAUDE.md`, `frontend.md` e `GEMINI.md` (19.657 bytes). `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. Testes próprios fora do repositório (jsdom, API simulada): 41 novos passaram, e os 244 das tarefas anteriores foram repetidos e passaram. Há mudanças no `Backend/` (VND-003 e VND-004), de outra tarefa, não revisadas.
- **Aviso, sem correção pedida:** a mensagem "CNPJ é obrigatório" que fica no campo depois de escolher um vínculo, citada pelo Executor, já era assim e não impede salvar.
- **Para o teste do usuário (não verificado no navegador nem com a API real):** cadastro, lista e busca de Empresas no computador e no celular; CNPJ de outra empresa, ao criar e ao editar; certificado de verdade; e-mail repetido em Clientes e em Fornecedores.

### Resumo PO: rodada 1 (27/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos e código. `pnpm build` passou e `pnpm lint` ficou com 0 erros. A mensagem "CNPJ é obrigatório" que fica até salvar de novo está aceita.
- **Antes de testar:** fechar as janelas dos serviços e rodar o `run_services.bat`.
- **Roteiro, no computador:**
  1. Nova empresa com `12.abc.345/01de-35`, digitado em minúsculas: fica em maiúsculas e com máscara, salva e aparece assim na lista.
  2. CNPJ com o último dígito errado: barrado no campo. Matriz sem CNPJ: barrada. Vinculada sem CNPJ: salva.
  3. CNPJ de outra empresa, ao criar e ao editar: a mensagem aparece no campo.
  4. Buscar por `12.ABC`, `12abc` e pelo nome.
  5. Editar uma empresa antiga: com CNPJ inválido, pede a correção; com válido, salva. Trocar o logo na mesma edição.
  6. Se houver certificado A1 enviado: "Confere" ou "Diverge" conforme o CNPJ da empresa.
  7. Cliente e fornecedor com o mesmo e-mail duas vezes, um em maiúsculas: erro no segundo. Trocando, salva. O mesmo telefone fixo duas vezes: aceita.
  8. O mesmo e-mail em dois clientes: aceita.
- **Roteiro, no celular:** itens 1, 4 e 7, sem nada rolando de lado.

### Resumo PO: rodada 1 (27/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 27/12/2026, no computador e no celular. O envio do certificado falhou por um defeito do backend, que segue na `TASK_BACKEND.md` (T2.1); a comparação com o CNPJ na tela será conferida junto com ele.
