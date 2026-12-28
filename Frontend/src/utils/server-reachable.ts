const TIMEOUT_MS = 8000;

// Sem conexão, recarregar trocaria o sistema pela página de erro do navegador: antes, confere se o
// servidor responde.
export async function isServerReachable(): Promise<boolean> {
  const controller = new AbortController();
  const timer = window.setTimeout(() => controller.abort(), TIMEOUT_MS);
  try {
    const response = await fetch(`${import.meta.env.BASE_URL}index.html`, {
      method: "HEAD",
      cache: "no-store",
      signal: controller.signal,
    });
    return response.ok;
  } catch {
    return false;
  } finally {
    window.clearTimeout(timer);
  }
}

export async function reloadIfServerReachable(): Promise<boolean> {
  const reachable = await isServerReachable();
  if (reachable) window.location.reload();
  return reachable;
}
