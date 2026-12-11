import { DAMAGE_LEVEL_MAX, DAMAGE_LEVEL_MIN, type Sex } from "../../api/types";
import type { PolicyFormValue } from "./model";

/**
 * 給付条件の重なりの検知(FRONTEND_SPEC §8.4)。バックエンドの変更は不要な、表示のための純関数。
 * 重なりは正常なケースも含むので、禁止・自動修正はしない。警告は「該当者が実際にいる」ことを意味しない。
 * - 範囲はすべて両端を含む。年齢の空欄は下限 0 / 上限 +∞
 * - 性別はどちらかが指定なし、または一致すれば重なりうる
 * - 金額は重なりの判定に使わない
 * - 入力が不正な条件(空・整数でない・範囲外・下限 > 上限)は比較から外す(入力エラーを優先)
 */

type Normalized = { damageFrom: number; damageTo: number; ageFrom: number; ageTo: number; sex: Sex };

const INT = /^\d+$/;

function normalize(p: PolicyFormValue): Normalized | null {
  if (!INT.test(p.damageFrom) || !INT.test(p.damageTo)) return null;
  const damageFrom = Number(p.damageFrom);
  const damageTo = Number(p.damageTo);
  if (damageFrom < DAMAGE_LEVEL_MIN || damageTo > DAMAGE_LEVEL_MAX || damageFrom > damageTo) return null;
  if ((p.ageFrom !== "" && !INT.test(p.ageFrom)) || (p.ageTo !== "" && !INT.test(p.ageTo))) return null;
  const ageFrom = p.ageFrom === "" ? 0 : Number(p.ageFrom);
  const ageTo = p.ageTo === "" ? Infinity : Number(p.ageTo);
  if (ageFrom > ageTo) return null;
  return { damageFrom, damageTo, ageFrom, ageTo, sex: p.sex };
}

const intersects = (aMin: number, aMax: number, bMin: number, bMax: number) => Math.max(aMin, bMin) <= Math.min(aMax, bMax);

function mayOverlap(a: Normalized, b: Normalized): boolean {
  return (
    intersects(a.damageFrom, a.damageTo, b.damageFrom, b.damageTo) &&
    intersects(a.ageFrom, a.ageTo, b.ageFrom, b.ageTo) &&
    (a.sex === "" || b.sex === "" || a.sex === b.sex)
  );
}

/** 重なりうる条件の組(0 始まりの番号、i < j)。全ペアを比較する(O(n²)) */
export function findOverlaps(policies: PolicyFormValue[]): [number, number][] {
  const n = policies.map(normalize);
  const out: [number, number][] = [];
  for (let i = 0; i < n.length; i++)
    for (let j = i + 1; j < n.length; j++) {
      const a = n[i];
      const b = n[j];
      if (a && b && mayOverlap(a, b)) out.push([i, j]);
    }
  return out;
}

/** 重なりの説明文(条件番号は 1 始まり) */
export function describeOverlap([i, j]: [number, number]): string {
  return `条件${i + 1}と条件${j + 1}は、同じ人が両方に該当する可能性があります。`;
}

/** 適用ルールが未確認のときの説明(確定額・優先順位は出さない) */
export const OVERLAP_RULE_NOTE = "給付額はサーバー側の適用ルールで決まります(詳細は確認中)。";
