import { useState } from "react";
import { useNavigate, useParams } from "react-router";
import { ApiError } from "../../api/ApiError";
import { formatDateTime, localInputToRfc3339 } from "../../features/common/model";
import { useProject } from "../../features/disasters/useProject";
import { describeDonation, describePolicy, emptyPolicy } from "../../features/donations/model";
import { useCreateDonation } from "../../features/donations/queries";
import {
  hasErrors,
  toCreateDonationRequest,
  validateDonationForm,
  type DonationFormErrors,
  type DonationFormValue,
} from "../../features/donations/schema";
import { useCurrentView } from "../../features/view/selection";
import { Button, Card, DateTimeInput, Field, Notice, StateMessage, Stack, Text, TextInput } from "../../ui";
import { PolicyEditor } from "./PolicyEditor";

/**
 * /donor/projects/:projectId/donate: 寄付作成(POST /donations)。入力 → 確認 → 送信の 2 段階。
 * donor_id は選んだ画面の ID(ドナー: npo、管理者: municipal-pool)を自動で入れる。
 * 成功したら寄付募集一覧に戻り、「作成しました」を出す。
 */
export function DonatePage() {
  const { projectId } = useParams();
  const navigate = useNavigate();
  const view = useCurrentView();
  const { isPending, error, project, disasterNames } = useProject(projectId);
  const create = useCreateDonation();
  const [form, setForm] = useState<DonationFormValue>({ budget: "", opensAt: "", closesAt: "", policies: [emptyPolicy()] });
  const [errors, setErrors] = useState<DonationFormErrors>({ policyItems: [] });
  const [step, setStep] = useState<"input" | "confirm">("input");

  if (isPending) return <StateMessage kind="loading" message="読み込み中…" />;
  if (error) return <StateMessage kind="error" message={ApiError.from(error).message} />;
  if (!project) return <StateMessage kind="empty" message="受付中のプロジェクトが見つかりません" />;

  const set = <K extends keyof DonationFormValue>(key: K, value: DonationFormValue[K]) => setForm((f) => ({ ...f, [key]: value }));

  const toConfirm = () => {
    const found = validateDonationForm(form, project);
    setErrors(found);
    if (!hasErrors(found)) setStep("confirm");
  };

  const submit = () => {
    if (!view?.donorId) return;
    create.mutate(toCreateDonationRequest(form, project.id, view.donorId), {
      onSuccess: () => navigate("/donor/projects", { state: { donated: project.name } }),
    });
  };

  const header = (
    <Stack gap="tight">
      <Text variant="strong">{project.name}</Text>
      <Text variant="muted">
        対象の災害: {disasterNames.join("、")} / プロジェクトの受付期間: {formatDateTime(project.opens_at)}〜{formatDateTime(project.closes_at)}
      </Text>
    </Stack>
  );

  if (step === "confirm") {
    return (
      <Card title="寄付の内容を確認">
        <Stack>
          {header}
          <Text>{describeDonation({ budget: form.budget, opensAt: localInputToRfc3339(form.opensAt), closesAt: localInputToRfc3339(form.closesAt) })}</Text>
          {form.policies.map((p, i) => (
            <Text key={i}>
              条件 {i + 1}: {describePolicy(p)}
            </Text>
          ))}
          {create.isError && <Notice kind="error" message="エラーが発生しました。もう一度お試しください。" />}
          <Stack direction="row" gap="tight">
            <Button onClick={submit} disabled={create.isPending}>
              {create.isPending ? "送信中…" : "この内容で寄付する"}
            </Button>
            <Button variant="secondary" onClick={() => setStep("input")} disabled={create.isPending}>
              入力に戻る
            </Button>
          </Stack>
        </Stack>
      </Card>
    );
  }

  return (
    <Card title="寄付を作成">
      <Stack>
        {header}
        <Field label="予算(RLUSD)" error={errors.budget}>
          <TextInput value={form.budget} onChange={(v) => set("budget", v)} placeholder="例: 100.00" name="budget" />
        </Field>
        <Field label="受付開始(日本時間)" error={errors.opensAt}>
          <DateTimeInput value={form.opensAt} onChange={(v) => set("opensAt", v)} name="opens_at" />
        </Field>
        <Field label="受付終了(日本時間)" hint="プロジェクトの受付期間内にしてください" error={errors.closesAt}>
          <DateTimeInput value={form.closesAt} onChange={(v) => set("closesAt", v)} name="closes_at" />
        </Field>
        <PolicyEditor policies={form.policies} errors={errors.policyItems} onChange={(v) => set("policies", v)} />
        {errors.policies && <Notice kind="error" message={errors.policies} />}
        <Stack direction="row" gap="tight">
          <Button onClick={toConfirm}>確認へ進む</Button>
          <Button variant="secondary" onClick={() => navigate("/donor/projects")}>
            キャンセル
          </Button>
        </Stack>
      </Stack>
    </Card>
  );
}
