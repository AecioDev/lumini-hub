# Tarefa de frontend: melhorias de uso (Enter, avisos, menu do celular e logo)

- **Sprint:** 1
- **Situação:** Concluída (rodada 2)
- **IDs:** CFG-065 (Enter e Ctrl + Enter), CFG-066 (avisos), CFG-067 (menu do celular) e CFG-068 (logo)
- **Escrita em:** 26/12/2026
- **Áreas:** `.claude/rules/frontend.md` e `.claude/rules/menu.md`
- **Depende de:** nada; não precisa de backend

## Objetivo

Agilizar a digitação nos formulários e deixar mais claros os avisos, o menu do celular e o caminho para a tela inicial.

## O que entra

### Enter avança, Ctrl + Enter salva (CFG-065)
Onde vale: os formulários de Clientes, Fornecedores, Usuários, Empresas (dados e fiscal), Perfis, Permissões, Integrações, E-mail e o modal de cadastrar cidade.

| Onde está o foco | Enter |
|---|---|
| Campo de texto, número ou senha | Vai para o próximo campo, sem enviar |
| Lista (`Select`) fechada | Vai para o próximo campo; abre com espaço, seta ou digitando |
| Lista aberta | Escolhe a opção e fica no campo; o Enter seguinte avança |
| Tipo de pessoa, caixa de marcar, liga/desliga | Vai para o próximo campo; muda com espaço ou setas |
| Observação e descrição (várias linhas) | Quebra a linha; `Tab` avança |
| Botão ou link | Aciona, como hoje |
| Último campo visível | Vai para o botão Salvar |

- **Próximo campo** é o seguinte na ordem da tela, dentro do mesmo formulário e da aba aberta. Pula desabilitados, escondidos e botões (remover, consultar de novo, Cancelar).
- **Ctrl + Enter** salva de qualquer campo do formulário, inclusive os de várias linhas, com o mesmo efeito do botão Salvar: valida, marca os erros e abre a aba do primeiro. Não faz nada enquanto já estiver salvando ou com o Salvar desabilitado.
- **Janelas abertas sobre o formulário** (cidade, pergunta do CEP, confirmações) não avançam nem enviam o formulário de trás. No modal da cidade, Ctrl + Enter salva só a cidade.
- Tela com mais de um formulário: vale só o que tem o foco.
- **Não mudam:** login, telas de senha, busca das listas, filtros e o campo de teste do E-mail, que já tem ação própria no Enter.
- **Dica na barra de status**, à direita, antes da etiqueta do ambiente: "Enter: próximo campo · Ctrl + Enter: salvar". Só com um desses formulários na tela e a partir de 768 px. Se faltar espaço, o nome da empresa é cortado primeiro.
- Um só lugar com a regra, usado por todos os formulários. Nada de copiar em cada um.

### Avisos mais visíveis (CFG-066)
- Borda e leve tom de fundo na cor do tipo: sucesso verde, erro vermelho, atenção amarelo e informação ciano, com as cores já definidas no tema. Bem visíveis e com texto legível no claro e no escuro.
- Criar o tipo **atenção** no `useFeedback` (`warning`, título "Atenção"). O título padrão de `info` passa de "Aviso" para "Informação". Rever os usos atuais de `info` e trocar para `warning` os que alertam sobre algo que não deu certo.
- Posição, tempo na tela e textos não mudam.

### Menu do celular (CFG-067)
- Título **"Menu principal"** acima dos itens, no mesmo estilo de "Favoritos".
- Os favoritos ficam num bloco próprio, com borda, fundo suave e uma estrela amarela (a mesma cor da estrela marcada no menu) ao lado do título. A tela atual continua identificável no bloco.
- Sem favoritos, nenhum dos dois títulos aparece.
- Só na gaveta do menu. O menu fixo e os favoritos do cabeçalho não mudam.

### Logo leva à tela inicial (CFG-068)
- O logo do topo do menu vira um link para `/`, no menu aberto, no recolhido (só o ícone) e na gaveta. Funciona pelo teclado e tem nome acessível ("Ir para a tela inicial").
- Na gaveta, clicar a fecha, mesmo se a pessoa já estiver na tela inicial.
- Os logos da barra de status, do login e da escolha de empresa não mudam.

### Documentação
- `frontend.md`, `menu.md` e `GEMINI.md` (menos de 24.000 bytes): como um formulário novo recebe o Enter e o Ctrl + Enter, os quatro tipos do `useFeedback` e o que mudou no menu.

