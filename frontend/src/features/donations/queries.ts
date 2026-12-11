import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../../api/endpoints";
import type { CreateDonationRequest, DonationDashboard } from "../../api/types";

export const donationKeys = {
  byProject: (projectId: string) => ["donations", { projectId }] as const,
  detail: (id: string) => ["donation", id] as const,
  dashboard: (id: string) => ["donation", id, "dashboard"] as const,
};

/** GET /donations/{id} */
export function useDonation(id: string | undefined) {
  return useQuery({
    queryKey: donationKeys.detail(id ?? ""),
    queryFn: () => api.getDonation(id!),
    enabled: !!id,
  });
}

/** 処理中・返還待ちの枠があるか(あるあいだは状態が変わるので取り直す) */
export function hasPendingGrants(d: DonationDashboard | undefined): boolean {
  return !!d && (d.totals.processing.count > 0 || d.totals.refund_pending.count > 0);
}

/** GET /donations/{id}/dashboard。処理中・返還待ちがあるあいだは 3 秒ごとに取り直し、なくなったら止める */
export function useDonationDashboard(id: string | undefined) {
  return useQuery({
    queryKey: donationKeys.dashboard(id ?? ""),
    queryFn: () => api.getDonationDashboard(id!),
    enabled: !!id,
    refetchInterval: (q) => (hasPendingGrants(q.state.data) ? 3_000 : false),
  });
}

/** GET /projects/{id}/donations(受付前・受付中・受付終了を含む) */
export function useProjectDonations(projectId: string | undefined) {
  return useQuery({
    queryKey: donationKeys.byProject(projectId ?? ""),
    queryFn: () => api.listProjectDonations(projectId!).then((r) => r.items),
    enabled: !!projectId,
  });
}

/** POST /donations。成功したらそのプロジェクトの寄付一覧を取り直す */
export function useCreateDonation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateDonationRequest) => api.createDonation(body),
    onSuccess: (_data, body) => qc.invalidateQueries({ queryKey: donationKeys.byProject(body.project_id) }),
  });
}
