import type { ReactNode } from "react";
import styles from "./Card.module.css";

type Props = {
  title?: ReactNode;
  /** 見出しの右側に置く操作(編集ボタンなど) */
  actions?: ReactNode;
  /** フォーカス移動・スクロール用の id */
  id?: string;
  tone?: "default" | "muted" | "highlight" | "warning";
  children: ReactNode;
};

export function Card({ title, actions, id, tone = "default", children }: Props) {
  return (
    <section id={id} className={[styles.card, tone !== "default" && styles[tone]].filter(Boolean).join(" ")}>
      {(title || actions) && (
        <div className={styles.head}>
          {title && <h2 className={styles.title}>{title}</h2>}
          {actions && <div className={styles.actions}>{actions}</div>}
        </div>
      )}
      <div className={styles.body}>{children}</div>
    </section>
  );
}
