import styles from "./StateMessage.module.css";

type Props = { kind: "loading" | "error" | "empty"; message: string };

/** loading / error / empty の表示用部品 */
export function StateMessage({ kind, message }: Props) {
  return (
    <p className={`${styles.message} ${styles[kind]}`} role={kind === "error" ? "alert" : "status"}>
      {message}
    </p>
  );
}
