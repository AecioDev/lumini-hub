import axios, { isAxiosError, type AxiosError, type InternalAxiosRequestConfig } from "axios";

// Marcas de tempo de cada tentativa, para separar demora de sistema fora do ar (utils/api-error.ts).
declare module "axios" {
  interface InternalAxiosRequestConfig {
    startedAt?: number;
    elapsedMs?: number;
  }
}

// Instância única do axios. baseURL aponta sempre para o api.gateway — nenhuma
// tela/serviço deve falar direto com api.auth/api.core (ver CLAUDE.md do projeto).
export const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL,
  withCredentials: true,
  // Limite geral; as chamadas demoradas (e-mail de teste, envio de arquivo) informam o seu no serviço.
  timeout: 30_000,
  // Tempo esgotado vem como ETIMEDOUT (ECONNABORTED também é usado para chamada abortada pelo navegador).
  transitional: { clarifyTimeoutError: true },
  headers: { "Content-Type": "application/json" },
});

interface RetryableRequestConfig extends InternalAxiosRequestConfig {
  _retry?: boolean;
}

// login/refresh-token nunca devem tentar se auto-renovar (evita loop).
function isLoginOrRefreshCall(url?: string): boolean {
  if (!url) return false;
  return url.includes("/auth/login") || url.includes("/auth/refresh-token");
}

// A checagem de sessão do AuthContext (bootstrap) já trata o 401 de forma
// gracil (usuário fica null, ProtectedRoute redireciona via SPA) — não faz
// sentido essa chamada específica forçar um reload duro da página.
function isMeCall(url?: string): boolean {
  return !!url && url.includes("/auth/me");
}

// Evita disparar N refreshes em paralelo quando várias requisições tomam 401 juntas.
let refreshInFlight: Promise<void> | null = null;

function redirectToLogin() {
  if (typeof window !== "undefined" && window.location.pathname !== "/login") {
    window.location.href = "/login";
  }
}

// Roda em toda tentativa, inclusive na repetida depois de renovar a sessão.
api.interceptors.request.use((config) => {
  config.startedAt = Date.now();
  return config;
});

api.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const original = error.config as RetryableRequestConfig | undefined;
    if (original?.startedAt) original.elapsedMs = Date.now() - original.startedAt;

    const shouldTryRefresh =
      error.response?.status === 401 &&
      original &&
      !original._retry &&
      !isLoginOrRefreshCall(original.url);

    if (!shouldTryRefresh) {
      return Promise.reject(error);
    }

    original._retry = true;

    try {
      // A própria promessa se limpa: quem esperava por ela não apaga uma renovação mais nova.
      refreshInFlight ??= api
        .post("/auth/refresh-token")
        .then(() => undefined)
        .finally(() => {
          refreshInFlight = null;
        });
      await refreshInFlight;
      return api(original);
    } catch (refreshError) {
      // Só vai para o login se a API recusou a renovação; demora ou sistema fora do ar mantêm a tela.
      const status = isAxiosError(refreshError) ? refreshError.response?.status : undefined;
      if ((status === 401 || status === 403) && !isMeCall(original.url)) {
        redirectToLogin();
      }
      return Promise.reject(refreshError);
    }
  }
);
