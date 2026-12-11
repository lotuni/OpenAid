import { useLocation, useNavigate } from "react-router";
import { ApiError } from "../../api/ApiError";
import type { Project } from "../../api/types";
import { formatDateTime } from "../../features/common/model";
import { useOpenProjects } from "../../features/disasters/queries";
import { Button, Card, Notice, StateMessage, Stack, Table, type Column } from "../../ui";

/**
 * /donor/projects: 寄付募集一覧(受付中のプロジェクト)。
 * 各プロジェクトから「寄付の一覧」「寄付する」へ進める。寄付を作成して戻ってきたときは「作成しました」を出す。
 */
export function DonorProjectsPage() {
  const { isPending, error, projects, disasters } = useOpenProjects();
  const navigate = useNavigate();
  const created = (useLocation().state as { donated?: string } | null)?.donated;
  const disasterName = (id: string) => disasters.find((d) => d.id === id)?.name ?? id;
  const base = (p: Project) => `/donor/projects/${encodeURIComponent(p.id)}`;

  const columns: Column<Project>[] = [
    { header: "プロジェクト名", render: (p) => p.name },
    { header: "対象の災害", render: (p) => p.disaster_ids.map(disasterName).join("、") },
    { header: "受付期間", render: (p) => `${formatDateTime(p.opens_at)}〜${formatDateTime(p.closes_at)}` },
    {
      header: "",
      render: (p) => (
        <Stack direction="row" gap="tight">
          <Button variant="secondary" onClick={() => navigate(`${base(p)}/donations`)}>
            寄付の一覧
          </Button>
          <Button onClick={() => navigate(`${base(p)}/donate`)}>寄付する</Button>
        </Stack>
      ),
    },
  ];

  return (
    <Stack>
      {created && <Notice kind="success" message={`「${created}」への寄付を作成しました。`} />}
      <Card title="寄付募集一覧(受付中のプロジェクト)">
        {isPending ? (
          <StateMessage kind="loading" message="読み込み中…" />
        ) : error ? (
          <StateMessage kind="error" message={ApiError.from(error).message} />
        ) : projects.length === 0 ? (
          <StateMessage kind="empty" message="受付中のプロジェクトはありません" />
        ) : (
          <Table columns={columns} rows={projects} rowKey={(p) => p.id} />
        )}
      </Card>
    </Stack>
  );
}
