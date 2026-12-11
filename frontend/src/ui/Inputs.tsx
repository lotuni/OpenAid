import type { ReactNode } from "react";
import styles from "./Inputs.module.css";

/**
 * 入力部品。props だけで動き、API やルーターに依存しない。
 * ラベル・エラーは Field で包んで付ける(CheckboxGroup は自前で見出しを持つ)。
 */

type TextInputProps = { value: string; onChange: (v: string) => void; placeholder?: string; name?: string };

export function TextInput({ value, onChange, placeholder, name }: TextInputProps) {
  return <input className={styles.input} type="text" name={name} value={value} placeholder={placeholder} onChange={(e) => onChange(e.target.value)} />;
}

type NumberInputProps = { value: string; onChange: (v: string) => void; min?: number; max?: number; name?: string; placeholder?: string };

/** 数値の入力。値は文字列のまま扱う(空文字 = 未入力) */
export function NumberInput({ value, onChange, min, max, name, placeholder }: NumberInputProps) {
  return (
    <input
      className={styles.input}
      type="number"
      inputMode="numeric"
      name={name}
      value={value}
      min={min}
      max={max}
      placeholder={placeholder}
      onChange={(e) => onChange(e.target.value)}
    />
  );
}

type DateTimeInputProps = { value: string; onChange: (v: string) => void; name?: string };

/** 日時の入力。値は "YYYY-MM-DDTHH:mm"(タイムゾーンなし) */
export function DateTimeInput({ value, onChange, name }: DateTimeInputProps) {
  return <input className={styles.input} type="datetime-local" name={name} value={value} onChange={(e) => onChange(e.target.value)} />;
}

export type Option = { value: string; label: string };

type SelectProps = { value: string; options: Option[]; onChange: (v: string) => void; name?: string };

export function Select({ value, options, onChange, name }: SelectProps) {
  return (
    <select className={styles.input} name={name} value={value} onChange={(e) => onChange(e.target.value)}>
      {options.map((o) => (
        <option key={o.value} value={o.value}>
          {o.label}
        </option>
      ))}
    </select>
  );
}

type CheckboxGroupProps = {
  legend: string;
  options: Option[];
  values: string[];
  onChange: (values: string[]) => void;
  error?: string;
  hint?: ReactNode;
};

/** 複数選択のチェックボックス */
export function CheckboxGroup({ legend, options, values, onChange, error, hint }: CheckboxGroupProps) {
  const toggle = (v: string) => onChange(values.includes(v) ? values.filter((x) => x !== v) : [...values, v]);
  return (
    <fieldset className={styles.group}>
      <legend className={styles.legend}>{legend}</legend>
      {options.map((o) => (
        <label key={o.value} className={styles.option}>
          <input type="checkbox" checked={values.includes(o.value)} onChange={() => toggle(o.value)} />
          {o.label}
        </label>
      ))}
      {hint && <span className={styles.hint}>{hint}</span>}
      {error && (
        <span className={styles.error} role="alert">
          {error}
        </span>
      )}
    </fieldset>
  );
}
