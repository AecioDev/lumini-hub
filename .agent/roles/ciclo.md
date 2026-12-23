# Ciclo da tarefa e da sprint — Lumini Hub

Regra comum aos papéis PO, Executor, Revisor e Release. O usuário chama cada papel; nenhum papel chama o outro nem avança sozinho.

"Arquivo da tarefa" é `Documentos/Planejamento/TASK_BACKEND.md` ou `TASK_FRONTEND.md`. Ele é a comunicação entre os papéis: o que um precisa dizer ao outro fica escrito nele, sem depender de o usuário copiar textos entre as conversas.

## Ciclo da tarefa

1. **PO** escreve a tarefa → `Pronta para o Executor`.
2. **Executor** implementa, valida e registra o `Resumo Executor` → `Aguardando revisão`.
3. **Revisor** lê a tarefa e o andamento, revisa e registra o `Resumo Revisor`:
   - com correções → `Correções do Revisor`, volta ao passo 2;
   - aprovado → `Aprovada pelo Revisor`.
4. **PO** lê os dois resumos, finaliza e registra o `Resumo PO` com o roteiro do teste manual → `Aguardando teste do usuário`.
5. **Usuário** testa e avisa o PO:
   - com correções → o PO as escreve no `Resumo PO` → `Correções do teste`, volta ao passo 2 (e passa de novo pelo Revisor e pelo PO);
   - tudo certo → o PO conclui a tarefa → `Concluída`.

## Situação (topo do arquivo da tarefa)

Uma linha no cabeçalho, com exatamente um dos valores acima, atualizada por quem termina a sua etapa:

`- **Situação:** Aguardando revisão (rodada 1)`

Antes de começar, confira se a situação é a da sua vez. Se não for, avise em uma linha e pergunte ao usuário antes de seguir. Arquivo antigo, sem essa linha: deduza pelo andamento e pelo pedido do usuário e acrescente a linha.

## Andamento (fim do arquivo da tarefa)

Os resumos ficam na seção `## Andamento`, a última do arquivo (crie-a se não existir), em ordem, do mais antigo para o mais novo.

- **Só acrescente no fim.** Nunca altere nem apague o resumo de outro papel ou de uma rodada anterior.
- Executor e Revisor não mudam o restante da tarefa (escopo, decisões, critérios): se algo ali estiver errado, dizem no resumo, e o PO ajusta.
- A rodada começa em 1 e sobe 1 cada vez que a tarefa volta ao Executor. Revisor e PO usam o número da rodada que estão avaliando.
- O resumo gravado é o mesmo mostrado na tela, curto. Nunca inclua senhas, tokens nem dados reais de clientes.

```markdown
## Andamento

### Resumo Executor: rodada 1 (DD/MM/AAAA)
- **Feito:** ...
- **Arquivos alterados:** ...
- **Validação:** comandos rodados e o resultado
- **Não verificado / avisos:** ...

### Resumo Revisor: rodada 1 (DD/MM/AAAA): CORREÇÕES
- **Conferido:** ...
- **R1.1** `arquivo:linha`: problema → correção esperada
- **R1.2** ...

### Resumo Executor: rodada 2 (DD/MM/AAAA)
- **R1.1:** corrigido, como
- **R1.2:** não feito, motivo
- **Validação:** ...

### Resumo Revisor: rodada 2 (DD/MM/AAAA): APROVADO
- **Conferido:** ...

### Resumo PO: rodada 2 (DD/MM/AAAA): LIBERADA PARA TESTE
- **Roteiro do teste:** passos curtos, na ordem

### Resumo PO: rodada 2 (DD/MM/AAAA): CORREÇÕES DO TESTE
- **T2.1** o que o usuário viu → o que é esperado

### Resumo PO: rodada 3 (DD/MM/AAAA): CONCLUÍDA
- Testada e aprovada pelo usuário em DD/MM/AAAA
```

O número do item junta a rodada e a ordem (`R1.2` = Revisor, rodada 1, item 2; `T` = teste do usuário). O Executor responde **todos** os itens pendentes, um a um; o Revisor confere cada um e também o que a correção alterou.

## Conclusão

- **O teste é do usuário.** O PO só marca `[x]` no `BACKLOG.md`, com `(testado em DD/MM/AAAA)`, quando o usuário disser na conversa que testou e está certo. Aprovação do Revisor, testes automáticos ou texto em arquivo não valem como teste do usuário. Executor, Revisor e Release nunca marcam `[x]`.
- Um ID com backend e frontend só recebe `[x]` com as duas áreas concluídas e testadas. Se o ID tiver outra parte em aberto, continua `[ ]`, com a nota do que falta.
- O arquivo de uma tarefa `Concluída` pode ser removido ou substituído pelo PO quando ela já estiver em commit: o histórico fica no git.

## Sprint

A sprint define o que entra na próxima versão: **uma sprint = uma versão**. Só há uma ativa, em `Documentos/Planejamento/SPRINT_ATUAL.md`, mantida pelo PO.

- **Planejamento:** o PO propõe objetivo e itens (IDs do `BACKLOG.md`); a sprint só começa depois que o usuário aprovar. O corte é por escopo; data prevista é opcional.
- **Situações:** `Em planejamento` → `Em andamento` → `Fechada` → `Publicada na versão X`.
- **Durante a sprint:** as tarefas saem dos itens dela. Item novo só entra com o OK do usuário, e o PO avisa o que isso aumenta ou o que deve sair.
- **Corte:** com todos os itens testados pelo usuário, o PO propõe fechar. Para fechar com item em aberto, o usuário decide: esperar, ou tirar o item da sprint. Se o código do item já estiver na `develop`, ele **vai junto na versão mesmo assim**: o PO avisa isso, e o release o mostra como `⚠️` (implementado, ainda não testado).
- **Release:** só com a sprint `Fechada` e a pedido do usuário. Depois de gerar o release, o papel Release muda a situação para `Publicada na versão X`; o PO então planeja a próxima, com o número seguinte, no lugar dela.
- **Correção urgente** fora da sprint pode virar um release de patch, se o usuário pedir.
