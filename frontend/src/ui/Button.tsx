import type { ButtonHTMLAttributes } from "react";
import styles from "./Button.module.css";

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  /** primary: 主操作 / donate: 寄付・受け取りなど金額を動かす操作 / secondary / ghost: 補助 / danger: 削除 / inverse: 濃い背景の上 */
  variant?: "primary" | "donate" | "secondary" | "ghost" | "danger" | "inverse";
  size?: "md" | "lg";
  block?: boolean;
};

export function Button({ variant = "primary", size = "md", block, className, type = "button", ...rest }: Props) {
  const cls = [styles.button, styles[variant], size === "lg" && styles.lg, block && styles.block, className].filter(Boolean).join(" ");
  return <button type={type} className={cls} {...rest} />;
}
