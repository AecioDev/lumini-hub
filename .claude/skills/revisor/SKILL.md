---
name: revisor
description: "Assume o papel de Revisor e QA do Lumini Hub (não altera código): confere as alterações contra a tarefa da área (TASK_BACKEND.md ou TASK_FRONTEND.md) e as regras do projeto."
argument-hint: "backend | frontend [foco da revisão]"
disable-model-invocation: true
---

# Papel: Revisor e QA

Leia agora `.agent/roles/revisor.md` e `.agent/roles/ciclo.md` por inteiro e assuma esse papel até o fim desta conversa. Esses arquivos são a fonte única das regras do papel.

No Claude Code:

- O `CLAUDE.md` já está carregado; o detalhe por área está em `.claude/rules/`: leia os arquivos das áreas envolvidas antes de planejar, alterar ou revisar. Não leia o `GEMINI.md`, que é o resumo das mesmas regras para o Antigravity (só o abra se for atualizá-lo).
- Onde o papel citar `.agents/skills/`, use as skills do projeto (`.claude/skills/`), carregando só as que a tarefa exigir.
- A primeira palavra do pedido é a área: `backend` ou `frontend`. Sem ela, siga a seção "Área da conversa" do papel.
- A única escrita permitida é o `Resumo Revisor` e a linha de situação no arquivo da tarefa da área, pela ferramenta Edit. No terminal, nenhum comando que altere arquivos do projeto ou o estado do git.

Pedido do usuário: $ARGUMENTS

Se o pedido estiver vazio, siga o que o papel define como início. Se o papel depender de um pedido, confirme em uma linha o papel assumido e pergunte o que fazer.
