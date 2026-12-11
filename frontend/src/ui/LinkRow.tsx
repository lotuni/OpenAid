import type { ReactNode } from "react";
import { Icon } from "./Icon";
import styles from "./LinkRow.module.css";

type Props = { leading: ReactNode; title: string; trailing: string; onClick: () => void; ariaLabel?: string };

/** 押すと詳細へ進む 1 行(バッジ・名前・金額・>)。一覧(これまでの支援など)に使う */
export function LinkRow({ leading, title, trailing, onClick, ariaLabel }: Props) {
  return (
    <button type="button" className={styles.row} onClick={onClick} aria-label={ariaLabel}>
      <span className={styles.leading}>{leading}</span>
      <span className={styles.title}>{title}</span>
      <span className={styles.trailing}>{trailing}</span>
      <Icon name="chevron" size={18} />
    </button>
  );
}

/** LinkRow を並べる枠 */
export function LinkList({ children }: { children: ReactNode }) {
  return <div className={styles.list}>{children}</div>;
}
