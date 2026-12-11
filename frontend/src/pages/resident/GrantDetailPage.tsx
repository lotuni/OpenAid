import { useNavigate, useParams } from "react-router";
import { QueryBoundary } from "../../app/QueryBoundary";
import { IS_DEMO } from "../../features/common/env";
import { useNow } from "../../features/common/useNow";
import { formatRlusd } from "../../features/donations/model";
import { grantView } from "../../features/grants/model";
import { useMyGrants } from "../../features/grants/queries";
import { Button, Card, DescriptionList, PageHeader, StateMessage, Stack, Text } from "../../ui";
import { DeadlineBox, GrantBadge, grantStatusText } from "./grantParts";

/**
 * /me/grants/:grantId: 支援金 1 件の詳細。1 件を取る API はないので、GET /me/grants から ID で探す。
 * 受け取れるときは「受け取る」で確認画面へ。
 */
export function GrantDetailPage() {
  const { grantId } = useParams();
  const navigate = useNavigate();
  const query = useMyGrants();
  const target = query.data?.find((x) => x.grant_id === grantId);
  const now = useNow(30_000, target ? [Date.parse(target.claim_deadline_at)] : []);

  return (
    <Stack>
      <PageHeader demo={IS_DEMO} title="支援金の詳細" />
      <QueryBoundary query={query}>
        {(grants) => {
          const g = grants.find((x) => x.grant_id === grantId);
          if (!g)
            return (
              <StateMessage
                kind="empty"
                message="この支援金は見つかりません"
                detail="一覧から選び直してください。"
                action={{ label: "支援の一覧に戻る", onClick: () => navigate("/me/grants") }}
              />
            );
          const v = grantView(g, now);
          return (
            <Card>
              <GrantBadge view={v} />
              <Text variant="amount">{formatRlusd(g.amount)}</Text>
              <Text>{grantStatusText(v)}</Text>
              <DeadlineBox grant={g} view={v} now={now} />
              <DescriptionList
                items={[
                  { term: "支援名", value: g.project_name },
                  { term: "支援した団体", value: g.donor_name },
                ]}
              />
              {v === "claimable" && (
                <Button variant="donate" size="lg" block onClick={() => navigate(`/me/grants/${encodeURIComponent(g.grant_id)}/accept`)}>
                  受け取る
                </Button>
              )}
              <Button variant="secondary" block onClick={() => navigate("/me/grants")}>
                一覧に戻る
              </Button>
            </Card>
          );
        }}
      </QueryBoundary>
    </Stack>
  );
}
