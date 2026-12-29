# Tarefa de frontend: quem cadastrou e quem alterou

- **Sprint:** 2
- **Situação:** Concluída (rodada 2)
- **ID:** CFG-070
- **Escrita em:** 29/12/2026
- **Área:** `Frontend/`
- **Depende de:** `TASK_BACKEND.md`, feita ao mesmo tempo. O contrato está na seção "Contrato" de lá: seguir à risca.

## Objetivo

Mostrar, nos detalhes de Clientes, Fornecedores e Empresas, quem cadastrou e quem fez a última alteração, com um atalho para o histórico na Auditoria.

## Decisões fechadas

1. **Bloco "Registro"**, no fim dos detalhes, escrito uma vez só e usado nos três cadastros:
   - "Cadastrado por": "Maria da Silva, em 29/12/2026 às 14:35".
   - "Última alteração por": no mesmo formato. Sem `updated_by`: "Nenhuma alteração".
   - Usuário excluído: "Maria da Silva (excluído)". Sem autor gravado ou não encontrado: "Usuário não identificado", com a data.
2. Os nomes vêm de `GET /users/names`, numa chamada só, com os IDs sem repetir. Se ela falhar, os detalhes continuam abertos e o bloco mostra só as datas.
3. **Empresas** ganha a ação "Ver detalhes" (olho, a primeira), com um painel lateral no padrão dos outros: ID, tipo (Matriz ou Vinculada, com o nome da matriz), razão social, nome fantasia, CNPJ com máscara, status e o bloco "Registro".
4. **Atalho "Ver histórico"** no bloco, só para quem tem `audit.view`: abre a Auditoria já filtrada por aquele registro, com o tipo e o número no endereço (`?entity_type=customers&entity_id=12`).
5. **Na Auditoria**, o filtro por registro aparece como etiqueta, por exemplo "Cliente nº 12", com um botão para remover. Remover limpa também o endereço. Os outros filtros funcionam junto com ele, e o voltar do navegador leva à lista de onde a pessoa veio. Valor inválido no endereço é ignorado.
6. Data e hora no fuso do navegador, com a função que o projeto já usa.

## Critérios de aceite

1. Decisões 1 a 6 atendidas, no computador e no celular, nos temas claro e escuro.
2. Abrir a Auditoria pelo menu continua igual a hoje.
3. `pnpm lint` sem erros e sem avisos novos (hoje são 7), e `pnpm build` sem erros.

## Divisão dos testes (para não repetir)

- **Executor:** `pnpm build` e `pnpm lint`.
- **PO:** leitura do código contra as decisões, sem repetir build e lint.
- **Usuário:** o roteiro na tela, no computador e no celular.

## Andamento

### Resumo Executor: rodada 1 (29/12/2026)
- **Feito:** decisões 1 a 6. Bloco "Registro" (`RecordInfo`) nos detalhes de clientes, fornecedores e empresas; "Ver detalhes" nas empresas; "Ver histórico" com `audit.view`; na Auditoria, filtro pelo endereço com etiqueta removível (remover troca a entrada do histórico). Com o filtro por registro, o campo "Entidade" da gaveta fica travado no tipo dele. Só valem no endereço os três cadastros e número inteiro positivo.
- **Arquivos alterados** (em `Frontend/src/`): novos `components/common/RecordInfo.tsx` e `components/companies/CompanyDetailDrawer.tsx`; `components/companies/CompaniesTable.tsx`, `components/person/{PersonDetailDrawer.tsx,person-registry.ts}`, `pages/settings/audit/AuditLogsPage.tsx`, `services/users/user-service.ts`, `types/{audit,common,company,person,user}.ts`, `utils/audit.ts`.
- **Validação:** `pnpm build` sem erros; `pnpm lint` com 0 erros e os mesmos 7 avisos.
- **Não verificado / avisos:** nada visto no navegador (celular, temas, integração com o backend). `PROXIMA_VERSAO.md` e `BACKLOG.md` não editados, por decisão do PO (ficam com o Executor de backend).

### Resumo PO: rodada 1 (29/12/2026): APROVADA NA LEITURA
- O PO leu toda a mudança contra as decisões 1 a 6, no lugar do Revisor. Sem correções. Aceito: com o filtro por registro ativo, o campo "Entidade" fica travado.
- Nada foi visto na tela nem testado com a API nova. O teste do usuário só é liberado depois da revisão do backend.

### Correções do teste: rodada 1 (29/12/2026)
- Roteiro aprovado pelo usuário no computador e no celular, com um ajuste:
- **T1.1** `RecordInfo.tsx`: trocar o rótulo "Última alteração por" por "Alterado por". O valor não muda.

### Resumo Executor: rodada 2 (29/12/2026)
- **T1.1:** corrigido, o rótulo em `RecordInfo.tsx` agora é "Alterado por"; `npx tsc -b` sem erros.

### Resumo PO: rodada 2 (29/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 29/12/2026, no computador e no celular.
