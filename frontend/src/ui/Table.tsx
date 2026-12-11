import type { ReactNode } from "react";
import styles from "./Table.module.css";

export type Column<T> = { header: string; render: (row: T) => ReactNode };

type Props<T> = { columns: Column<T>[]; rows: T[]; rowKey: (row: T) => string };

export function Table<T>({ columns, rows, rowKey }: Props<T>) {
  return (
    <div className={styles.wrapper}>
      <table className={styles.table}>
        <thead>
          <tr>{columns.map((c) => <th key={c.header}>{c.header}</th>)}</tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={rowKey(row)}>
              {columns.map((c) => <td key={c.header}>{c.render(row)}</td>)}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
