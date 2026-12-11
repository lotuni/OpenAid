import { useState, type ReactNode } from "react";
import { Icon, type IconName } from "./Icon";
import styles from "./Layout.module.css";

export type NavItem = { label: string; icon: IconName; active: boolean; onClick: () => void };

type Props = {
  /** サービス名 */
  title: string;
  /** サービス名の下の補足 */
  tagline?: string;
  nav?: NavItem[];
  /** サイドバー下部の利用者表示(例: デモ自治体(東京都)) */
  user?: ReactNode;
  /** サイドバー下部の操作(画面選択に戻る など) */
  footerAction?: ReactNode;
  /** mobile: 被支援者向け。サイドバーを出さず、上部バー + メニューにする */
  variant?: "sidebar" | "mobile";
  children: ReactNode;
};

/**
 * ページ共通の枠(ルーターには依存しない)。
 * 広い画面: 左サイドバー + 本文。狭い画面(〜860px)と mobile: 上部バー + 開閉メニュー。
 */
export function Layout({ title, tagline, nav = [], user, footerAction, variant = "sidebar", children }: Props) {
  const [open, setOpen] = useState(false);
  const navList = (
    <ul className={styles.navList}>
      {nav.map((n) => (
        <li key={n.label}>
          <button
            type="button"
            className={[styles.navItem, n.active && styles.navActive].filter(Boolean).join(" ")}
            aria-current={n.active ? "page" : undefined}
            onClick={() => {
              setOpen(false);
              n.onClick();
            }}
          >
            <Icon name={n.icon} />
            {n.label}
          </button>
        </li>
      ))}
    </ul>
  );

  return (
    <div className={[styles.root, variant === "mobile" && styles.mobileOnly].filter(Boolean).join(" ")}>
      <aside className={styles.sidebar} aria-label="サイドメニュー">
        <div className={styles.brand}>
          <span className={styles.title}>{title}</span>
          {tagline && <span className={styles.tagline}>{tagline}</span>}
        </div>
        <nav aria-label="メイン">{navList}</nav>
        <div className={styles.sideFooter}>
          {user && (
            <div className={styles.user}>
              <Icon name="building" />
              <span>{user}</span>
            </div>
          )}
          {footerAction}
        </div>
      </aside>

      <header className={styles.topbar}>
        <span className={styles.topTitle}>{title}</span>
        <button type="button" className={styles.menuButton} aria-expanded={open} aria-controls="mobile-menu" onClick={() => setOpen((v) => !v)}>
          <Icon name={open ? "close" : "menu"} />
          <span className={styles.srOnly}>メニュー</span>
        </button>
      </header>
      {open && (
        <div id="mobile-menu" className={styles.mobileMenu}>
          <nav aria-label="メイン">{navList}</nav>
          {user && <div className={styles.mobileUser}>{user}</div>}
          {footerAction}
        </div>
      )}

      <main className={styles.main}>{children}</main>
    </div>
  );
}
