import { useState } from "react";
import { useNavigate } from "react-router";
import type { Disaster } from "../../api/types";
import { IS_DEMO } from "../../features/common/env";
import { elapsedSince, formatDateTime } from "../../features/common/model";
import { useNow } from "../../features/common/useNow";
import { useOpenProjects } from "../../features/disasters/queries";
import {
  countLevel,
  countOpenProjectsByRegion,
  DISASTER_FILTERS,
  filterDisasters,
  openCountForDisaster,
  PREFECTURES,
  searchPrefectures,
  type DisasterFilter,
} from "../../features/disasters/regions";
import { ApiError } from "../../api/ApiError";
import {
  Button,
  Card,
  Chip,
  ChipList,
  Field,
  PageHeader,
  StateMessage,
  Stack,
  Table,
  Text,
  TextInput,
  TileMap,
  ToggleGroup,
  type Column,
} from "../../ui";

/**
 * /admin/disasters: 災害一覧。FRONTEND_SPEC §4。
 * - 地図(タイル地図)と都道府県名の検索は同じ selectedRegion を更新する。「すべての地域」で解除
 * - 地図の色は「受付中プロジェクト数」(地域内の災害のプロジェクト ID を重複なしで数える)。未取得・失敗は斜線で 0 件と区別
 * - 表示切替: すべて(既定)/ 受付中あり / 現在受付中なし。発生の新しい順
 * - 各行から「この災害でプロジェクトを作成」(disaster_id を引き継ぐ)。過去の災害でも作成できる
 */
export function DisastersPage() {
  const navigate = useNavigate();
  const now = useNow(60_000);
  const { disasters, disastersQuery, byDisaster, refetch } = useOpenProjects();
  const [region, setRegion] = useState("");
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<DisasterFilter>("all");

  const regionCounts = countOpenProjectsByRegion(disasters, byDisaster);
  const rows = filterDisasters(disasters, byDisaster, region, filter);
  const suggestions = searchPrefectures(query).filter((p) => p.name !== region);
  const unknownRegions = [...new Set(disasters.map((d) => d.region))].filter((r) => !PREFECTURES.some((p) => p.name === r));

  const select = (name: string) => {
    setRegion((cur) => (cur === name ? "" : name));
    setQuery("");
  };

  const openCountCell = (d: Disaster) => {
    const s = byDisaster[d.id]?.status;
    if (s === "error") return <Text variant="muted">取得できません</Text>;
    if (s !== "success") return <Text variant="muted">取得中…</Text>;
    return <strong>{openCountForDisaster(byDisaster, d.id)} 件</strong>;
  };

  const columns: Column<Disaster>[] = [
    { header: "災害名", render: (d) => <strong>{d.name}</strong> },
    { header: "地域", render: (d) => d.region },
    { header: "発生日時(JST)", render: (d) => formatDateTime(d.observed_at) },
    { header: "経過時間", render: (d) => elapsedSince(d.observed_at, now) ?? "確認できません" },
    { header: "受付中プロジェクト", render: openCountCell },
    {
      header: "",
      render: (d) => (
        <Button variant="secondary" onClick={() => navigate(`/admin/projects/new?disaster_id=${encodeURIComponent(d.id)}`)}>
          この災害でプロジェクトを作成
        </Button>
      ),
    },
  ];

  const hasFailure = Object.values(byDisaster).some((b) => b.status === "error");

  return (
    <Stack>
      <PageHeader demo={IS_DEMO} title="災害一覧" description="災害を選択して、支援プロジェクトを作成・管理します。" />

      <Card>
        <Stack direction="row" gap="loose">
          <Stack>
            <TileMap
              label="都道府県の地図(受付中プロジェクト数)"
              tiles={PREFECTURES.map((p) => {
                const c = regionCounts[p.name] ?? { status: "success" as const, count: 0 };
                const level = countLevel(c);
                const countText = c.status === "success" ? `${c.count}件` : c.status === "error" ? "取得失敗" : "取得中";
                return {
                  key: p.name,
                  short: p.short,
                  x: p.x,
                  y: p.y,
                  level,
                  selected: region === p.name,
                  badge: c.status === "success" && c.count > 0 ? String(c.count) : undefined,
                  ariaLabel: `${p.name} 受付中プロジェクト ${countText}`,
                };
              })}
              onSelect={select}
              legend={[
                { level: "3", label: "5件以上" },
                { level: "2", label: "2〜4件" },
                { level: "1", label: "1件" },
                { level: "0", label: "0件" },
                { level: "unknown", label: "不明(取得中・失敗)" },
              ]}
            />
            <Text variant="muted">簡易地図(1 マス = 1 都道府県)。色は受付中プロジェクトの数で、被害の大きさや支援の不足量ではありません。</Text>
          </Stack>

          <Stack>
            <Field label="地域名で検索" hint="都道府県名の一部で探せます(例: 東京)。">
              <TextInput type="search" value={query} onChange={setQuery} placeholder="都道府県名" />
            </Field>
            {suggestions.length > 0 && (
              <ChipList>
                {suggestions.slice(0, 8).map((p) => (
                  <Button key={p.name} variant="ghost" onClick={() => select(p.name)}>
                    {p.name}
                  </Button>
                ))}
              </ChipList>
            )}
            <Stack gap="tight">
              <Text variant="strong">選択中の地域</Text>
              <ChipList>
                {region ? <Chip label={region} onRemove={() => setRegion("")} removeLabel="地域の選択を解除" /> : <Text variant="muted">すべての地域</Text>}
              </ChipList>
            </Stack>
            <Stack gap="tight">
              <Text variant="strong">災害の表示</Text>
              <ToggleGroup label="災害の表示" value={filter} options={DISASTER_FILTERS} onChange={setFilter} />
            </Stack>
          </Stack>
        </Stack>
      </Card>

      <Card title={region ? `${region}の災害` : "すべての地域の災害"}>
        {hasFailure && (
          <StateMessage kind="error" message="一部の災害で、受付中プロジェクトの数を取得できませんでした" action={{ label: "再読み込み", onClick: refetch }} />
        )}
        {disastersQuery.isPending ? (
          <StateMessage kind="loading" message="災害の一覧を読み込み中…" />
        ) : disastersQuery.isError ? (
          <StateMessage kind="error" message="災害の一覧を取得できませんでした" detail={ApiError.from(disastersQuery.error).message} action={{ label: "再読み込み", onClick: refetch }} />
        ) : rows.length === 0 ? (
          <StateMessage kind="empty" message="条件に合う災害はありません" detail={region ? "地域の選択を解除すると、すべての災害を表示します。" : undefined} />
        ) : (
          <Table columns={columns} rows={rows} rowKey={(d) => d.id} />
        )}
        {unknownRegions.length > 0 && <Text variant="muted">地図にない地域({unknownRegions.join("、")})の災害も、一覧には表示しています。</Text>}
      </Card>
    </Stack>
  );
}
