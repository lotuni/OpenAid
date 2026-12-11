/** 表示・変換用の純関数 */

const dateTimeFormat = new Intl.DateTimeFormat("ja-JP", {
  timeZone: "Asia/Tokyo",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
});

/** RFC 3339 → "2026/12/11 10:00"(日本時間) */
export function formatDateTime(iso: string): string {
  const t = Date.parse(iso);
  return Number.isNaN(t) ? iso : dateTimeFormat.format(t);
}

/** 日時入力の値("YYYY-MM-DDTHH:mm"、日本時間として扱う) → RFC 3339("YYYY-MM-DDTHH:mm:00+09:00") */
export function localInputToRfc3339(value: string): string {
  return `${value}:00+09:00`;
}

/** 日時入力の値として正しい形か */
export function isLocalDateTime(value: string): boolean {
  return /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(value);
}
