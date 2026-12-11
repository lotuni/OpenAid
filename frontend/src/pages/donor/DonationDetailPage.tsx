import { useNavigate, useParams } from "react-router";
import type { DashboardBucket } from "../../api/types";
import { QueryBoundary } from "../../app/QueryBoundary";
import { formatDateTime } from "../../features/common/model";
import { useProject } from "../../features/disasters/useProject";
import { describePolicy, formatRlusd, policyFromApi, subtractRlusd } from "../../features/donations/model";
import { hasPendingGrants, useDonation, useDonationDashboard, useProjectDonations } from "../../features/donations/queries";
import { Button, Card, Stack, Stat, StatGrid, StatusBadge, Text } from "../../ui";

/** ダッシュボードの区分の表示名(寄付元から見た言い方) */
const BUCKETS: { key: DashboardBucket; label: string }[] = [
  { key: "claimable", label: "受取待ち" },
  { key: "processing", label: "送金処理中" },
  { key: "received", label: "受取済み" },
  { key: "refund_pending", label: "返還待ち" },
  { key: "refunded", label: "返還済み" },
];

/**
 * /donor/donations/:donationId: 寄付詳細(GET /donations/{id})と給付の状況(GET /donations/{id}/dashboard)。
 * - プロジェクト名は受付中のプロジェクト一覧から探す。見つからなければ「Not found」
 * - 寄付者名は GET /projects/{id}/donations から探す(寄付詳細には donor_name がない)
 * - 予算の使用額・残りは、取り直されるダッシュボードの値を使う
 * - 閲覧権限は Go API が判定する
 */
export function DonationDetailPage() {
  const { donationId } = useParams();
  const navigate = useNavigate();
  const detail = useDonation(donationId);
  const dashboard = useDonationDashboard(donationId);
  const projectId = detail.data?.project_id;
  const { project } = useProject(projectId);
  const siblings = useProjectDonations(projectId);
  const donorName = siblings.data?.find((d) => d.id === donationId)?.donor_name ?? detail.data?.donor_id;

  return (
    <Stack>
      <Card title="寄付の内容">
        <QueryBoundary query={detail}>
          {(d) => (
            <Stack>
              <Text>プロジェクト: {project ? project.name : "Not found"}</Text>
              <Text>寄付者: {donorName}</Text>
              <Text>
                受付期間: {formatDateTime(d.opens_at)}〜{formatDateTime(d.closes_at)}
              </Text>
              <StatGrid>
                <Stat label="予算" value={formatRlusd(d.budget)} />
                <Stat label="使用額" value={formatRlusd(dashboard.data?.used_budget ?? d.used_budget)} detail="予約中と支払済みの合計" />
                <Stat label="残り" value={formatRlusd(subtractRlusd(d.budget, dashboard.data?.used_budget ?? d.used_budget))} />
                <Stat label="資金を確保済みの給付枠" value={`${d.donated_number} 件`} detail="エスクロー作成の成功が確定した枠" />
              </StatGrid>
              <Text variant="strong">給付条件</Text>
              {d.policies.map((p, i) => (
                <Text key={i}>
                  条件 {i + 1}: {describePolicy(policyFromApi(p))}
                </Text>
              ))}
            </Stack>
          )}
        </QueryBoundary>
      </Card>

      <Card title="給付の状況">
        <QueryBoundary query={dashboard}>
          {(dash) => (
            <Stack>
              <StatGrid>
                {BUCKETS.map((b) => (
                  <Stat
                    key={b.key}
                    label={<StatusBadge status={b.key} label={b.label} />}
                    value={`${dash.totals[b.key].count} 件`}
                    detail={formatRlusd(dash.totals[b.key].amount)}
                  />
                ))}
              </StatGrid>
              <Text variant="muted">
                {formatDateTime(dash.as_of)} 時点の集計
                {hasPendingGrants(dash) ? "(処理中の枠があるため自動で更新しています)" : ""}
              </Text>
            </Stack>
          )}
        </QueryBoundary>
      </Card>

      <Stack direction="row" gap="tight">
        <Button variant="secondary" onClick={() => navigate(-1)}>
          戻る
        </Button>
      </Stack>
    </Stack>
  );
}
