import type { ReactNode } from "react";
import styles from "./Text.module.css";

type Props = { variant?: "body" | "muted" | "strong"; children: ReactNode };

/** 文章。見た目は variant で指定する */
export function Text({ variant = "body", children }: Props) {
  return <p className={[styles.text, variant !== "body" && styles[variant]].filter(Boolean).join(" ")}>{children}</p>;
}
