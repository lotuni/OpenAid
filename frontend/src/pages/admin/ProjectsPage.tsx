import { useLocation, useNavigate } from "react-router";
import type { Project } from "../../api/types";
import { formatDateTime } from "../../features/common/model";
import { useOpenProjects } from "../../features/disasters/queries";
import { ApiError } from "../../api/ApiError";
import { Button, Card, Notice, StateMessage, Stack, Table, type Column } from "../../ui";

/**
 * /admin/projects: 受付中のプロジェクト一覧(受付開始前・終了後は API が返さないので出ない)。
 * 作成ページから戻ってきたときは「作成しました」を出す。
 */
export function ProjectsPage() {
  const { isPending, error, projects, disasters } = useOpenProjects();
  const navigate = useNavigate();
  const created = (useLocation().state as { created?: string } | null)?.created;
  const disasterName = (id: string) => disasters.find((d) => d.id === id)?.name ?? id;

  const columns: Column<Project>[] = [
    { header: "プロジェクト名", render: (p) => p.name },
    { header: "対象の災害", render: (p) => p.disaster_ids.map(disasterName).join("、") },
    { header: "受付開始", render: (p) => formatDateTime(p.opens_at) },
    { header: "受付終了", render: (p) => formatDateTime(p.closes_at) },
    {
      header: "",
      render: (p) => (
        <Button variant="secondary" onClick={() => navigate(`/donor/projects/${encodeURIComponent(p.id)}/donations`)}>
          寄付の一覧
        </Button>
      ),
    },
  ];

  return (
    <Stack>
      {created && <Notice kind="success" message={`プロジェクト「${created}」を作成しました。受付開始前のプロジェクトは一覧に出ません。`} />}
      <Card title="プロジェクト一覧(受付中)">
        <Stack>
          <Button onClick={() => navigate("/admin/projects/new")}>プロジェクトを作成</Button>
          {isPending ? (
            <StateMessage kind="loading" message="読み込み中…" />
          ) : error ? (
            <StateMessage kind="error" message={ApiError.from(error).message} />
          ) : projects.length === 0 ? (
            <StateMessage kind="empty" message="受付中のプロジェクトはありません" />
          ) : (
            <Table columns={columns} rows={projects} rowKey={(p) => p.id} />
          )}
        </Stack>
      </Card>
    </Stack>
  );
}
