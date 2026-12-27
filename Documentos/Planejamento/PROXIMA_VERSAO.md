# Próxima versão

Alterações feitas desde o último envio ao servidor. O Claude acrescenta uma linha aqui ao terminar cada tarefa. Quando você enviar a versão, peça o release: o Claude lê este arquivo, gera `releases/Release_<versão>.md` e zera esta lista.

- **Versão prevista:** a definir (próxima publicação: patch ou nova sequência se não mexer no banco; versão do banco +1 se mexer)
- **Última versão gerada:** `2026.5.6.0` (versão do banco 5), release em `releases/Release_2026.5.6.0.md`. Já publicada e conferida no ambiente de testes.
- **Formato:** `ano.versao_do_banco.sequencia_versao.sequencia_patch`. A versão do banco sobe uma unidade por **publicação** que contém mudanças de banco (quantas tabelas, campos ou triggers forem, na mesma publicação conta uma só); a seção "Mudanças que afetam o banco" abaixo lista o que mudou nessa versão.

## Mudanças que afetam o banco ou a configuração do servidor

- **Muda o banco** (VND-001, CFG-040): colunas novas `contact.is_primary`, `address.complement` e `address.is_primary`; tamanho definido em `contact.contact` e `contact.name` (100), `address.street` (150), `address.number` (20) e `address.neighborhood` (100), pelo `AutoMigrate` do `api.core`. Migração `0003_vnd001_clientes_documento_e_celular.sql`: o documento do cliente continua único, mas vários clientes podem ficar sem documento; o contato deixa de ser único na tabela inteira, e só o celular é único entre clientes.
- **Muda o banco** (CFG-040, cidades): `city.ibge_code` passa a aceitar vazio, com tamanho 7, e é único só quando preenchido; `city.name` com tamanho 100. Migração `0004_cfg040_cidade_sem_codigo_ibge.sql`, que não altera nem remove cidades.
- **Muda o banco** (COM-001): o documento do fornecedor continua único, mas vários fornecedores podem ficar sem documento. Migração `0005_com001_fornecedor_sem_documento.sql`, que não altera nenhum fornecedor.
- **Servidor** (CFG-040): o `api.core` precisa de saída para a internet (HTTPS) até `viacep.com.br`, para a consulta de CEP. Sem ela, só essa consulta falha, com aviso ao usuário.

## Novidades e melhorias

- **VND-001 (backend):** o cliente é gravado junto com contatos (pelo menos um) e endereços, com um principal em cada lista. CPF opcional na pessoa física e CNPJ obrigatório na jurídica, com dígito verificador conferido e aceitando o novo CNPJ com letras. O celular é único entre clientes, e o erro diz de quem ele é. Busca única por nome, razão social, documento ou contato, com ou sem máscara. Excluir o cliente exclui também contatos e endereços. (testado em 23/12/2026)
- **VND-001 (frontend):** telas de Clientes em `/customers`: lista com busca única, filtros por tipo de pessoa e status e cartões no celular; gaveta de detalhes; cadastro e edição em página inteira, com vários contatos e endereços e um principal em cada lista. Na pessoa física, o nome é um campo só, "Nome completo". O CEP preenche logradouro, bairro e cidade (CFG-040); quando não existe ou a consulta está fora do ar, só avisa, e o endereço pode ser preenchido à mão. A cidade é escolhida numa lista com busca ou cadastrada na hora. CPF e CNPJ, inclusive o CNPJ com letras, são conferidos na tela. (testado em 23/12/2026)
- **CFG-040 (parte de CEP e geografia):** consulta de CEP (`GET /api/cep/:cep`), que cadastra país, estado e cidade quando faltam. (testado em 23/12/2026)
- **CFG-040 (cidades, backend):** busca de cidades por nome (sem diferenciar acentos) e UF (`POST /api/cities/filter`) e cadastro rápido com nome, UF e código IBGE opcional (`POST /api/cities`), só com login. A mesma cidade não se repete no estado: a segunda chamada devolve a existente. A consulta de CEP completa o código que faltar e corrige o que foi digitado na cidade errada. (testado em 23/12/2026)
- **VND-001 (formato dos nomes, backend):** nome e sobrenome da pessoa física, nome do contato e cidade cadastrada à mão são gravados no formato "Maria da Silva"; razão social e nome fantasia ficam como digitados. O mínimo de 3 letras vale para o nome completo ("Bo Li" é aceito). Cadastros antigos se ajustam quando forem salvos de novo. (testado em 23/12/2026)
- **COM-001 (backend):** o fornecedor é gravado junto com contatos (pelo menos um) e endereços, com um principal em cada lista, e com as mesmas regras do cliente: CPF opcional na pessoa física, CNPJ obrigatório na jurídica (inclusive com letras), tipo de pessoa conferido (CFG-040), formato dos nomes e busca única por nome, razão social, documento ou contato. O celular pode repetir entre fornecedores. Excluir o fornecedor exclui também contatos e endereços. (testado em 26/12/2026)
- **COM-001 (frontend):** telas de Fornecedores em `/suppliers`, com os mesmos recursos das de Clientes: lista com busca única, filtros e cartões no celular; gaveta de detalhes; cadastro e edição em página inteira, com contatos, endereços, CEP e cidade. Nas listas de Clientes e de Fornecedores, o contato principal mostra também o nome do contato. Em todas as listas, a primeira carga mostra o formato das linhas (ou dos cartões, no celular) até os dados chegarem, em vez de "Não há dados". (testado em 26/12/2026)
- **CFG-062 (frontend):** em Clientes e Fornecedores, a consulta de CEP pergunta antes de trocar logradouro, bairro ou cidade já preenchidos com outro valor, mostrando o endereço encontrado. Com os campos vazios, preenche direto. Número e complemento nunca mudam. (testado em 26/12/2026)
- **CFG-058 (backend):** o cadastro de Empresas aceita o novo CNPJ da Receita, com letras, além do numérico, e passa a conferir o dígito verificador ao criar e ao editar. Empresa antiga com CNPJ inválido continua funcionando, mas só é salva de novo depois de corrigida. O titular do certificado A1 com CNPJ com letras também é reconhecido. Sem mudança de banco; a tela vem depois. (implementado, aguardando teste)
- **CFG-065 (frontend):** nos formulários de cadastro e configuração, Enter vai para o próximo campo e, do último, para o botão Salvar; Ctrl + Enter salva de qualquer campo. Na observação o Enter quebra a linha, e em lista aberta escolhe a opção. A barra de status mostra a dica enquanto há um formulário na tela, fora do celular. (testado em 26/12/2026)
- **CFG-066 (frontend):** avisos com borda e leve tom na cor do tipo (sucesso, erro, atenção e informação), nos temas claro e escuro. Tipo novo "Atenção", usado quando o usuário é criado, mas o e-mail não sai. (testado em 26/12/2026)
- **CFG-067 (frontend):** no menu do celular, os favoritos ficam num bloco próprio, com estrela no título e a tela atual destacada, e os itens ganham o título "Menu principal". Sem favoritos, nenhum título aparece. (testado em 26/12/2026)
- **CFG-068 (frontend):** o logo do topo do menu leva à tela inicial, com o menu aberto, recolhido ou no celular. (testado em 26/12/2026)

