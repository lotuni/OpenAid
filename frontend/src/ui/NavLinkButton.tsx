import styles from "./NavLinkButton.module.css";

/** ヘッダーのナビゲーション項目(ルーターには依存しない。押したときの動きは onClick で渡す) */
export function NavLinkButton({ label, active, onClick }: { label: string; active: boolean; onClick: () => void }) {
  return (
    <button type="button" className={[styles.item, active && styles.active].filter(Boolean).join(" ")} aria-current={active ? "page" : undefined} onClick={onClick}>
      {label}
    </button>
  );
}
