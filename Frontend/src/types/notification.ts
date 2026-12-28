import type { ApiPagination } from "@/types/common";

export type NotificationLevel = "info" | "success" | "warning" | "error";

// Item de GET /notifications (notificações do próprio usuário).
export interface ApiNotification {
  id: number;
  created_at: string;
  type: string;
  level: NotificationLevel;
  title: string;
  message: string;
  link: string;
  /** `null` enquanto não lida. */
  read_at: string | null;
}

export interface ApiNotificationListPaginated {
  data: ApiNotification[];
  pagination?: ApiPagination;
}
