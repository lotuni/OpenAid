import type { Sex } from "../../api/types";
import { formatDateTime } from "../common/model";

/** 表示・変換用の純関数(寄付)。金額は文字列のまま扱い、Number で演算しない */

/** RLUSD の金額として正しい形か: 0 より大きく、小数は 2 桁まで */
export function isValidRlusd(value: string): boolean {
  return /^[0-9]+(\.[0-9]{1,2})?$/.test(value) && /[1-9]/.test(value);
}

/** "25" → "25.00 RLUSD"(表示用。小数 2 桁にそろえ、3 桁区切りを入れる) */
export function formatRlusd(value: string): string {
  const [i, f = ""] = value.split(".");
  return `${i.replace(/\B(?=(\d{3})+(?!\d))/g, ",")}.${(f + "00").slice(0, 2)} RLUSD`;
}

export const SEX_OPTIONS: { value: Sex; label: string }[] = [
  { value: "", label: "指定なし" },
  { value: "female", label: "女性" },
  { value: "male", label: "男性" },
];

/** 入力途中の値(すべて文字列。空文字 = 未入力) */
export type PolicyFormValue = {
  grantAmount: string;
  damageFrom: string;
  damageTo: string;
  ageFrom: string;
  ageTo: string;
  sex: Sex;
};

export function emptyPolicy(): PolicyFormValue {
  return { grantAmount: "", damageFrom: "0", damageTo: "10", ageFrom: "", ageTo: "", sex: "" };
}

function ageText(p: PolicyFormValue): string {
  if (!p.ageFrom && !p.ageTo) return "年齢 指定なし";
  if (p.ageFrom && p.ageTo) return `年齢 ${p.ageFrom}〜${p.ageTo} 歳`;
  return p.ageFrom ? `年齢 ${p.ageFrom} 歳以上` : `年齢 ${p.ageTo} 歳以下`;
}

/** 1 つの条件を自然文にする(確認ステップ用) */
export function describePolicy(p: PolicyFormValue): string {
  const sex = SEX_OPTIONS.find((o) => o.value === p.sex)?.label ?? "指定なし";
  return `被害レベル ${p.damageFrom}〜${p.damageTo}、${ageText(p)}、性別 ${sex}の方に、1 人あたり ${formatRlusd(p.grantAmount)} を給付します。`;
}

/** 寄付全体の自然文(確認ステップ用) */
export function describeDonation(v: { budget: string; opensAt: string; closesAt: string }): string {
  return `予算は ${formatRlusd(v.budget)}、受付は ${formatDateTime(v.opensAt)}〜${formatDateTime(v.closesAt)} です。`;
}
