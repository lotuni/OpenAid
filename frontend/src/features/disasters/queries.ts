import { useMutation, useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../../api/endpoints";
import type { CreateProjectRequest, Project } from "../../api/types";

export const disasterKeys = {
  list: (region?: string) => ["disasters", { region }] as const,
  projects: (disasterId: string) => ["projects", { disasterId }] as const,
};

/** GET /disasters?region= */
export function useDisasters(region?: string) {
  return useQuery({
    queryKey: disasterKeys.list(region),
    queryFn: () => api.listDisasters(region).then((r) => r.items),
  });
}

/** 災害ごとのプロジェクト取得の状態(件数の未取得・失敗を 0 件と区別するため) */
export type DisasterProjects = { status: "pending" | "error" | "success"; projects: Project[] };

/**
 * 受付中のプロジェクトをすべて集める。
 * DESIGN.md に GET /projects(全件一覧)はないので、災害ごとの GET /disasters/{id}/projects を
 * まとめて、同じ ID のプロジェクトを 1 つにする(複数の災害に紐づくプロジェクトがあるため)。
 * 災害一覧(地図・件数)とプロジェクト一覧で同じ Query キャッシュを共有する。
 */
export function useOpenProjects() {
  const disasters = useDisasters();
  const ids = disasters.data?.map((d) => d.id) ?? [];
  return useQueries({
    queries: ids.map((id) => ({
      queryKey: disasterKeys.projects(id),
      queryFn: () => api.listProjects(id).then((r) => r.items),
    })),
    combine: (results) => {
      const isPending = disasters.isPending || results.some((r) => r.isPending);
      const error = disasters.error ?? results.find((r) => r.error)?.error ?? null;
      const byId = new Map<string, Project>();
      const byDisaster: Record<string, DisasterProjects> = {};
      results.forEach((r, i) => {
        byDisaster[ids[i]] = { status: r.isPending ? "pending" : r.isError ? "error" : "success", projects: r.data ?? [] };
        for (const p of r.data ?? []) byId.set(p.id, p);
      });
      const projects = [...byId.values()].sort((a, b) => Date.parse(a.opens_at) - Date.parse(b.opens_at));
      const refetch = () => {
        if (disasters.isError) void disasters.refetch();
        results.forEach((r) => r.isError && void r.refetch());
      };
      return { isPending, error, projects, disasters: disasters.data ?? [], disastersQuery: disasters, byDisaster, refetch };
    },
  });
}

/** POST /projects。成功したら災害ごとのプロジェクト一覧を取り直す */
export function useCreateProject() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateProjectRequest) => api.createProject(body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["projects"] }),
  });
}
