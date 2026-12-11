import styles from "./StatusBadge.module.css";

/** 被支援者の給付の状態(/me/grants)と、ダッシュボードの区分(返還待ち・返還済み)を含む */
export type GrantStatus = "claimable" | "processing" | "received" | "expired" | "refund_pending" | "refunded";

const LABELS: Record<GrantStatus, string> = {
  claimable: "受け取れます",
  processing: "処理中",
  received: "受取済み",
  expired: "期限切れ",
  refund_pending: "返還待ち",
  refunded: "返還済み",
};

/** 状態は意味(status)で指定し、色は UI 層が決める。label で表示名だけ差し替えられる */
export function StatusBadge({ status, label }: { status: GrantStatus; label?: string }) {
  return <span className={`${styles.badge} ${styles[status]}`}>{label ?? LABELS[status]}</span>;
}
