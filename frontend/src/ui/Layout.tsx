import type { ReactNode } from "react";
import styles from "./Layout.module.css";

type Props = {
  /** サービス名 */
  title: string;
  /** サービス名の下に出す補足(今使っている画面など) */
  subtitle?: ReactNode;
  /** ナビゲーション */
  nav?: ReactNode;
  /** 右端の操作 */
  actions?: ReactNode;
  children: ReactNode;
};

/** ページ共通の枠(ルーターには依存しない)。狭い画面ではヘッダーを折り返す */
export function Layout({ title, subtitle, nav, actions, children }: Props) {
  return (
    <div className={styles.root}>
      <header className={styles.header}>
        <div className={styles.inner}>
          <div className={styles.brand}>
            <span className={styles.logo} aria-hidden="true">
              ◆
            </span>
            <span>
              <strong className={styles.title}>{title}</strong>
              {subtitle && <span className={styles.subtitle}>{subtitle}</span>}
            </span>
          </div>
          {actions && <div className={styles.actions}>{actions}</div>}
        </div>
        {nav && (
          <nav className={styles.nav} aria-label="メイン">
            <div className={styles.navInner}>{nav}</div>
          </nav>
        )}
      </header>
      <main className={styles.main}>{children}</main>
    </div>
  );
}
