import type { Grant } from "../../api/types";
import { sumMoney } from "../common/money";

/**
 * 支援金の表示用の分類(FRONTEND_SPEC §10)。API の状態を勝手に確定状態へ書き換えない。
 * - claimable: 状態が claimable で、今 < 受取期限 → 受け取れる
 * - overdue: 状態はまだ claimable だが、期限を過ぎた → 「受付期限を過ぎました。状態確認中」(操作不可・再取得)
 * - processing / received / expired: API の状態どおり(処理中に期限が来ても expired にしない)
 */
export type GrantView = "claimable" | "overdue" | "processing" | "received" | "expired";

export function grantView(g: Grant, now: number): GrantView {
  if (g.status === "claimable") return now < Date.parse(g.claim_deadline_at) ? "claimable" : "overdue";
  return g.status;
}

/** 受け取れる支援金を期限が近い順に先頭へ。そのほかは 処理中 → 受取済み → 期限切れ、同じ状態は期限の新しい順 */
export function sortGrantsForResident(grants: Grant[], now: number): Grant[] {
  const order: Record<GrantView, number> = { claimable: 0, overdue: 1, processing: 2, received: 3, expired: 4 };
  return [...grants].sort((a, b) => {
    const va = grantView(a, now);
    const vb = grantView(b, now);
    if (va !== vb) return order[va] - order[vb];
    const da = Date.parse(a.claim_deadline_at);
    const db = Date.parse(b.claim_deadline_at);
    return va === "claimable" ? da - db : db - da;
  });
}

/** 今受け取れる支援金の合計(取得できた、受け取れる枠だけを合算)。形が不正なものがあれば null */
export function claimableTotal(grants: Grant[], now: number): string | null {
  const amounts = grants.filter((g) => grantView(g, now) === "claimable").map((g) => g.amount);
  return amounts.length === 0 ? null : sumMoney(amounts);
}

/** 期限が 24 時間を切っているか(強調表示用) */
export function isDeadlineSoon(g: Grant, now: number): boolean {
  const t = Date.parse(g.claim_deadline_at);
  return t > now && t - now < 24 * 3600_000;
}
