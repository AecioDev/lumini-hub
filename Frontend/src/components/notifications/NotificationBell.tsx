import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { BellOutlined } from "@ant-design/icons";
import { Alert, Badge, Button, Empty, Flex, Popover, Spin, theme, Typography } from "antd";
import { BREAKPOINT_TABLET } from "@/components/layout/layout-constants";
import { NotificationItem } from "@/components/notifications/NotificationItem";
import { useMediaQuery } from "@/hooks/useMediaQuery";
import { useNotifications } from "@/hooks/useNotifications";
import type { ApiNotification } from "@/types/notification";

// Só caminhos do próprio sistema: uma única "/" no começo ("//site" e "/\site" levariam para fora).
const isInternalLink = (link: string) => /^\/(?![/\\])/.test(link);

// Sininho do cabeçalho: contador de não lidas e a lista ligada a ele.
export function NotificationBell() {
  const { unreadCount, items, hasMore, loading, error, reload, loadNext, markAsRead, markAllAsRead } =
    useNotifications();
  const { token } = theme.useToken();
  const isMobile = !useMediaQuery(`(min-width: ${BREAKPOINT_TABLET}px)`);
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const [open, setOpen] = useState(false);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const panelRef = useRef<HTMLDivElement>(null);

  const close = () => {
    setOpen(false);
    buttonRef.current?.focus();
  };

  useEffect(() => {
    setOpen(false);
  }, [pathname]);

  // Esc fecha, esteja o foco no sininho ou dentro da lista.
  useEffect(() => {
    if (!open) return;
    const onKeyDown = (event: globalThis.KeyboardEvent) => {
      if (event.key !== "Escape") return;
      setOpen(false);
      buttonRef.current?.focus();
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [open]);

  const handleOpenChange = (next: boolean) => {
    setOpen(next);
    if (next) reload();
  };

  // A lista fica no fim do documento: ao sair dela com Tab, volta para o sininho.
  const handlePanelKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key !== "Tab") return;
    const buttons = panelRef.current?.querySelectorAll<HTMLButtonElement>("button:not(:disabled)");
    const edge = event.shiftKey ? buttons?.[0] : buttons?.[buttons.length - 1];
    const onPanel = event.target === panelRef.current;
    if (!buttons?.length || event.target === edge || (event.shiftKey && onPanel)) {
      event.preventDefault();
      close();
    }
  };

  const handleSelect = (notification: ApiNotification) => {
    markAsRead(notification);
    if (notification.link && isInternalLink(notification.link)) {
      close();
      navigate(notification.link);
    }
  };

  const handleMarkAll = () => {
    markAllAsRead();
    // O botão some com o contador zerado: o foco fica na lista.
    panelRef.current?.focus();
  };

  const label =
    unreadCount === 0
      ? "Notificações"
      : `Notificações, ${unreadCount} ${unreadCount === 1 ? "não lida" : "não lidas"}`;

  const content = (
    <div
      ref={panelRef}
      role="dialog"
      aria-label="Notificações"
      tabIndex={-1}
      onKeyDown={handlePanelKeyDown}
      style={{ width: isMobile ? "100%" : 360, outline: "none" }}
    >
      <Flex
        align="center"
        justify="space-between"
        gap={8}
        style={{ padding: "8px 12px", minHeight: 48, borderBottom: `1px solid ${token.colorBorderSecondary}` }}
      >
        <Typography.Text strong>Notificações</Typography.Text>
        {/* Só depois da primeira página, para a resposta dela não desmarcar o que foi marcado. */}
        {unreadCount > 0 && !(loading && items.length === 0) && (
          <Button type="link" size="small" onClick={handleMarkAll} style={{ padding: 0 }}>
            Marcar todas como lidas
          </Button>
        )}
      </Flex>

      <div style={{ maxHeight: "min(440px, calc(100vh - 160px))", overflowY: "auto", padding: 4 }}>
        {items.length > 0 && (
          <ul style={{ listStyle: "none", margin: 0, padding: 0, display: "flex", flexDirection: "column", gap: 2 }}>
            {items.map((notification) => (
              <li key={notification.id}>
                <NotificationItem notification={notification} onSelect={handleSelect} />
              </li>
            ))}
          </ul>
        )}

        {loading && (
          <Flex justify="center" style={{ padding: 16 }} role="status" aria-label="Carregando notificações">
            <Spin />
          </Flex>
        )}

        {!loading && error && (
          <Alert
            type="error"
            message={error}
            action={
              <Button size="small" onClick={loadNext}>
                Tentar de novo
              </Button>
            }
            style={{ margin: 8 }}
          />
        )}

        {!loading && !error && items.length === 0 && (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="Nenhuma notificação" />
        )}

        {!loading && !error && hasMore && (
          <Button type="link" block onClick={loadNext}>
            Carregar mais
          </Button>
        )}
      </div>
    </div>
  );

  return (
    <Popover
      content={content}
      trigger="click"
      open={open}
      onOpenChange={handleOpenChange}
      afterOpenChange={(visible) => {
        if (visible) panelRef.current?.focus({ preventScroll: true });
      }}
      placement={isMobile ? "bottom" : "bottomRight"}
      arrow={!isMobile}
      // No celular a caixa ocupa a largura da tela, com 8 px de margem de cada lado.
      overlayStyle={isMobile ? { width: "100vw", paddingInline: 8, boxSizing: "border-box" } : undefined}
      overlayInnerStyle={{ padding: 0 }}
    >
      <Badge count={unreadCount} overflowCount={99} size="small" offset={[-2, 2]}>
        <Button
          ref={buttonRef}
          shape="circle"
          icon={<BellOutlined />}
          aria-label={label}
          aria-haspopup="dialog"
          aria-expanded={open}
        />
      </Badge>
    </Popover>
  );
}
