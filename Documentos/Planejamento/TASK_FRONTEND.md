# Tarefa de frontend: telas carregadas sob demanda e ícones dentro do sistema

- **Sprint:** 2
- **Situação:** Concluída (rodada 1)
- **IDs:** CFG-074 (telas) e CFG-078 (ícones)
- **Escrita em:** 28/12/2026
- **Área:** só `Frontend/`, mais as regras em `.claude/rules/frontend.md`, `.claude/rules/menu.md` e `GEMINI.md`
- **Depende de:** nada. Sem mudança de API, banco, permissão ou rota.

## Objetivo

O sistema abre baixando só o necessário para a primeira tela, e os ícones do menu não dependem mais de um serviço da internet.

## Situação atual

- `src/routes/router.tsx` importa as 25 telas de uma vez. O build gera um único JavaScript de 1,7 MB.
- `@iconify/react` busca os ícones em `api.iconify.design` na hora do uso. É usado em `SidebarMenu.tsx`, `FavoriteLink.tsx` e `ActiveCompanySwitcher.tsx`.
- O nome do ícone do menu vem do banco (`menu_items.icon`). Todos os do seed e das migrações são da família `ph:` (Phosphor).

## Decisões fechadas: CFG-074

1. Cada página de `src/pages/` vira um arquivo próprio, carregado quando a rota abre. Ficam no pacote inicial só `LoginPage`, os layouts e as proteções de rota.
2. **Sem permissão, a tela não é baixada:** o `RequirePermission` decide antes.
3. **Enquanto carrega:** menu, cabeçalho e barra de status continuam na tela; só a área do conteúdo mostra um `Skeleton` do antd. Vale também na primeira abertura e nas telas do `AuthLayout`. Atenção ao `v7_startTransition` do `App.tsx`: com ele, a tela antiga pode ficar parada, sem nenhum sinal, até a nova chegar. O clique precisa ter resposta visível. Em carregamento instantâneo, evitar o skeleton piscando.
4. **Versão nova publicada com a aba aberta:** o arquivo antigo da tela deixa de existir. A página se recarrega **uma vez**, sozinha, e abre a tela em que o usuário clicou. O servidor responde com o `index.html` no lugar do arquivo que falta (`deploy/Caddyfile`), então a falha pode ser de tipo de conteúdo, não 404.
5. **Se falhar de novo, ou sem internet:** mensagem "Não foi possível carregar esta tela. Verifique a conexão e tente novamente.", com o botão "Tentar novamente", sem laço de recarga. O menu continua funcionando, e ir para outra tela já carregada tira a mensagem.
6. Um erro de programação dentro de uma tela **não** pode ser confundido com falha de carregamento nem causar recarga.
7. Nenhuma biblioteca nova para isto. Sem divisão manual de bibliotecas (`manualChunks`), a menos que o ganho seja medido e explicado no resumo.

## Decisões fechadas: CFG-078

1. Os ícones usados ficam num arquivo do projeto, só com os necessários: os do seed e das migrações de menu e os citados no código. **Não** empacotar a família inteira.
2. Usar a versão sem rede da biblioteca atual (`@iconify/react/offline`), para que **nenhum** pedido saia para fora, nem com ícone desconhecido.
3. Um componente único para ícone, usado nos três lugares. Ícone fora da lista ou vazio mostra um ícone neutro da mesma família no menu; nos favoritos, vazio continua com a estrela, como hoje.
4. Tamanho, cor e alinhamento iguais aos atuais.
5. Os dados dos ícones vêm do pacote oficial da família (`@iconify-json/ph`), copiados para o arquivo do projeto, com a licença citada em comentário. O pacote não fica como dependência do projeto.
6. Registrar em `menu.md` que ícone novo no menu precisa entrar nesse arquivo.

## Fica de fora

- Cache no servidor (CFG-075), tempo limite do axios (CFG-077) e tela de administração do menu (CFG-039).
- Trocar os ícones do antd ou qualquer visual. Mudança de rota, permissão ou `menu_items`.

## Critérios de aceite

1. `pnpm build` gera um arquivo por tela, e o JavaScript inicial fica menor. O resumo traz o tamanho antes e depois (total e o baixado até o login).
2. Todas as rotas atuais continuam iguais: endereço, permissão, título e botão voltar do navegador.
3. Decisões 3 a 6 do CFG-074 atendidas.
4. `api.iconify.design` não aparece em `dist/`, e os ícones do menu, dos favoritos e do seletor de empresa continuam iguais.
5. Todo ícone citado no seed, nas migrações e no código existe no arquivo.
6. `pnpm build` e `pnpm lint` sem erros e sem avisos novos (hoje são 7 avisos antigos).
7. Regra registrada em `frontend.md`: tela nova entra no `router.tsx` sob demanda. `GEMINI.md` em dia, abaixo de 24.000 bytes.

