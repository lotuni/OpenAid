import { useId, type ReactNode } from "react";
import { FieldContext } from "./fieldContext";
import styles from "./Field.module.css";

type Props = {
  label: string;
  error?: string;
  hint?: ReactNode;
  /** 必須なら「必須」、任意なら「任意」を出す。未指定なら出さない */
  required?: boolean;
  /** ラベルを画面には出さず、読み上げだけにする(表の中など、見出しが別にあるとき) */
  hideLabel?: boolean;
  /** 表の中など、狭い場所に並べるとき(最小幅を持たない) */
  compact?: boolean;
  children: ReactNode;
};

/** ラベル・ヒント・エラー表示のラッパー。入力要素は children で渡す */
export function Field({ label, error, hint, required, hideLabel, compact, children }: Props) {
  const id = useId();
  const hintId = hint ? `${id}-hint` : undefined;
  const errorId = error ? `${id}-error` : undefined;
  const describedBy = [errorId, hintId].filter(Boolean).join(" ") || undefined;
  return (
    <FieldContext.Provider value={{ id, invalid: !!error, describedBy, required }}>
      <div className={[styles.field, compact && styles.compact].filter(Boolean).join(" ")}>
        <label className={hideLabel ? styles.srOnly : styles.label} htmlFor={id}>
          {label}
          {required === true && <span className={styles.required}>必須</span>}
          {required === false && <span className={styles.optional}>任意</span>}
        </label>
        {children}
        {hint && (
          <span id={hintId} className={styles.hint}>
            {hint}
          </span>
        )}
        {error && (
          <span id={errorId} className={styles.error}>
            {error}
          </span>
        )}
      </div>
    </FieldContext.Provider>
  );
}
