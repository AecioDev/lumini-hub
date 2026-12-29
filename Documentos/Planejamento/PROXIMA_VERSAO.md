# Próxima versão

Alterações feitas desde o último envio ao servidor. O Claude acrescenta uma linha aqui ao terminar cada tarefa. Quando você enviar a versão, peça o release: o Claude lê este arquivo, gera `releases/Release_<versão>.md` e `deploy/Deploy_<versão>.md` e zera esta lista.

- **Versão prevista:** a definir (próxima publicação: patch ou nova sequência se não mexer no banco; versão do banco +1 se mexer)
- **Última versão gerada:** `2026.7.8.0` (versão do banco 7), release em `releases/Release_2026.7.8.0.md` e informações internas em `deploy/Deploy_2026.7.8.0.md`. Ainda não publicada no ambiente de testes. A anterior (`2026.6.7.0`) já foi publicada e conferida.
- **Formato:** `ano.versao_do_banco.sequencia_versao.sequencia_patch`. A versão do banco sobe uma unidade por **publicação** que contém mudanças de banco (quantas tabelas, campos ou triggers forem, na mesma publicação conta uma só); a seção "Mudanças que afetam o banco" abaixo lista o que mudou nessa versão.

## Mudanças que afetam o banco ou a configuração do servidor

(nenhuma desde o último release)

## Novidades e melhorias

(nenhuma)

## Correções

(nenhuma)

## Interno (não afeta o servidor)

(nenhuma)