## O que fica de fora

- `Backend/`, outros atalhos de teclado e aviso de alterações não salvas.
- "Sistema indisponível" nas demais telas (CFG-064).

## Arquivos esperados

- `hooks/useFeedback.ts`, `theme/antd-theme.ts` ou `index.css`
- `components/layout/`: `StatusBar`, `SiderContent`, `FavoritesShortcuts`, `FavoriteLink`, `MobileMenu`
- Um componente ou hook comum para o Enter e os formulários listados acima

## Critérios de aceite

1. Preencher um fornecedor só com o teclado, usando Enter: passa por todos os campos na ordem, sem enviar antes da hora, e do último vai para o Salvar.
2. Ctrl + Enter salva a partir de um campo comum, de uma lista e da observação. Com erro, marca os campos e abre a aba certa.
3. Enter na observação quebra a linha; em lista aberta escolhe a opção; em lista fechada avança.
4. No modal da cidade, Enter e Ctrl + Enter não mexem no cadastro de trás. Na pergunta do CEP, Enter aciona o botão com foco.
5. Apertar Ctrl + Enter várias vezes seguidas grava uma vez só.
6. Login, telas de senha, busca e teste de e-mail funcionam com Enter como hoje.
7. A dica aparece só com formulário na tela, some ao sair dele e não aparece no celular.
8. Os quatro tipos de aviso se destacam do fundo nos temas claro e escuro.
9. Na gaveta, com favoritos: bloco destacado e "Menu principal". Sem favoritos: sem títulos.
10. O logo leva à tela inicial nos três formatos do menu, e a gaveta fecha.

## Verificação

Em `Frontend/`:

```powershell
pnpm build
pnpm lint
```

O uso no navegador é conferido pelo usuário; o Executor informa o que não pôde verificar.

Ao terminar: uma linha por item no `PROXIMA_VERSAO.md` e a nota `(implementado, aguardando teste)` nos quatro itens do `BACKLOG.md`, mantendo `[ ]`.

## Andamento

