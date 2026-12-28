# Tarefa de frontend: cadastro sem esperar o e-mail e tempo limite das chamadas

- **Sprint:** 2
- **Situação:** Concluída (rodada 3)
- **ID:** CFG-077
- **Escrita em:** 28/12/2026
- **Área:** `Frontend/`
- **Depende de:** `TASK_BACKEND.md`, feita ao mesmo tempo. O contrato está na seção "Contrato" de lá: seguir à risca.

## Objetivo

A tela informa o cadastro na hora, sem falar de falha de e-mail, e nenhuma chamada fica esperando para sempre.

## Decisões fechadas

1. **Cadastro de usuário:** mensagem só de sucesso, "Usuário cadastrado com sucesso.", com ou sem convite. O aviso amarelo de e-mail não enviado sai: a falha chega pelo sininho.
2. **Permissões:** se o usuário for criado e a gravação das permissões falhar, a tela diz "Usuário cadastrado, mas as permissões escolhidas não foram gravadas. Confira na edição." e abre a edição desse usuário, em vez de mostrar erro de criação.
3. **Reenviar convite:** "Convite a caminho de fulano@exemplo.com. Se o e-mail não sair, você será avisado no sininho."
4. **Tempo limite** no `api.ts`: 30 s em geral, 40 s no e-mail de teste e 120 s no envio de arquivos (logo, certificado). As exceções ficam no serviço de cada chamada.
5. **Mensagem de demora**, quando o limite estoura:
   - consulta (GET, `/filter`): "O sistema demorou para responder. Tente novamente."
   - gravação: "O sistema demorou para responder. A ação pode ter sido concluída: confira antes de repetir."
6. Gravação sem resposta, ou com 502, 503 ou 504 sem mensagem, que falhou **depois de 8 s ou mais** conta como demora de gravação, porque o servidor corta em 10 s. Antes disso, continua "Sistema indisponível no momento...". Mensagem que a API mandou tem prioridade, como hoje.
7. Tudo no ponto comum (`services/common/api.ts` e o utilitário de erros), sem mudar tela por tela. O que já trata sistema fora do ar no login e na entrada continua igual.
8. Uma demora ao renovar a sessão não pode jogar a pessoa para o login: isso só acontece quando a API recusa a renovação.

## Critérios de aceite

1. Decisões 1 a 8 atendidas.
2. Nenhum uso restante de `email_sent` e `email_error`.
3. Requisição cancelada pela tela continua sem mostrar mensagem.
4. `pnpm lint` sem erros e sem avisos novos (hoje são 7), e `pnpm build` sem erros.

## Divisão dos testes (para não repetir)

- **Executor:** `pnpm build` e `pnpm lint`.
- **Revisor ou PO:** leitura do código contra as decisões, sem repetir build e lint.
- **Usuário:** o roteiro na tela.

## Andamento

### Resumo Executor: rodada 1 (28/12/2026)
- **Feito:** decisões 1 a 8. Cadastro só com sucesso (falha nas permissões abre a edição); novo texto do reenvio; limites de 30/40/120 s; mensagens de demora no `api-error.ts`, com o tempo medido por tentativa no `api.ts`; login só quando a renovação volta 401/403; `email_sent`/`email_error` removidos.
- **Interpretação (conferir):** `/auth/login` e `/auth/refresh-token` contam como consulta, para o login não falar em "ação concluída" e uma demora na renovação (a chamada original não rodou) dizer só "tente novamente".
- **Arquivos alterados:** em `Frontend/src/`: `services/common/api.ts`, `utils/api-error.ts`, `components/users/forms/CreateUserForm.tsx`, `pages/users/UsersListPage.tsx`, `types/user.ts`, serviços de usuário, empresa (logo, certificado, e-mail) e e-mail do sistema.
- **Validação:** `pnpm build` sem erros; `pnpm lint` com 0 erros e os 7 avisos antigos.
- **Não verificado / avisos:** nada testado na tela. Na abertura do sistema, se `/auth/me` falhar (inclusive por demora), o `AuthContext` ainda leva ao login, como antes (decisão 7). Telas com texto próprio, sem `getApiErrorMessage` (ex.: carregar listas), não mostram a mensagem de demora. Quem cadastra sem `users.edit` cai em "sem acesso" se as permissões falharem. O backend devolve 401 para qualquer erro na renovação, inclusive de banco.

### Resumo PO: rodada 1 (28/12/2026): APROVADA SEM REVISOR
- O PO leu a mudança inteira contra as decisões, sem chamar o Revisor. Sem correções.
- **Login e renovação como consulta:** aceito.
- **Abertura do sistema:** se a sessão não puder ser conferida por demora, continua indo para o login, como hoje. Aceito: a sessão não é apagada, e atualizar a página resolve.
- Regra do tempo limite em `frontend.md` e `GEMINI.md`: pedida ao Executor de backend, que já edita esses arquivos.

### Resumo PO: rodada 1 (28/12/2026): LIBERADA PARA TESTE
- Mesmo roteiro da `TASK_BACKEND.md`.

### Correções do teste: rodada 1 (28/12/2026)
- **T1.1** `UsersListPage.tsx`: trocar "no sininho" na mensagem do reenvio. Esperado: "Convite a caminho de fulano@exemplo.com. Se o e-mail não sair, você será avisado nas Notificações (ícone de sino)."
- Em apuração pelo PO: com a porta do e-mail do sistema errada, o usuário não recebeu a notificação depois do cadastro.

### Resumo Executor: rodada 2 (28/12/2026)
- **T1.1:** corrigido; o reenvio agora diz "nas Notificações (ícone de sino)" (`UsersListPage.tsx`).
- **Validação:** `npx tsc -b` sem erros; `pnpm lint` com 0 erros e os 7 avisos antigos.

### Correções do teste: rodada 2 (28/12/2026)
- **T2.1** `UsersListPage.tsx`: na mensagem do reenvio, mostrar o ícone do sino (o mesmo do cabeçalho, `BellOutlined`) no lugar das palavras "(ícone de sino)": "Convite a caminho de fulano@exemplo.com. Se o e-mail não sair, você será avisado nas Notificações [ícone]." O ícone fica no tamanho e na cor do texto e é ignorado pelo leitor de tela.
- **Notificação que não chegou:** provável teste com a empresa usando e-mail próprio, sem falha no envio. O usuário está repetindo o teste.

### Resumo Executor: rodada 3 (28/12/2026)
- **T2.1:** corrigido; a mensagem do reenvio mostra o `BellOutlined` (oculto do leitor de tela) e o `useFeedback` aceita `ReactNode` no texto.
- **Validação:** `npx tsc -b` sem erros; `pnpm lint` com 0 erros e os 7 avisos antigos.

### Resumo PO: rodada 3 (28/12/2026): LIBERADA PARA TESTE
- T1.1 e T2.1 conferidos pelo PO no código. Falta o usuário ver o ícone na mensagem e repetir o teste da notificação com a porta errada no e-mail da empresa.

### Resumo PO: rodada 3 (28/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 28/12/2026. A notificação que não tinha chegado era do teste: a empresa usava e-mail próprio, sem falha. Com a porta errada nela, o aviso chegou.
