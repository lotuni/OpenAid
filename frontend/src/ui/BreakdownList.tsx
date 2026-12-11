import type { ReactNode } from "react";
import styles from "./BreakdownList.module.css";

export type BreakdownRow = { key: string; label: ReactNode; amount: string; count: string; note?: string; separated?: boolean };

/** 状態ごとの内訳(ラベル | 金額 | 件数)。separated の行は区切り線の下に置く */
export function BreakdownList({ caption, rows }: { caption: string; rows: BreakdownRow[] }) {
  return (
    <table className={styles.table}>
      <caption className={styles.caption}>{caption}</caption>
      <thead className={styles.srOnly}>
        <tr>
          <th scope="col">状態</th>
          <th scope="col">金額</th>
          <th scope="col">給付枠の数</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((r) => (
          <tr key={r.key} className={r.separated ? styles.separated : undefined}>
            <th scope="row" className={styles.label}>
              {r.label}
              {r.note && <span className={styles.note}>{r.note}</span>}
            </th>
            <td className={styles.amount}>{r.amount}</td>
            <td className={styles.count}>{r.count}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
