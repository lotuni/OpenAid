import { useState } from "react";
import { useNavigate, useSearchParams } from "react-router";
import { QueryBoundary } from "../../app/QueryBoundary";
import { IS_DEMO } from "../../features/common/env";
import { addHoursToLocalInput, ceilToLocalInput, formatDuration, localInputToMs, localInputToRfc3339 } from "../../features/common/model";
import { matchesDisaster, PERIOD_PRESETS, presetHours, suggestProjectName, type PeriodPreset } from "../../features/disasters/model";
import { useCreateProject, useDisasters } from "../../features/disasters/queries";
import { validateProjectForm, type ProjectFormErrors } from "../../features/disasters/schema";
import { useCurrentView } from "../../features/view/selection";
import {
  Button,
  Card,
  Chip,
  ChipList,
  DateTimeInput,
  Field,
  focusFirstInvalid,
  Notice,
  PageHeader,
  Stack,
  Text,
  TextInput,
  ToggleGroup,
} from "../../ui";

/** 作成後にプロジェクト一覧へ渡す、送信した値(成功を確認できた事実だけを出す) */
export type CreatedProjectState = { name: string; disasterNames: string[]; opensAt: string; closesAt: string };

/**
 * /admin/projects/new: プロジェクト作成(POST /projects)。FRONTEND_SPEC §6。
 * - ?disaster_id= の災害を選んだ状態で開く。災害はチップで表示し、検索して追加できる(複数可、重複不可)
 * - 名前は、利用者が触るまで選んだ災害からの候補を入れる。入力した名前は上書きしない
 * - 開始は今(分単位で切り上げ)、終了は開始 + 24時間。プリセット中は開始に追従、終了を手で変えたら「日時指定」
 * - creator_id は選んだ画面の ID。送信の形は従来どおり
 */
