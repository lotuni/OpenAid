import type {
  CreateDonationRequest,
  CreateProjectRequest,
  DashboardBucket,
  Disaster,
  DonationDashboard,
  DonationDetail,
  DonationSummary,
  Grant,
  Money,
  Policy,
  Project,
} from "../types";
import { DAMAGE_LEVEL_MAX, DAMAGE_LEVEL_MIN } from "../types";
import { canViewDonation } from "../../features/donations/model";

/**
 * MSW 用のインメモリ DB。DESIGN.md(origin/main)の API の振る舞いをまねる。
 * - データはページを再読み込みすると初期状態に戻る
 * - 初期データは DESIGN.md の応答例(荒川水系洪水・緊急支援、自治体緊急支援プール、grant_001)をもとにし、
 *   期間は「今」を基準にずらしている(受付中として表示されるように)
 * - 寄付詳細の donated_number / used_budget とダッシュボードは、給付枠の状態から計算する
 * - デモ住民Aに初期給付枠を割り当てる
 */

/** 受取要求から送金確定(processing → received)までの模擬時間 */
const SETTLE_MS = 2_000;
/** 期限切れから取消確定(refund_pending → refunded)までの模擬時間 */
const REFUND_MS = 3_000;
const HOUR_MS = 60 * 60 * 1000;

