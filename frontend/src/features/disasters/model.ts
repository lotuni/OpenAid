import type { Disaster } from "../../api/types";

/** 災害・プロジェクトの表示用の純関数 */

/** 選んだ災害からプロジェクト名の候補を作る(例: 荒川水系洪水・支援)。編集してよい候補で、確定値ではない */
export function suggestProjectName(disasters: Pick<Disaster, "name">[]): string {
  if (disasters.length === 0) return "";
  if (disasters.length === 1) return `${disasters[0].name}・支援`;
  return `${disasters[0].name}ほか${disasters.length - 1}件・支援`;
}

/** 受付期間のプリセット(終了 = 開始 + 時間) */
export type PeriodPreset = "24h" | "72h" | "168h" | "custom";
export const PERIOD_PRESETS: { value: PeriodPreset; label: string; hours?: number }[] = [
  { value: "24h", label: "24時間", hours: 24 },
  { value: "72h", label: "3日", hours: 72 },
  { value: "168h", label: "7日", hours: 168 },
  { value: "custom", label: "日時指定" },
];

export function presetHours(p: PeriodPreset): number | undefined {
  return PERIOD_PRESETS.find((x) => x.value === p)?.hours;
}

/** 災害名・地域の部分一致(大文字小文字・前後の空白を無視) */
export function matchesDisaster(d: Pick<Disaster, "name" | "region">, query: string): boolean {
  const q = query.trim();
  return q === "" || d.name.includes(q) || d.region.includes(q);
}
