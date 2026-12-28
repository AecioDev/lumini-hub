import { lazy, Suspense, useState, type ComponentType } from "react";
import { ScreenLoadError, ScreenSkeleton } from "@/components/common/ScreenFallbacks";
import { isServerReachable } from "@/utils/server-reachable";

const RELOADED_KEY_PREFIX = "lumini-hub:screen-reload:";

// Mensagens do Chrome, do Firefox, do Safari e do Vite para "o arquivo não carregou". Qualquer outro
// erro é erro de programação e segue o caminho normal, sem recarga.
const LOAD_FAILURE =
  /dynamically imported module|importing a module script failed|valid javascript mime type|unable to preload css/i;

// Marca a recarga desta tela; devolve false se ela já foi feita (ou se não há como lembrar disso),
// o que impede o laço de recarga.
function markReload(name: string): boolean {
  try {
    const key = RELOADED_KEY_PREFIX + name;
    if (window.sessionStorage.getItem(key)) return false;
    window.sessionStorage.setItem(key, "1");
    return true;
  } catch {
    return false;
  }
}

function clearReloadMark(name: string) {
  try {
    window.sessionStorage.removeItem(RELOADED_KEY_PREFIX + name);
  } catch {
    // sem sessionStorage não há marca para apagar
  }
}

// Tela carregada só quando a rota abre (CFG-074). Toda tela nova entra no router.tsx por aqui.
// `name` é o nome do export da página. Devolve o elemento pronto para o `element` da rota.
export function lazyScreen<Name extends string>(
  load: () => Promise<Record<Name, ComponentType>>,
  name: Name
) {
  let failed = false;

  const create = () =>
    lazy(async (): Promise<{ default: ComponentType }> => {
      const path = window.location.pathname;
      try {
        const module = await load();
        clearReloadMark(name);
        return { default: module[name] };
      } catch (error) {
        if (!(error instanceof Error) || !LOAD_FAILURE.test(error.message)) throw error;
        // Versão nova publicada com a aba aberta: recarrega uma vez, já no endereço da tela clicada.
        // Se o usuário já saiu dela, não recarrega (perderia o que estivesse fazendo na outra).
        if ((await isServerReachable()) && window.location.pathname === path && markReload(name)) {
          window.location.reload();
          return new Promise<never>(() => {});
        }
        failed = true;
        return { default: ScreenLoadError };
      }
    });

  let current = create();

  function LazyScreen() {
    // Depois de uma falha, a próxima visita tenta carregar de novo.
    const [Screen] = useState(() => {
      if (failed) {
        failed = false;
        current = create();
      }
      return current;
    });

    // Um Suspense por tela: sendo novo a cada navegação, o "carregando" aparece mesmo com o
    // v7_startTransition, que manteria a tela anterior parada num Suspense já exibido.
    return (
      <Suspense fallback={<ScreenSkeleton />}>
        <Screen />
      </Suspense>
    );
  }

  return <LazyScreen />;
}