### Resumo Executor: rodada 1 (26/12/2026)
- **CFG-065:** a regra fica só no `KeyboardForm` (`components/common/`), que substitui o `<form>` em todos os formulários da tarefa, no modal da cidade e na aba Permissões do Perfil, que não era um formulário e passou a ser. Com modal aberto, as teclas não mexem no formulário de trás. Também impede gravar duas vezes enquanto a gravação não termina, inclusive pelo clique. O Ctrl + Enter leva o foco ao Salvar antes de acioná-lo, como no clique, porque alguns campos completam o valor ao sair (ex.: sugestão de usuário). O tipo de pessoa ganhou `name`: sem ele, as setas não trocavam a opção.
- **Dica:** na barra de status, a partir de 768 px, só com um formulário visível e que tenha o Salvar. Some em outra aba e em tela só de leitura.
- **CFG-066:** borda e tom na cor do tipo, num lugar só (`useFeedback`), com as cores do tema. Tipo `warning` criado. Dos dois usos de `info`, "E-mail não enviado" (criação de usuário) virou `warning`; "Exportação ainda não implementada" continua `info`.
- **CFG-067:** bloco com borda, fundo suave e estrela amarela, e título "Menu principal". A tela atual fica no azul do item selecionado do menu; antes, na gaveta, ela não tinha destaque visível.
- **CFG-068:** o logo é um link para `/`, com nome acessível, nos três formatos do menu; na gaveta, fecha mesmo se já estiver na tela inicial.
- **Arquivos novos:** `components/common/KeyboardForm.tsx` e `keyboard-form-store.ts`.
- **Arquivos alterados:** `PersonForm`, `CityCreateModal`, `CompanyForm`, `CompanyFiscalConfigForm`, `IntegrationSettingsForm`, `PermissionForm`, `RoleForm`, `RolePermissionsEditor`, `SmtpConfigForm`, `CreateUserForm`, `EditUserForm`; páginas de criar e editar de Perfis e Permissões (devolvem a promessa da gravação); `StatusBar`, `SiderContent`, `FavoritesShortcuts`, `FavoriteLink`, `MobileMenu`; `useFeedback.ts`, `antd-theme.ts`; `frontend.md`, `menu.md`, `GEMINI.md`, `PROXIMA_VERSAO.md`, `BACKLOG.md` e este arquivo.
- **Validação:** `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. 43 testes temporários (jsdom, API simulada, fora do repositório) passaram: os 34 anteriores e 9 novos, de teclado (fornecedor, cidade, e-mail e permissões do perfil), dica, gaveta, logo e avisos nos dois temas. Três dos novos falharam no começo por causa do simulador (teclas sem o código que o antd usa e um clique em rádio); ajustei os testes, não o código.
- **Não verificado / avisos:**
  - Nada foi visto no navegador: aparência dos avisos e do bloco de favoritos, corte do nome da empresa na barra de status e a dica ao trocar de aba. O teclado em Usuários, Empresas, Integrações e nos dados de Perfis e Permissões usa o mesmo componente, mas não teve teste próprio.
  - Na pergunta do CEP, o foco vai para a janela, não para um botão: é preciso `Tab` até o botão antes do Enter. Deixei assim para um Enter de quem está digitando não aceitar o endereço sem querer.
  - Na configuração fiscal, o Enter na senha do certificado vai para o Salvar da configuração, não para "Confirmar Envio", porque a regra pula os botões.
  - Os dois avisos dos favoritos do menu (limite de 5 e erro ao salvar) usam outro componente do antd, no alto e no centro, e não ganharam a borda. Mudá-los trocaria a posição, que a tarefa manda manter; o PO decide.

### Resumo Revisor: rodada 1 (26/12/2026): CORREÇÕES
- **R1.1** `components/common/KeyboardForm.tsx`, `handleKeyDown` (a saída antecipada "Botões e links continuam com o Enter deles"): no último campo, **segurar** o Enter por cerca de meio segundo pode gravar o cadastro. A primeira tecla leva o foco ao Salvar; as repetições já chegam ao botão, que não as bloqueia, e o navegador as trata como clique. Contraria o critério 1 ("sem enviar antes da hora"). O `event.repeat` já é barrado nos campos e no Ctrl + Enter; falta este caso → ignorar (`preventDefault`) o Enter repetido quando o foco está no botão Salvar. Um Enter novo nele continua gravando.
  - Conferido no simulador: a repetição no Salvar passa sem bloqueio. O clique que ela gera é o comportamento padrão dos navegadores; não foi visto em um.
- **De acordo, sem correção:**
  - **CFG-065, campos:** Enter percorre todos os campos, na ordem da tela, até o Salvar, sem enviar, nos formulários de Fornecedores (física, jurídica, dois contatos e endereços), Usuários (dados e permissões), Empresas (dados e fiscal), Perfis (dados e permissões), Permissões, Integrações e E-mail. Clientes usa o mesmo formulário de Fornecedores. Lista aberta escolhe e fica; fechada avança; liga/desliga e caixas não mudam com Enter; observação e descrição quebram a linha.
  - **CFG-065, janelas:** com a pergunta do CEP aberta, Enter e Ctrl + Enter não avançam nem enviam o cadastro de trás, e os botões dela mantêm o Enter. No modal da cidade, as teclas valem só para a cidade.
  - **CFG-065, gravação:** vários Ctrl + Enter e um clique seguidos gravaram uma vez só; com erro, os campos são marcados.
  - **Não mudaram:** login, telas de senha, busca e filtros não têm alteração no código; o campo de teste do E-mail continua com a ação própria no Enter.
  - **CFG-066, CFG-067 e CFG-068:** de acordo: quatro tipos com cor e título próprios, bloco de favoritos e "Menu principal" só na gaveta, e logo como link, que fecha a gaveta mesmo já na tela inicial.
- **Conferido também:** escopo, `BACKLOG.md` em `[ ]` com as notas, `PROXIMA_VERSAO.md`, `frontend.md`, `menu.md` e `GEMINI.md` (19.736 bytes). `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. Testes próprios fora do repositório (jsdom, API simulada): 41 novos passaram, e os 199 das tarefas anteriores foram repetidos e passaram. Há mudanças no `Backend/` (CFG-058), de outra tarefa, não revisadas.
- **Para o PO decidir (não são correções):**
  - Os dois avisos dos favoritos (limite de 5 e erro ao salvar) usam outro componente e ficaram sem a borda, como o Executor avisou.
  - Na configuração fiscal, o Enter na senha do certificado vai para o Salvar, que não envia o certificado: é preciso clicar em "Confirmar Envio". Segue a regra da tarefa, mas pode confundir.
