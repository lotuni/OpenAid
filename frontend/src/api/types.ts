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

/** GET /disasters の要素(項目は決定済み) */
export type Disaster = {
  id: string;
  event_id: string;
  name: string;
  region: string;
  observed_at: DateTime;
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


// ---- 寄付 ----

/** 性別の条件。空文字は「性別の条件なし」 */
export type Sex = "male" | "female" | "";

/**
 * 給付条件(決定済み)。
 * - grant_amount: 1 人あたりの給付額(RLUSD)。省略しない
 * - damage_level_from / damage_level_to: 被害レベル 0〜10
 * - age_from / age_to: 省略可。省略した側は条件なし
 * - sex: male / female。空なら性別の条件なし
 * - 1 つの寄付に複数の policy を付けられる。重なったときの扱いはバックエンドが決める
 */
export type Policy = {
  grant_amount: Money;
  damage_level_from: number;
  damage_level_to: number;
  age_from?: number;
  age_to?: number;
  sex: Sex;
};

export const DAMAGE_LEVEL_MIN = 0;
export const DAMAGE_LEVEL_MAX = 10;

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


/** GET /projects/{id}/donations の要素。受付前・受付中・受付終了を含む。予算と条件は GET /donations/{id} で取る */
export type DonationSummary = {
  id: string;
  project_id: string;
  donor_id: string;
  donor_name: string;
  opens_at: DateTime;
  closes_at: DateTime;
};

// ---- ダッシュボード ----

/**
 * ダッシュボードの区分(GET /donations/{id}/dashboard)。
 * - claimable: 資金拘束が確定し、受付期間内で受取可能
 * - processing: 受取要求を受け付け、送金の結果を照合中(期限を過ぎても確定まではここ)
 * - received: 送金の成功が確定
 * - refund_pending: 資金拘束が確定した未受領枠で、期限切れ後の取消を待っているか、取消の結果を照合中
 * - refunded: 取消の成功が確定
 */
export type DashboardBucket = "claimable" | "processing" | "received" | "refund_pending" | "refunded";

/** count は給付枠数、amount はその金額の合計(RLUSD 十進文字列) */
export type BucketTotal = { count: number; amount: Money };

/**
 * GET /donations/{id}/dashboard の応答。寄付 1 件の集計時点のスナップショット。
 * - as_of: API が集計した時点(取引が台帳で確定した日時ではない)
 * - used_budget: 予約中または支払済みで予算を使用している額(取消が成功した枠は含まない)
 * - totals: 5 区分すべてが必ず入る(該当なしは { count: 0, amount: "0.00" })
 */
export type DonationDashboard = {
  donation_id: string;
  project_id: string;
  donor_id: string;
  as_of: DateTime;
  budget: Money;
  used_budget: Money;
  totals: Record<DashboardBucket, BucketTotal>;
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
