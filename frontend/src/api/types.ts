/**
 * API の型定義(AGENTS.md ステップ 2)。
 * 正: origin/main の DESIGN.md(2026-12-11 時点、PR #26 マージ後)。
 * DESIGN.md に定義がない部分は「仮置き」とコメントし、確定したら合わせる。
 *
 * 共通:
 * - 金額は RLUSD 建ての十進文字列(例 "25.00")。Number で演算しない
 * - 日時は RFC 3339 文字列
 * - 一覧は { items: [...] }
 */

export type Money = string;
export type DateTime = string;

export type List<T> = { items: T[] };

// ---- 災害・プロジェクト ----

/**
 * GET /disasters の要素。
 * 仮置き: DESIGN.md に項目の定義がない。クエリパラメータ region があるので region は持つ前提。
 */
export type Disaster = {
  id: string;
  name: string;
  region: string;
};

/**
 * GET /disasters/{id}/projects の要素(「現在立ち上がっているプロジェクト」)。
 * DESIGN.md には POST /projects の項目しかないため、それに id を足した形を仮置きする。
 */
export type Project = {
  id: string;
  disaster_ids: string[];
  name: string;
  creator_id: string;
  opens_at: DateTime;
  closes_at: DateTime;
};

/** POST /projects の本文。creator_id はセッションから入れる(AGENTS.md §2.1) */
export type CreateProjectRequest = Omit<Project, "id">;

/** POST /projects の応答。仮置き: DESIGN.md に定義がない。最低限 id が返る前提(AGENTS.md §2.3) */
export type CreateProjectResponse = Project;

// ---- 寄付 ----

/**
 * 給付条件。
 * 仮置き: DESIGN.md では `"grant?"` とだけ書かれている。名前は grant、省略可として扱う。
 * damage_level の段階・意味は未確定(AGENTS.md §7)。
 */
export type Policy = {
  grant?: Money;
  damage_level_from: number;
  damage_level_to: number;
  age_from: number;
  age_to: number;
  sex: string;
};

/** POST /donations の本文。donor_id はセッションから入れる(AGENTS.md §2.1) */
export type CreateDonationRequest = {
  project_id: string;
  donor_id: string;
  budget: Money;
  policies: Policy[];
  opens_at: DateTime;
  closes_at: DateTime;
};

/** GET /donations/{id} の応答 */
export type DonationDetail = CreateDonationRequest & {
  id: string;
  donated_number: number;
  used_budget: Money;
};

/** POST /donations の応答。仮置き: DESIGN.md に定義がない。寄付詳細と同じ形が返る前提 */
export type CreateDonationResponse = DonationDetail;

/** GET /projects/{id}/donations の要素。受付前・受付中・受付終了を含む。予算と条件は GET /donations/{id} で取る */
export type DonationSummary = {
  id: string;
  project_id: string;
  donor_id: string;
  donor_name: string;
  opens_at: DateTime;
  closes_at: DateTime;
};

// ---- 被支援者 ----

/**
 * 給付枠の状態(GET /me/grants)。
 * - claimable: 受取可能。「受け取る」ボタンを出す
 * - processing: 受取要求の受付後、XRPL で送金が確定するまで
 * - received: XRPL で送金が確定
 * - expired: 受取期限が過ぎた
 */
export type GrantStatus = "claimable" | "processing" | "received" | "expired";

/** GET /me/grants の要素 */
export type Grant = {
  grant_id: string;
  project_id: string;
  project_name: string;
  donation_id: string;
  donor_name: string;
  amount: Money;
  claim_deadline_at: DateTime;
  status: GrantStatus;
};

/** POST /accept の本文。応答は仮置き: DESIGN.md に定義がないので本文を読まない */
export type AcceptRequest = { grant_id: string };
