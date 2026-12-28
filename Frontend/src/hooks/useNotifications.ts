import { useCallback, useEffect, useRef, useState } from "react";
import { useLocation } from "react-router-dom";
import { useFeedback } from "@/hooks/useFeedback";
import { notificationService } from "@/services/notifications/notification-service";
import type { ApiNotification } from "@/types/notification";
import { getApiErrorMessage } from "@/utils/api-error";

const PAGE_SIZE = 20;
const POLL_INTERVAL_MS = 60_000;
// Sem mouse, toque ou teclado por este tempo, a consulta periódica para: uma tela esquecida aberta não
// pode manter a sessão viva para sempre.
const IDLE_LIMIT_MS = 15 * 60_000;
const ACTIVITY_EVENTS = ["pointermove", "pointerdown", "keydown", "wheel", "touchstart"] as const;

const setReadAt = (items: ApiNotification[], ids: number[], readAt: string | null) =>
  items.map((item) => (ids.includes(item.id) ? { ...item, read_at: readAt } : item));

// Contador e lista de notificações do usuário logado. O estado é de quem usa o hook: monte o componente
// com `key` no id do usuário, para nada de um usuário aparecer para outro.
export function useNotifications() {
  const feedback = useFeedback();
  const { pathname } = useLocation();

  const [unreadCount, setUnreadCount] = useState(0);
  const [items, setItems] = useState<ApiNotification[]>([]);
  const [page, setPage] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Cancela as buscas pendentes ao sair; `countSeq` e `listSeq` descartam as respostas ultrapassadas.
  const abortRef = useRef(new AbortController());
  const countSeq = useRef(0);
  const listSeq = useRef(0);

  useEffect(() => {
    const controller = new AbortController();
    abortRef.current = controller;
    return () => controller.abort();
  }, []);

  const refreshCount = useCallback(async () => {
    const seq = ++countSeq.current;
    try {
      const count = await notificationService.unreadCount(abortRef.current.signal);
      if (seq === countSeq.current) setUnreadCount(count);
    } catch {
      // Falha no contador é silenciosa: fica o último valor.
    }
  }, []);

  // Ao entrar e ao trocar de tela.
  useEffect(() => {
    void refreshCount();
  }, [pathname, refreshCount]);

  // A cada 60 segundos (com a aba visível e o usuário ativo) e ao voltar para a aba.
  useEffect(() => {
    let lastActivity = Date.now();
    const isIdle = () => Date.now() - lastActivity >= IDLE_LIMIT_MS;

    const onActivity = () => {
      const wasIdle = isIdle();
      lastActivity = Date.now();
      if (wasIdle) void refreshCount();
    };
    const onVisibilityChange = () => {
      if (!document.hidden) void refreshCount();
    };
    const timer = window.setInterval(() => {
      if (!document.hidden && !isIdle()) void refreshCount();
    }, POLL_INTERVAL_MS);

    ACTIVITY_EVENTS.forEach((event) => window.addEventListener(event, onActivity, { capture: true, passive: true }));
    document.addEventListener("visibilitychange", onVisibilityChange);
    return () => {
      window.clearInterval(timer);
      ACTIVITY_EVENTS.forEach((event) => window.removeEventListener(event, onActivity, { capture: true }));
      document.removeEventListener("visibilitychange", onVisibilityChange);
    };
  }, [refreshCount]);

  const fetchPage = useCallback(async (nextPage: number) => {
    const seq = ++listSeq.current;
    setLoading(true);
    setError(null);
    try {
      const result = await notificationService.list(nextPage, PAGE_SIZE, abortRef.current.signal);
      if (seq !== listSeq.current) return;
      const received = result.data ?? [];
      // Um aviso novo entre uma página e outra empurra os demais: sem repetir os que já estão na lista.
      setItems((current) => {
        if (nextPage === 1) return received;
        const known = new Set(current.map((item) => item.id));
        return [...current, ...received.filter((item) => !known.has(item.id))];
      });
      setPage(nextPage);
      setHasMore(nextPage < (result.pagination?.totalPages ?? 0));
    } catch (err) {
      if (seq === listSeq.current) setError(getApiErrorMessage(err, "Não foi possível carregar as notificações."));
    } finally {
      if (seq === listSeq.current) setLoading(false);
    }
  }, []);

  // Busca tudo de novo, do começo: a cada abertura da lista.
  const reload = useCallback(() => {
    setItems([]);
    setPage(0);
    setHasMore(false);
    void refreshCount();
    void fetchPage(1);
  }, [fetchPage, refreshCount]);

  // "Carregar mais" e "Tentar de novo": repete a página que falhou ou busca a seguinte.
  const loadNext = useCallback(() => void fetchPage(page + 1), [fetchPage, page]);

  // Muda a tela na hora e desfaz se a chamada falhar. Respostas do contador pedidas antes são descartadas.
  const applyRead = async (ids: number[], removed: number, request: () => Promise<void>) => {
    const { signal } = abortRef.current;
    countSeq.current++;
    setItems((current) => setReadAt(current, ids, new Date().toISOString()));
    setUnreadCount((count) => Math.max(0, count - removed));
    try {
      await request();
    } catch (err) {
      if (signal.aborted) return;
      countSeq.current++;
      setItems((current) => setReadAt(current, ids, null));
      setUnreadCount((count) => count + removed);
      feedback.error(getApiErrorMessage(err, "Não foi possível marcar como lida."));
    }
    if (!signal.aborted) void refreshCount();
  };

  const markAsRead = (notification: ApiNotification) => {
    if (notification.read_at) return;
    void applyRead([notification.id], 1, () => notificationService.markAsRead(notification.id));
  };

  const markAllAsRead = () => {
    const ids = items.filter((item) => !item.read_at).map((item) => item.id);
    void applyRead(ids, unreadCount, () => notificationService.markAllAsRead());
  };

  return { unreadCount, items, hasMore, loading, error, reload, loadNext, markAsRead, markAllAsRead };
}
