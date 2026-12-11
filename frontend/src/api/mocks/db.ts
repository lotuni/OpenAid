import type {
  CreateDonationRequest,
  CreateProjectRequest,
  Disaster,
  DonationDetail,
  DonationSummary,
  Grant,
  Project,
} from "../types";

/**
 * MSW 用のインメモリ DB。DESIGN.md(origin/main)の API の振る舞いをまねる。
 * - データはページを再読み込みすると初期状態に戻る
 * - 初期データは DESIGN.md の応答例(荒川水系洪水・緊急支援、自治体緊急支援プール、grant_001)をもとにし、
 *   期間は「今」を基準にずらしている(受付中として表示されるように)
 * - DESIGN.md に定義がない部分(災害の ID、エラー時のステータスや本文、本人の判定など)は仮置き
 */

/** 受取要求から送金確定(processing → received)までの模擬時間 */
const SETTLE_MS = 2_000;
const HOUR_MS = 60 * 60 * 1000;

/** 仮置き: エラー本文の形式は未確定(AGENTS.md §7)。ApiError が読める { message } で返す */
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

type StoredGrant = Grant & { accepted_at?: number };

type State = {
  disasters: Disaster[];
  projects: Project[];
  donations: DonationDetail[];
  grants: StoredGrant[];
};

function initialState(now: number): State {
  const opens = toJst(now - HOUR_MS);
  const closes = toJst(now + 24 * HOUR_MS);
  const project: Project = {
    id: "project_arakawa_emergency",
    disaster_ids: ["disaster_arakawa_flood"],
    name: "荒川水系洪水・緊急支援",
    creator_id: "municipality",
    opens_at: opens,
    closes_at: closes,
  };
  const donation: DonationDetail = {
    id: "donation_arakawa_pool",
    project_id: project.id,
    donor_id: "municipal-pool",
    budget: "100.00",
    policies: [{ grant: "25.00", damage_level_from: 2, damage_level_to: 5, age_from: 0, age_to: 120, sex: "" }],
    opens_at: opens,
    closes_at: closes,
    donated_number: 3,
    used_budget: "75.00",
  };
  const grant = (id: string, status: Grant["status"], deadline: number): StoredGrant => ({
    grant_id: id,
    project_id: project.id,
    project_name: project.name,
    donation_id: donation.id,
    donor_name: DONOR_NAMES[donation.donor_id],
    amount: "25.00",
    claim_deadline_at: toJst(deadline),
    status,
  });
  return {
    // 仮置き: 災害の項目と ID は DESIGN.md に定義がない
    disasters: [{ id: "disaster_arakawa_flood", name: "荒川水系洪水", region: "東京都" }],
    projects: [project],
    donations: [donation],
    // 画面を作りやすいよう、4 つの状態を 1 件ずつ用意する
    grants: [
      grant("grant_001", "claimable", now + 24 * HOUR_MS),
      grant("grant_002", "received", now + 24 * HOUR_MS),
      grant("grant_003", "claimable", now - HOUR_MS), // 期限切れ(読み出し時に expired になる)
      // 処理中の見た目を確認できるよう、初期データの processing は確定させない(accepted_at を持たない)
      grant("grant_004", "processing", now + 24 * HOUR_MS),
    ],
  };
}

let state: State = initialState(Date.now());

/** モックの状態を初期状態に戻す */
export function resetMockDb(): void {
  state = initialState(Date.now());
}

/** 時間経過で進む状態: 受取から SETTLE_MS で送金確定、期限を過ぎた受取可能枠は期限切れ */
function grantView(g: StoredGrant, now: number): Grant {
  if (g.status === "processing" && g.accepted_at !== undefined && now >= g.accepted_at + SETTLE_MS) {
    g.status = "received";
  }
  if (g.status === "claimable" && now >= Date.parse(g.claim_deadline_at)) {
    g.status = "expired";
  }
  const { accepted_at: _omit, ...view } = g;
  void _omit;
  return view;
}

const isOpen = (p: { opens_at: string; closes_at: string }, now: number) =>
  Date.parse(p.opens_at) <= now && now < Date.parse(p.closes_at);

export const db = {
  /** GET /disasters?region= */
  listDisasters(region?: string): Disaster[] {
    return state.disasters.filter((d) => !region || d.region === region);
  },

  /** GET /disasters/{id}/projects: 現在立ち上がっているプロジェクトだけ */
  listProjects(disasterId: string): Project[] {
    // 仮置き: 存在しない災害の扱いは DESIGN.md に定義がない。404 とする
    if (!state.disasters.some((d) => d.id === disasterId)) throw new MockHttpError(404, "disaster not found");
    const now = Date.now();
    return state.projects.filter((p) => p.disaster_ids.includes(disasterId) && isOpen(p, now));
  },

  /** POST /projects */
  createProject(body: Partial<CreateProjectRequest>): Project {
    // 仮置き: 入力チェックとエラー時の応答は DESIGN.md に定義がない。最低限だけ確認して 400
    if (!body.name || !body.disaster_ids?.length || !body.creator_id || !body.opens_at || !body.closes_at)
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
    // 仮置き: 入力チェックとエラー時の応答は DESIGN.md に定義がない
    if (!body.project_id || !body.donor_id || !body.budget || !body.policies?.length || !body.opens_at || !body.closes_at)
      throw new MockHttpError(400, "invalid donation");
    if (!state.projects.some((p) => p.id === body.project_id)) throw new MockHttpError(404, "project not found");
    // 対象者の割り当て(エスクロー作成)はモックでは行わない。作成直後は 0 人・0.00
    const donation: DonationDetail = {
      id: newId("donation"),
      project_id: body.project_id,
      donor_id: body.donor_id,
      budget: body.budget,
      policies: body.policies,
      opens_at: body.opens_at,
      closes_at: body.closes_at,
      donated_number: 0,
      used_budget: "0.00",
    };
    state.donations.push(donation);
    return donation;
  },

  /** GET /projects/{id}/donations: opens_at の昇順、同じなら id の昇順 */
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
  getDonation(id: string): DonationDetail {
    const d = state.donations.find((x) => x.id === id);
    if (!d) throw new MockHttpError(404, "donation not found");
    return d;
  },

  /**
   * GET /me/grants。
   * 仮置き: 認証方式が未確定(AGENTS.md §7)なので本人を区別せず、デモの被支援者 1 人分として全件返す。
   */
  listMyGrants(): Grant[] {
    const now = Date.now();
    return state.grants.map((g) => grantView(g, now));
  },

  /**
   * POST /accept。本人に割り当てられ、受取可能であることを確認して processing にする。
   * 仮置き: 失敗時のステータスは DESIGN.md に定義がない。見つからなければ 404、受取可能でなければ 409
   */
  accept(grantId: unknown): void {
    if (typeof grantId !== "string" || !grantId) throw new MockHttpError(400, "grant_id is required");
    const g = state.grants.find((x) => x.grant_id === grantId);
    if (!g) throw new MockHttpError(404, "grant not found");
    const now = Date.now();
    if (grantView(g, now).status !== "claimable") throw new MockHttpError(409, "grant is not claimable");
    g.status = "processing";
    g.accepted_at = now;
  },
};
