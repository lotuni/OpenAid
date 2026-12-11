import type { ReactNode } from "react";
import styles from "./Notice.module.css";

type Props = {
  kind: "success" | "error" | "warning" | "info";
  /** 見出し(太字) */
  title?: string;
  message: ReactNode;
  /** 再試行など */
  action?: ReactNode;
};

const ICON = { success: "✓", error: "!", warning: "!", info: "i" } as const;

/** 操作結果・注意のお知らせ。エラーは alert、それ以外は status として読み上げる */
export function Notice({ kind, title, message, action }: Props) {
  return (
    <div className={`${styles.notice} ${styles[kind]}`} role={kind === "error" ? "alert" : "status"}>
      <span className={styles.icon} aria-hidden="true">
        {ICON[kind]}
      </span>
      <div className={styles.body}>
        {title && <strong className={styles.title}>{title}</strong>}
        <div>{message}</div>
        {action && <div className={styles.action}>{action}</div>}
      </div>
    </div>
  );
}
