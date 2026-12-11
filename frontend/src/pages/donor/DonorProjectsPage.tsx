import { useState } from "react";
import { useLocation, useNavigate } from "react-router";
import { ApiError } from "../../api/ApiError";
import type { Project } from "../../api/types";
import { IS_DEMO } from "../../features/common/env";
import { formatDateTime, remainingUntil } from "../../features/common/model";
import { useNow } from "../../features/common/useNow";
import { useOpenProjects } from "../../features/disasters/queries";
import { Button, Card, Grid, Notice, PageHeader, StateMessage, Stack, Text, TextInput, ToggleGroup } from "../../ui";

type Sort = "deadline" | "newest";

/**
 * /donor/projects: 寄付募集一覧(受付中のプロジェクト)。FRONTEND_SPEC §7。
 * - カードで、名称・対象災害・地域(取得済みの災害から導出)・受付期限と、主操作(寄付する / 寄付一覧)を目立たせる
 * - 集めた金額・人数・目標・進捗は、データがないので出さない
 * - 自治体(管理者)も同じ画面を使える
 */
export function DonorProjectsPage() {
  const { isPending, error, projects, disasters, refetch } = useOpenProjects();
  const navigate = useNavigate();
  const created = (useLocation().state as { donated?: string } | null)?.donated;
  const now = useNow(30_000, projects.map((p) => Date.parse(p.closes_at)));
  const [q, setQ] = useState("");
  const [sort, setSort] = useState<Sort>("deadline");

  const disastersOf = (p: Project) => p.disaster_ids.map((id) => disasters.find((d) => d.id === id));
  const base = (p: Project) => `/donor/projects/${encodeURIComponent(p.id)}`;
  const query = q.trim();
  const visible = projects
    .filter((p) => Date.parse(p.closes_at) > now)
    .filter((p) => {
      if (!query) return true;
      const ds = disastersOf(p);
      return p.name.includes(query) || ds.some((d) => d && (d.name.includes(query) || d.region.includes(query)));
    })
    .sort((a, b) => (sort === "deadline" ? Date.parse(a.closes_at) - Date.parse(b.closes_at) : Date.parse(b.opens_at) - Date.parse(a.opens_at)));

  return (
    <Stack>
      {created && (
        <Notice
          kind="success"
          title={`「${created}」への寄付を作成しました`}
          message="寄付の申し込みを受け付けました。給付の割り当てや送金の状況は、寄付の詳細で確認できます。"
        />
      )}
      <PageHeader demo={IS_DEMO} title="寄付募集一覧" description="受付中の支援プロジェクトに寄付できます。" />
      <Stack direction="row" justify="between">
        <TextInput type="search" value={q} onChange={setQ} placeholder="プロジェクト名・災害名・地域で検索" ariaLabel="寄付募集を検索" />
        <ToggleGroup
          label="並び順"
          value={sort}
          onChange={setSort}
          options={[
            { value: "deadline", label: "締切が近い順" },
            { value: "newest", label: "新しい順" },
          ]}
        />
      </Stack>

      {isPending ? (
        <StateMessage kind="loading" message="寄付募集を読み込み中…" />
      ) : error ? (
        <StateMessage kind="error" message="寄付募集を取得できませんでした" detail={ApiError.from(error).message} action={{ label: "再読み込み", onClick: refetch }} />
      ) : visible.length === 0 ? (
        <StateMessage kind="empty" message={query ? "条件に合う寄付募集はありません" : "受付中の寄付募集はありません"} />
      ) : (
        <Grid min={360}>
          {visible.map((p) => {
            const ds = disastersOf(p);
            const regions = [...new Set(ds.flatMap((d) => (d ? [d.region] : [])))];
            const remaining = remainingUntil(p.closes_at, now);
            return (
              <Card key={p.id} title={p.name} actions={regions.length > 0 ? <Text variant="muted">{regions.join("・")}</Text> : undefined}>
                <Text variant="strong">● 支援受付中</Text>
                <Text variant="muted">対象災害: {ds.map((d, i) => d?.name ?? p.disaster_ids[i]).join("、")}</Text>
                <Card tone="muted">
                  <Text variant="muted">受付期限</Text>
                  <Text variant="strong">
                    {remaining ? `残り ${remaining}` : "まもなく終了"}({formatDateTime(p.closes_at)} JST)
                  </Text>
                </Card>
                <Stack direction="row" gap="tight">
                  <Button variant="secondary" onClick={() => navigate(`${base(p)}/donations`)}>
                    支援状況を見る
                  </Button>
                  <Button variant="donate" onClick={() => navigate(`${base(p)}/donate`)}>
                    寄付する
                  </Button>
                </Stack>
              </Card>
            );
          })}
        </Grid>
      )}
    </Stack>
  );
}
