import { useState } from "react";
import { useNavigate, useSearchParams } from "react-router";
import { QueryBoundary } from "../../app/QueryBoundary";
import { localInputToRfc3339 } from "../../features/common/model";
import { useCreateProject, useDisasters } from "../../features/disasters/queries";
import { validateProjectForm, type ProjectForm, type ProjectFormErrors } from "../../features/disasters/schema";
import { useCurrentView } from "../../features/view/selection";
import { Button, Card, CheckboxGroup, DateTimeInput, Field, Notice, Stack, TextInput } from "../../ui";

/**
 * /admin/projects/new: プロジェクト作成(POST /projects)。
 * creator_id は選んだ画面(管理者)の ID を自動で入れる。成功したらプロジェクト一覧へ戻る(一覧は取り直す)。
 * ?disaster_id= があれば、その災害を選んだ状態で開く。
 */
export function ProjectNewPage() {
  const [params] = useSearchParams();
  const initialDisaster = params.get("disaster_id");
  const [form, setForm] = useState<ProjectForm>({
    name: "",
    disasterIds: initialDisaster ? [initialDisaster] : [],
    opensAt: "",
    closesAt: "",
  });
  const [errors, setErrors] = useState<ProjectFormErrors>({});
  const disasters = useDisasters();
  const create = useCreateProject();
  const view = useCurrentView();
  const navigate = useNavigate();

  const set = <K extends keyof ProjectForm>(key: K, value: ProjectForm[K]) => setForm((f) => ({ ...f, [key]: value }));

  const submit = () => {
    const found = validateProjectForm(form);
    setErrors(found);
    if (Object.keys(found).length > 0 || !view?.creatorId) return;
    create.mutate(
      {
        name: form.name.trim(),
        disaster_ids: form.disasterIds,
        creator_id: view.creatorId,
        opens_at: localInputToRfc3339(form.opensAt),
        closes_at: localInputToRfc3339(form.closesAt),
      },
      { onSuccess: () => navigate("/admin/projects", { state: { created: form.name.trim() } }) },
    );
  };

  return (
    <Card title="プロジェクト作成">
      <Stack>
        <Field label="プロジェクト名" error={errors.name}>
          <TextInput value={form.name} onChange={(v) => set("name", v)} name="name" placeholder="例: 荒川水系洪水・本支援" />
        </Field>
        <QueryBoundary query={disasters} isEmpty={(d) => d.length === 0} emptyMessage="選べる災害がありません">
          {(list) => (
            <CheckboxGroup
              legend="対象の災害"
              options={list.map((d) => ({ value: d.id, label: `${d.name}(${d.region})` }))}
              values={form.disasterIds}
              onChange={(v) => set("disasterIds", v)}
              error={errors.disasterIds}
            />
          )}
        </QueryBoundary>
        <Field label="受付開始(日本時間)" error={errors.opensAt}>
          <DateTimeInput value={form.opensAt} onChange={(v) => set("opensAt", v)} name="opens_at" />
        </Field>
        <Field label="受付終了(日本時間)" error={errors.closesAt}>
          <DateTimeInput value={form.closesAt} onChange={(v) => set("closesAt", v)} name="closes_at" />
        </Field>
        {create.isError && <Notice kind="error" message="エラーが発生しました。もう一度お試しください。" />}
        <Stack direction="row" gap="tight">
          <Button onClick={submit} disabled={create.isPending}>
            {create.isPending ? "作成中…" : "作成する"}
          </Button>
          <Button variant="secondary" onClick={() => navigate("/admin/projects")}>
            キャンセル
          </Button>
        </Stack>
      </Stack>
    </Card>
  );
}
