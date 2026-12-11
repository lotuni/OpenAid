import { useState } from "react";
import { useNavigate, useParams } from "react-router";
import { ApiError } from "../../api/ApiError";
import type { Project } from "../../api/types";
import { IS_DEMO } from "../../features/common/env";
import { formatDateTime, formatDuration, localInputToMs, localInputToRfc3339 } from "../../features/common/model";
import { useProject } from "../../features/disasters/useProject";
import { formatRlusd, SEX_OPTIONS } from "../../features/donations/model";
import { describeOverlap, findOverlaps, OVERLAP_RULE_NOTE } from "../../features/donations/overlap";
import { useCreateDonation } from "../../features/donations/queries";
import {
  hasErrors,
  initialDonationPeriod,
  newEditablePolicy,
  toCreateDonationRequest,
  validateDonationForm,
  type DonationFormErrors,
  type EditablePolicy,
  type PolicyErrors,
} from "../../features/donations/schema";
import { useCurrentView } from "../../features/view/selection";
import {
  Button,
  Card,
  DateTimeInput,
  DescriptionList,
  Field,
  focusById,
  focusFirstInvalid,
  Icon,
  Notice,
  PageHeader,
  StateMessage,
  Stack,
  Table,
  Text,
  TextInput,
} from "../../ui";
import { PolicyEditor } from "./PolicyEditor";

/**
 * /donor/projects/:projectId/donate: 寄付作成(POST /donations)。FRONTEND_SPEC §8。入力 → 確認 → 送信の 2 段階。
 * donor_id は選んだ画面の ID(ドナー: npo、管理者: municipal-pool)を自動で入れる。
 */
export function DonatePage() {
  const { projectId } = useParams();
  const navigate = useNavigate();
  const { isPending, error, project, disasterNames } = useProject(projectId);

  if (isPending) return <StateMessage kind="loading" message="プロジェクトを読み込み中…" />;
  if (error && !project) return <StateMessage kind="error" message="プロジェクトを取得できませんでした" detail={ApiError.from(error).message} />;
  if (!project)
    return (
      <Stack>
        <PageHeader demo={IS_DEMO} title="寄付の作成" />
        <StateMessage
          kind="empty"
          message="このプロジェクトは現在受付中ではないため、寄付を作成できません"
          detail="受付期間が終わったか、まだ始まっていない可能性があります。"
          action={{ label: "寄付募集一覧に戻る", onClick: () => navigate("/donor/projects") }}
        />
      </Stack>
    );
  // プロジェクトが変わったら別のフォームとして扱う(key)
  return <DonateFlow key={project.id} project={project} disasterNames={disasterNames} />;
}

type Step = "input" | "confirm";