/** エラーは形式を作り込まない(画面では一律「エラー」として扱う)。ApiError が読める { message } で返す */
export class MockHttpError extends Error {
  readonly status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

/** RFC 3339(+09:00)で出す */
function toJst(ms: number): string {
  return new Date(ms + 9 * HOUR_MS).toISOString().replace(/\.\d{3}Z$/, "+09:00");
}

/** 金額は整数のセントで計算する(浮動小数を使わない) */
function toCents(m: Money): number {
  const [i, f = ""] = m.split(".");
  return Number(i) * 100 + Number((f + "00").slice(0, 2));
}
function fromCents(c: number): Money {
  return `${Math.floor(c / 100)}.${String(c % 100).padStart(2, "0")}`;
}

let seq = 0;
function newId(prefix: string): string {
  seq += 1;
  return `${prefix}_mock_${String(seq).padStart(3, "0")}`;
}

/** ドナー名。仮置き: DESIGN.md にドナーの一覧 API はない。応答例に出てくる名前を使う */
const DONOR_NAMES: Record<string, string> = {
  "municipal-pool": "自治体緊急支援プール",
  municipality: "自治体",
  npo: "NPO",
};

/**
 * 給付枠の内部状態。モックの給付枠はすべて資金拘束(エスクロー作成)が確定しているものとして扱う。
 * - accepted_at: 受取要求の時刻。あれば SETTLE_MS 後に received になる
 * - expired_at: 期限切れを検知した時刻。あれば REFUND_MS 後に取消が確定する
 * - refund: 取消の状態。"hold" は確定させない(見た目の確認用)
 */
type StoredGrant = {
  grant_id: string;
  donation_id: string;
  amount: Money;
  claim_deadline_at: string;
  status: "claimable" | "processing" | "received" | "expired";
  accepted_at?: number;
  expired_at?: number;
  refund?: "pending" | "hold" | "done";
};

type StoredDonation = CreateDonationRequest & Pick<DonationDetail, "id">;

type State = {
  disasters: Disaster[];
  projects: Project[];
  donations: StoredDonation[];
  grants: StoredGrant[];
};

function initialState(now: number): State {
  const opens = toJst(now - HOUR_MS);
  const closes = toJst(now + 24 * HOUR_MS);
  const project: Project = {
    id: "project_arakawa_emergency",
    disaster_ids: ["disaster_arakawa_flood"],
    name: "荒川水系洪水・緊急支援",
    creator_id: "municipal-pool",
    opens_at: opens,
    closes_at: closes,
  };
  const donation: StoredDonation = {
    id: "donation_arakawa_pool",
    project_id: project.id,
    donor_id: "municipal-pool",
    budget: "150.00",
    policies: [{ grant_amount: "25.00", damage_level_from: 2 }],
    opens_at: opens,
    closes_at: closes,
  };
  const future = toJst(now + 24 * HOUR_MS);
  const past = toJst(now - HOUR_MS);
  const grant = (id: string, rest: Partial<StoredGrant>): StoredGrant => ({
    grant_id: id,
    donation_id: donation.id,
    amount: "25.00",
    claim_deadline_at: future,
    status: "claimable",
    ...rest,
  });
  return {
    disasters: [
      {
        id: "disaster_arakawa_flood",
        event_id: "arakawa-demo-20261211-001",
        name: "荒川水系洪水",
        region: "東京都",
        observed_at: "2026-12-11T09:00:00+09:00",
      },
    ],
    projects: [project],
    donations: [donation],
    // 画面を作りやすいよう、/me/grants の 4 状態とダッシュボードの 5 区分がすべて出るようにする
    grants: [
      grant("grant_001", {}), // claimable
      grant("grant_002", { status: "received" }), // received
      // processing のまま確定させない(accepted_at を持たない)
      grant("grant_004", { status: "processing" }),
      // 期限切れ。取消を確定させない(/me/grants: expired、ダッシュボード: refund_pending)
      grant("grant_003", { status: "expired", claim_deadline_at: past, expired_at: now - HOUR_MS, refund: "hold" }),
      // 期限切れで取消済み(/me/grants: expired、ダッシュボード: refunded)
      grant("grant_005", { status: "expired", claim_deadline_at: past, expired_at: now - HOUR_MS, refund: "done" }),
    ],
  };
}

let state: State = initialState(Date.now());

/** モックの状態を初期状態に戻す */
export function resetMockDb(): void {
  state = initialState(Date.now());
}

/**
 * 時間経過で状態を進める(バックエンドの照合処理に相当)。
 * - 受取要求から SETTLE_MS で送金確定
 * - 期限を過ぎた受取可能枠は期限切れになり、取消が始まる。REFUND_MS で取消確定
 * - 処理中の枠は期限を過ぎても確定まで processing のまま(DESIGN.md)
 */
function advance(g: StoredGrant, now: number): StoredGrant {
  if (g.status === "processing" && g.accepted_at !== undefined && now >= g.accepted_at + SETTLE_MS) {
    g.status = "received";
  }
  if (g.status === "claimable" && now >= Date.parse(g.claim_deadline_at)) {
    g.status = "expired";
    g.expired_at = now;
    g.refund = "pending";
  }
  if (g.refund === "pending" && g.expired_at !== undefined && now >= g.expired_at + REFUND_MS) {
    g.refund = "done";
  }
  return g;
}

function grantsOf(donationId: string, now: number): StoredGrant[] {
  return state.grants.filter((g) => g.donation_id === donationId).map((g) => advance(g, now));
}

/** ダッシュボードの区分 */
function bucketOf(g: StoredGrant): DashboardBucket {
  if (g.status === "expired") return g.refund === "done" ? "refunded" : "refund_pending";
  return g.status;
}

/** 予算を使用している額: 取消が確定した枠以外の合計 */
function usedCents(grants: StoredGrant[]): number {
  return grants.filter((g) => bucketOf(g) !== "refunded").reduce((s, g) => s + toCents(g.amount), 0);
}

function findDonation(id: string, owner: string): StoredDonation {
  const d = state.donations.find((x) => x.id === id);
  if (!d || !canViewDonation(owner, d.donor_id)) throw new MockHttpError(404, "donation not found");
  return d;
}

function toDetail(d: StoredDonation, now: number): DonationDetail {
  const grants = grantsOf(d.id, now);
  return {
    ...d,
    donated_number: grants.length,
    used_budget: fromCents(usedCents(grants)),
    eligible_number: grants.length,
    planned_budget: fromCents(grants.reduce((sum, grant) => sum + toCents(grant.amount), 0)),
  };
}

function toGrant(g: StoredGrant): Grant {
  const d = state.donations.find((x) => x.id === g.donation_id)!;
  const p = state.projects.find((x) => x.id === d.project_id)!;
  return {
    grant_id: g.grant_id,
    project_id: p.id,
    project_name: p.name,
    donation_id: d.id,
    donor_name: DONOR_NAMES[d.donor_id] ?? d.donor_id,
    amount: g.amount,
    claim_deadline_at: g.claim_deadline_at,
    status: g.status,
  };
}

/** policy の検証: grant_amount は必須、damage_level は 0〜10、年齢は省略可(0 以上、from <= to)、sex は male / female / 空 */
function isValidPolicy(p: Partial<Policy>): boolean {
  const inRange = (n: unknown) => Number.isInteger(n) && (n as number) >= DAMAGE_LEVEL_MIN && (n as number) <= DAMAGE_LEVEL_MAX;
  const from = p.damage_level_from ?? DAMAGE_LEVEL_MIN;
  const to = p.damage_level_to ?? DAMAGE_LEVEL_MAX;
  return (
    typeof p.grant_amount === "string" &&
    /^[0-9]+(\.[0-9]{1,2})?$/.test(p.grant_amount) &&
    inRange(from) &&
    inRange(to) &&
    from <= to &&
    (p.age_from === undefined || (Number.isInteger(p.age_from) && p.age_from >= 0)) &&
    (p.age_to === undefined || (Number.isInteger(p.age_to) && p.age_to >= 0)) &&
    (p.age_from === undefined || p.age_to === undefined || p.age_from <= p.age_to) &&
    (p.sex === undefined || p.sex === "" || p.sex === "male" || p.sex === "female")
  );
}

const isOpen = (p: { opens_at: string; closes_at: string }, now: number) =>
  Date.parse(p.opens_at) <= now && now < Date.parse(p.closes_at);

const BUCKETS: DashboardBucket[] = ["claimable", "processing", "received", "refund_pending", "refunded"];

export const db = {
  /** GET /disasters?region= */
  listDisasters(region?: string): Disaster[] {
    return state.disasters.filter((d) => !region || d.region === region);
  },

  /** GET /disasters/{id}/projects: 現在立ち上がっているプロジェクトだけ */
  listProjects(disasterId: string): Project[] {
    if (!state.disasters.some((d) => d.id === disasterId)) throw new MockHttpError(404, "disaster not found");
    const now = Date.now();
    return state.projects.filter((p) => p.disaster_ids.includes(disasterId) && isOpen(p, now));
  },

  /** POST /projects */
  createProject(body: Partial<CreateProjectRequest>): Project {
    if (!body.name || !body.disaster_ids?.length || body.creator_id !== "municipality" || !body.opens_at || !body.closes_at)
      throw new MockHttpError(400, "invalid project");
    if (body.disaster_ids.some((id) => !state.disasters.some((d) => d.id === id)))
      throw new MockHttpError(400, "unknown disaster_id");
    const project: Project = {
      id: newId("project"),
      disaster_ids: body.disaster_ids,
      name: body.name,
      creator_id: body.creator_id,
      opens_at: body.opens_at,
      closes_at: body.closes_at,
    };
    state.projects.push(project);
    return project;
  },

  /** POST /donations */
  createDonation(body: Partial<CreateDonationRequest>): DonationDetail {
    if (!body.project_id || !body.donor_id || !body.budget || !body.policies?.length || !body.opens_at || !body.closes_at)
      throw new MockHttpError(400, "invalid donation");
    if (!body.policies.every(isValidPolicy)) throw new MockHttpError(400, "invalid policy");
    if (!state.projects.some((p) => p.id === body.project_id)) throw new MockHttpError(404, "project not found");
    // 対象者の割り当て(エスクロー作成)はモックでは行わない。作成直後は 0 件・0.00
    const donation: StoredDonation = {
      id: newId("donation"),
      project_id: body.project_id,
      donor_id: body.donor_id,
      budget: body.budget,
      policies: body.policies,
      opens_at: body.opens_at,
      closes_at: body.closes_at,
    };
    state.donations.push(donation);
    return toDetail(donation, Date.now());
  },

  /** GET /projects/{id}/donations: 受付前・受付中・受付終了を含む。opens_at の昇順、同じなら id の昇順 */
  listProjectDonations(projectId: string): DonationSummary[] {
    if (!state.projects.some((p) => p.id === projectId)) throw new MockHttpError(404, "project not found");
    return state.donations
      .filter((d) => d.project_id === projectId)
      .sort((a, b) => Date.parse(a.opens_at) - Date.parse(b.opens_at) || a.id.localeCompare(b.id))
      .map((d) => ({
        id: d.id,
        project_id: d.project_id,
        donor_id: d.donor_id,
        donor_name: DONOR_NAMES[d.donor_id] ?? d.donor_id,
        opens_at: d.opens_at,
        closes_at: d.closes_at,
      }));
  },

  /** GET /donations/{id} */
  getDonation(id: string, owner: string): DonationDetail {
    return toDetail(findDonation(id, owner), Date.now());
  },

  /** GET /donations/{id}/dashboard: 指定した寄付について5区分すべてを返す */
  getDashboard(id: string, owner: string): DonationDashboard {
    const d = findDonation(id, owner);
    const now = Date.now();
    const grants = grantsOf(d.id, now);
    const totals = {} as DonationDashboard["totals"];
    for (const b of BUCKETS) {
      const inBucket = grants.filter((g) => bucketOf(g) === b);
      totals[b] = { count: inBucket.length, amount: fromCents(inBucket.reduce((s, g) => s + toCents(g.amount), 0)) };
    }
    return {
      donation_id: d.id,
      project_id: d.project_id,
      donor_id: d.donor_id,
      as_of: toJst(now),
      budget: d.budget,
      used_budget: fromCents(usedCents(grants)),
      totals,
    };
  },

  /** GET /me/grants */
  listMyGrants(residentId: string): Grant[] {
    if (residentId !== "resident-a") return [];
    const now = Date.now();
    return state.grants.map((g) => toGrant(advance(g, now)));
  },

  /**
   * POST /accept。本人に割り当てられ、受取可能であることを確認して processing にする。
   */
  accept(residentId: string, grantId: unknown): Grant {
    if (typeof grantId !== "string" || !grantId) throw new MockHttpError(400, "grant_id is required");
    const g = state.grants.find((x) => x.grant_id === grantId);
    if (!g || residentId !== "resident-a") throw new MockHttpError(404, "grant not found");
    const now = Date.now();
    if (advance(g, now).status !== "claimable") throw new MockHttpError(409, "grant is not claimable");
    g.status = "processing";
    g.accepted_at = now;
    return toGrant(g);
  },
};