export function ProjectNewPage() {
  const [params] = useSearchParams();
  const initialDisaster = params.get("disaster_id");
  const disasters = useDisasters();
  const create = useCreateProject();
  const view = useCurrentView();
  const navigate = useNavigate();

  const [disasterIds, setDisasterIds] = useState<string[]>(initialDisaster ? [initialDisaster] : []);
  const [name, setName] = useState("");
  const [nameEdited, setNameEdited] = useState(false);
  const [opensAt, setOpensAt] = useState(() => ceilToLocalInput(Date.now()));
  const [preset, setPreset] = useState<PeriodPreset>("24h");
  const [customClosesAt, setCustomClosesAt] = useState("");
  const [search, setSearch] = useState("");
  const [adding, setAdding] = useState(false);
  const [errors, setErrors] = useState<ProjectFormErrors>({});

  const list = disasters.data ?? [];
  const selected = disasterIds.map((id) => ({ id, disaster: list.find((d) => d.id === id) }));
  const unknownIds = disasters.isSuccess ? selected.filter((s) => !s.disaster).map((s) => s.id) : [];
  const suggestion = suggestProjectName(selected.flatMap((s) => (s.disaster ? [s.disaster] : [])));
  const nameValue = nameEdited ? name : suggestion;
  const hours = presetHours(preset);
  const closesAt = hours !== undefined ? addHoursToLocalInput(opensAt, hours) : customClosesAt;
  const duration = formatDuration(localInputToMs(closesAt) - localInputToMs(opensAt));

  const clearError = (key: keyof ProjectFormErrors) => setErrors((e) => (e[key] ? { ...e, [key]: undefined } : e));

  const submit = () => {
    const found = validateProjectForm({ name: nameValue, disasterIds, opensAt, closesAt });
    if (!disasters.isSuccess) found.disasterIds = "災害の一覧を取得できていないため、作成できません";
    else if (unknownIds.length > 0) found.disasterIds = "見つからない災害が含まれています。外してから作成してください";
    setErrors(found);
    if (Object.values(found).some(Boolean)) {
      focusFirstInvalid();
      return;
    }
    if (!view?.creatorId || create.isPending) return;
    const body = {
      name: nameValue.trim(),
      disaster_ids: disasterIds,
      creator_id: view.creatorId,
      opens_at: localInputToRfc3339(opensAt),
      closes_at: localInputToRfc3339(closesAt),
    };
    create.mutate(body, {
      onSuccess: () => {
        const state: CreatedProjectState = {
          name: body.name,
          disasterNames: selected.map((s) => s.disaster?.name ?? s.id),
          opensAt: body.opens_at,
          closesAt: body.closes_at,
        };
        navigate("/admin/projects", { state: { created: state } });
      },
    });
  };

  const candidates = list.filter((d) => !disasterIds.includes(d.id) && matchesDisaster(d, search));

  return (
    <Stack>
      <PageHeader demo={IS_DEMO} title="プロジェクトを作成" description="災害を選んで、寄付を受け付ける支援プロジェクトを作成します。" />
      <Card>
        <Stack>
          <Field label="対象の災害" required error={errors.disasterIds} hint="複数選べます。">
            <QueryBoundary query={disasters} loadingMessage="災害の一覧を読み込み中…">
              {() => (
                <Stack gap="tight">
                  <ChipList>
                    {selected.map((s) => (
                      <Chip
                        key={s.id}
                        label={s.disaster ? s.disaster.name : `見つからない災害(${s.id})`}
                        onRemove={() => {
                          setDisasterIds((ids) => ids.filter((x) => x !== s.id));
                          clearError("disasterIds");
                        }}
                      />
                    ))}
                    <Button variant="secondary" onClick={() => setAdding((v) => !v)} aria-expanded={adding}>
                      {adding ? "閉じる" : "＋ 災害を追加"}
                    </Button>
                  </ChipList>
                  {adding && (
                    <Card tone="muted">
                      <TextInput type="search" value={search} onChange={setSearch} placeholder="災害名・地域で検索" ariaLabel="災害を検索" />
                      {candidates.length === 0 ? (
                        <Text variant="muted">追加できる災害はありません</Text>
                      ) : (
                        <ChipList>
                          {candidates.map((d) => (
                            <Button
                              key={d.id}
                              variant="ghost"
                              onClick={() => {
                                setDisasterIds((ids) => (ids.includes(d.id) ? ids : [...ids, d.id]));
                                clearError("disasterIds");
                              }}
                            >
                              ＋ {d.name}({d.region})
                            </Button>
                          ))}
                        </ChipList>
                      )}
                    </Card>
                  )}
                </Stack>
              )}
            </QueryBoundary>
          </Field>

          <Field label="プロジェクト名" required error={errors.name} hint={!nameEdited && suggestion ? "選んだ災害からの候補です。自由に変更できます。" : undefined}>
            <TextInput
              name="name"
              value={nameValue}
              placeholder="例: 荒川水系洪水・支援"
              onChange={(v) => {
                setNameEdited(true);
                setName(v);
                clearError("name");
              }}
            />
          </Field>

          <Field label="受付期間(日本時間)" required>
            <ToggleGroup
              label="受付期間の長さ"
              value={preset}
              options={PERIOD_PRESETS.map((p) => ({ value: p.value, label: p.label }))}
              onChange={(p) => {
                if (p === "custom") setCustomClosesAt(closesAt);
                setPreset(p);
                clearError("closesAt");
              }}
            />
          </Field>
          <Stack direction="row" alignTop>
            <Field label="受付開始" error={errors.opensAt}>
              <Stack direction="row" gap="tight">
                <DateTimeInput
                  name="opens_at"
                  value={opensAt}
                  onChange={(v) => {
                    setOpensAt(v);
                    clearError("opensAt");
                  }}
                />
                <Button variant="ghost" onClick={() => setOpensAt(ceilToLocalInput(Date.now()))}>
                  現在時刻
                </Button>
              </Stack>
            </Field>
            <Field label="受付終了" error={errors.closesAt}>
              <DateTimeInput
                name="closes_at"
                value={closesAt}
                onChange={(v) => {
                  setPreset("custom");
                  setCustomClosesAt(v);
                  clearError("closesAt");
                }}
              />
            </Field>
          </Stack>
          {duration ? (
            <Text variant="strong">受付期間: {duration}</Text>
          ) : (
            <Notice kind="warning" message="受付終了は受付開始より後にしてください。" />
          )}

          {create.isError && <Notice kind="error" title="作成できませんでした" message="入力内容はそのまま残っています。時間をおいてもう一度お試しください。" />}
          <Stack direction="row" justify="end" gap="tight">
            <Button variant="secondary" onClick={() => navigate("/admin/projects")} disabled={create.isPending}>
              キャンセル
            </Button>
            <Button onClick={submit} disabled={create.isPending}>
              {create.isPending ? "作成中…" : "プロジェクトを作成"}
            </Button>
          </Stack>
        </Stack>
      </Card>
    </Stack>
  );
}
