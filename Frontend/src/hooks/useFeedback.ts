import { useMemo, type ReactNode } from "react";
import { App as AntdApp } from "antd";
import { STATUS_COLORS } from "@/theme/antd-theme";

type FeedbackType = keyof typeof STATUS_COLORS;

// Borda na cor do tipo e um leve tom dela sobre o fundo do antd, que já muda com o tema.
function feedbackStyle(type: FeedbackType) {
  const color = STATUS_COLORS[type];
  const tint = `${color}24`; // 14% de opacidade
  return {
    border: `1px solid ${color}`,
    borderRadius: "inherit",
    backgroundImage: `linear-gradient(${tint}, ${tint})`,
  };
}

// Notification (canto superior direito) no lugar do `message` (toast
// centralizado) — mais legível e não empilha feio quando duas chamadas
// falham juntas (cada uma vira um card próprio, com título). Placement
// default vem de `notification={{ placement: "topRight" }}` no <App> raiz
// (src/App.tsx), então não precisa repetir aqui.
//
// Memoizado (useMemo) pra devolver a mesma referência entre renders — igual
// o `message`/`notification` que o antd já devolve via App.useApp() — assim
// dá pra usar `feedback` em array de dependências de useEffect sem disparar
// re-execução a cada render.
export function useFeedback() {
  const { notification } = AntdApp.useApp();

  return useMemo(() => {
    const show = (type: FeedbackType, message: string, description: ReactNode) =>
      notification[type]({ message, description, style: feedbackStyle(type) });
    return {
      success: (description: ReactNode, message = "Sucesso") => show("success", message, description),
      error: (description: ReactNode, message = "Erro") => show("error", message, description),
      /** Algo não deu certo ou pede cuidado, mas a ação não falhou. */
      warning: (description: ReactNode, message = "Atenção") => show("warning", message, description),
      info: (description: ReactNode, message = "Informação") => show("info", message, description),
    };
  }, [notification]);
}
