import { api } from "../common/api";
import type { ApiResponse } from "@/types/common";
import type { ApiNotificationListPaginated } from "@/types/notification";

export const notificationService = {
  async list(page: number, limit: number, signal?: AbortSignal): Promise<ApiNotificationListPaginated> {
    const { data } = await api.get<ApiResponse<ApiNotificationListPaginated>>("/notifications", {
      params: { page, limit },
      signal,
    });
    return data.data!;
  },

  async unreadCount(signal?: AbortSignal): Promise<number> {
    const { data } = await api.get<ApiResponse<{ count: number }>>("/notifications/unread-count", { signal });
    return data.data?.count ?? 0;
  },

  async markAsRead(id: number): Promise<void> {
    await api.put(`/notifications/${id}/read`);
  },

  async markAllAsRead(): Promise<void> {
    await api.put("/notifications/read-all");
  },
};
