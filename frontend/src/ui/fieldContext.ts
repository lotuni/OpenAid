import { createContext, useContext } from "react";

/** Field の中の入力部品に、id・aria-invalid・aria-describedby を渡すための文脈 */
export type FieldCtx = { id: string; invalid: boolean; describedBy?: string; required?: boolean };
export const FieldContext = createContext<FieldCtx | null>(null);

/** 入力部品が使う。Field の外では空の属性を返す */
export function useFieldProps() {
  const ctx = useContext(FieldContext);
  if (!ctx) return {};
  return {
    id: ctx.id,
    "aria-invalid": ctx.invalid || undefined,
    "aria-describedby": ctx.describedBy,
    "aria-required": ctx.required || undefined,
  } as const;
}

/** 画面内で最初に aria-invalid="true" になっている入力欄にフォーカスする(送信・確認を試みたとき用) */
export function focusFirstInvalid(): void {
  requestAnimationFrame(() => {
    const el = document.querySelector<HTMLElement>('[aria-invalid="true"]');
    if (!el) return;
    const target = el.matches("fieldset") ? el.querySelector<HTMLElement>("input,select,textarea,button") ?? el : el;
    target.focus();
  });
}

/** id で要素を探してフォーカスする(新しく追加した条件カードや、確認画面から戻った欄など) */
export function focusById(id: string): void {
  requestAnimationFrame(() => {
    const el = document.getElementById(id);
    if (!el) return;
    const target = el.matches("input,select,textarea,button") ? el : el.querySelector<HTMLElement>("input,select,textarea,button") ?? el;
    target.focus();
    el.scrollIntoView({ block: "center", behavior: "smooth" });
  });
}
