import type { ReactNode } from "react";
import styles from "./DescriptionList.module.css";

/** 項目名と値の一覧(寄付の内容、支援金の詳細など) */
export function DescriptionList({ items }: { items: { term: string; value: ReactNode }[] }) {
  return (
    <dl className={styles.list}>
      {items.map((i) => (
        <div key={i.term} className={styles.row}>
          <dt className={styles.term}>{i.term}</dt>
          <dd className={styles.value}>{i.value}</dd>
        </div>
      ))}
    </dl>
  );
}
