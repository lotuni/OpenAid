import { useState } from "react";
import { useNavigate, useParams } from "react-router";
import { QueryBoundary } from "../../app/QueryBoundary";
import { formatDateTime } from "../../features/common/model";
import { formatRlusd } from "../../features/donations/model";
import { canClaim, useMyGrants } from "../../features/grants/queries";
import { Button, Card, StateMessage, Stack, StatusBadge, Text } from "../../ui";

/**
 * /me/grants/:grantId: 支援金 1 件の詳細。DESIGN.md に 1 件を取る API はないので、一覧から ID で探す。
 * 受け取れるときは「受け取る」で確認画面へ。
 */
export function GrantDetailPage() {
  const { grantId } = useParams();
  const navigate = useNavigate();
  const query = useMyGrants();
  const [now] = useState(() => Date.now());

  return (
    <Card title="支援金の詳細">
      <QueryBoundary query={query}>
        {(grants) => {
          const g = grants.find((x) => x.grant_id === grantId);
          if (!g) return <StateMessage kind="empty" message="支援金が見つかりません" />;
          return (
            <Stack>
              <Text variant="strong">{formatRlusd(g.amount)}</Text>
              <StatusBadge status={g.status} />
              <Text>プロジェクト: {g.project_name}</Text>
              <Text>寄付者: {g.donor_name}</Text>
              <Text>受け取りの期限: {formatDateTime(g.claim_deadline_at)}</Text>
              {g.status === "processing" && <Text variant="muted">送金を処理しています。終わると「受取済み」になります。</Text>}
              {g.status === "expired" && <Text variant="muted">受け取りの期限が過ぎたため、受け取れません。</Text>}
              <Stack direction="row" gap="tight">
                {canClaim(g, now) && (
                  <Button onClick={() => navigate(`/me/grants/${encodeURIComponent(g.grant_id)}/accept`)}>受け取る</Button>
                )}
                <Button variant="secondary" onClick={() => navigate("/me/grants")}>
                  一覧に戻る
                </Button>
              </Stack>
            </Stack>
          );
        }}
      </QueryBoundary>
    </Card>
  );
}
