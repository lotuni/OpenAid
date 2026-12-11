import type { Grant } from "../../api/types";
import { formatDateTime, remainingUntil } from "../../features/common/model";
import { formatRlusd } from "../../features/donations/model";
import type { GrantView } from "../../features/grants/model";
import { Card, StatusBadge, Text } from "../../ui";

/** 被支援者の画面で共通に使う、状態バッジと期限の表示 */

export function GrantBadge({ view }: { view: GrantView }) {
  if (view === "overdue") return <StatusBadge status="processing" label="状態確認中" />;
  return <StatusBadge status={view} />;
}

/** 受取期限(残り時間と日時)。期限を過ぎていれば、その旨を出す */
export function DeadlineBox({ grant, view, now }: { grant: Grant; view: GrantView; now: number }) {
  const remaining = remainingUntil(grant.claim_deadline_at, now);
  return (
    <Card tone={view === "claimable" && remaining && Date.parse(grant.claim_deadline_at) - now < 24 * 3600_000 ? "warning" : "muted"}>
      <Text variant="muted">受取期限</Text>
      {view === "claimable" && remaining ? <Text variant="strong">残り {remaining}</Text> : view === "overdue" ? <Text variant="strong">受付期限を過ぎました。状態を確認中です</Text> : null}
      <Text variant="muted">{formatDateTime(grant.claim_deadline_at)}(日本時間)</Text>
    </Card>
  );
}

/** 状態ごとの説明(操作が要るか) */
export function grantStatusText(view: GrantView): string {
  switch (view) {
    case "claimable":
      return "受け取れます。「受け取る」を押して申し込んでください。";
    case "overdue":
      return "受付期限を過ぎました。最新の状態を確認しています。受け取りはできません。";
    case "processing":
      return "受け取りの申し込みを受け付け、送金を処理しています。操作は不要です。終わると「受取済み」になります。";
    case "received":
      return "受け取りが完了しました。";
    case "expired":
      return "受け取りの期限が過ぎたため、受け取れません。";
  }
}

export function amountText(g: Grant): string {
  return formatRlusd(g.amount);
}
