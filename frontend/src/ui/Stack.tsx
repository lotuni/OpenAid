import type { ReactNode } from "react";
import styles from "./Stack.module.css";

type Props = { direction?: "column" | "row"; gap?: "normal" | "tight"; children: ReactNode };

/** 子要素を縦(既定)または横に並べる */
export function Stack({ direction = "column", gap = "normal", children }: Props) {
  const cls = [styles.stack, direction === "row" && styles.row, gap === "tight" && styles.tight].filter(Boolean).join(" ");
  return <div className={cls}>{children}</div>;
}
