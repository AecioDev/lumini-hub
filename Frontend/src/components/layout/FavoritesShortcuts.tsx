import type { ReactNode } from "react";
import { StarFilled } from "@ant-design/icons";
import { theme, Typography } from "antd";
import { FavoriteLink } from "@/components/layout/FavoriteLink";
import { useMenuFavorites } from "@/hooks/useMenuFavorites";
import { STATUS_COLORS } from "@/theme/antd-theme";

function SectionTitle({ children }: { children: ReactNode }) {
  return (
    <Typography.Text type="secondary" style={{ display: "block", padding: "0 8px 4px", fontSize: 12 }}>
      {children}
    </Typography.Text>
  );
}

// Topo da gaveta do menu (celular e telas estreitas, onde o cabeçalho não tem espaço): o bloco dos favoritos
// e, para separá-los do resto, o título do menu que vem logo abaixo. Sem favoritos, nada aparece.
export function FavoritesShortcuts() {
  const { favorites } = useMenuFavorites();
  const { token } = theme.useToken();

  if (favorites.length === 0) return null;

  return (
    <>
      <nav
        aria-label="Favoritos"
        style={{
          margin: "4px 8px 16px",
          padding: 8,
          border: `1px solid ${token.colorBorder}`,
          borderRadius: token.borderRadiusLG,
          background: token.colorFillQuaternary,
        }}
      >
        <SectionTitle>
          <StarFilled style={{ color: STATUS_COLORS.warning, marginRight: 6 }} />
          Favoritos
        </SectionTitle>
        {favorites.map((item) => (
          <FavoriteLink key={item.id} item={item} showLabel variant="list" />
        ))}
      </nav>
      <div style={{ padding: "0 16px" }}>
        <SectionTitle>Menu principal</SectionTitle>
      </div>
    </>
  );
}
