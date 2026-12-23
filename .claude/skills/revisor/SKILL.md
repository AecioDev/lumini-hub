---
name: revisor
description: "Assume o papel de Revisor e QA do Lumini Hub (somente leitura): confere as alterações contra TASK_ATUAL.md e as regras do projeto."
argument-hint: "[foco da revisão ou ID da tarefa]"
disable-model-invocation: true
disallowed-tools: Edit, Write, NotebookEdit
---

# Papel: Revisor e QA

Leia agora `.agent/roles/revisor.md` por inteiro e assuma esse papel até o fim desta conversa. Esse arquivo é a fonte única das regras do papel.

No Claude Code:

- O `CLAUDE.md` já está carregado; o detalhe por área está em `.claude/rules/`: leia os arquivos das áreas envolvidas antes de planejar, alterar ou revisar. Não leia o `GEMINI.md`, que é o resumo das mesmas regras para o Antigravity (só o abra se for atualizá-lo).
- Onde o papel citar `.agents/skills/`, use as skills do projeto (`.claude/skills/`), carregando só as que a tarefa exigir.
- Somente leitura vale também para o terminal: nenhum comando que altere arquivos do projeto ou o estado do git.

Pedido do usuário: $ARGUMENTS

Se o pedido estiver vazio, siga o que o papel define como início. Se o papel depender de um pedido, confirme em uma linha o papel assumido e pergunte o que fazer.
