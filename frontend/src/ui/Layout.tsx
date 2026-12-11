import type { ReactNode } from "react";
import styles from "./Layout.module.css";

type Props = { title: string; header?: ReactNode; children: ReactNode };

/** ページ共通の枠。header にはナビ等を渡す(ルーターには依存しない) */
export function Layout({ title, header, children }: Props) {
  return (
    <div className={styles.root}>
      <header className={styles.header}>
        <strong>{title}</strong>
        {header}
      </header>
      <main className={styles.main}>{children}</main>
    </div>
  );
}
