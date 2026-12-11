import { z } from "zod";
import { isLocalDateTime } from "../common/model";

/**
 * プロジェクト作成フォームの入力チェック。DESIGN.md に決まりはないので最低限だけ確認する。
 * 日時は日時入力の値("YYYY-MM-DDTHH:mm"、日本時間)。
 */
export const projectFormSchema = z
  .object({
    name: z.string().trim().min(1, "プロジェクト名を入力してください"),
    disasterIds: z.array(z.string()).min(1, "災害を 1 つ以上選んでください"),
    opensAt: z.string().refine(isLocalDateTime, "開始日時を入力してください"),
    closesAt: z.string().refine(isLocalDateTime, "終了日時を入力してください"),
  })
  .refine((v) => !isLocalDateTime(v.opensAt) || !isLocalDateTime(v.closesAt) || v.closesAt > v.opensAt, {
    path: ["closesAt"],
    message: "終了日時は開始日時より後にしてください",
  });

export type ProjectForm = z.input<typeof projectFormSchema>;
export type ProjectFormErrors = Partial<Record<keyof ProjectForm, string>>;

/** 入力チェック。エラーがあれば項目ごとのメッセージを返す */
export function validateProjectForm(form: ProjectForm): ProjectFormErrors {
  const r = projectFormSchema.safeParse(form);
  if (r.success) return {};
  const errors: ProjectFormErrors = {};
  for (const issue of r.error.issues) {
    const key = issue.path[0] as keyof ProjectForm;
    errors[key] ??= issue.message;
  }
  return errors;
}
