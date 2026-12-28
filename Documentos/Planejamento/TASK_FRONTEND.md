# Tarefa de frontend: acessos na tela de Auditoria

- **Sprint:** 2
- **Situação:** Concluída (rodada 3)
- **ID:** CFG-072
- **Escrita em:** 28/12/2026
- **Área:** `Frontend/`
- **Depende de:** `TASK_BACKEND.md`, feita ao mesmo tempo. O contrato está na seção "Contrato" de lá: seguir à risca.

## Objetivo

Mostrar entradas, falhas de entrada e saídas na tela Configurações → Auditoria, com filtro.

## Decisões fechadas

1. Etiquetas em "O que foi feito", seguidas da entidade `auth`, que aparece como **Acesso ao sistema**: `LOGIN` = "Entrou" (verde), `LOGIN_FAILED` = "Falha ao entrar" (vermelho), `LOGOUT` = "Saiu" (cinza).
2. O filtro Ação ganha, depois das opções atuais, "Entrou", "Falha ao entrar" e "Saiu". A entidade "Acesso ao sistema" aparece sozinha no filtro Entidade, pela lista da API.
3. Motivo da falha em português: `invalid_password` = "Senha incorreta", `inactive_user` = "Usuário inativo", `unknown_user` = "Usuário não encontrado". Valor desconhecido aparece como veio. O motivo aparece na gaveta de detalhes, em uma linha "Motivo", e na lista e no cartão do celular, ao lado da etiqueta, em texto discreto.
4. Falha sem usuário mostra "—" na coluna Usuário, como hoje.
5. Na gaveta de um acesso não aparece o aviso de "Sem detalhes do conteúdo": os dados do topo bastam.
6. Subtítulo da tela: "Quem acessou o sistema e alterou o quê, e quando".
7. Sem coluna, tela ou componente novo.

## Critérios de aceite

1. Os três eventos aparecem com etiqueta, entidade e motivo, no computador e no celular.
2. Cada opção nova do filtro manda o valor do contrato, e as antigas não mudam.
3. Registros antigos e a gaveta deles continuam iguais.
4. `pnpm lint` sem erros e sem avisos novos (hoje são 7), e `pnpm build` sem erros.

## Divisão dos testes (para não repetir)

- **Executor:** `pnpm build` e `pnpm lint`.
- **Revisor:** leitura do código contra o contrato e os critérios. Não repetir build e lint.
- **Usuário:** o roteiro na tela, no computador e no celular.

## Andamento

### Resumo Executor: rodada 1 (28/12/2026)
- **Feito:** etiquetas, entidade "Acesso ao sistema", motivo da falha (lista, cartão e gaveta), três opções no filtro Ação, sem o aviso de "Sem detalhes" nos acessos e subtítulo novo. Na gaveta, a linha "Registro" dos acessos mostra "Acesso ao sistema" no lugar de `auth`; os demais registros não mudam.
- **Arquivos alterados:** `Frontend/src/pages/settings/audit/AuditLogsPage.tsx`, `components/audit/AuditDetailDrawer.tsx`, `types/audit.ts` e `utils/audit.ts` (novo).
- **Validação:** `pnpm build` sem erros (fica o aviso de pacote acima de 500 kB do Vite); `pnpm lint` com 0 erros e 7 avisos, a mesma contagem de antes.
- **Não verificado / avisos:** nada visto na tela nem contra o backend. `PROXIMA_VERSAO.md` e `BACKLOG.md` ficam com o Executor de backend, por decisão do PO.

### Resumo PO: rodada 1 (28/12/2026): APROVADA SEM REVISOR
- Mudança pequena: o PO leu o código inteiro contra o contrato e os critérios, sem chamar o Revisor. Sem correções. A linha "Registro" com "Acesso ao sistema" na gaveta foi aceita.
- Falta liberar para teste junto com o backend.

### Resumo PO: rodada 1 (28/12/2026): LIBERADA PARA TESTE
- Mesmo roteiro da `TASK_BACKEND.md`, no computador e no celular.

### Resumo PO: rodada 1 (28/12/2026): CONCLUÍDA
- Roteiro testado e aprovado pelo usuário em 28/12/2026.

### Correções do teste: rodada 1 (28/12/2026)
- **T1.1** `AuditLogsPage.tsx`: no computador, o olhinho de detalhes fica no fim da grid, e é preciso rolar a página até a barra e depois para o lado. Esperado:
  1. a coluna do olhinho passa a ser a primeira, à esquerda, estreita e fixa (`fixed: "left"`), visível mesmo com a grid rolada;
  2. a coluna "Rota" sai da grid, porque já está nos detalhes; textos longos de "Campos alterados" são cortados com reticências, com o texto completo ao passar o mouse, para a grid caber sem rolagem lateral em telas comuns de computador (1366 px, com o menu aberto);
  3. nada muda no cartão do celular nem nas outras listas.

### Resumo Executor: rodada 2 (28/12/2026)
- **T1.1:** olhinho na primeira coluna, fixa à esquerda; "Rota" fora da grid; "Usuário" e "Campos alterados" com reticências e texto completo ao passar o mouse. A grid passa a ter largura mínima de 900 px ("O que foi feito" ocupa a sobra e pode quebrar linha). Cartão do celular sem mudança. No `ResponsiveTable`, só o skeleton passou a respeitar `fixed` (nenhuma outra lista usa).
- **Validação:** `pnpm build` sem erros; `pnpm lint` com 0 erros e 7 avisos.
- **Não verificado / avisos:** nada visto na tela, nos dois temas inclusive (o fundo da coluna fixa é o padrão do antd).

### Resumo PO: rodada 2 (28/12/2026): LIBERADA PARA TESTE
- T1.1 conferido pelo PO na leitura do código, sem Revisor (mudança pequena, só na grid da Auditoria e no skeleton dela).
- Roteiro: olhinho à esquerda, grid sem rolagem lateral no computador, texto completo ao passar o mouse, celular igual a antes.

### Correções do teste: rodada 2 (28/12/2026)
- T1.1 aprovado pelo usuário na tela, com um ajuste:
- **T2.1** `AuditLogsPage.tsx`: o IP (`192.168.100.105`) quebra em duas linhas. Esperado: qualquer IPv4 (até 15 caracteres) em uma linha só; IPv6 longo cortado com reticências, com o texto completo ao passar o mouse.

### Resumo Executor: rodada 3 (28/12/2026)
- **T2.1:** coluna "IP" de 130 para 150 px, sem quebra, com reticências e texto completo ao passar o mouse; a diferença sai da sobra de "O que foi feito".
- **Validação:** `pnpm build` sem erros; `pnpm lint` com 0 erros e 7 avisos. Não visto na tela.

### Resumo PO: rodada 3 (28/12/2026): LIBERADA PARA TESTE
- T2.1 conferido pelo PO no código (coluna de 150 px, com reticências). Falta o usuário ver o IP em uma linha.

### Resumo PO: rodada 3 (28/12/2026): CONCLUÍDA
- Grid e IP testados e aprovados pelo usuário em 28/12/2026.
