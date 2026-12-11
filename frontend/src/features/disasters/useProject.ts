import { useOpenProjects } from "./queries";

/**
 * ID からプロジェクトを探す。DESIGN.md に GET /projects/{id} はないので、受付中のプロジェクト一覧から探す。
 * 受付中でないプロジェクトは見つからない(project: undefined)。
 */
export function useProject(projectId: string | undefined) {
  const { isPending, error, projects, disasters } = useOpenProjects();
  const project = projects.find((p) => p.id === projectId);
  const disasterNames = project?.disaster_ids.map((id) => disasters.find((d) => d.id === id)?.name ?? id) ?? [];
  return { isPending, error, project, disasterNames };
}
