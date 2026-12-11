import styles from "./TileMap.module.css";

export type MapTile = {
  key: string;
  /** マスに出す短い名前 */
  short: string;
  x: number;
  y: number;
  /** 色の段階。unknown は斜線(未取得・失敗) */
  level: "0" | "1" | "2" | "3" | "unknown";
  selected: boolean;
  /** 読み上げ用(例: 東京都 受付中 2件) */
  ariaLabel: string;
  /** マスに出す件数の文字(色だけに頼らない) */
  badge?: string;
};

type Props = {
  label: string;
  tiles: MapTile[];
  onSelect: (key: string) => void;
  legend: { level: MapTile["level"]; label: string }[];
};

/** タイル地図(1 マス = 1 地域)。各マスはボタンで、キーボードでも選べる。選択は枠で、件数は色と文字で示す */
export function TileMap({ label, tiles, onSelect, legend }: Props) {
  const cols = Math.max(...tiles.map((t) => t.x)) + 1;
  const rows = Math.max(...tiles.map((t) => t.y)) + 1;
  return (
    <div className={styles.wrap}>
      <div className={styles.legend} aria-label={`${label}の凡例`}>
        {legend.map((l) => (
          <span key={l.level} className={styles.legendItem}>
            <span className={`${styles.swatch} ${styles[`l${l.level}`]}`} aria-hidden="true" />
            {l.label}
          </span>
        ))}
      </div>
      <div className={styles.grid} role="group" aria-label={label} style={{ gridTemplateColumns: `repeat(${cols}, 1fr)`, gridTemplateRows: `repeat(${rows}, auto)` }}>
        {tiles.map((t) => (
          <button
            key={t.key}
            type="button"
            className={[styles.tile, styles[`l${t.level}`], t.selected && styles.selected].filter(Boolean).join(" ")}
            style={{ gridColumn: t.x + 1, gridRow: t.y + 1 }}
            aria-pressed={t.selected}
            aria-label={t.ariaLabel}
            title={t.ariaLabel}
            onClick={() => onSelect(t.key)}
          >
            <span className={styles.short}>{t.short}</span>
            {t.badge && <span className={styles.badge}>{t.badge}</span>}
          </button>
        ))}
      </div>
    </div>
  );
}
