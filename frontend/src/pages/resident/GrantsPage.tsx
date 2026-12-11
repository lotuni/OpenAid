import { useState } from "react";
import { useLocation, useNavigate } from "react-router";
import type { Grant } from "../../api/types";
import { QueryBoundary } from "../../app/QueryBoundary";
import { formatDateTime } from "../../features/common/model";
import { formatRlusd } from "../../features/donations/model";
import { canClaim, hasProcessing, sortGrants, useMyGrants } from "../../features/grants/queries";
import { Button, Card, Notice, Stack, StatusBadge, Table, Text, type Column } from "../../ui";

/**
 * /me/grants: 自分への支援金の一覧(GET /me/grants)。
 * 行の「詳細」で詳細ページへ。受け取れるものは行の「受け取る」から確認画面へ直接進める。
 */
export function GrantsPage() {
  const query = useMyGrants();
  const navigate = useNavigate();
  const accepted = (useLocation().state as { accepted?: string } | null)?.accepted;
  // 受け取れるかの判定に使う時刻(最初の描画時に 1 回だけ取る)
  const [now] = useState(() => Date.now());
  const base = (g: Grant) => `/me/grants/${encodeURIComponent(g.grant_id)}`;

  const columns: Column<Grant>[] = [
    { header: "支援金", render: (g) => formatRlusd(g.amount) },
    { header: "プロジェクト", render: (g) => g.project_name },
    { header: "状態", render: (g) => <StatusBadge status={g.status} /> },
    { header: "受け取りの期限", render: (g) => formatDateTime(g.claim_deadline_at) },
    {
      header: "",
      render: (g) => (
        <Stack direction="row" gap="tight">
          <Button variant="secondary" onClick={() => navigate(base(g))}>
            詳細
          </Button>
          {canClaim(g, now) && <Button onClick={() => navigate(`${base(g)}/accept`)}>受け取る</Button>}
        </Stack>
      ),
    },
  ];

  return (
    <Stack>
      {accepted && <Notice kind="success" message={`${accepted} の受け取りを申し込みました。処理が終わると「受取済み」になります。`} />}
      <Card title="支援金の一覧">
        <QueryBoundary query={query} isEmpty={(d) => d.length === 0} emptyMessage="あなたへの支援金はまだありません">
          {(grants) => (
            <Stack>
              <Table columns={columns} rows={sortGrants(grants, now)} rowKey={(g) => g.grant_id} />
              {hasProcessing(grants) && <Text variant="muted">処理中の支援金があるため、自動で更新しています。</Text>}
            </Stack>
          )}
        </QueryBoundary>
      </Card>
    </Stack>
  );
}
