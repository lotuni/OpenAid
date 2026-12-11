import type { ReactNode } from "react";
import styles from "./Text.module.css";

type Props = {
  /** body: 本文 / muted: 補足 / strong: 強調 / amount: 主要な金額 / heading: 小見出し(h3) */
  variant?: "body" | "muted" | "strong" | "amount" | "heading";
  children: ReactNode;
};

/** 文章。見た目は variant で指定する */
export function Text({ variant = "body", children }: Props) {
  if (variant === "heading") return <h3 className={`${styles.text} ${styles.heading}`}>{children}</h3>;
  return <p className={[styles.text, variant !== "body" && styles[variant]].filter(Boolean).join(" ")}>{children}</p>;
}
