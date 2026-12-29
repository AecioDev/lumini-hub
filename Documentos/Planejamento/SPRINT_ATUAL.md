# Sprint 2

- **Situação:** Publicada na versão 2026.7.8.0
- **Objetivo:** robustez, desempenho e proteção dos dados antes dos próximos módulos
- **Início:** 27/12/2026 (aprovada pelo usuário)
- **Data prevista do corte:** sem data, o corte é por escopo
- **Versão:** `2026.7.8.0` (versão do banco 7). Sprint fechada em 29/12/2026

## Itens, na ordem sugerida

| ID | Item | Deploy | Backend | Frontend | Teste do usuário |
|---|---|---|---|---|---|
| CFG-071 | Backup diário criptografado, com restauração testada | Concluído | Não tem | Não tem | Testado na VM em 28 e 29/12/2026: cópia, restauração, aviso de falha e cópia automática das 3h. Tarefa no commit `2caf8d6` |
| CFG-043 | HTTPS na VM de teste, com endereço gratuito (DuckDNS) até sair o domínio próprio | Concluído | Concluído | Não tem | Testado na VM em 29/12/2026 |
| CFG-072 | Registro de login, falha de login e saída na Auditoria | Não tem | Concluído | Concluído | Testado em 28/12/2026; IP conferido na VM em 29/12/2026 |
| CFG-073 | Teto de 100 registros por página | Não tem | Concluído | Não tem | Testado em 28/12/2026 |
| CFG-076 | Limite de conexões com o banco | Não tem | Concluído | Não tem | Testado em 28/12/2026 |
| CFG-087 | Notificações do sistema (sininho), antes do CFG-077 | Não tem | Concluído | Concluído | Testado em 28/12/2026, no computador e no celular |
| CFG-077 | Tempo limite das chamadas e do envio de e-mail | Não tem | Concluído | Concluído | Testado em 28/12/2026 |
| CFG-086 | Log do servidor sem dados da conta no login | Não tem | Concluído | Não tem | Testado em 28/12/2026 |
| CFG-088 | Corrigir ou excluir um usuário que nunca entrou | Não tem | Concluído | Concluído | Testado em 28/12/2026 |
| CFG-074 | Carregar cada tela só quando aberta | Não tem | Não tem | Concluído | Testado em 28/12/2026, no computador e no celular. A recarga após publicar não precisa de teste agora: ninguém usa o sistema ainda |
| CFG-078 | Ícones do menu dentro do sistema | Não tem | Não tem | Concluído | Testado em 28/12/2026, no computador e no celular |
| CFG-075 | Cache dos arquivos no navegador | Concluído | Não tem | Não tem | Testado na VM em 29/12/2026 |
| CFG-070 | Quem cadastrou e quem alterou, com atalho para a Auditoria | Não tem | Concluído | Concluído | Testado em 29/12/2026, no computador e no celular |

## Critério de corte

Todos os itens acima testados e aprovados pelo usuário. Regras em `.agent/roles/ciclo.md`.
