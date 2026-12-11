import type { ReactNode } from "react";
import styles from "./PolicySummary.module.css";

type Props = {
  /** 例: 条件 1 */
  title: string;
  /** 1 人あたりの給付額(例: 25.00 RLUSD) */
  amount: string;
  /** 被害レベル・年齢・性別などの要約(指定なしも省略しない) */
  tags: string[];
  actions?: ReactNode;
  /** 重複などの注意 */
  note?: ReactNode;
};

/** 給付条件 1 件の要約カード(確認画面・寄付詳細で比較しやすく並べる) */
export function PolicySummary({ title, amount, tags, actions, note }: Props) {
  return (
    <div className={styles.card}>
      <div className={styles.head}>
        <span className={styles.title}>{title}</span>
        <span className={styles.amount}>
          {amount}
          <span className={styles.per}> / 人</span>
        </span>
        {actions && <span className={styles.actions}>{actions}</span>}
      </div>
      <ul className={styles.tags}>
        {tags.map((t) => (
          <li key={t} className={styles.tag}>
            {t}
          </li>
        ))}
      </ul>
      {note && <div className={styles.note}>{note}</div>}
    </div>
  );
}
