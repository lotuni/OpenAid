import type { ReactNode } from "react";
import styles from "./Field.module.css";

type Props = { label: string; error?: string; hint?: string; children: ReactNode };

/** ラベル・ヒント・エラー表示のラッパー。入力要素は children で渡す */
export function Field({ label, error, hint, children }: Props) {
  return (
    <label className={styles.field}>
      <span className={styles.label}>{label}</span>
      {children}
      {hint && <span className={styles.hint}>{hint}</span>}
      {error && <span className={styles.error} role="alert">{error}</span>}
    </label>
  );
}