- **Para o teste do usuário (não verificado no navegador):** aparência dos avisos nos dois temas e do bloco de favoritos; dica ao trocar de aba e corte do nome da empresa perto de 768 px; setas no tipo de pessoa; Tab até os botões na pergunta do CEP; Enter no login, nas telas de senha e na busca.

### Resumo Executor: rodada 2 (26/12/2026)
- **R1.1:** corrigido. O Enter repetido (tecla segurada) no botão Salvar é ignorado; um Enter novo nele continua gravando, e os outros botões não mudam. A correção não ficou no `handleKeyDown`, mas num ouvinte de teclado no documento, dentro do `KeyboardForm`: o "Salvar cidade" fica no rodapé do modal, fora do `<form>`, e tinha o mesmo problema.
- **Arquivos alterados:** `components/common/KeyboardForm.tsx` e este arquivo. As linhas do `PROXIMA_VERSAO.md` e do `BACKLOG.md` continuam valendo.
- **Validação:** `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. 45 testes temporários (jsdom, API simulada, fora do repositório) passaram: os 43 da rodada 1 e 2 novos, da tecla repetida no Salvar do formulário e no do modal da cidade. Um dos antigos falhou uma vez, porque o modal pegou o foco no meio do teste; o teste passou a esperar a janela abrir, sem mudança no código, e passou em duas execuções.
- **Não verificado:** segurar o Enter num navegador de verdade.

### Resumo Revisor: rodada 2 (26/12/2026): APROVADO
- **R1.1:** resolvido. Com a tecla segurada, o Enter repetido no Salvar é ignorado; um Enter novo grava. Vale também para o "Salvar cidade", no rodapé do modal, que a minha revisão da rodada 1 não tinha apontado. Os outros botões e o login não mudam.
- **O que a correção alterou:** só o `KeyboardForm.tsx`. O ouvinte de teclado age apenas no botão de envio do próprio formulário e sai junto com ele.
- **Conferido também:** `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. Testes próprios fora do repositório (jsdom, API simulada): 244 passaram, os 240 da rodada 1 e 4 novos, da tecla segurada.
- **Para o PO decidir:** continuam os dois pontos da rodada 1 (avisos dos favoritos sem a borda e Enter na senha do certificado).
- **Para o teste do usuário (não verificado no navegador):** segurar o Enter no último campo, no cadastro e no modal da cidade, além dos itens da rodada 1.

### Resumo PO: rodada 2 (26/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos, a regra do Enter (`KeyboardForm`), avisos, menu e logo no código. `pnpm build` passou e `pnpm lint` ficou com 0 erros.
- **Decisões sobre os avisos:** os dois avisos dos favoritos (limite de 5 e erro ao salvar) e o Enter na senha do certificado ficam como estão, salvo pedido do usuário no teste.
- **Roteiro no computador:**
  1. Cadastrar um fornecedor só com o teclado: Enter passa por todos os campos e para no Salvar, sem gravar antes. No tipo de pessoa, as setas trocam a opção.
  2. Segurar o Enter no último campo: não grava. Soltar e apertar de novo no Salvar: grava.
  3. Ctrl + Enter num campo, numa lista e na observação: salva. Com um campo obrigatório vazio: marca o erro e abre a aba certa.
  4. Na observação, Enter quebra a linha. Em lista fechada avança; em lista aberta escolhe a opção.
  5. Cadastrar uma cidade pelo "+": Ctrl + Enter salva só a cidade. Na pergunta do CEP, o Enter não muda o cadastro; com Tab se chega aos botões.
  6. Repetir rapidamente em Usuários, Empresas, Perfis (dados e permissões) e E-mail.
  7. Login, troca de senha e busca das listas: Enter como antes.
  8. A dica aparece na barra de status com um formulário aberto e some na lista.
  9. Avisos de sucesso e de erro, nos temas claro e escuro.
  10. Clicar no logo com o menu aberto e recolhido.
- **Roteiro no celular:**
  11. Menu: bloco de favoritos com estrela e o título "Menu principal". Sem favoritos, nenhum dos dois.
  12. O logo leva à tela inicial e fecha o menu, mesmo já estando nela.
  13. O Enter do teclado do celular avança de campo, e a dica não aparece.

### Resumo PO: rodada 2 (26/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 26/12/2026, no computador e no celular.
- **Achado no teste, fora desta tarefa:** o mesmo e-mail é aceito duas vezes na lista de contatos de um cadastro. Virou o VND-004 no `BACKLOG.md`.
