import styles from "./StatusBadge.module.css";

/** 被支援者の給付の状態(/me/grants)と、ダッシュボードの区分(返還処理中・返還済み)を含む */
export type GrantStatus = "claimable" | "processing" | "received" | "expired" | "refund_pending" | "refunded";

const LABELS: Record<GrantStatus, string> = {
  claimable: "受け取れます",
  processing: "処理中",
  received: "受取済み",
  expired: "期限切れ",
  refund_pending: "返還処理中",
  refunded: "返還済み",
};

/** 色だけに頼らないよう、状態ごとに記号も付ける */
const ICONS: Record<GrantStatus, string> = {
  claimable: "●",
  processing: "◔",
  received: "✓",
  expired: "×",
  refund_pending: "↺",
  refunded: "↩",
};

/** 状態は意味(status)で指定し、色は UI 層が決める。label で表示名だけ差し替えられる */
export function StatusBadge({ status, label }: { status: GrantStatus; label?: string }) {
  return (
    <span className={`${styles.badge} ${styles[status]}`}>
      <span aria-hidden="true">{ICONS[status]}</span>
      {label ?? LABELS[status]}
    </span>
  );
}
