import type { ReactNode } from "react";
import { useFieldProps } from "./fieldContext";
import styles from "./Inputs.module.css";

/**
 * 入力部品。props だけで動き、API やルーターに依存しない。
 * Field の中に置くと、ラベルとの関連付け・aria-invalid・aria-describedby が自動で付く。
 */

type TextInputProps = {
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  name?: string;
  type?: "text" | "search";
  inputMode?: "text" | "decimal" | "numeric" | "search";
  /** 入力欄の外に固定表示する単位(例: RLUSD) */
  suffix?: string;
  disabled?: boolean;
  ariaLabel?: string;
};

export function TextInput({ value, onChange, placeholder, name, type = "text", inputMode, suffix, disabled, ariaLabel }: TextInputProps) {
  const field = useFieldProps();
  const input = (
    <input
      {...field}
      aria-label={ariaLabel}
      className={styles.input}
      type={type}
      inputMode={inputMode}
      name={name}
      value={value}
      placeholder={placeholder}
      disabled={disabled}
      onChange={(e) => onChange(e.target.value)}
    />
  );
  if (!suffix) return input;
  return (
    <span className={styles.withSuffix}>
      {input}
      <span className={styles.suffix} aria-hidden="true">
        {suffix}
      </span>
    </span>
  );
}

type NumberInputProps = {
  value: string;
  onChange: (v: string) => void;
  min?: number;
  max?: number;
  name?: string;
  placeholder?: string;
  suffix?: string;
  ariaLabel?: string;
};

/** 整数の入力。値は文字列のまま扱う(空文字 = 未入力。0 は空と区別する) */
export function NumberInput({ value, onChange, min, max, name, placeholder, suffix, ariaLabel }: NumberInputProps) {
  const field = useFieldProps();
  const input = (
    <input
      {...field}
      aria-label={ariaLabel}
      className={styles.input}
      type="number"
      inputMode="numeric"
      step={1}
      name={name}
      value={value}
      min={min}
      max={max}
      placeholder={placeholder}
      onChange={(e) => onChange(e.target.value)}
    />
  );
  if (!suffix) return input;
  return (
    <span className={styles.withSuffix}>
      {input}
      <span className={styles.suffix} aria-hidden="true">
        {suffix}
      </span>
    </span>
  );
}

type DateTimeInputProps = { value: string; onChange: (v: string) => void; name?: string; disabled?: boolean };

/** 日時の入力。値は "YYYY-MM-DDTHH:mm"(日本時間として扱う) */
export function DateTimeInput({ value, onChange, name, disabled }: DateTimeInputProps) {
  const field = useFieldProps();
  return (
    <input
      {...field}
      className={styles.input}
      type="datetime-local"
      name={name}
      value={value}
      disabled={disabled}
      onChange={(e) => onChange(e.target.value)}
    />
  );
}

export type Option = { value: string; label: string };

type SelectProps = { value: string; options: Option[]; onChange: (v: string) => void; name?: string; ariaLabel?: string };

export function Select({ value, options, onChange, name, ariaLabel }: SelectProps) {
  const field = useFieldProps();
  return (
    <select {...field} aria-label={ariaLabel} className={styles.input} name={name} value={value} onChange={(e) => onChange(e.target.value)}>
      {options.map((o) => (
        <option key={o.value} value={o.value}>
          {o.label}
        </option>
      ))}
    </select>
  );
}

type CheckboxProps = { checked: boolean; onChange: (v: boolean) => void; label: ReactNode; name?: string };

/** チェックボックス 1 つ */
export function Checkbox({ checked, onChange, label, name }: CheckboxProps) {
  return (
    <label className={styles.option}>
      <input type="checkbox" name={name} checked={checked} onChange={(e) => onChange(e.target.checked)} />
      {label}
    </label>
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
    <fieldset className={styles.group} aria-invalid={!!error || undefined}>
      <legend className={styles.legend}>{legend}</legend>
      {options.map((o) => (
        <label key={o.value} className={styles.option}>
          <input type="checkbox" checked={values.includes(o.value)} onChange={() => toggle(o.value)} />
          {o.label}
        </label>
      ))}
      {hint && <span className={styles.hint}>{hint}</span>}
      {error && <span className={styles.error}>{error}</span>}
    </fieldset>
  );
}
