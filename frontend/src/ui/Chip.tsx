import type { ReactNode } from "react";
import styles from "./Chip.module.css";

type Props = { label: string; onRemove?: () => void; removeLabel?: string };

/** 選択済みの項目を示すチップ。onRemove があれば × ボタンで外せる */
export function Chip({ label, onRemove, removeLabel }: Props) {
  return (
    <span className={styles.chip}>
      {label}
      {onRemove && (
        <button type="button" className={styles.remove} onClick={onRemove} aria-label={removeLabel ?? `${label} を外す`}>
          ×
        </button>
      )}
    </span>
  );
}

/** チップを並べる枠 */
export function ChipList({ children }: { children: ReactNode }) {
  return <div className={styles.list}>{children}</div>;
}
