import type { ReactNode } from "react";
import styles from "./PageHeader.module.css";

type Props = {
  title: string;
  /** 画面の目的の説明 */
  description?: ReactNode;
  /** 主操作 */
  actions?: ReactNode;
  /** 見出しの上の小さな文字(例: 手順 2 / 2) */
  eyebrow?: ReactNode;
  /** 「デモ」バッジを出す(モックで動いているとき) */
  demo?: boolean;
};

/** ページの見出し(h1)、目的の説明、主操作 */
export function PageHeader({ title, description, actions, eyebrow, demo }: Props) {
  return (
    <div className={styles.header}>
      <div className={styles.text}>
        {eyebrow && <div className={styles.eyebrow}>{eyebrow}</div>}
        <h1 className={styles.title}>
          {demo && <span className={styles.demo}>デモ</span>}
          {title}
        </h1>
        {description && <div className={styles.description}>{description}</div>}
      </div>
      {actions && <div className={styles.actions}>{actions}</div>}
    </div>
  );
}
