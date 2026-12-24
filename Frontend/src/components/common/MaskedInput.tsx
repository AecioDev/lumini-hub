import { forwardRef, type ChangeEvent } from "react";
import { Input, type InputProps, type InputRef } from "antd";

interface MaskedInputProps extends Omit<InputProps, "value" | "onChange"> {
  /** Valor sem máscara: é o que fica no formulário e vai para a API. */
  value: string;
  onChange: (value: string) => void;
  /** Formata para a tela, já limitando o tamanho (ex.: maskCPF). */
  mask: (value: string) => string;
  /** Tira a pontuação (ex.: onlyDigits; normalizeDocument no CNPJ). */
  unmask: (value: string) => string;
}

// Campo com máscara: mostra o valor formatado e devolve só o valor puro. Ao editar no meio do texto, o
// cursor continua depois do mesmo caractere (o React o jogaria para o fim, porque o texto é refeito).
export const MaskedInput = forwardRef<InputRef, MaskedInputProps>(function MaskedInput(
  { value, onChange, mask, unmask, ...inputProps },
  ref
) {
  const handleChange = (event: ChangeEvent<HTMLInputElement>) => {
    const input = event.target;
    const typed = input.value;
    const charsBeforeCaret = unmask(typed.slice(0, input.selectionStart ?? typed.length)).length;
    const masked = mask(unmask(typed));

    let caret = 0;
    while (caret < masked.length && unmask(masked.slice(0, caret)).length < charsBeforeCaret) caret++;
    requestAnimationFrame(() => {
      if (document.activeElement === input) input.setSelectionRange(caret, caret);
    });

    const next = unmask(masked);
    if (next !== value) onChange(next);
  };

  return <Input {...inputProps} ref={ref} value={mask(value)} onChange={handleChange} />;
});
