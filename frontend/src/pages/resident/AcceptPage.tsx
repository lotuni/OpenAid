import { useNavigate, useParams } from "react-router";
import { ApiError } from "../../api/ApiError";
import { QueryBoundary } from "../../app/QueryBoundary";
import { IS_DEMO } from "../../features/common/env";
import { useNow } from "../../features/common/useNow";
import { formatRlusd } from "../../features/donations/model";
import { grantView } from "../../features/grants/model";
import { useAccept, useMyGrants } from "../../features/grants/queries";
import { Button, Card, DescriptionList, Notice, PageHeader, StateMessage, Stack, Text } from "../../ui";
import { DeadlineBox, GrantBadge, grantStatusText } from "./grantParts";

/**
 * /me/grants/:grantId/accept: 受け取りの確認画面。FRONTEND_SPEC §10。
 * - 送信の直前に、最新の状態と期限で受け取れるかを判定し直す(連打は送信中の無効化で防ぐ)
 * - POST /accept の本文は { grant_id } だけ。受け取り先のウォレットは入力させない
 * - 成功は「申し込みを受け付けた」であって入金の確定ではない
 * - 失敗したら状態を取り直す。通信が切れて結果が不明なときは、自動で再送しない
 */
export function AcceptPage() {
  const { grantId } = useParams();
  const navigate = useNavigate();
  const query = useMyGrants();
  const accept = useAccept();
  const target = query.data?.find((x) => x.grant_id === grantId);
  const now = useNow(15_000, target ? [Date.parse(target.claim_deadline_at)] : []);

  return (
    <Stack>
      <PageHeader demo={IS_DEMO} title="支援金を受け取る" description="内容を確認して「受け取る」を押してください。" />
      <QueryBoundary query={query}>
        {(grants) => {
          const g = grants.find((x) => x.grant_id === grantId);
          if (!g)
            return <StateMessage kind="empty" message="この支援金は見つかりません" action={{ label: "支援の一覧に戻る", onClick: () => navigate("/me/grants") }} />;
          const v = grantView(g, now);
          const amount = formatRlusd(g.amount);
          const err = accept.isError ? ApiError.from(accept.error) : null;

          const submit = () => {
            if (accept.isPending) return;
            // 送信直前に判定し直す(期限ちょうどを越えていないか)
            if (grantView(g, Date.now()) !== "claimable") {
              void query.refetch();
              return;
            }
            accept.mutate(g.grant_id, {
              onSuccess: () => navigate("/me/grants", { state: { accepted: amount } }),
              onError: () => void query.refetch(),
            });
          };

          return (
            <Card>
              <GrantBadge view={v} />
              <Text variant="muted">受け取る金額</Text>
              <Text variant="amount">{amount}</Text>
              <DescriptionList
                items={[
                  { term: "支援名", value: g.project_name },
                  { term: "支援した団体", value: g.donor_name },
                ]}
              />
              <DeadlineBox grant={g} view={v} now={now} />

              {v !== "claimable" && !accept.isPending && <Notice kind="info" title="この支援金はいま受け取れません" message={grantStatusText(v)} />}
              {err &&
                (err.status === 0 ? (
                  <Notice
                    kind="warning"
                    title="申し込みの結果を確認できませんでした"
                    message="通信が途切れた可能性があります。自動では再送しません。支援の一覧で状態(処理中・受取済み)を確認してください。"
                  />
                ) : (
                  <Notice kind="error" title="申し込みできませんでした" message={`${err.message}。最新の状態を確認しました。表示を確かめてください。`} />
                ))}

              {v === "claimable" && (
                <Button variant="donate" size="lg" block onClick={submit} disabled={accept.isPending}>
                  {accept.isPending ? "申し込み中…" : `${amount} を受け取る`}
                </Button>
              )}
              <Button variant="secondary" block disabled={accept.isPending} onClick={() => navigate(-1)}>
                戻る
              </Button>
            </Card>
          );
        }}
      </QueryBoundary>
    </Stack>
  );
}
