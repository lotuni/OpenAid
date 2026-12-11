import type { Disaster } from "../../api/types";
import type { DisasterProjects } from "./queries";

/**
 * 47 都道府県と、タイル地図(簡易地図)での位置。FRONTEND_SPEC §4。
 * 正確な境界の地図素材がないため、1 県 = 1 マスの格子で配置する(位置は概略)。
 * API の region は都道府県名(例: 東京都)の完全一致で対応づける。対応しない地域は地図に出さず、一覧では見られる。
 */
export type Prefecture = { name: string; short: string; x: number; y: number };

const P = (name: string, short: string, x: number, y: number): Prefecture => ({ name, short, x, y });

export const PREFECTURES: Prefecture[] = [
  P("北海道", "北海道", 11, 0),
  P("青森県", "青森", 11, 1),
  P("秋田県", "秋田", 10, 2), P("岩手県", "岩手", 11, 2),
  P("山形県", "山形", 10, 3), P("宮城県", "宮城", 11, 3),
  P("石川県", "石川", 8, 4), P("富山県", "富山", 9, 4), P("新潟県", "新潟", 10, 4), P("福島県", "福島", 11, 4),
  P("福井県", "福井", 7, 5), P("岐阜県", "岐阜", 8, 5), P("長野県", "長野", 9, 5), P("群馬県", "群馬", 10, 5), P("栃木県", "栃木", 11, 5),
  P("島根県", "島根", 3, 6), P("鳥取県", "鳥取", 4, 6), P("兵庫県", "兵庫", 5, 6), P("京都府", "京都", 6, 6), P("滋賀県", "滋賀", 7, 6),
  P("愛知県", "愛知", 8, 6), P("山梨県", "山梨", 9, 6), P("埼玉県", "埼玉", 10, 6), P("茨城県", "茨城", 11, 6),
  P("山口県", "山口", 2, 7), P("広島県", "広島", 3, 7), P("岡山県", "岡山", 4, 7), P("大阪府", "大阪", 5, 7), P("奈良県", "奈良", 6, 7),
  P("三重県", "三重", 7, 7), P("静岡県", "静岡", 8, 7), P("神奈川県", "神奈川", 9, 7), P("東京都", "東京", 10, 7), P("千葉県", "千葉", 11, 7),
  P("佐賀県", "佐賀", 0, 8), P("福岡県", "福岡", 1, 8), P("愛媛県", "愛媛", 3, 8), P("香川県", "香川", 4, 8), P("和歌山県", "和歌山", 6, 8),
  P("長崎県", "長崎", 0, 9), P("熊本県", "熊本", 1, 9), P("大分県", "大分", 2, 9), P("高知県", "高知", 3, 9), P("徳島県", "徳島", 4, 9),
  P("鹿児島県", "鹿児島", 1, 10), P("宮崎県", "宮崎", 2, 10),
  P("沖縄県", "沖縄", 0, 11),
];

/** 都道府県名の部分一致(「東京」でも「東京都」でも見つかる) */
export function searchPrefectures(query: string): Prefecture[] {
  const q = query.trim();
  if (!q) return [];
  return PREFECTURES.filter((p) => p.name.includes(q) || p.short.includes(q));
}

/** 件数の段階(色分け用)。0 件 / 1 件 / 2〜4 件 / 5 件以上 / 不明(未取得・失敗) */
export type CountLevel = "0" | "1" | "2" | "3" | "unknown";

export function countLevel(c: RegionCount): CountLevel {
  if (c.status !== "success") return "unknown";
  if (c.count === 0) return "0";
  if (c.count === 1) return "1";
  return c.count <= 4 ? "2" : "3";
}

/** 地域ごとの受付中プロジェクト数。pending / error は 0 件と区別する */
export type RegionCount = { status: "pending" | "error" | "success"; count: number };

/**
 * 地域ごとに、受付中プロジェクトの ID を重複なしで数える。
 * 同じ県の災害 A・B に同じプロジェクトが紐づいていれば 1 件。災害がない県は 0 件(取得済み)。
 * 県の中に未取得・失敗の災害があれば、その県は pending / error(0 件と区別する)。
 */
export function countOpenProjectsByRegion(disasters: Disaster[], byDisaster: Record<string, DisasterProjects>): Record<string, RegionCount> {
  const ids: Record<string, Set<string>> = {};
  const status: Record<string, RegionCount["status"]> = {};
  for (const d of disasters) {
    const s = byDisaster[d.id]?.status ?? "pending";
    ids[d.region] ??= new Set();
    const prev = status[d.region] ?? "success";
    status[d.region] = prev === "error" || s === "error" ? "error" : prev === "pending" || s === "pending" ? "pending" : "success";
    for (const p of byDisaster[d.id]?.projects ?? []) ids[d.region].add(p.id);
  }
  const out: Record<string, RegionCount> = {};
  for (const region of Object.keys(ids)) out[region] = { status: status[region], count: ids[region].size };
  return out;
}

/** 災害ごとの受付中プロジェクト数(未取得・失敗は null) */
export function openCountForDisaster(byDisaster: Record<string, DisasterProjects>, disasterId: string): number | null {
  const r = byDisaster[disasterId];
  return r?.status === "success" ? r.projects.length : null;
}

/** 表示の切り替え */
export type DisasterFilter = "all" | "open" | "none";
export const DISASTER_FILTERS: { value: DisasterFilter; label: string }[] = [
  { value: "all", label: "すべての災害" },
  { value: "open", label: "受付中プロジェクトあり" },
  { value: "none", label: "現在受付中のプロジェクトなし" },
];

/** 地域・表示切替で絞り、発生の新しい順に並べる。件数が未取得・失敗の災害は「あり/なし」どちらにも入れない */
export function filterDisasters(
  disasters: Disaster[],
  byDisaster: Record<string, DisasterProjects>,
  region: string,
  filter: DisasterFilter,
): Disaster[] {
  return disasters
    .filter((d) => !region || d.region === region)
    .filter((d) => {
      if (filter === "all") return true;
      const c = openCountForDisaster(byDisaster, d.id);
      if (c === null) return false;
      return filter === "open" ? c > 0 : c === 0;
    })
    .sort((a, b) => (Date.parse(b.observed_at) || 0) - (Date.parse(a.observed_at) || 0));
}
