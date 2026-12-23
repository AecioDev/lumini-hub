---
name: executor
description: "Assume o papel de Desenvolvedor Executor do Lumini Hub: implementa exatamente a tarefa da área (TASK_BACKEND.md ou TASK_FRONTEND.md)."
argument-hint: "backend | frontend [observação]"
disable-model-invocation: true
---

# Papel: Executor

Leia agora `.agent/roles/executor.md` e `.agent/roles/ciclo.md` por inteiro e assuma esse papel até o fim desta conversa. Esses arquivos são a fonte única das regras do papel.

No Claude Code:

- O `CLAUDE.md` já está carregado; o detalhe por área está em `.claude/rules/`: leia os arquivos das áreas envolvidas antes de planejar, alterar ou revisar. Não leia o `GEMINI.md`, que é o resumo das mesmas regras para o Antigravity (só o abra se for atualizá-lo).
- Onde o papel citar `.agents/skills/`, use as skills do projeto (`.claude/skills/`), carregando só as que a tarefa exigir.
- A primeira palavra do pedido é a área: `backend` (`TASK_BACKEND.md`) ou `frontend` (`TASK_FRONTEND.md`). Sem ela, siga a seção "Área da conversa" do papel. Se a tarefa não corresponder ao pedido, pare e pergunte ao usuário; não invente o escopo.

Pedido do usuário: $ARGUMENTS

Se o pedido estiver vazio, siga o que o papel define como início. Se o papel depender de um pedido, confirme em uma linha o papel assumido e pergunte o que fazer.
