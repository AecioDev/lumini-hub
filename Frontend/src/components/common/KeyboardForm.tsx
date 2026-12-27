import { useEffect, useRef, type FormEvent, type KeyboardEvent, type ReactNode } from "react";
import { setKeyboardFormVisible } from "./keyboard-form-store";

interface KeyboardFormProps {
  id?: string;
  /** O `handleSubmit(...)` do react-hook-form, ou outra função que devolva a promessa da gravação. */
  onSubmit: (event: FormEvent<HTMLFormElement>) => Promise<void>;
  children: ReactNode;
}

const FIELD_SELECTOR = [
  "input:not([type=file], [type=hidden], [type=button], [type=submit])",
  "textarea",
  "button[role=switch]",
].join(", ");

// Grupo de opções (ex.: tipo de pessoa): conta como um campo só.
const radioGroupOf = (element: Element) => element.closest(".ant-radio-group");

// O botão Salvar pode ficar fora do <form>, ligado pelo atributo `form` (rodapé de um modal).
const submitButtonOf = (form: HTMLFormElement) =>
  Array.from(form.elements).find(
    (element): element is HTMLButtonElement =>
      element instanceof HTMLButtonElement && element.type === "submit"
  );

// Escondido inclui o que está em outra aba: o antd a mantém na página com `display: none`.
function isHidden(element: Element, form: HTMLFormElement) {
  for (let node: Element | null = element; node && node !== form; node = node.parentElement) {
    const { display, visibility } = getComputedStyle(node);
    if (display === "none" || visibility === "hidden") return true;
  }
  return false;
}

// Um modal aberto sobre o formulário. O foco leva um instante para ir para ele, e nesse intervalo as
// teclas ainda chegam ao formulário de trás.
const isBehindModal = (form: HTMLFormElement) =>
  Array.from(document.querySelectorAll<HTMLElement>(".ant-modal-wrap")).some(
    (modal) => modal.style.display !== "none" && !modal.contains(form)
  );

function focusNextField(form: HTMLFormElement, current: Element) {
  const fields = Array.from(form.querySelectorAll<HTMLInputElement>(FIELD_SELECTOR));
  const group = radioGroupOf(current);
  const next = fields
    .slice(fields.findIndex((field) => field === current) + 1)
    .find(
      (field) =>
        !field.disabled && !(group && radioGroupOf(field) === group) && !isHidden(field, form)
    );
  if (!next) {
    submitButtonOf(form)?.focus();
    return;
  }
  const checked = radioGroupOf(next)?.querySelector<HTMLInputElement>("input:checked:enabled");
  const target = checked ?? next;
  target.focus();
  // Como no Tab: o texto do campo chega selecionado.
  if (target.matches("input:not([type=radio], [type=checkbox])")) target.select();
}

// O <form> de todo cadastro e configuração: Enter vai para o próximo campo e, do último, para o botão
// Salvar; Ctrl + Enter salva. Também impede gravar duas vezes enquanto a gravação não termina.
export function KeyboardForm({ id, onSubmit, children }: KeyboardFormProps) {
  const formRef = useRef<HTMLFormElement>(null);
  const isSaving = useRef(false);

  // O tamanho vai a zero quando a aba ou o modal do formulário se esconde. Sem botão Salvar (só leitura),
  // a dica não se aplica.
  useEffect(() => {
    const form = formRef.current;
    if (!form) return;
    const observer = new ResizeObserver(([entry]) =>
      setKeyboardFormVisible(form, entry.contentRect.width > 0 && submitButtonOf(form) !== undefined)
    );
    observer.observe(form);
    return () => {
      observer.disconnect();
      setKeyboardFormVisible(form, false);
    };
  }, []);

  // Segurar o Enter no último campo leva o foco ao Salvar, e as repetições da tecla o acionariam: só um Enter
  // novo grava. No documento porque o Salvar de um modal fica fora do <form>.
  useEffect(() => {
    const blockRepeatOnSubmit = (event: globalThis.KeyboardEvent) => {
      if (event.key !== "Enter" || !event.repeat) return;
      const { target } = event;
      if (
        target instanceof HTMLButtonElement &&
        target.type === "submit" &&
        target.form === formRef.current
      ) {
        event.preventDefault();
      }
    };
    document.addEventListener("keydown", blockRepeatOnSubmit, true);
    return () => document.removeEventListener("keydown", blockRepeatOnSubmit, true);
  }, []);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    // No React o envio se propaga até pelo portal do modal: sem isto, salvar um cadastro de apoio enviaria
    // também o formulário em volta.
    event.stopPropagation();
    if (isSaving.current) return;
    isSaving.current = true;
    try {
      await onSubmit(event);
    } finally {
      isSaving.current = false;
    }
  };

  // Na fase de captura, antes do Select do antd, que abriria a lista com o Enter.
  const handleKeyDown = (event: KeyboardEvent<HTMLFormElement>) => {
    const form = event.currentTarget;
    const target = event.target as HTMLElement;
    if (event.key !== "Enter" || event.nativeEvent.isComposing) return;
    // As teclas de um modal aberto de dentro do formulário também passam por aqui.
    if (!form.contains(target)) return;

    const submitButton = submitButtonOf(form);
    const saves = event.ctrlKey && !event.altKey;
    const isField = target.matches(FIELD_SELECTOR);
    // Botões e links continuam com o Enter deles.
    if (!isField && !(saves && target === submitButton)) return;

    const isBlocked = isBehindModal(form);
    if (!saves && !isBlocked) {
      if (target instanceof HTMLTextAreaElement) return;
      if (target.getAttribute("aria-expanded") === "true") return; // lista aberta: escolhe a opção
    }

    event.preventDefault();
    event.stopPropagation();
    if (isBlocked || event.repeat) return;
    if (!saves) {
      focusNextField(form, target);
    } else if (submitButton && !submitButton.disabled && !isSaving.current) {
      // Como no clique: o campo perde o foco antes, porque alguns completam o valor ao sair.
      submitButton.focus();
      submitButton.click();
    }
  };

  return (
    <form
      ref={formRef}
      id={id}
      onSubmit={(event) => void handleSubmit(event)}
      onKeyDownCapture={handleKeyDown}
      noValidate
    >
      {children}
    </form>
  );
}
