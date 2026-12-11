import type { ReactNode } from "react";
import styles from "./Stat.module.css";

type Props = { label: ReactNode; value: string; detail?: string };

/** 数値を 1 つ見せるタイル(件数・金額など) */
export function Stat({ label, value, detail }: Props) {
  return (
    <div className={styles.stat}>
      <div className={styles.label}>{label}</div>
      <div className={styles.value}>{value}</div>
      {detail && <div className={styles.detail}>{detail}</div>}
    </div>
  );
}

/** Stat を並べる枠 */
export function StatGrid({ children }: { children: ReactNode }) {
  return <div className={styles.grid}>{children}</div>;
}