function DonateFlow({ project, disasterNames }: { project: Project; disasterNames: string[] }) {
  const navigate = useNavigate();
  const view = useCurrentView();
  const create = useCreateDonation();
  // 初期値はデータ取得後に一度だけ作る(再取得で編集中の値を上書きしない)
  const [initial] = useState(() => initialDonationPeriod(project, Date.now()));
  const [budget, setBudget] = useState("");
  const [opensAt, setOpensAt] = useState(initial.opensAt);
  const [closesAt, setClosesAt] = useState(initial.closesAt);
  const [policies, setPolicies] = useState<EditablePolicy[]>(() => [newEditablePolicy()]);
  const [attempted, setAttempted] = useState(false);
  const [closedNotice, setClosedNotice] = useState(false);
  const [step, setStep] = useState<Step>("input");

  const form = { budget, opensAt, closesAt, policies };
  // 一度確認を試みたあとは、入力のたびに検証し直す(直したエラーを残さない)
  const errors: DonationFormErrors = attempted ? validateDonationForm(form, project) : { policyItems: [] };
  const policyErrors: Record<string, PolicyErrors> = {};
  policies.forEach((p, i) => (policyErrors[p.uid] = errors.policyItems[i] ?? {}));
  const overlaps = findOverlaps(policies);
  const duration = formatDuration(localInputToMs(closesAt) - localInputToMs(opensAt));

  const projectClosed = () => Date.now() >= Date.parse(project.closes_at);

  const toConfirm = () => {
    setAttempted(true);
    if (projectClosed()) return setClosedNotice(true);
    if (hasErrors(validateDonationForm(form, project))) return focusFirstInvalid();
    setStep("confirm");
    window.scrollTo({ top: 0 });
  };

  /** 確認画面から、入力画面の該当欄に戻る(値はそのまま) */
  const editAt = (id: string) => {
    setStep("input");
    focusById(id);
  };

  const submit = () => {
    if (!view?.donorId || create.isPending) return;
    // 最終送信の直前にも検証し直す。受付が終わっていれば POST しない
    if (projectClosed()) {
      setClosedNotice(true);
      return;
    }
    const found = validateDonationForm(form, project);
    if (hasErrors(found)) {
      setStep("input");
      focusFirstInvalid();
      return;
    }
    create.mutate(toCreateDonationRequest(form, project.id, view.donorId), {
      onSuccess: () => navigate("/donor/projects", { state: { donated: project.name } }),
    });
  };

  const projectBox = (
    <Card tone="muted">
      <DescriptionList
        items={[
          { term: "対象プロジェクト", value: <strong>{project.name}</strong> },
          { term: "対象災害", value: disasterNames.join("、") },
          { term: "プロジェクトの受付期間(JST)", value: `${formatDateTime(project.opens_at)} 〜 ${formatDateTime(project.closes_at)}` },
        ]}
      />
    </Card>
  );

  const closed = closedNotice && (
    <Notice
      kind="error"
      title="このプロジェクトの受付は終了しました"
      message="寄付は送信していません。寄付募集一覧から、受付中のプロジェクトを選んでください。"
      action={<Button variant="secondary" onClick={() => navigate("/donor/projects")}>寄付募集一覧に戻る</Button>}
    />
  );

  if (step === "confirm") {
    const sendError = create.isError ? ApiError.from(create.error) : null;
    return (
      <Stack>
        <PageHeader demo={IS_DEMO} eyebrow="手順 2 / 2" title="寄付内容の確認" description="以下の内容で寄付を作成します。よろしければ「この内容で寄付する」を押してください。" />
        {closed}
        <Card>
          <Stack>
            <Card tone="muted">
              <Stack>
                <Stack direction="row" justify="between">
                  <Text variant="muted">総予算</Text>
                  <Button variant="ghost" onClick={() => editAt("field-budget")} disabled={create.isPending}>
                    <Icon name="edit" size={16} /> 予算を編集
                  </Button>
                </Stack>
                <Text variant="amount">{formatRlusd(budget)}</Text>
                <Stack direction="row" justify="between">
                  <Text>
                    受付期間(JST): {formatDateTime(localInputToRfc3339(opensAt))} 〜 {formatDateTime(localInputToRfc3339(closesAt))}
                    {duration ? `(${duration})` : ""}
                  </Text>
                  <Button variant="ghost" onClick={() => editAt("field-period")} disabled={create.isPending}>
                    <Icon name="edit" size={16} /> 期間を編集
                  </Button>
                </Stack>
                <Text variant="muted">対象プロジェクト: {project.name}</Text>
              </Stack>
            </Card>

            <Text variant="heading">給付条件({policies.length}件・共通の予算を使います)</Text>
            <Table
              rowKey={(p) => p.uid}
              rows={policies}
              columns={[
                { header: "#", render: (p) => policies.indexOf(p) + 1 },
                { header: "被害レベル", render: (p) => `${p.damageFrom} 〜 ${p.damageTo}` },
                {
                  header: "年齢",
                  render: (p) =>
                    !p.ageFrom && !p.ageTo ? "指定なし" : p.ageFrom && p.ageTo ? `${p.ageFrom}〜${p.ageTo}歳` : p.ageFrom ? `${p.ageFrom}歳以上` : `${p.ageTo}歳以下`,
                },
                { header: "性別", render: (p) => SEX_OPTIONS.find((o) => o.value === p.sex)?.label ?? "指定なし" },
                { header: "給付額(1人あたり)", render: (p) => <strong>{formatRlusd(p.grantAmount)}</strong> },
                {
                  header: "",
                  render: (p) => (
                    <Button variant="ghost" onClick={() => editAt(p.uid)} disabled={create.isPending} aria-label={`条件${policies.indexOf(p) + 1}を編集`}>
                      <Icon name="edit" size={16} /> 編集
                    </Button>
                  ),
                },
              ]}
            />
            {overlaps.length > 0 && (
              <Notice
                kind="warning"
                title="条件が重なる可能性があります"
                message={
                  <>
                    {overlaps.map((o) => (
                      <span key={o.join("-")}>
                        {describeOverlap(o)}
                        <br />
                      </span>
                    ))}
                    {OVERLAP_RULE_NOTE}
                  </>
                }
              />
            )}

            {sendError &&
              (sendError.status === 0 ? (
                <Notice
                  kind="warning"
                  title="送信結果を確認できませんでした"
                  message="通信が途切れた可能性があります。自動では再送しません。プロジェクトの寄付一覧で作成されていないことを確認してから、もう一度送信してください。"
                />
              ) : (
                <Notice kind="error" title="寄付を作成できませんでした" message={`${sendError.message}。入力内容はそのまま残っています。もう一度お試しください。`} />
              ))}
            <Stack direction="row" justify="end" gap="tight">
              <Button variant="secondary" onClick={() => setStep("input")} disabled={create.isPending}>
                入力に戻る
              </Button>
              <Button variant="donate" onClick={submit} disabled={create.isPending}>
                {create.isPending ? "送信中…" : `この内容で寄付する(${formatRlusd(budget)})`}
              </Button>
            </Stack>
          </Stack>
        </Card>
      </Stack>
    );
  }

  return (
    <Stack>
      <PageHeader demo={IS_DEMO} eyebrow="手順 1 / 2" title="寄付の作成" description="プロジェクトに対して、給付条件(ポリシー)を設定して寄付します。" />
      {closed}
      <Card>
        <Stack>
          {projectBox}
          <Stack id="field-budget">
            <Field label="総予算" required error={errors.budget} hint="0 より大きい金額を、小数 2 桁まで入力します。">
              <TextInput name="budget" value={budget} inputMode="decimal" suffix="RLUSD" placeholder="100.00" onChange={setBudget} />
            </Field>
          </Stack>
          <Stack id="field-period">
            <Stack direction="row" alignTop>
              <Field label="受付開始(JST)" required error={errors.opensAt}>
                <DateTimeInput name="opens_at" value={opensAt} onChange={setOpensAt} />
              </Field>
              <Field label="受付終了(JST)" required error={errors.closesAt} hint="プロジェクトの受付期間内にしてください。">
                <DateTimeInput name="closes_at" value={closesAt} onChange={setClosesAt} />
              </Field>
            </Stack>
          </Stack>
          {duration ? (
            <Text variant="strong">寄付の受付期間: {duration}</Text>
          ) : (
            <Notice kind="warning" message="受付終了は受付開始より後にしてください。" />
          )}
          {!initial.opensAt && <Notice kind="warning" message="プロジェクトの残りの受付期間が短いため、期間の初期値を設定できませんでした。期間を入力してください。" />}

          <PolicyEditor policies={policies} errors={policyErrors} overlaps={overlaps} onChange={setPolicies} />
          {errors.policies && <Notice kind="error" message={errors.policies} />}

          <Stack direction="row" justify="end" gap="tight">
            <Button variant="secondary" onClick={() => navigate("/donor/projects")}>
              キャンセル
            </Button>
            <Button onClick={toConfirm}>確認画面へ</Button>
          </Stack>
        </Stack>
      </Card>
    </Stack>
  );
}
