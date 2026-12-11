import styles from "./StateMessage.module.css";

type Props = {
  kind: "loading" | "error" | "empty";
  message: string;
  /** 次の行動の説明(エラーや空のとき) */
  detail?: string;
  /** 再試行など(エラーのとき)。ボタンを出す */
  action?: { label: string; onClick: () => void; disabled?: boolean };
};

const ICON = { loading: "…", error: "!", empty: "–" } as const;

/** loading / error / empty の表示用部品。種類はアイコンと文言でも区別する(色だけに頼らない) */
export function StateMessage({ kind, message, detail, action }: Props) {
  return (
    <div className={`${styles.box} ${styles[kind]}`} role={kind === "error" ? "alert" : "status"} aria-busy={kind === "loading" || undefined}>
      <span className={styles.icon} aria-hidden="true">
        {ICON[kind]}
      </span>
      <p className={styles.message}>{message}</p>
      {detail && <p className={styles.detail}>{detail}</p>}
      {action && (
        <button type="button" className={styles.action} onClick={action.onClick} disabled={action.disabled}>
          {action.label}
        </button>
      )}
    </div>
  );
}
