import { theme } from "antd";
import { Link } from "react-router-dom";
import { ActiveCompanySwitcher } from "@/components/layout/ActiveCompanySwitcher";
import { FavoritesShortcuts } from "@/components/layout/FavoritesShortcuts";
import { Logo } from "@/components/layout/Logo";
import { SidebarMenu } from "@/components/layout/SidebarMenu";
import { TOP_BAR_HEIGHT } from "@/components/layout/layout-constants";
import type { ApiUserMenuItem } from "@/types/menu";

interface SiderContentProps {
  /** Só ícones/logo (menu lateral recolhido). Na gaveta é sempre `false`. */
  collapsed: boolean;
  menuItems: ApiUserMenuItem[];
  /** Mostra os favoritos no topo do menu (só na gaveta; no menu fixo eles ficam no cabeçalho). */
  showFavorites?: boolean;
  /** Clique no logo, que leva à tela inicial (a gaveta se fecha, mesmo se a pessoa já estiver nela). */
  onLogoClick?: () => void;
}

// Conteúdo do menu: logo da marca no topo (mesma altura do cabeçalho), o menu, que é a única parte que rola,
// e no pé a empresa ativa (clicar abre a troca de empresa). É o mesmo no menu lateral fixo (AppSider) e na
// gaveta que o substitui em telas menores (MobileMenu).
export function SiderContent({
  collapsed,
  menuItems,
  showFavorites = false,
  onLogoClick,
}: SiderContentProps) {
  const { token } = theme.useToken();

  return (
    <div style={{ display: "flex", flexDirection: "column", height: "100%" }}>
      <div
        style={{
          height: TOP_BAR_HEIGHT,
          flexShrink: 0,
          boxSizing: "border-box",
          display: "flex",
          alignItems: "center",
          justifyContent: collapsed ? "center" : "flex-start",
          padding: collapsed ? 0 : "0 16px",
          borderBottom: `1px solid ${token.colorBorderSecondary}`,
        }}
      >
        <Link
          to="/"
          aria-label="Ir para a tela inicial"
          onClick={onLogoClick}
          // O espaço em volta aumenta a área de clique; no menu aberto, a margem mantém o logo no lugar.
          style={{ color: "inherit", padding: 8, marginLeft: collapsed ? 0 : -8, borderRadius: 8 }}
        >
          <Logo size={20} showWordmark={!collapsed} />
        </Link>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "8px 0" }}>
        {showFavorites && <FavoritesShortcuts />}
        <SidebarMenu items={menuItems} />
      </div>

      <ActiveCompanySwitcher collapsed={collapsed} />
    </div>
  );
}
