# Tarefa de frontend: corrigir ou excluir um usuário que nunca entrou

- **Sprint:** 2
- **Situação:** Concluída (rodada 3)
- **ID:** CFG-088
- **Escrita em:** 28/12/2026
- **Área:** `Frontend/`
- **Depende de:** `TASK_BACKEND.md`, feita ao mesmo tempo. O contrato está na seção "Contrato" de lá: seguir à risca.

## Objetivo

Na tela de Usuários, permitir corrigir o nome de usuário e excluir o cadastro de quem nunca entrou (`pending_invite`).

## Decisões fechadas

1. **Edição, nunca entrou:** o campo "Usuário" fica editável, com as mesmas regras do cadastro. O nome de usuário só vai no pedido se tiver mudado.
2. **Edição, já entrou:** o campo continua bloqueado, com a dica "Não pode mudar depois do primeiro acesso".
3. **Ao salvar com o nome de usuário trocado:** mensagem de sucesso "Usuário atualizado com sucesso. O e-mail já enviado mostra o nome de usuário antigo: use "Reenviar convite" para mandar um novo." Se quem salvou não puder reenviar (sem `users.create`, ou usuário inativo), só a primeira frase.
4. **Lista:** ação "Excluir" (perigo), a última, só para quem nunca entrou, com `users.delete`, e nunca no próprio usuário. Vale também para usuário inativo.
5. **Confirmação:** título "Excluir o usuário?" e texto "O cadastro de Fulano (fulano.silva) será excluído, e o link do convite deixa de funcionar. Esta ação não pode ser desfeita."
6. **Depois de excluir:** "Usuário excluído com sucesso." e a lista é atualizada. Se era o único da página, volta para a anterior.
7. **Erros da API:** o do campo `username` marca o campo e abre a aba Dados. O 409 da exclusão mostra a mensagem da API e atualiza a lista.
8. Usar os componentes e o padrão de exclusão das outras listas, sem modal novo.

## Critérios de aceite

1. Decisões 1 a 8 atendidas, no computador e no celular.
2. Salvar a edição sem mexer no nome de usuário funciona igual a hoje.
3. `pnpm lint` sem erros e sem avisos novos (hoje são 7), e `pnpm build` sem erros.

## Divisão dos testes (para não repetir)

- **Executor:** `pnpm build` e `pnpm lint`.
- **Revisor ou PO:** leitura do código contra as decisões, sem repetir build e lint.
- **Usuário:** o roteiro na tela, no computador e no celular.

## Andamento

### Resumo Executor: rodada 1 (28/12/2026)
- **Feito:** decisões 1 a 8. Edição libera o "Usuário" para quem nunca entrou (só vai no pedido se mudar); lista ganhou "Excluir" com confirmação, volta de página e recarga no 409.
- **Arquivos alterados (`Frontend/src/`):** `components/users/forms/EditUserForm.tsx`, `pages/users/UsersListPage.tsx`, `schemas/create-user-schema.ts`, `schemas/update-user-schema.ts`, `types/auth.ts`, `types/user.ts`, `utils/api-error.ts`.
- **Validação:** `pnpm build` sem erros; `pnpm lint` com 0 erros e os 7 avisos antigos.
- **Não verificado / avisos:** nada testado na tela nem contra a API nova. `PROXIMA_VERSAO.md` e `BACKLOG.md` não editados (ficam com o Executor de backend).

### Resumo PO: rodada 1 (28/12/2026): APROVADA NA LEITURA
- O PO leu toda a mudança contra as decisões 1 a 8, no lugar do Revisor, por ser pequena. Sem correções.
- Nada foi visto na tela nem testado com a API nova. O teste do usuário só é liberado depois da revisão do backend.

### Correções do teste: rodada 1 (28/12/2026)
- Roteiro aprovado pelo usuário, com dois ajustes:
- **T1.1** `ResponsiveTable.tsx`: a ação de perigo da coluna Ações aparece com borda vermelha. Esperado: só o ícone da lixeira, vermelho, sem borda nem fundo parado (ao passar o mouse, o realce padrão do antd pode ficar). O tamanho e o alinhamento continuam iguais aos das outras ações, que não mudam. Vale para todas as listas.
- **T1.2** `ResetPasswordPage.tsx`: no convite, o erro diz "peça uma nova redefinição de senha" e, logo abaixo, "Peça um novo convite". Esperado, só no convite e só para link inválido ou expirado: título "Link inválido ou expirado", mantendo a descrição atual. Na redefinição de senha nada muda.

### Resumo Executor: rodada 2 (28/12/2026)
- **T1.1:** ação de perigo vira `type="text"` em `ResponsiveTable.tsx`. **T1.2:** no convite, link inválido ou expirado mostra o título novo (`ResetPasswordPage.tsx`, reconhecido pelo começo da mensagem da API).
- **Validação:** `pnpm lint` (0 erros, 7 avisos antigos) e `npx tsc -b` sem erros. Não visto na tela.

### Resumo PO: rodada 2 (28/12/2026): LIBERADA PARA TESTE
- T1.1 e T1.2 conferidos pelo PO no código. Nada visto na tela.

### Correções do teste: rodada 2 (28/12/2026)
- **T2.1** Desfazer o T1.1: a lixeira volta a ter borda, como antes. Todos os botões da coluna Ações têm borda; no tema escuro ela quase não aparece nos outros. O `ResponsiveTable.tsx` fica igual ao do último commit. O T1.2 continua.

### Resumo Executor: rodada 3 (28/12/2026)
- **T1.1 desfeito** a pedido do usuário (a borda fica): `ResponsiveTable.tsx` igual ao do último commit; T1.2 mantido.

### Resumo PO: rodada 3 (28/12/2026): LIBERADA PARA TESTE
- T2.1 conferido: `ResponsiveTable.tsx` igual ao do último commit.

### Resumo PO: rodada 3 (28/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 28/12/2026.
