import type { ReactNode } from "react";
import styles from "./Grid.module.css";

/** カードを並べる格子。幅に合わせて列数が変わる(狭い画面では 1 列) */
export function Grid({ min = 280, children }: { min?: 200 | 280 | 360; children: ReactNode }) {
  return <div className={`${styles.grid} ${styles[`min${min}`]}`}>{children}</div>;
}
