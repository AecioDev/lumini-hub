# Tarefa de frontend: tela de Fornecedores e CEP que pergunta antes de sobrescrever

- **Sprint:** 1
- **Situação:** Pronta para o Executor (rodada 1)
- **IDs:** COM-001 (frontend) e CFG-062 (CEP)
- **Escrita em:** 26/12/2026
- **Áreas:** `.claude/rules/frontend.md`
- **Depende de:** backend de Fornecedores, aprovado e em commit. Contrato da API: `Backend/microservices/api.core/internal/domain/supplier.go` e o Swagger

## Objetivo

Entregar as telas de Fornecedores com os mesmos recursos das de Clientes, reaproveitando o que já existe, e fazer a consulta de CEP perguntar antes de trocar um endereço já preenchido, nos dois cadastros.

## Decisões fechadas

1. **Rotas:** `/suppliers` (a mesma dos dois itens "Fornecedores" do menu), `/suppliers/create` e `/suppliers/:id/edit`.
2. **Permissões:** `suppliers.view`, `suppliers.create`, `suppliers.edit` e `suppliers.delete`, já existentes.
3. **Regras iguais às de Clientes:** nome completo num campo só na pessoa física; nome fantasia e razão social na jurídica; CPF opcional; CNPJ obrigatório na jurídica, com ou sem letras; pelo menos um contato; endereços opcionais; um principal por lista.
4. **Celular:** pode ser o mesmo de outro fornecedor ou de um cliente. Só não pode repetir na lista do próprio fornecedor, regra que o schema comum já tem.
5. **CEP:** pergunta **só quando for sobrescrever** algo já preenchido. Com os campos vazios, preenche direto.
6. **Sem parte fiscal**, condições de pagamento, categorias ou vínculo com produtos.

## O que entra

### Telas de Fornecedores
- **Lista:** igual à de Clientes: busca única no servidor (`POST /suppliers/filter`, campo `search`), filtros de tipo de pessoa e status, mesmas colunas (a segunda se chama "Fornecedor"), cartões no celular, volta à página anterior quando a exclusão esvazia a última, e ações conforme a permissão. A confirmação de excluir avisa que contatos e endereços também saem.
- **Detalhes:** gaveta com dados, observação, contatos e endereços.
- **Cadastro e edição:** página inteira, em duas abas ("Dados e contatos" e "Endereços"), com os erros da API no campo certo e a aba dele aberta.
- Textos com "fornecedor" em títulos, botões, mensagens e estados de erro (não encontrado, sem permissão). Breadcrumb: "Novo Fornecedor" e "Editar Fornecedor".
- Alinhar `types/supplier.ts` e `supplier-service.ts` ao contrato novo: `contacts`, `addresses`, `notes` no detalhe, `person_type` na edição e `search` no filtro.

### Reaproveitar, sem copiar
- As telas dos dois cadastros são iguais, a não ser por textos, rotas, permissões e service. Extrair de Clientes o que é comum (formulário, valores do formulário, schema, gaveta e lista) para componentes que recebem essas diferenças. O backend fez o mesmo (`domain/person.go`).
- O Executor escolhe a divisão e os nomes. O que não pode: duas cópias da mesma tela, nem mudança de comportamento em Clientes, fora o CEP.
- Contatos, endereços, cidade, máscaras, documento e nome já estão prontos: usar como estão.

### CEP pergunta antes de sobrescrever (`AddressesFields`)
- **Quando pergunta:** a consulta funcionou e pelo menos um entre logradouro, bairro e cidade está preenchido com valor **diferente** do encontrado. A comparação ignora maiúsculas, acentos e espaços a mais. Campo que a consulta trouxe vazio não conta.
- **Quando não pergunta:** campos vazios, valores iguais, ou conteúdo que veio da consulta de um CEP anterior e não foi mexido (hoje já é apagado no início da nova consulta).
- **Edição:** o endereço gravado conta como preenchido. Trocar o CEP dele por outro válido pergunta.
- **A pergunta:** uma confirmação com o CEP consultado e o endereço encontrado (logradouro, bairro e cidade/UF), "Usar este endereço?", com os botões "Usar este endereço" e "Manter o que está". Fechar ou apertar Esc equivale a manter.
- **Usar:** troca logradouro, bairro e cidade pelos encontrados, sem trocar nada por vazio. Número e complemento nunca mudam.
- **Manter:** nenhum campo muda; o CEP continua o digitado, para a pessoa corrigir se for o caso.
- Se o CEP mudar, ou o endereço for removido, enquanto a consulta ou a pergunta estiver aberta, o resultado antigo é descartado. Responder não envia nem perde o formulário.
- Falha e CEP inexistente continuam só como aviso.

### Documentação
- `.claude/rules/frontend.md` e `GEMINI.md` (menos de 24.000 bytes): Fornecedores entre as telas prontas, os componentes comuns aos dois cadastros e a regra nova do CEP.

## O que fica de fora

- Qualquer alteração no `Backend/`. Se algo da API impedir um critério, avisar em vez de contornar.
- Empresas (CFG-058), histórico de compras, importação e exportação.
- Acesso pelo celular na rede local: é configuração de ambiente, tratada no teste. Não mudar o `vite.config.ts`.

## Arquivos esperados

- `types/supplier.ts`, `services/suppliers/supplier-service.ts`
- `pages/suppliers/` e o que for extraído de `components/customers/`, `pages/customers/` e `schemas/customer-schema.ts`
- `components/address-contact/AddressesFields.tsx`
- `routes/router.tsx` e `utils/breadcrumb.ts`

## Critérios de aceite

1. Cadastrar fornecedor físico só com nome e celular; jurídico sem CNPJ é barrado, e com `12.ABC.345/01DE-35` é aceito.
2. Dois fornecedores com o mesmo celular são aceitos; o mesmo celular duas vezes na lista de um deles não.
3. Documento de outro fornecedor: a mensagem aparece no campo do documento.
4. Editar sem mexer em nada preserva observação, contatos e endereços, com os mesmos IDs. Desativar e reativar funciona.
5. A busca acha por nome, razão social, documento e telefone com máscara; os filtros combinam com ela.
6. Botões e rotas respeitam as permissões de fornecedores.
7. CEP com o endereço vazio preenche direto, sem perguntar.
8. CEP com rua, bairro ou cidade preenchidos com outro valor pergunta. "Usar" troca os três; "Manter" não muda nada. Número e complemento ficam iguais nos dois casos.
9. Corrigir um CEP logo depois de outro, sem ter mexido no que veio dele, não pergunta.
10. Clientes continua com o mesmo comportamento, fora a pergunta do CEP.
11. No celular: lista em cartões, formulário em uma coluna e nada rolando de lado, em Fornecedores e em Clientes.

## Verificação

Em `Frontend/`:

```powershell
pnpm build
pnpm lint
```

O uso no navegador é conferido pelo usuário; o Executor informa o que não pôde verificar.

Ao terminar: linhas do COM-001 (frontend) e do CFG-062 no `PROXIMA_VERSAO.md` e a nota `(frontend implementado, aguardando teste)` nos dois itens do `BACKLOG.md`, mantendo `[ ]`.

## Andamento
