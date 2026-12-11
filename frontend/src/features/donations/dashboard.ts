import type { DashboardBucket, DonationDashboard } from "../../api/types";
import { compareMoney, moneyRatio, subtractMoney, sumMoney, toCents } from "../common/money";

/**
 * 資金ダッシュボードの集計(純関数、FRONTEND_SPEC §9.2)。
 * すべて同じ DonationDashboard スナップショット(budget / used_budget / totals / as_of)から計算する。
 *
 * - 使用額に含む区分: claimable / processing / received / refund_pending
 * - refunded(返還済み)は現在の使用額に含めない。返還実績として別に出し、残予算に加算しない
 * - 残予算 available = budget - used_budget
 */

/** 現在の使用額に含まれる区分(表示順) */
export const IN_USE_BUCKETS: DashboardBucket[] = ["claimable", "processing", "received", "refund_pending"];

/** 区分の表示名(寄付元から見た言い方) */
export const BUCKET_LABELS: Record<DashboardBucket, string> = {
  claimable: "受取待ち",
  processing: "送金処理中",
  received: "受取済み",
  refund_pending: "返還処理中",
  refunded: "返還済み",
};

export type DashboardSummary =
  | {
      ok: true;
      budget: string;
      used: string;
      available: string;
      /** グラフ用の割合(0〜1) */
      usedRatio: number;
      availableRatio: number;
    }
  | {
      ok: false;
      /** 集計を図にできない理由(画面に出す) */
      reason: string;
      budget: string;
      used: string;
    };

/** スナップショットを検証して、予算・使用額・残予算と割合を返す。不整合なら ok: false */
export function summarizeDashboard(d: DonationDashboard): DashboardSummary {
  const fail = (reason: string): DashboardSummary => ({ ok: false, reason, budget: d.budget, used: d.used_budget });
  const budget = toCents(d.budget);
  const used = toCents(d.used_budget);
  if (budget === null || used === null) return fail("金額の形式を確認できません");
  if (budget <= 0n) return fail("予算が 0 のため割合を表示できません");
  if (used < 0n || used > budget) return fail("使用額が予算を超えているなど、集計に不整合があります");
  const inUse = sumMoney(IN_USE_BUCKETS.map((b) => d.totals[b]?.amount ?? "x"));
  if (inUse === null || compareMoney(inUse, d.used_budget) !== 0) return fail("状態ごとの内訳の合計が使用額と一致しません");
  const available = subtractMoney(d.budget, d.used_budget)!;
  return {
    ok: true,
    budget: d.budget,
    used: d.used_budget,
    available,
    usedRatio: moneyRatio(d.used_budget, d.budget) ?? 0,
    availableRatio: moneyRatio(available, d.budget) ?? 0,
  };
}
