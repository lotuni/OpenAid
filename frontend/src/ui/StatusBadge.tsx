import styles from "./StatusBadge.module.css";

export type GrantStatus = "claimable" | "processing" | "received" | "expired";

const LABELS: Record<GrantStatus, string> = {
  claimable: "受け取れます",
  processing: "処理中",
  received: "受取済み",
  expired: "期限切れ",
};

/** 状態は意味(status)で指定し、色は UI 層が決める */
export function StatusBadge({ status }: { status: GrantStatus }) {
  return <span className={`${styles.badge} ${styles[status]}`}>{LABELS[status]}</span>;
}
