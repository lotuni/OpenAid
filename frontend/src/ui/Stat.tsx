import type { ReactNode } from "react";
import styles from "./Stat.module.css";

type Props = { label: ReactNode; value: string; detail?: ReactNode; emphasis?: boolean };

/** 数値を 1 つ見せるタイル(件数・金額など)。emphasis で大きく見せる */
export function Stat({ label, value, detail, emphasis }: Props) {
  return (
    <div className={[styles.stat, emphasis && styles.emphasis].filter(Boolean).join(" ")}>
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
