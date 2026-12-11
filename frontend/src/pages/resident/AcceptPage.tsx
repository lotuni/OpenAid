import { useState } from "react";
import { useNavigate, useParams } from "react-router";
import { QueryBoundary } from "../../app/QueryBoundary";
import { formatDateTime } from "../../features/common/model";
import { formatRlusd } from "../../features/donations/model";
import { canClaim, useAccept, useMyGrants } from "../../features/grants/queries";
import { Button, Card, Notice, StateMessage, Stack, Text } from "../../ui";

/**
 * /me/grants/:grantId/accept: 受け取りの確認画面。「受け取る」で POST /accept を送る。
 * 受け取り先のウォレットは入力させない(バックエンドが知っている前提)。
 * 成功したら一覧に戻り、「申し込みました」を出す。
 */
export function AcceptPage() {
  const { grantId } = useParams();
  const navigate = useNavigate();
  const query = useMyGrants();
  const accept = useAccept();
  const [now] = useState(() => Date.now());

  return (
    <Card title="支援金を受け取る">
      <QueryBoundary query={query}>
        {(grants) => {
          const g = grants.find((x) => x.grant_id === grantId);
          if (!g) return <StateMessage kind="empty" message="支援金が見つかりません" />;
          if (!canClaim(g, now) && !accept.isPending)
            return <StateMessage kind="empty" message="この支援金は受け取れる状態ではありません" />;
          const amount = formatRlusd(g.amount);
          return (
            <Stack>
              <Text variant="strong">{amount} を受け取りますか?</Text>
              <Text variant="muted">
                {g.project_name}(寄付者: {g.donor_name})/ 受け取りの期限: {formatDateTime(g.claim_deadline_at)}
              </Text>
              {accept.isError && <Notice kind="error" message="エラーが発生しました。もう一度お試しください。" />}
              <Stack direction="row" gap="tight">
                <Button
                  disabled={accept.isPending}
                  onClick={() =>
                    accept.mutate(g.grant_id, { onSuccess: () => navigate("/me/grants", { state: { accepted: amount } }) })
                  }
                >
                  {accept.isPending ? "送信中…" : "受け取る"}
                </Button>
                <Button variant="secondary" disabled={accept.isPending} onClick={() => navigate(-1)}>
                  やめる
                </Button>
              </Stack>
            </Stack>
          );
        }}
      </QueryBoundary>
    </Card>
  );
}
