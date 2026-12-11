import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../../api/endpoints";
import type { Grant } from "../../api/types";

export const grantKeys = { mine: ["me", "grants"] as const };

/** 状態が変わる途中の給付(処理中)があるか */
export function hasProcessing(grants: Grant[] | undefined): boolean {
  return !!grants?.some((g) => g.status === "processing");
}

/** 受け取れるか: 状態が claimable で、受け取りの期限内 */
export function canClaim(g: Grant, now: number): boolean {
  return g.status === "claimable" && now < Date.parse(g.claim_deadline_at);
}

/** 受け取れる給付を上に、そのほかは受け取りの期限が新しい順 */
export function sortGrants(grants: Grant[], now: number): Grant[] {
  return [...grants].sort((a, b) => {
    const ca = canClaim(a, now) ? 0 : 1;
    const cb = canClaim(b, now) ? 0 : 1;
    if (ca !== cb) return ca - cb;
    return Date.parse(b.claim_deadline_at) - Date.parse(a.claim_deadline_at);
  });
}

/** 状態の確定を待つ枠があるか(処理中、または期限を過ぎたのに API がまだ claimable の枠) */
export function needsPolling(grants: Grant[] | undefined, now: number): boolean {
  return !!grants?.some((g) => g.status === "processing" || (g.status === "claimable" && now >= Date.parse(g.claim_deadline_at)));
}

/** GET /me/grants。処理中(または期限超過で状態確認中)の枠があるあいだは 3 秒ごとに取り直し、なくなったら止める */
export function useMyGrants() {
  return useQuery({
    queryKey: grantKeys.mine,
    queryFn: () => api.listMyGrants().then((r) => r.items),
    refetchInterval: (q) => (needsPolling(q.state.data, Date.now()) ? 3_000 : false),
  });
}

/** POST /accept の結果を反映し、一覧を取り直す */
export function useAccept() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (grantId: string) => api.accept({ grant_id: grantId }),
    onSuccess: (accepted) => {
      qc.setQueryData<Grant[]>(grantKeys.mine, (grants) =>
        grants?.map((grant) => (grant.grant_id === accepted.grant_id ? accepted : grant)),
      );
      return qc.invalidateQueries({ queryKey: grantKeys.mine });
    },
  });
}
