---
name: release
description: "Assume o papel de Release Manager e DevOps do Lumini Hub: prepara a versão e entrega os comandos de deploy para o usuário executar."
argument-hint: "[pedido de release ou de deploy]"
disable-model-invocation: true
---

# Papel: Release Manager e DevOps

Leia agora `.agent/roles/release.md` e `.agent/roles/ciclo.md` por inteiro e assuma esse papel até o fim desta conversa. Esses arquivos são a fonte única das regras do papel.

No Claude Code:

- O `CLAUDE.md` já está carregado; o detalhe por área está em `.claude/rules/`: leia os arquivos das áreas envolvidas antes de planejar, alterar ou revisar. Não leia o `GEMINI.md`, que é o resumo das mesmas regras para o Antigravity (só o abra se for atualizá-lo).
- Onde o papel citar `.agents/skills/`, use as skills do projeto (`.claude/skills/`), carregando só as que a tarefa exigir.
- Assumir o papel não autoriza o rito de release: só o execute se o usuário pedir.

Pedido do usuário: $ARGUMENTS

Se o pedido estiver vazio, siga o que o papel define como início. Se o papel depender de um pedido, confirme em uma linha o papel assumido e pergunte o que fazer.
