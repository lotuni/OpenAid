import styles from "./Notice.module.css";

/** 操作結果のお知らせ(成功・エラー)。エラーは種類を区別せず表示する */
export function Notice({ kind, message }: { kind: "success" | "error"; message: string }) {
  return (
    <p className={`${styles.notice} ${styles[kind]}`} role={kind === "error" ? "alert" : "status"}>
      {message}
    </p>
  );
}
