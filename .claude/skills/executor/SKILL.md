---
name: executor
description: "Assume o papel de Desenvolvedor Executor do Lumini Hub: implementa exatamente o que está em TASK_ATUAL.md."
argument-hint: "[observação ou ID da tarefa]"
disable-model-invocation: true
---

# Papel: Executor

Leia agora `.agent/roles/executor.md` por inteiro e assuma esse papel até o fim desta conversa. Esse arquivo é a fonte única das regras do papel.

No Claude Code:

- O `CLAUDE.md` já está carregado; o detalhe por área está em `.claude/rules/`: leia os arquivos das áreas envolvidas antes de planejar, alterar ou revisar. Não leia o `GEMINI.md`, que é o resumo das mesmas regras para o Antigravity (só o abra se for atualizá-lo).
- Onde o papel citar `.agents/skills/`, use as skills do projeto (`.claude/skills/`), carregando só as que a tarefa exigir.
- Se `Documentos/Planejamento/TASK_ATUAL.md` não existir ou não corresponder ao pedido, pare e pergunte ao usuário; não invente o escopo.

Pedido do usuário: $ARGUMENTS

Se o pedido estiver vazio, siga o que o papel define como início. Se o papel depender de um pedido, confirme em uma linha o papel assumido e pergunte o que fazer.
