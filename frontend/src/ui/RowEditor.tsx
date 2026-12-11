import type { ReactNode } from "react";
import styles from "./RowEditor.module.css";

export type EditorRow = {
  /** 安定した一時 ID(削除しても隣の行の入力・エラーが移らないように) */
  id: string;
  /** 行の見出し(例: 1) */
  label: string;
  cells: ReactNode[];
  /** 行の下に出す注意・エラー */
  note?: ReactNode;
  highlighted?: boolean;
};

type Props = { columns: string[]; rows: EditorRow[]; caption: string };

/**
 * 表の形で並べる編集行(給付条件など)。広い画面は表、狭い画面は行ごとのカードにする。
 * 各セルには項目名を付けて、カード表示でも何の入力か分かるようにする。
 */
export function RowEditor({ columns, rows, caption }: Props) {
  return (
    <div className={styles.wrap} role="table" aria-label={caption}>
      <div className={`${styles.row} ${styles.head}`} role="row">
        <span role="columnheader">#</span>
        {columns.map((c) => (
          <span key={c} role="columnheader">
            {c}
          </span>
        ))}
      </div>
      {rows.map((r) => (
        <div key={r.id} id={r.id} className={[styles.rowGroup, r.highlighted && styles.highlighted].filter(Boolean).join(" ")}>
          <div className={styles.row} role="row">
            <span className={styles.index} role="rowheader">
              {r.label}
            </span>
            {r.cells.map((cell, i) => (
              <div key={columns[i] ?? i} className={styles.cell} role="cell">
                <span className={styles.cellLabel}>{columns[i]}</span>
                {cell}
              </div>
            ))}
          </div>
          {r.note && <div className={styles.note}>{r.note}</div>}
        </div>
      ))}
    </div>
  );
}
