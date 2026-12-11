import { z } from "zod";
import type { CreateDonationRequest, Policy, Project } from "../../api/types";
import { DAMAGE_LEVEL_MAX, DAMAGE_LEVEL_MIN } from "../../api/types";
import { ceilToLocalInput, floorToLocalInput, isLocalDateTime, localInputToMs, localInputToRfc3339 } from "../common/model";
import { emptyPolicy, isValidRlusd, type PolicyFormValue } from "./model";

/** 寄付作成フォームの値(入力途中。日時は日時入力の値 "YYYY-MM-DDTHH:mm"、日本時間) */
export type DonationFormValue = {
  budget: string;
  opensAt: string;
  closesAt: string;
  policies: PolicyFormValue[];
};

export type PolicyErrors = Partial<Record<keyof PolicyFormValue, string>>;
export type DonationFormErrors = {
  budget?: string;
  opensAt?: string;
  closesAt?: string;
  policies?: string;
  policyItems: PolicyErrors[];
};

const money = z.string().refine(isValidRlusd, "0 より大きい金額を、小数 2 桁までで入力してください");
const damage = z.coerce
  .number({ message: "数値を入力してください" })
  .int("整数で入力してください")
  .min(DAMAGE_LEVEL_MIN, `${DAMAGE_LEVEL_MIN}〜${DAMAGE_LEVEL_MAX} で入力してください`)
  .max(DAMAGE_LEVEL_MAX, `${DAMAGE_LEVEL_MIN}〜${DAMAGE_LEVEL_MAX} で入力してください`);
/** 年齢は空なら条件なし */
const age = z.union([z.literal(""), z.coerce.number().int("整数で入力してください").min(0, "0 以上で入力してください")]);

function firstError(schema: z.ZodType, value: unknown): string | undefined {
  const r = schema.safeParse(value);
  return r.success ? undefined : r.error.issues[0]?.message;
}

function validatePolicy(p: PolicyFormValue): PolicyErrors {
  const e: PolicyErrors = {};
  e.grantAmount = firstError(money, p.grantAmount);
  e.damageFrom = p.damageFrom === "" ? "入力してください" : firstError(damage, p.damageFrom);
  e.damageTo = p.damageTo === "" ? "入力してください" : firstError(damage, p.damageTo);
  if (!e.damageFrom && !e.damageTo && Number(p.damageFrom) > Number(p.damageTo)) e.damageTo = "下限以上にしてください";
  e.ageFrom = firstError(age, p.ageFrom);
  e.ageTo = firstError(age, p.ageTo);
  if (!e.ageFrom && !e.ageTo && p.ageFrom && p.ageTo && Number(p.ageFrom) > Number(p.ageTo)) e.ageTo = "下限以上にしてください";
  for (const k of Object.keys(e) as (keyof PolicyErrors)[]) if (!e[k]) delete e[k];
  return e;
}

/**
 * 入力チェック。期間はプロジェクトの受付期間内であること(決定事項)。
 * DESIGN.md に決まりはないので、ほかは最低限だけ確認する。
 */
export function validateDonationForm(v: DonationFormValue, project: Pick<Project, "opens_at" | "closes_at">): DonationFormErrors {
  const errors: DonationFormErrors = { policyItems: v.policies.map(validatePolicy) };
  errors.budget = firstError(money, v.budget);
  if (!isLocalDateTime(v.opensAt)) errors.opensAt = "受付開始を入力してください";
  if (!isLocalDateTime(v.closesAt)) errors.closesAt = "受付終了を入力してください";
  if (!errors.opensAt && !errors.closesAt) {
    const opens = Date.parse(localInputToRfc3339(v.opensAt));
    const closes = Date.parse(localInputToRfc3339(v.closesAt));
    if (closes <= opens) errors.closesAt = "受付終了は受付開始より後にしてください";
    else if (opens < Date.parse(project.opens_at) || closes > Date.parse(project.closes_at))
      errors.closesAt = "受付期間はプロジェクトの受付期間内にしてください";
  }
  if (v.policies.length === 0) errors.policies = "給付条件を 1 つ以上追加してください";
  return errors;
}

export function hasErrors(e: DonationFormErrors): boolean {
  return !!(e.budget || e.opensAt || e.closesAt || e.policies || e.policyItems.some((p) => Object.keys(p).length > 0));
}

function toPolicy(p: PolicyFormValue): Policy {
  const policy: Policy = {
    grant_amount: p.grantAmount,
    damage_level_from: Number(p.damageFrom),
    damage_level_to: Number(p.damageTo),
    sex: p.sex,
  };
  // 年齢は空なら送らない(省略 = 条件なし)
  if (p.ageFrom !== "") policy.age_from = Number(p.ageFrom);
  if (p.ageTo !== "") policy.age_to = Number(p.ageTo);
  return policy;
}

/** フォームの値 → POST /donations の本文。donor_id は選んだ画面の ID を渡す */
export function toCreateDonationRequest(v: DonationFormValue, projectId: string, donorId: string): CreateDonationRequest {
  return {
    project_id: projectId,
    donor_id: donorId,
    budget: v.budget,
    policies: v.policies.map(toPolicy),
    opens_at: localInputToRfc3339(v.opensAt),
    closes_at: localInputToRfc3339(v.closesAt),
  };
}

// ---- 画面での編集用(UI 用の一時 ID。API には送らない) ----

/** 編集中の条件。uid は削除・複製しても入力やエラーが隣に移らないための一時 ID。ageMode は「年齢を指定するか」 */
export type EditablePolicy = PolicyFormValue & { uid: string; ageMode: "none" | "range" };

let seq = 0;
export function newPolicyUid(): string {
  seq += 1;
  return `policy-${seq}`;
}

export function newEditablePolicy(): EditablePolicy {
  return { ...emptyPolicy(), uid: newPolicyUid(), ageMode: "none" };
}

/** 複製(値を独立してコピーし、新しい uid を付ける) */
export function duplicatePolicy(p: EditablePolicy): EditablePolicy {
  return { ...p, uid: newPolicyUid() };
}

/** 初期値から変わっているか(削除前の確認・元に戻すの判断用) */
export function isPolicyTouched(p: PolicyFormValue): boolean {
  const e = emptyPolicy();
  return (Object.keys(e) as (keyof PolicyFormValue)[]).some((k) => p[k] !== e[k]);
}

/**
 * 受付期間の初期値(FRONTEND_SPEC §8.1)。開始 = max(今, プロジェクト開始) を分で切り上げ、終了 = プロジェクト終了を分で切り下げ。
 * 有効な期間(終了 > 開始)にならなければ空にする。
 */
export function initialDonationPeriod(project: Pick<Project, "opens_at" | "closes_at">, now: number): { opensAt: string; closesAt: string } {
  const opensAt = ceilToLocalInput(Math.max(now, Date.parse(project.opens_at)));
  const closesAt = floorToLocalInput(Date.parse(project.closes_at));
  return localInputToMs(closesAt) > localInputToMs(opensAt) ? { opensAt, closesAt } : { opensAt: "", closesAt: "" };
}
