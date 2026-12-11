import { useState } from "react";
import { useNavigate, useParams } from "react-router";
import type { DonationSummary } from "../../api/types";
import { QueryBoundary } from "../../app/QueryBoundary";
import { formatDateTime } from "../../features/common/model";
import { useProject } from "../../features/disasters/useProject";
import { canViewDonation } from "../../features/donations/model";
import { useProjectDonations } from "../../features/donations/queries";
import { useCurrentView } from "../../features/view/selection";
import { Button, Card, Stack, Table, Text, type Column } from "../../ui";

function periodLabel(d: DonationSummary, now: number): string {
  if (now < Date.parse(d.opens_at)) return "受付前";
  if (now < Date.parse(d.closes_at)) return "受付中";
  return "受付終了";
}

/**
 * /donor/projects/:projectId/donations: プロジェクトに属する寄付の一覧(GET /projects/{id}/donations)。
 * 管理者のプロジェクト一覧からも開ける。予算と条件は寄付詳細(ステップ 6)で扱う。
 */
export function ProjectDonationsPage() {
  const { projectId } = useParams();
  const navigate = useNavigate();
  const { project, disasterNames } = useProject(projectId);
  const query = useProjectDonations(projectId);
  const view = useCurrentView();
  // 受付前・受付中・受付終了の判定に使う時刻(最初の描画時に 1 回だけ取る)
  const [now] = useState(() => Date.now());

  const columns: Column<DonationSummary>[] = [
    { header: "寄付者", render: (d) => d.donor_name },
    { header: "受付期間", render: (d) => `${formatDateTime(d.opens_at)}〜${formatDateTime(d.closes_at)}` },
    { header: "状態", render: (d) => periodLabel(d, now) },
    {
      header: "",
      render: (d) => (
        <Button
          variant="secondary"
          disabled={!canViewDonation(view?.donorId, d.donor_id)}
          onClick={() => navigate(`/donor/donations/${encodeURIComponent(d.id)}`)}
        >
          詳細
        </Button>
      ),
    },
  ];

  return (
    <Card title={`寄付の一覧${project ? `: ${project.name}` : ""}`}>
      <Stack>
        {project && <Text variant="muted">対象の災害: {disasterNames.join("、")}</Text>}
        <QueryBoundary query={query} isEmpty={(d) => d.length === 0} emptyMessage="このプロジェクトへの寄付はまだありません">
          {(donations) => <Table columns={columns} rows={donations} rowKey={(d) => d.id} />}
        </QueryBoundary>
        <Stack direction="row" gap="tight">
          {project && <Button onClick={() => navigate(`/donor/projects/${encodeURIComponent(project.id)}/donate`)}>寄付する</Button>}
          <Button variant="secondary" onClick={() => navigate(-1)}>
            戻る
          </Button>
        </Stack>
      </Stack>
    </Card>
  );
}
