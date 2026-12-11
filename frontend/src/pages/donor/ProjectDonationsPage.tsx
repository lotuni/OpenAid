import { useNavigate, useParams } from "react-router";
import type { DonationSummary } from "../../api/types";
import { QueryBoundary } from "../../app/QueryBoundary";
import { IS_DEMO } from "../../features/common/env";
import { formatDateTime } from "../../features/common/model";
import { useNow } from "../../features/common/useNow";
import { useProject } from "../../features/disasters/useProject";
import { canViewDonation } from "../../features/donations/model";
import { useProjectDonations } from "../../features/donations/queries";
import { useCurrentView } from "../../features/view/selection";
import { Button, Card, Icon, PageHeader, Stack, Table, Text, type Column } from "../../ui";

/** 受付前・受付中・受付終了(opens_at <= now < closes_at が受付中) */
function periodLabel(d: DonationSummary, now: number): string {
  if (now < Date.parse(d.opens_at)) return "○ 受付前";
  if (now < Date.parse(d.closes_at)) return "● 受付中";
  return "× 受付終了";
}

/**
 * /donor/projects/:projectId/donations: プロジェクトに属する寄付の一覧(GET /projects/{id}/donations)。FRONTEND_SPEC §7。
 * 状態は境界の時刻とタブに戻ったときに更新する(表示を開いた時刻で固定しない)。
 * 管理者のプロジェクト一覧からも開ける。予算と条件は寄付の詳細で扱う。
 */
export function ProjectDonationsPage() {
  const { projectId } = useParams();
  const navigate = useNavigate();
  const { project, disasterNames, isPending: projectPending } = useProject(projectId);
  const query = useProjectDonations(projectId);
  const view = useCurrentView();
  const boundaries = (query.data ?? []).flatMap((d) => [Date.parse(d.opens_at), Date.parse(d.closes_at)]);
  const now = useNow(30_000, boundaries);

  const columns: Column<DonationSummary>[] = [
    { header: "寄付者", render: (d) => <strong>{d.donor_name}</strong> },
    { header: "受付期間(JST)", render: (d) => `${formatDateTime(d.opens_at)} 〜 ${formatDateTime(d.closes_at)}` },
    { header: "状態", render: (d) => periodLabel(d, now) },
    {
      header: "",
      render: (d) => (
        <Button
          variant="ghost"
          disabled={!canViewDonation(view?.donorId, d.donor_id)}
          onClick={() => navigate(`/donor/donations/${encodeURIComponent(d.id)}`)}
        >
          詳細 <Icon name="arrow" size={16} />
        </Button>
      ),
    },
  ];

  return (
    <Stack>
      <PageHeader
        demo={IS_DEMO}
        title="寄付の一覧"
        description={project ? `${project.name}(対象災害: ${disasterNames.join("、")})` : projectPending ? "読み込み中…" : "このプロジェクトは受付中の一覧にありません。寄付の一覧と詳細は見られます。"}
        actions={
          <>
            <Button variant="secondary" onClick={() => navigate(-1)}>
              戻る
            </Button>
            {project && (
              <Button variant="donate" onClick={() => navigate(`/donor/projects/${encodeURIComponent(project.id)}/donate`)}>
                寄付する
              </Button>
            )}
          </>
        }
      />
      <Card>
        <QueryBoundary query={query} isEmpty={(d) => d.length === 0} emptyMessage="このプロジェクトへの寄付はまだありません" emptyDetail={project ? "「寄付する」から最初の寄付を作成できます。" : undefined}>
          {(donations) => <Table columns={columns} rows={donations} rowKey={(d) => d.id} />}
        </QueryBoundary>
        <Text variant="muted">状態は、寄付の受付開始・終了の時刻になると自動で切り替わります。</Text>
      </Card>
    </Stack>
  );
}
