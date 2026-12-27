import { useSyncExternalStore } from "react";

// Formulários com Enter e Ctrl + Enter (KeyboardForm) que estão visíveis agora. A barra de status usa
// isso para mostrar a dica só quando ela vale.
const visibleForms = new Set<HTMLFormElement>();
const listeners = new Set<() => void>();

export function setKeyboardFormVisible(form: HTMLFormElement, visible: boolean) {
  if (visible === visibleForms.has(form)) return;
  if (visible) visibleForms.add(form);
  else visibleForms.delete(form);
  listeners.forEach((notify) => notify());
}

export function useHasKeyboardForm(): boolean {
  return useSyncExternalStore(
    (notify) => {
      listeners.add(notify);
      return () => listeners.delete(notify);
    },
    () => visibleForms.size > 0
  );
}
