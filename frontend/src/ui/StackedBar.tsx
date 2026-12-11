import styles from "./StackedBar.module.css";

export type BarSegment = {
  key: string;
  label: string;
  /** 全体に対する割合(0〜1)。呼び出し側で精度を保って計算した値を渡す */
  ratio: number;
  /** 凡例に出す値(例: "100.00 RLUSD") */
  valueText: string;
  tone: "primary" | "secondary" | "muted";
};

/** 横積みの棒グラフ。割合は凡例の文字でも読めるようにする(色だけに頼らない) */
export function StackedBar({ label, segments }: { label: string; segments: BarSegment[] }) {
  return (
    <figure className={styles.figure}>
      <div className={styles.bar} role="img" aria-label={`${label}: ${segments.map((s) => `${s.label} ${s.valueText}`).join("、")}`}>
        {segments.map((s) =>
          s.ratio > 0 ? <span key={s.key} className={`${styles.segment} ${styles[s.tone]}`} style={{ width: `${Math.min(100, s.ratio * 100)}%` }} /> : null,
        )}
      </div>
      <figcaption className={styles.legend}>
        {segments.map((s) => (
          <span key={s.key} className={styles.legendItem}>
            <span className={`${styles.swatch} ${styles[s.tone]}`} aria-hidden="true" />
            {s.label} <strong>{s.valueText}</strong>
            <span className={styles.pct}>({Math.round(s.ratio * 1000) / 10}%)</span>
          </span>
        ))}
      </figcaption>
    </figure>
  );
}
