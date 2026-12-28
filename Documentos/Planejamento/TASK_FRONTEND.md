# Tarefa de frontend: sininho de notificações

- **Sprint:** 2
- **Situação:** Concluída (rodada 1)
- **ID:** CFG-087
- **Escrita em:** 28/12/2026
- **Área:** `Frontend/`
- **Depende de:** `TASK_BACKEND.md`, feita ao mesmo tempo. O contrato está na seção "Contrato" de lá: seguir à risca.

## Objetivo

Fazer funcionar o sininho do cabeçalho (`AppHeader.tsx`), que hoje é só enfeite, com um ponto vermelho sempre aceso.

## Decisões fechadas

1. **Contador:** número de não lidas sobre o sininho ("99+" acima de 99). Sem não lidas, nenhum ponto.
2. **Ao clicar:** abre uma lista ligada ao sininho, com cerca de 360 px no computador e a largura da tela, com margem, no celular. Altura limitada, com rolagem interna.
3. **Cada aviso:** ícone e cor conforme o `level`, título, mensagem completa e tempo ("há 5 minutos", com data e hora ao passar o mouse). Não lida se distingue da lida também sem depender só da cor.
4. **Clicar no aviso** marca como lido e, se houver `link`, fecha a lista e vai para a tela. Só aceitar `link` que comece com uma única `/`.
5. **"Marcar todas como lidas"** no topo da lista, visível só quando há não lidas. **"Carregar mais"** no fim, quando houver mais páginas (20 por vez).
6. Estados de carregando, vazio ("Nenhuma notificação") e erro com "Tentar de novo", dentro da lista. Falha ao buscar o contador é silenciosa.
7. **Atualização do contador:** ao entrar, ao trocar de tela, ao voltar para a aba e a cada 60 segundos. A consulta periódica para com a aba escondida ou depois de 15 minutos sem mouse, toque ou teclado, e volta na próxima ação: uma tela esquecida aberta não pode manter a sessão viva para sempre.
8. A lista é buscada de novo a cada abertura.
9. Sem tela nova, sem item de menu e sem biblioteca nova.

## Critérios de aceite

1. Decisões 1 a 8 atendidas, nos temas claro e escuro, no computador e no celular.
2. Uso pelo teclado: abrir, percorrer, acionar e fechar com Esc. O sininho anuncia a quantidade de não lidas (`aria-label`).
3. Sair e entrar com outro usuário não mostra avisos nem contador do anterior.
4. Temporizadores e escutas são desligados ao sair.
5. `pnpm lint` sem erros e sem avisos novos (hoje são 7), e `pnpm build` sem erros.

## Divisão dos testes (para não repetir)

- **Executor:** `pnpm build` e `pnpm lint`.
- **Revisor:** leitura do código contra as decisões e os critérios, sem repetir build e lint.
- **Usuário:** o roteiro na tela, no computador e no celular.

## Andamento

### Resumo Executor: rodada 1 (28/12/2026)
- **Feito:** decisões 1 a 9. Sininho em componente próprio, com `key` no usuário; buscas canceladas ao sair; "Carregar mais" sem repetir itens; leitura atualiza na hora e desfaz (com aviso de erro) se falhar. Esc fecha; Tab além do fim da lista fecha e volta ao sininho.
- **Arquivos alterados:** em `Frontend/src/`: `components/layout/AppHeader.tsx`; novos `components/notifications/NotificationBell.tsx` e `NotificationItem.tsx`, `hooks/useNotifications.ts`, `services/notifications/notification-service.ts`, `types/notification.ts`.
- **Validação:** `pnpm build` sem erros; `pnpm lint` com 0 erros e os 7 avisos antigos.
- **Não verificado / avisos:** nada foi visto na tela nem contra a API (posição no celular, temas, foco e Esc ficam para o teste). `PROXIMA_VERSAO.md` e `BACKLOG.md` não editados (ficam com o Executor de backend).

### Resumo PO: rodada 1 (28/12/2026): APROVADA SEM REVISOR
- O PO leu o código inteiro contra as decisões e os critérios, sem chamar o Revisor. Sem correções. Conferidos: troca de usuário, temporizadores e escutas desligados ao sair, pausa por inatividade, respostas atrasadas, "Carregar mais" sem repetir, link só interno e nomes da paginação iguais aos do backend.
- O aviso de erro quando marcar como lida falha foi aceito.
- Falta ver na tela: posição no celular, temas e teclado. Liberar para teste junto com o backend.

### Resumo PO: rodada 1 (28/12/2026): LIBERADA PARA TESTE
- Mesmo roteiro da `TASK_BACKEND.md`, no computador e no celular.

### Resumo PO: rodada 1 (28/12/2026): CONCLUÍDA
- Roteiro testado e aprovado pelo usuário em 28/12/2026.
