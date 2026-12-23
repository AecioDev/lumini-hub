# Próxima versão

Alterações feitas desde o último envio ao servidor. O Claude acrescenta uma linha aqui ao terminar cada tarefa. Quando você enviar a versão, peça o release: o Claude lê este arquivo, gera `releases/Release_<versão>.md` e zera esta lista.

- **Versão prevista:** a definir (próxima publicação: patch ou nova sequência se não mexer no banco; versão do banco +1 se mexer)
- **Última versão gerada:** `2026.5.6.0` (versão do banco 5), release em `releases/Release_2026.5.6.0.md`. Já publicada e conferida no ambiente de testes.
- **Formato:** `ano.versao_do_banco.sequencia_versao.sequencia_patch`. A versão do banco sobe uma unidade por **publicação** que contém mudanças de banco (quantas tabelas, campos ou triggers forem, na mesma publicação conta uma só); a seção "Mudanças que afetam o banco" abaixo lista o que mudou nessa versão.

## Mudanças que afetam o banco ou a configuração do servidor

(nenhuma desde o último release)

## Novidades e melhorias

(nenhuma)

## Correções

(nenhuma)

## Interno (não afeta o servidor)

- Papéis de trabalho (PO, Executor, Revisor e Release) disponíveis no Claude Code como `/po`, `/executor`, `/revisor` e `/release`, usando as mesmas regras de `.agent/roles/`; documentação alinhada entre `CLAUDE.md` e `GEMINI.md`, e comandos de validação do backend corrigidos para `go build work` e `go test work`.
- `CLAUDE.md` enxugado: as regras de cada área (backend, RBAC, banco, e-mail, auditoria, menu, frontend, integrações) foram para `.claude/rules/`, carregadas só quando a área é usada. Senha fixa retirada do `README.md`.
