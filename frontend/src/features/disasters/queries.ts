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

/**
 * 受付中のプロジェクトをすべて集める。
 * DESIGN.md に GET /projects(全件一覧)はないので、災害ごとの GET /disasters/{id}/projects を
 * まとめて、同じ ID のプロジェクトを 1 つにする(複数の災害に紐づくプロジェクトがあるため)。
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
      for (const r of results) for (const p of r.data ?? []) byId.set(p.id, p);
      const projects = [...byId.values()].sort((a, b) => Date.parse(a.opens_at) - Date.parse(b.opens_at));
      return { isPending, error, projects, disasters: disasters.data ?? [] };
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
