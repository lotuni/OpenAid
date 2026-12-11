import styles from "./ToggleGroup.module.css";

type Props<T extends string> = {
  label: string;
  value: T;
  options: { value: T; label: string }[];
  onChange: (v: T) => void;
};

/** 表示の切り替え・プリセットの選択(どれか 1 つが押された状態になるボタン群) */
export function ToggleGroup<T extends string>({ label, value, options, onChange }: Props<T>) {
  return (
    <div className={styles.group} role="group" aria-label={label}>
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          className={[styles.item, o.value === value && styles.active].filter(Boolean).join(" ")}
          aria-pressed={o.value === value}
          onClick={() => onChange(o.value)}
        >
          {o.label}
        </button>
      ))}
    </div>
  );
}