## Correções

- **VND-001:** desativar um cliente pela API era recusado; agora funciona. A observação do cliente passa a voltar na consulta. Documento repetido aponta sempre o campo `document_number`. (testado em 23/12/2026)
- **CFG-040 (subida dos serviços, backend):** o `api.core` podia parar na subida com `não existe a restrição "uni_city_ibge_code"` quando a migração 0004 rodava ao mesmo tempo no `api.auth`. Agora um espera o outro, em qualquer ordem. (testado em 26/12/2026)
- **COM-001 (backend):** desativar um fornecedor pela API era recusado; agora funciona. A observação volta na consulta, e o documento repetido aponta o campo `document_number`. (testado em 26/12/2026)
- **COM-001 (formato dos nomes, backend):** iniciais juntas ficam certas em clientes, fornecedores e cidades: "J.R. SOUZA" vira "J.R. Souza", e não mais "J.r. Souza". (testado em 26/12/2026)
- **CFG-063 (frontend):** com o sistema fora do ar, o login mostrava "Usuário ou senha inválidos."; agora mostra "Sistema indisponível no momento. Tente novamente em alguns minutos.", assim como as telas que exibem o erro da API. Erro interno do servidor no login também tem mensagem própria. (testado em 26/12/2026)

## Interno (não afeta o servidor)

- **CFG-061 (backend):** `run_services.bat` compila os serviços sempre nos mesmos arquivos, em `Backend/bin/`, e só os abre se todos compilarem; o firewall do Windows deixa de pedir liberação a cada execução. Se algum serviço ainda estiver aberto, avisa e para. `run_services.bat compilar` só compila. (testado em 26/12/2026)
- Papéis de trabalho (PO, Executor, Revisor e Release) disponíveis no Claude Code como `/po`, `/executor`, `/revisor` e `/release`, usando as mesmas regras de `.agent/roles/`; documentação alinhada entre `CLAUDE.md` e `GEMINI.md`, e comandos de validação do backend corrigidos para `go build work` e `go test work`.
- `CLAUDE.md` enxugado: as regras de cada área (backend, RBAC, banco, e-mail, auditoria, menu, frontend, integrações) foram para `.claude/rules/`, carregadas só quando a área é usada. Senha fixa retirada do `README.md`.
- Tarefas separadas por área: `TASK_BACKEND.md` e `TASK_FRONTEND.md` no lugar do `TASK_ATUAL.md`, com `/executor` e `/revisor` recebendo `backend` ou `frontend`.
- Ciclo de trabalho no próprio arquivo da tarefa: resumos do Executor, do Revisor e do PO, correções numeradas e situação da tarefa. Sprint em `SPRINT_ATUAL.md` define o corte de cada versão. Regras em `.agent/roles/ciclo.md`.
- **COM-001:** removido o `Backend/build.bat`, que compilava uma pasta que não existe mais; use `run_services.bat compilar`.
