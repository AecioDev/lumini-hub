---
paths:
  - "Backend/microservices/api.auth/internal/**/menu*"
  - "Backend/microservices/api.auth/internal/service/auth_service.go"
  - "Frontend/src/components/layout/**"
  - "Frontend/src/routes/**"
  - "Frontend/src/hooks/useMenuFavorites.ts"
  - "Frontend/src/types/menu.ts"
  - "Frontend/src/utils/breadcrumb.ts"
---

# Menu lateral e favoritos

### O menu lateral vem dos dados, não é fixo no código

A barra lateral (`src/components/layout/SidebarMenu.tsx`, `Menu` do antd recursivo, de profundidade arbitrária) é montada a partir de `user.menuItems`, que vem no corpo da resposta de login/refresh/me, **não** de um arquivo de configuração estático. A fonte da verdade é a tabela `menu_items` do `api.auth` (domínio `MenuItem` autorreferenciado, `internal/domain/menu_item.go`), gerenciada por `/menu-items` (só de desenvolvedor, protegido por `admin.create_permissions`, ainda sem tela de administração: apenas CRUD). O `AuthService.GetMenuItemsForUser` monta a árvore e a filtra por usuário (o ADMIN vê tudo; um nó com `href` precisa da sua própria permissão vinculada ou do bypass do ADMIN; um nó de grupo puro, sem `href`, só fica visível se tiver algum descendente visível: nunca conceda acesso a ele por conta própria, já que não tem permissão própria para checar). Os ícones são strings do Iconify (prefixo `ph:` = Phosphor), desenhadas pelo `AppIcon` (`components/common/AppIcon.tsx`), nunca pelo `<Icon>` da biblioteca. Nada é buscado na internet (CFG-078): **ícone novo no menu (seed, migração ou cadastro) ou no código precisa entrar em `components/common/icons-data.ts`**, copiado do pacote `@iconify-json/ph` (que não é dependência do projeto); fora da lista ou vazio, aparece o ícone neutro `ph:circle` (nos favoritos, vazio continua com a estrela). **As `key`s dos itens do `Menu` do antd devem ser montadas a partir do `id` do item, não do seu `href`**: a árvore semeada de verdade tem hrefs duplicados em posições diferentes (por exemplo, "Clientes" aparece em Vendas > Cadastros e em Financeiro > Contas a Receber, ambos apontando para `/customers`), o que colide se o `href` for usado como chave. Os hrefs semeados são caminhos aninhados como `/settings/users`, não planos: confira sempre os `menu_items` da resposta real de login antes de ligar uma rota nova no frontend, não presuma o caminho. **Favoritos do menu** (CFG-034, 2026-10-30): cada usuário marca até 5 telas do menu (`domain.MaxMenuFavorites` no backend, `MAX_MENU_FAVORITES` em `hooks/useMenuFavorites.ts`; mantenha os dois iguais) como favoritas. Ficam na tabela `user_menu_favorites` do `api.auth` (`user_id`, `menu_item_id`, `position` = ordem no cabeçalho; sem FK de propósito: um item que sumiu do menu ou que o usuário deixou de enxergar é ignorado na leitura, `AuthService.FillFavorites`). `GET /auth/me`, login e refresh devolvem `favorite_menu_item_ids` no usuário; `PUT /auth/favorites` (`menu_item_ids`) troca a lista inteira de forma atômica, só aceita telas (com `href`) que o usuário enxerga, sem repetição e no máximo 5 (400 caso contrário), e só exige estar logado (é dado do próprio usuário, sem `RequirePermission`). No frontend, a estrela fica no `ItemLabel` do `SidebarMenu`, os favoritos aparecem no centro do `AppHeader` (`HeaderFavorites`, a partir do tablet; só ícone com dica abaixo de 1280 px) e, abaixo do tablet, no topo da gaveta (`FavoritesShortcuts`: um bloco com borda e estrela, seguido do título "Menu principal"; sem favoritos, nenhum dos dois aparece, CFG-067); toda a lógica passa por `useMenuFavorites`.

**Logo** (CFG-068): o do topo do menu (`SiderContent`) é um link para `/`, no menu aberto, no recolhido e na gaveta, que se fecha ao clicar (`onLogoClick`). Os outros logos não são links.

Para mudar a árvore do menu, edite as linhas de `menu_items` (ou, para os padrões do seed, `internal/seeder/menu_item_seeder.go`).
