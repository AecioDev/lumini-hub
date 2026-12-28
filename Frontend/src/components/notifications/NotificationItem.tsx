import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  ExclamationCircleOutlined,
  InfoCircleOutlined,
} from "@ant-design/icons";
import { Button, theme, Typography } from "antd";
import dayjs from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime";
import "dayjs/locale/pt-br";
import { STATUS_COLORS } from "@/theme/antd-theme";
import type { ApiNotification } from "@/types/notification";

dayjs.extend(relativeTime);

const LEVELS = {
  info: { Icon: InfoCircleOutlined, label: "Informação" },
  success: { Icon: CheckCircleOutlined, label: "Sucesso" },
  warning: { Icon: ExclamationCircleOutlined, label: "Atenção" },
  error: { Icon: CloseCircleOutlined, label: "Erro" },
} as const;

// "há 5 minutos". Relógio do computador atrasado não vira "em alguns segundos".
function timeAgo(iso: string): string {
  const date = dayjs(iso);
  const now = dayjs();
  return (date.isAfter(now) ? now : date).locale("pt-br").from(now);
}

interface NotificationItemProps {
  notification: ApiNotification;
  onSelect: (notification: ApiNotification) => void;
}

export function NotificationItem({ notification, onSelect }: NotificationItemProps) {
  const { token } = theme.useToken();
  const level = notification.level in LEVELS ? notification.level : "info";
  const { Icon, label } = LEVELS[level];
  const unread = !notification.read_at;

  return (
    <Button
      type="text"
      block
      onClick={() => onSelect(notification)}
      style={{
        height: "auto",
        display: "flex",
        alignItems: "flex-start",
        justifyContent: "flex-start",
        gap: 10,
        padding: "10px 12px",
        textAlign: "left",
        whiteSpace: "normal",
        background: unread ? token.colorPrimaryBg : undefined,
      }}
    >
      <Icon aria-label={label} style={{ color: STATUS_COLORS[level], fontSize: 18, marginTop: 2 }} />
      {/* Spans em bloco: um botão não aceita <div> dentro. */}
      <span style={{ display: "block", flex: 1, minWidth: 0, overflowWrap: "anywhere" }}>
        <span style={{ display: "block", fontWeight: unread ? 600 : 400 }}>{notification.title}</span>
        <span style={{ display: "block", whiteSpace: "pre-line" }}>{notification.message}</span>
        <Typography.Text type="secondary" style={{ fontSize: token.fontSizeSM }}>
          <time dateTime={notification.created_at} title={dayjs(notification.created_at).format("DD/MM/YYYY HH:mm:ss")}>
            {timeAgo(notification.created_at)}
          </time>
          {unread && " · Não lida"}
        </Typography.Text>
      </span>
      {unread && (
        <span
          aria-hidden
          style={{ width: 8, height: 8, marginTop: 7, flexShrink: 0, borderRadius: "50%", background: token.colorPrimary }}
        />
      )}
    </Button>
  );
}
