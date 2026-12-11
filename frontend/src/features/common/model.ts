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

// ---- 日本時間(Asia/Tokyo、UTC+9 固定)での日時計算。ブラウザのタイムゾーンに依存しない ----

const JST_OFFSET_MS = 9 * 3600_000;
const MINUTE_MS = 60_000;

/** エポックミリ秒 → 日時入力の値("YYYY-MM-DDTHH:mm"、日本時間)。秒以下は切り捨て */
export function msToLocalInput(ms: number): string {
  return new Date(ms + JST_OFFSET_MS).toISOString().slice(0, 16);
}

/** 日時入力の値(日本時間)→ エポックミリ秒。形が不正なら NaN */
export function localInputToMs(value: string): number {
  return isLocalDateTime(value) ? Date.parse(localInputToRfc3339(value)) : NaN;
}

/** 開始用: 分単位で切り上げた日本時間の入力値(境界より前にならないように) */
export function ceilToLocalInput(ms: number): string {
  return msToLocalInput(Math.ceil(ms / MINUTE_MS) * MINUTE_MS);
}

/** 終了用: 分単位で切り下げた日本時間の入力値(境界を越えないように) */
export function floorToLocalInput(ms: number): string {
  return msToLocalInput(Math.floor(ms / MINUTE_MS) * MINUTE_MS);
}

/** 日時入力の値に時間を足す(日本時間のまま)。不正なら空文字 */
export function addHoursToLocalInput(value: string, hours: number): string {
  const ms = localInputToMs(value);
  return Number.isNaN(ms) ? "" : msToLocalInput(ms + hours * 3600_000);
}

/** ミリ秒の長さ → "24時間"、"3日"、"1日12時間"、"45分"。0 以下は null */
export function formatDuration(ms: number): string | null {
  if (!(ms > 0)) return null;
  const totalMin = Math.floor(ms / MINUTE_MS);
  if (totalMin === 0) return "1分未満";
  const d = Math.floor(totalMin / 1440);
  const h = Math.floor((totalMin % 1440) / 60);
  const m = totalMin % 60;
  if (d === 0 && h === 0) return `${m}分`;
  return `${d > 0 ? `${d}日` : ""}${h > 0 ? `${h}時間` : ""}${d === 0 && m > 0 ? `${m}分` : ""}`;
}

/** 発生からの経過時間。未来・不正な日時は null(負の経過を出さない) */
export function elapsedSince(iso: string, now: number): string | null {
  const t = Date.parse(iso);
  if (Number.isNaN(t) || t > now) return null;
  return formatDuration(now - t) ?? "1分未満";
}

/** 期限までの残り時間。過ぎた・不正なら null */
export function remainingUntil(iso: string, now: number): string | null {
  const t = Date.parse(iso);
  if (Number.isNaN(t) || t <= now) return null;
  return formatDuration(t - now);
}
