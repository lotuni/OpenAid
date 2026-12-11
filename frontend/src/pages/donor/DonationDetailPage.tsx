import { useNavigate, useParams } from "react-router";
import type { DonationDashboard, DonationDetail } from "../../api/types";
import { QueryBoundary } from "../../app/QueryBoundary";
import { IS_DEMO } from "../../features/common/env";
import { formatDateTime } from "../../features/common/model";
import { useProject } from "../../features/disasters/useProject";
import { BUCKET_LABELS, IN_USE_BUCKETS, summarizeDashboard } from "../../features/donations/dashboard";
import { formatRlusd, policyFromApi, subtractRlusd, summarizePolicy } from "../../features/donations/model";
import { hasPendingGrants, useDonation, useDonationDashboard, useProjectDonations } from "../../features/donations/queries";
import {
  BreakdownList,
  Button,
  Card,
  DescriptionList,
  Icon,
  Notice,
  PageHeader,
  PolicySummary,
  StackedBar,
  Stack,
  Stat,
  StatGrid,
  StatusBadge,
  Text,
} from "../../ui";

/**
 * /donor/donations/:donationId: 寄付詳細(GET /donations/{id})と資金の状況(GET /donations/{id}/dashboard)。
 * FRONTEND_SPEC §9。
 * - 予算・使用額・残予算・内訳・グラフは、すべて同じダッシュボードのスナップショットから出す(詳細 API の金額と混ぜない)
 * - 返還済みは現在の使用額に含めず、返還実績として別に出す(残予算に加算しない)
 * - ダッシュボードが取れないときだけ、寄付詳細の金額を「取得元」と「未更新」を明示して出す
 * - プロジェクト名は受付中のプロジェクト一覧から探す。見つからなくてもページ全体を失敗にしない
 * - 閲覧権限は扱わない(サーバーが判定する)
 */
export function DonationDetailPage() {
  const { donationId } = useParams();
  const navigate = useNavigate();
  const detail = useDonation(donationId);
  const dashboard = useDonationDashboard(donationId);
  const projectId = detail.data?.project_id;
  const projectLookup = useProject(projectId);
  const siblings = useProjectDonations(projectId);
  const donorName = siblings.data?.find((d) => d.id === donationId)?.donor_name ?? detail.data?.donor_id;

  const projectText = !projectId
    ? "…"
    : projectLookup.project
      ? projectLookup.project.name
      : projectLookup.isPending
        ? "読み込み中…"
        : `受付中のプロジェクト一覧にないため、名前を表示できません(プロジェクト ID: ${projectId})`;

  const refresh = () => {
    void dashboard.refetch();
    void detail.refetch();
  };

  return (
    <Stack>
      <PageHeader
        demo={IS_DEMO}
        title="寄付詳細"
        description={projectLookup.project ? projectLookup.project.name : "寄付した資金が、いまどの状態にあるかを確認できます。"}
        actions={
          <Button variant="secondary" onClick={() => navigate(-1)}>
            戻る
          </Button>
        }
      />

      <QueryBoundary query={detail} loadingMessage="寄付の内容を読み込み中…">
        {(d) => (
          <>
            <Card title="寄付の内容">
              <DescriptionList
                items={[
                  { term: "プロジェクト", value: projectText },
                  { term: "寄付者", value: donorName ?? "-" },
                  { term: "受付期間(日本時間)", value: `${formatDateTime(d.opens_at)} 〜 ${formatDateTime(d.closes_at)}` },
                  {
                    term: "資金を確保済みの給付枠",
                    value: `${d.donated_number} 枠(エスクロー作成の成功が確定した枠の数。下の状態ごとの件数とは別の指標です)`,
                  },
                ]}
              />
            </Card>

            <FundsCard detail={d} dashboard={dashboard.data} dashboardError={dashboard.isError} loading={dashboard.isPending} fetching={dashboard.isFetching} onRefresh={refresh} />

            <Card title={`給付条件(${d.policies.length} 件・共通の予算を使います)`}>
              <Stack gap="tight">
                {d.policies.map((p, i) => {
                  const s = summarizePolicy(policyFromApi(p));
                  return <PolicySummary key={i} title={`条件 ${i + 1}`} amount={s.amount} tags={[s.damage, s.age, s.sex]} />;
                })}
              </Stack>
            </Card>
          </>
        )}
      </QueryBoundary>
    </Stack>
  );
}

