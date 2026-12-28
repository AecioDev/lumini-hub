import { Button, Result, Skeleton } from "antd";
import { useEffect, useState } from "react";
import { reloadIfServerReachable } from "@/utils/server-reachable";

// O React só troca o "carregando" pela tela depois de uns 300 ms; um skeleton que aparecesse antes
// disso piscaria mesmo em carregamento instantâneo.
const SKELETON_DELAY_MS = 400;

// Área do conteúdo enquanto o arquivo da tela não chega (menu e cabeçalho continuam na tela).
export function ScreenSkeleton() {
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    const timer = window.setTimeout(() => setVisible(true), SKELETON_DELAY_MS);
    return () => window.clearTimeout(timer);
  }, []);

  return visible ? <Skeleton active title paragraph={{ rows: 6 }} /> : null;
}

export function ScreenLoadError() {
  const [retrying, setRetrying] = useState(false);

  // O navegador pode guardar a falha do arquivo: só recarregando a página ele é pedido de novo.
  const retry = async () => {
    setRetrying(true);
    if (!(await reloadIfServerReachable())) setRetrying(false);
  };

  return (
    <Result
      status="warning"
      title="Não foi possível carregar esta tela. Verifique a conexão e tente novamente."
      extra={
        <Button type="primary" loading={retrying} onClick={() => void retry()}>
          Tentar novamente
        </Button>
      }
    />
  );
}
