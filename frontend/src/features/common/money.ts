/**
 * RLUSD の金額計算(純関数)。金額は十進文字列で持ち、計算するときだけ BigInt の整数セントにする。
 * Number で金額を計算しない(AGENTS.md §4、FRONTEND_SPEC §1.3)。
 */

/** 十進文字列("25"、"25.5"、"25.00")→ 整数セント。形が正しくなければ null(小数 3 桁以上も null) */
export function toCents(value: string): bigint | null {
  const m = /^(-)?(\d+)(?:\.(\d{1,2}))?$/.exec(value.trim());
  if (!m) return null;
  const cents = BigInt(m[2]) * 100n + BigInt(((m[3] ?? "") + "00").slice(0, 2));
  return m[1] ? -cents : cents;
}

/** 整数セント → 十進文字列("2550" → "25.50") */
export function centsToString(cents: bigint): string {
  const neg = cents < 0n;
  const abs = neg ? -cents : cents;
  return `${neg ? "-" : ""}${abs / 100n}.${String(abs % 100n).padStart(2, "0")}`;
}

/** a - b。どちらかの形が正しくなければ null */
export function subtractMoney(a: string, b: string): string | null {
  const x = toCents(a);
  const y = toCents(b);
  return x === null || y === null ? null : centsToString(x - y);
}

/** 合計。1 つでも形が正しくなければ null */
export function sumMoney(values: string[]): string | null {
  let total = 0n;
  for (const v of values) {
    const c = toCents(v);
    if (c === null) return null;
    total += c;
  }
  return centsToString(total);
}

/**
 * part / whole の割合(0〜1、表示用。小数 4 桁まで)。whole が 0 以下・形が不正なら null。
 * 金額そのものではなく、グラフの幅にだけ使う。
 */
export function moneyRatio(part: string, whole: string): number | null {
  const p = toCents(part);
  const w = toCents(whole);
  if (p === null || w === null || w <= 0n || p < 0n) return null;
  return Number((p * 10000n) / w) / 10000;
}

/** budget / perPerson の切り捨て(「この条件だけに全予算を使った場合」の上限)。0 除算・不正値は null */
export function floorDivMoney(budget: string, perPerson: string): bigint | null {
  const b = toCents(budget);
  const p = toCents(perPerson);
  if (b === null || p === null || b < 0n || p <= 0n) return null;
  return b / p;
}

/** a と b の比較(a < b なら負、等しければ 0、a > b なら正)。不正値は null */
export function compareMoney(a: string, b: string): number | null {
  const x = toCents(a);
  const y = toCents(b);
  if (x === null || y === null) return null;
  return x === y ? 0 : x < y ? -1 : 1;
}
