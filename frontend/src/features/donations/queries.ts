import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../../api/endpoints";
import type { CreateDonationRequest } from "../../api/types";

export const donationKeys = {
  byProject: (projectId: string) => ["donations", { projectId }] as const,
};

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