type FundsProps = {
  detail: DonationDetail;
  dashboard: DonationDashboard | undefined;
  dashboardError: boolean;
  loading: boolean;
  fetching: boolean;
  onRefresh: () => void;
};

/** 資金の状況(§9.2)。予算 = 使用中・使用済み + 利用可能残予算 */
function FundsCard({ detail, dashboard, dashboardError, loading, fetching, onRefresh }: FundsProps) {
  const refreshButton = (
    <Button variant="secondary" onClick={onRefresh} disabled={fetching}>
      <Icon name="refresh" size={16} /> {fetching ? "更新中…" : "更新"}
    </Button>
  );

  if (!dashboard) {
    if (loading) return <Card title="資金の状況">{<Text variant="muted">集計を読み込み中…</Text>}</Card>;
    // ダッシュボードが取れないときは、寄付詳細の金額だけを出所つきで出す。状態ごとの件数は作らない
    return (
      <Card title="資金の状況" actions={refreshButton}>
        <Notice
          kind={dashboardError ? "error" : "warning"}
          title="最新の集計を取得できませんでした"
          message="下の金額は寄付詳細(GET /donations/{id})の値で、最新ではない可能性があります。状態ごとの内訳は表示できません。"
        />
        <StatGrid>
          <Stat label="総予算" value={formatRlusd(detail.budget)} />
          <Stat label="使用中・使用済み(寄付詳細の値)" value={formatRlusd(detail.used_budget)} />
          <Stat label="利用可能残予算(寄付詳細の値)" value={subtractRlusd(detail.budget, detail.used_budget) === "-" ? "-" : formatRlusd(subtractRlusd(detail.budget, detail.used_budget))} />
        </StatGrid>
      </Card>
    );
  }

  const summary = summarizeDashboard(dashboard);
  const refunded = dashboard.totals.refunded;

  return (
    <Card title="資金の状況" actions={refreshButton}>
      {summary.ok ? (
        <>
          <StatGrid>
            <Stat emphasis label="総予算" value={formatRlusd(summary.budget)} />
            <Stat emphasis label="利用可能残予算" value={formatRlusd(summary.available)} detail="総予算 − 使用中・使用済み" />
            <Stat label="使用中・使用済み" value={formatRlusd(summary.used)} detail="受取待ち・送金処理中・受取済み・返還処理中の合計" />
          </StatGrid>
          <StackedBar
            label="総予算の内訳"
            segments={[
              { key: "used", label: "使用中・使用済み", ratio: summary.usedRatio, valueText: formatRlusd(summary.used), tone: "primary" },
              { key: "available", label: "利用可能", ratio: summary.availableRatio, valueText: formatRlusd(summary.available), tone: "muted" },
            ]}
          />
        </>
      ) : (
        <>
          <Notice kind="warning" title="集計情報を確認できません" message={`${summary.reason}。API の値をそのまま表示します。`} />
          <StatGrid>
            <Stat label="総予算(API の値)" value={formatRlusd(summary.budget)} />
            <Stat label="使用中・使用済み(API の値)" value={formatRlusd(summary.used)} />
          </StatGrid>
        </>
      )}

      <BreakdownList
        caption="状態別の内訳"
        rows={[
          ...IN_USE_BUCKETS.map((b) => ({
            key: b,
            label: <StatusBadge status={b} label={BUCKET_LABELS[b]} />,
            amount: formatRlusd(dashboard.totals[b].amount),
            count: `${dashboard.totals[b].count} 件`,
          })),
          {
            key: "refunded",
            separated: true,
            label: <StatusBadge status="refunded" label={BUCKET_LABELS.refunded} />,
            note: "返還実績。すでに利用可能残予算に含まれています(別に加算しません)",
            amount: formatRlusd(refunded.amount),
            count: `${refunded.count} 件`,
          },
        ]}
      />
      <Text variant="muted">
        {formatDateTime(dashboard.as_of)}(日本時間)時点の集計です。台帳で取引が確定した時刻ではありません。
        {hasPendingGrants(dashboard) ? " 送金処理中・返還処理中の枠があるため、数秒ごとに自動で更新しています。" : ""}
        「件数」は給付枠の数で、受け取る人の人数ではありません。
      </Text>
    </Card>
  );
}
