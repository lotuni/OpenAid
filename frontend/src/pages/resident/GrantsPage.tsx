import { useLocation, useNavigate } from "react-router";
import type { Grant } from "../../api/types";
import { QueryBoundary } from "../../app/QueryBoundary";
import { IS_DEMO } from "../../features/common/env";
import { useNow } from "../../features/common/useNow";
import { formatRlusd } from "../../features/donations/model";
import { claimableTotal, grantView, sortGrantsForResident } from "../../features/grants/model";
import { useMyGrants } from "../../features/grants/queries";
import { Button, Card, LinkList, LinkRow, Notice, PageHeader, Stack, Text } from "../../ui";
import { DeadlineBox, GrantBadge } from "./grantParts";

/**
 * /me/grants: 自分への支援金(GET /me/grants)。FRONTEND_SPEC §10。スマホ優先のカード表示。
 * - 受け取れる支援金を、期限が近い順に大きなカードで出す(金額・支援名・期限・受け取るボタン)
 * - それ以外は「これまでの支援」に並べる。押すと詳細へ
 * - 残り時間とボタンの可否は、時間の経過・期限ちょうど・タブに戻ったときに更新する
 */
export function GrantsPage() {
  const query = useMyGrants();
  const navigate = useNavigate();
  const accepted = (useLocation().state as { accepted?: string } | null)?.accepted;
  const now = useNow(30_000, (query.data ?? []).map((g) => Date.parse(g.claim_deadline_at)));
  const path = (g: Grant) => `/me/grants/${encodeURIComponent(g.grant_id)}`;

  return (
    <Stack>
      {accepted && <Notice kind="success" title="受け取りを申し込みました。処理中です" message={`${accepted} の送金を処理しています。入金の確定までお待ちください。`} />}
      <PageHeader demo={IS_DEMO} title="支援の受け取り" />
      <QueryBoundary query={query} isEmpty={(d) => d.length === 0} emptyMessage="あなたへの支援金はまだありません" emptyDetail="支援が決まると、ここに表示されます。">
        {(grants) => {
          const sorted = sortGrantsForResident(grants, now);
          const claimable = sorted.filter((g) => grantView(g, now) === "claimable");
          const others = sorted.filter((g) => grantView(g, now) !== "claimable");
          const total = claimableTotal(grants, now);
          return (
            <Stack>
              {claimable.length > 1 && total && <Text variant="muted">受け取れる支援金は {claimable.length} 件、合計 {formatRlusd(total)} です。</Text>}
              {claimable.map((g) => (
                <Card key={g.grant_id} tone="highlight">
                  <GrantBadge view="claimable" />
                  <Stack gap="tight">
                    <Text variant="muted">受取可能額</Text>
                    <Text variant="amount">{formatRlusd(g.amount)}</Text>
                    <Text variant="muted">{g.project_name}</Text>
                  </Stack>
                  <DeadlineBox grant={g} view="claimable" now={now} />
                  <Button variant="donate" size="lg" block onClick={() => navigate(`${path(g)}/accept`)}>
                    受け取る
                  </Button>
                  <Button variant="ghost" onClick={() => navigate(path(g))}>
                    詳しく見る
                  </Button>
                </Card>
              ))}
              {claimable.length === 0 && <Text variant="muted">いま受け取れる支援金はありません。</Text>}

              {others.length > 0 && (
                <Card title="これまでの支援">
                  <LinkList>
                    {others.map((g) => {
                      const v = grantView(g, now);
                      return (
                        <LinkRow
                          key={g.grant_id}
                          leading={<GrantBadge view={v} />}
                          title={g.project_name}
                          trailing={formatRlusd(g.amount)}
                          onClick={() => navigate(path(g))}
                          ariaLabel={`${g.project_name} ${formatRlusd(g.amount)} の詳細`}
                        />
                      );
                    })}
                  </LinkList>
                </Card>
              )}
            </Stack>
          );
        }}
      </QueryBoundary>
    </Stack>
  );
}
