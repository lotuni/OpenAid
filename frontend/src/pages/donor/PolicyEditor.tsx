import { DAMAGE_LEVEL_MAX, DAMAGE_LEVEL_MIN, type Sex } from "../../api/types";
import { emptyPolicy, SEX_OPTIONS, type PolicyFormValue } from "../../features/donations/model";
import type { PolicyErrors } from "../../features/donations/schema";
import { Button, Card, Field, NumberInput, Select, Stack, Text, TextInput } from "../../ui";

type Props = {
  policies: PolicyFormValue[];
  errors: PolicyErrors[];
  onChange: (policies: PolicyFormValue[]) => void;
};

/**
 * 給付条件(policy)の編集。条件は複数追加できる(重なったときの扱いはバックエンドが決める)。
 * 年齢は空なら条件なし、性別は「指定なし」なら条件なし。
 */
export function PolicyEditor({ policies, errors, onChange }: Props) {
  const update = (i: number, patch: Partial<PolicyFormValue>) =>
    onChange(policies.map((p, j) => (j === i ? { ...p, ...patch } : p)));
  const remove = (i: number) => onChange(policies.filter((_, j) => j !== i));

  return (
    <Stack>
      {policies.map((p, i) => {
        const e = errors[i] ?? {};
        return (
          <Card key={i} title={`給付条件 ${i + 1}`}>
            <Stack>
              <Field label="1 人あたりの給付額(RLUSD)" error={e.grantAmount}>
                <TextInput value={p.grantAmount} onChange={(v) => update(i, { grantAmount: v })} placeholder="例: 25.00" />
              </Field>
              <Stack direction="row" gap="tight">
                <Field label={`被害レベル 下限(${DAMAGE_LEVEL_MIN}〜${DAMAGE_LEVEL_MAX})`} error={e.damageFrom}>
                  <NumberInput value={p.damageFrom} min={DAMAGE_LEVEL_MIN} max={DAMAGE_LEVEL_MAX} onChange={(v) => update(i, { damageFrom: v })} />
                </Field>
                <Field label="被害レベル 上限" error={e.damageTo}>
                  <NumberInput value={p.damageTo} min={DAMAGE_LEVEL_MIN} max={DAMAGE_LEVEL_MAX} onChange={(v) => update(i, { damageTo: v })} />
                </Field>
              </Stack>
              <Stack direction="row" gap="tight">
                <Field label="年齢 下限(空なら条件なし)" error={e.ageFrom}>
                  <NumberInput value={p.ageFrom} min={0} onChange={(v) => update(i, { ageFrom: v })} />
                </Field>
                <Field label="年齢 上限(空なら条件なし)" error={e.ageTo}>
                  <NumberInput value={p.ageTo} min={0} onChange={(v) => update(i, { ageTo: v })} />
                </Field>
              </Stack>
              <Field label="性別">
                <Select value={p.sex} options={SEX_OPTIONS} onChange={(v) => update(i, { sex: v as Sex })} />
              </Field>
              {policies.length > 1 && (
                <Button variant="danger" onClick={() => remove(i)}>
                  この条件を削除
                </Button>
              )}
            </Stack>
          </Card>
        );
      })}
      {policies.length > 1 && <Text variant="muted">複数の条件に当てはまる方への給付額は、システム側で決まります。</Text>}
      <Button variant="secondary" onClick={() => onChange([...policies, emptyPolicy()])}>
        給付条件を追加
      </Button>
    </Stack>
  );
}
