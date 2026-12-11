import { useState } from "react";
import { useLocation, useNavigate } from "react-router";
import type { Project } from "../../api/types";
import { IS_DEMO } from "../../features/common/env";
import { formatDateTime } from "../../features/common/model";
import { useNow } from "../../features/common/useNow";
import { useOpenProjects } from "../../features/disasters/queries";
import { ApiError } from "../../api/ApiError";
import { Button, Card, Icon, Notice, PageHeader, StateMessage, Stack, Table, TextInput, type Column } from "../../ui";
import type { CreatedProjectState } from "./ProjectNewPage";

/**
 * /admin/projects: 受付中のプロジェクト一覧。FRONTEND_SPEC §5。
 * - 現行 API で取れるのは受付中だけ(受付前・終了のタブは全件 API が合意されるまで作らない)
 * - 作成後は、送信した値(名前・災害・期間)だけを出す。開始が未来なら「まだ一覧に出ない」と明示する
 */
export function ProjectsPage() {
  const { isPending, error, projects, disasters, refetch } = useOpenProjects();
  const navigate = useNavigate();
  const created = (useLocation().state as { created?: CreatedProjectState } | null)?.created;
  const now = useNow(60_000, projects.map((p) => Date.parse(p.closes_at)));
  const [q, setQ] = useState("");
  const disasterName = (id: string) => disasters.find((d) => d.id === id)?.name ?? id;
  // 期間が過ぎたものは表示から外す(次の再取得で一覧も最新になる)
  const visible = projects
    .filter((p) => Date.parse(p.closes_at) > now)
    .filter((p) => !q.trim() || p.name.includes(q.trim()) || p.disaster_ids.some((id) => disasterName(id).includes(q.trim())));

  const columns: Column<Project>[] = [
    { header: "プロジェクト名", render: (p) => <strong>{p.name}</strong> },
    { header: "対象災害", render: (p) => p.disaster_ids.map(disasterName).join("、") },
    { header: "受付期間(JST)", render: (p) => `${formatDateTime(p.opens_at)} 〜 ${formatDateTime(p.closes_at)}` },
    { header: "状態", render: () => "受付中" },
    {
      header: "寄付",
      render: (p) => (
        <Button variant="ghost" onClick={() => navigate(`/donor/projects/${encodeURIComponent(p.id)}/donations`)}>
          寄付一覧 <Icon name="arrow" size={16} />
        </Button>
      ),
    },
  ];

  return (
    <Stack>
      {created && <CreatedNotice created={created} />}
      <PageHeader
        demo={IS_DEMO}
        title="プロジェクト一覧(受付中)"
        description="現在受付中のプロジェクトを確認できます。受付開始前・終了後のプロジェクトは表示されません。"
        actions={<Button onClick={() => navigate("/admin/projects/new")}>＋ プロジェクトを作成</Button>}
      />
      <Card>
        <TextInput type="search" value={q} onChange={setQ} placeholder="プロジェクト名・災害名で検索" ariaLabel="プロジェクトを検索" />
        {isPending ? (
          <StateMessage kind="loading" message="読み込み中…" />
        ) : error ? (
          <StateMessage kind="error" message="プロジェクトを取得できませんでした" detail={ApiError.from(error).message} action={{ label: "再読み込み", onClick: refetch }} />
        ) : visible.length === 0 ? (
          <StateMessage
            kind="empty"
            message={q ? "条件に合うプロジェクトはありません" : "受付中のプロジェクトはありません"}
            detail={q ? undefined : "「＋ プロジェクトを作成」から新しく作成できます。"}
          />
        ) : (
          <Table columns={columns} rows={visible} rowKey={(p) => p.id} />
        )}
      </Card>
    </Stack>
  );
}

function CreatedNotice({ created }: { created: CreatedProjectState }) {
  const [now] = useState(() => Date.now());
  const future = Date.parse(created.opensAt) > now;
  return (
    <Notice
      kind="success"
      title={`プロジェクト「${created.name}」を作成しました`}
      message={
        <>
          対象災害: {created.disasterNames.join("、")} / 受付期間: {formatDateTime(created.opensAt)} 〜 {formatDateTime(created.closesAt)}
          {future && (
            <>
              <br />
              受付開始は {formatDateTime(created.opensAt)} です。受付中の一覧にはまだ表示されません。
            </>
          )}
        </>
      }
    />
  );
}
