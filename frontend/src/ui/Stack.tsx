import type { ReactNode } from "react";
import styles from "./Stack.module.css";

type Props = {
  direction?: "column" | "row";
  gap?: "normal" | "tight" | "loose";
  /** row のとき、両端に寄せる */
  justify?: "start" | "between" | "end";
  /** row のとき、子要素を上端で揃える(高さの違う入力欄を並べるとき) */
  alignTop?: boolean;
  /** フォーカス移動・スクロール用の id */
  id?: string;
  children: ReactNode;
};

/** 子要素を縦(既定)または横に並べる。横並びは狭い画面で折り返す */
export function Stack({ direction = "column", gap = "normal", justify = "start", alignTop, id, children }: Props) {
  const cls = [
    styles.stack,
    direction === "row" && styles.row,
    gap !== "normal" && styles[gap],
    justify !== "start" && styles[justify],
    alignTop && styles.top,
  ]
    .filter(Boolean)
    .join(" ");
  return (
    <div id={id} className={cls}>
      {children}
    </div>
  );
}
