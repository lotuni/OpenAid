import { useState } from "react";
import { DAMAGE_LEVEL_MAX, DAMAGE_LEVEL_MIN, type Sex } from "../../api/types";
import { SEX_OPTIONS } from "../../features/donations/model";
import { describeOverlap, OVERLAP_RULE_NOTE } from "../../features/donations/overlap";
import { duplicatePolicy, isPolicyTouched, newEditablePolicy, type EditablePolicy, type PolicyErrors } from "../../features/donations/schema";
import { Button, Field, focusById, Icon, Notice, NumberInput, RowEditor, Select, Stack, Text, TextInput } from "../../ui";

type Props = {
  policies: EditablePolicy[];
  /** 条件ごとのエラー(uid で引く) */
  errors: Record<string, PolicyErrors>;
  /** 重なりうる条件の組(0 始まり) */
  overlaps: [number, number][];
  onChange: (policies: EditablePolicy[]) => void;
};

const AGE_MODES = [
  { value: "none", label: "指定なし" },
  { value: "range", label: "範囲を指定" },
];

/**
 * 給付条件(policy)の編集。FRONTEND_SPEC §8.2。
 * - 条件は何件でも追加・複製・削除できる(最低 1 件)。並び順は変えない
 * - 削除は「元に戻す」で取り消せる
 * - 年齢は「指定なし」を明示し、範囲を指定するときだけ入力欄を出す(下限のみ・上限のみ・両方)。0 歳は空欄と区別する
 * - 重なりは警告するだけで、禁止・自動修正はしない
 */
export function PolicyEditor({ policies, errors, overlaps, onChange }: Props) {
  const [removed, setRemoved] = useState<{ policy: EditablePolicy; index: number } | null>(null);

  const update = (uid: string, patch: Partial<EditablePolicy>) => onChange(policies.map((p) => (p.uid === uid ? { ...p, ...patch } : p)));

  const add = (p: EditablePolicy) => {
    onChange([...policies, p]);
    focusById(p.uid);
  };

  const remove = (index: number) => {
    const target = policies[index];
    onChange(policies.filter((_, i) => i !== index));
    setRemoved(isPolicyTouched(target) ? { policy: target, index } : null);
  };

  const undo = () => {
    if (!removed) return;
    const next = [...policies];
    next.splice(Math.min(removed.index, next.length), 0, removed.policy);
    onChange(next);
    setRemoved(null);
    focusById(removed.policy.uid);
  };

  const overlapsOf = (i: number) => overlaps.filter(([a, b]) => a === i || b === i);

  return (
    <Stack>
      <Stack direction="row" justify="between">
        <Text variant="heading">給付条件(ポリシー)</Text>
        <Button variant="secondary" onClick={() => add(newEditablePolicy())}>
          <Icon name="plus" size={18} /> 条件を追加
        </Button>
      </Stack>
      <Text variant="muted">
        複数の条件は 1 つの共通の予算を使います。年齢・性別を指定すると、対象がその人に絞り込まれます(指定しなければ条件なし)。
        被害レベルは {DAMAGE_LEVEL_MIN}〜{DAMAGE_LEVEL_MAX} の数値で指定します。各段階の定義は確認中です。
      </Text>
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
      {removed && (
        <Notice
          kind="info"
          message={`条件を削除しました。`}
          action={
            <Button variant="secondary" onClick={undo}>
              元に戻す
            </Button>
          }
        />
      )}

      <RowEditor
        caption="給付条件"
        columns={["被害レベル(0〜10)", "年齢", "性別", "給付額(1人あたり)", "操作"]}
        rows={policies.map((p, i) => {
          const e = errors[p.uid] ?? {};
          const ov = overlapsOf(i);
          return {
            id: p.uid,
            label: String(i + 1),
            highlighted: ov.length > 0,
            note: ov.length > 0 ? <Text variant="muted">⚠ {ov.map((o) => `条件${(o[0] === i ? o[1] : o[0]) + 1}`).join("・")}と重なる可能性があります</Text> : undefined,
            cells: [
              <Stack key="damage" direction="row" gap="tight">
                <Field label={`条件${i + 1} 被害レベル 下限`} hideLabel compact error={e.damageFrom}>
                  <NumberInput value={p.damageFrom} min={DAMAGE_LEVEL_MIN} max={DAMAGE_LEVEL_MAX} onChange={(v) => update(p.uid, { damageFrom: v })} />
                </Field>
                <span aria-hidden="true">〜</span>
                <Field label={`条件${i + 1} 被害レベル 上限`} hideLabel compact error={e.damageTo}>
                  <NumberInput value={p.damageTo} min={DAMAGE_LEVEL_MIN} max={DAMAGE_LEVEL_MAX} onChange={(v) => update(p.uid, { damageTo: v })} />
                </Field>
              </Stack>,
              <Stack key="age" gap="tight">
                <Field label={`条件${i + 1} 年齢の指定`} hideLabel compact>
                  <Select
                    value={p.ageMode}
                    options={AGE_MODES}
                    onChange={(v) => update(p.uid, v === "none" ? { ageMode: "none", ageFrom: "", ageTo: "" } : { ageMode: "range" })}
                  />
                </Field>
                {p.ageMode === "range" && (
                  <Stack direction="row" gap="tight">
                    <Field label={`条件${i + 1} 年齢 下限(空欄は制限なし)`} hideLabel compact error={e.ageFrom}>
                      <NumberInput value={p.ageFrom} min={0} placeholder="下限" suffix="歳" onChange={(v) => update(p.uid, { ageFrom: v })} />
                    </Field>
                    <Field label={`条件${i + 1} 年齢 上限(空欄は制限なし)`} hideLabel compact error={e.ageTo}>
                      <NumberInput value={p.ageTo} min={0} placeholder="上限" suffix="歳" onChange={(v) => update(p.uid, { ageTo: v })} />
                    </Field>
                  </Stack>
                )}
              </Stack>,
              <Field key="sex" label={`条件${i + 1} 性別`} hideLabel compact>
                <Select value={p.sex} options={SEX_OPTIONS} onChange={(v) => update(p.uid, { sex: v as Sex })} />
              </Field>,
              <Field key="amount" label={`条件${i + 1} 1人あたりの給付額`} hideLabel compact error={e.grantAmount}>
                <TextInput value={p.grantAmount} inputMode="decimal" suffix="RLUSD" placeholder="25.00" onChange={(v) => update(p.uid, { grantAmount: v })} />
              </Field>,
              <Stack key="ops" direction="row" gap="tight">
                <Button variant="ghost" onClick={() => add(duplicatePolicy(p))} aria-label={`条件${i + 1}を複製`} title="複製">
                  <Icon name="copy" />
                </Button>
                <Button variant="ghost" onClick={() => remove(i)} disabled={policies.length <= 1} aria-label={`条件${i + 1}を削除`} title="削除">
                  <Icon name="trash" />
                </Button>
              </Stack>,
            ],
          };
        })}
      />
    </Stack>
  );
}