## Divisão dos testes (para não repetir)

- **Executor:** `pnpm build`, `pnpm lint`, critérios 1, 4 e 5 por busca no `dist/`.
- **Revisor:** leitura crítica das decisões 3 a 6 do CFG-074 (laço de recarga, navegação durante a carga, erro comum de tela) e critérios 2, 3 e 7. Rodar de novo só o que gerar dúvida.
- **Usuário:** comportamento no navegador, no PC e no celular. Sem automação de navegador.

## Andamento

### Resumo Executor: rodada 1 (28/12/2026)
- **Feito:** cada tela entra no router por `lazyScreen`, com um `Suspense` próprio (novo a cada tela, por isso o skeleton aparece mesmo com `v7_startTransition`; só após 400 ms, antes disso a área fica em branco). Falha de carregamento (só as mensagens de import dos navegadores; outro erro segue como hoje): se o servidor responde (`HEAD index.html`) e a tela ainda não recarregou (marca em `sessionStorage` por tela, apagada quando ela carrega), recarrega; senão, mensagem com "Tentar novamente", que só recarrega com o servidor respondendo. Ícones: `AppIcon` + `icons-data.ts` (29, com o neutro `ph:circle` e os do histórico do seed), via `@iconify/react/offline`.
- **Arquivos alterados:** `routes/{router,lazyScreen}.tsx`, `components/common/{AppIcon.tsx,ScreenFallbacks.tsx,icons-data.ts}`, `utils/server-reachable.ts`, `SidebarMenu`, `FavoriteLink`, `ActiveCompanySwitcher`, `frontend.md`, `menu.md`, `GEMINI.md`.
- **Validação:** `pnpm build` ok; `pnpm lint` 0 erros e os 7 avisos antigos. JS antes: 1 arquivo, 1.690 kB (527 gzip). Depois: 52 arquivos, total 1.714 kB (566 gzip); inicial até o login 1.251 kB (399 gzip). Nenhum `api.iconify.design` no build; os 28 ícones citados em seed, migrações e código estão no arquivo.
- **Não verificado / avisos:** nada testado em navegador (skeleton, recarga, sem conexão, visual dos ícones). Resta o aviso do Vite de arquivo acima de 500 kB (bibliotecas no pacote inicial; sem `manualChunks`). O `pnpm build` regravou o `dist/`.

### Resumo Revisor: rodada 1 (28/12/2026): APROVADO
- **Conferido (leitura do código):** sem laço de recarga (uma por tela; `sessionStorage` com exceção = nenhuma recarga); mensagens de import de Chrome/Edge, Firefox, Safari (inclusive MIME) e de CSS do Vite cobertas; a recarga abre a tela clicada e não ocorre se o usuário já saiu dela, então não descarta formulário; erro de programação não recarrega; `RequirePermission` decide antes do download; no router só mudaram os `element`; nenhum outro arquivo importa páginas; `AppIcon` offline, com os 29 ícones em 256x256; regra em `frontend.md` e `GEMINI.md` com 20.183 bytes. Build e lint não repetidos.
- **Avisos (não pedem correção):** na primeira abertura de cada tela a área do conteúdo fica em branco por cerca de 300 ms; se uma tela nunca carregar após a recarga automática, a marca dela fica na aba, e uma falha futura mostra a mensagem com "Tentar novamente" em vez de recarregar sozinha; item de menu sem ícone agora mostra o círculo neutro (decisão 3).
- **Não verificado:** nada em navegador (skeleton, recarga, sem conexão, visual dos ícones).

### Resumo PO: rodada 1 (28/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos, carregamento das telas, recarga e ícone único. Tipos sem erros; lint com 0 erros e os 7 avisos antigos.
- **Roteiro** (`pnpm dev`, sem mexer no backend):
  1. Entrar e abrir todas as telas do menu, no PC e no celular; voltar e avançar.
  2. Abrir cadastro e edição de um cliente, preencher e salvar.
  3. Rede lenta: o menu continua e o conteúdo mostra o carregamento.
  4. Sem internet, abrir tela ainda não visitada: mensagem e botão; ir para uma já visitada; voltar a rede e tentar de novo.
  5. Ícones no menu aberto, recolhido e do celular, nos favoritos e no seletor de empresa.
  6. Na VM, depois de publicar: aba aberta na versão antiga, clicar em tela ainda não aberta; recarrega uma vez e abre a tela clicada.

### Resumo PO: rodada 1 (28/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 28/12/2026, no computador e no celular (itens 1 a 5 do roteiro).
- **Fica para conferir na VM, a partir da segunda publicação com esta mudança:** a recarga única com a aba aberta na versão antiga (item 6).
