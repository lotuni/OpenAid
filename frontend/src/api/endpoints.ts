import { request, withQuery } from "./client";
import type {
  AcceptRequest,
  CreateDonationRequest,
  CreateProjectRequest,
  Disaster,
  DonationDashboard,
  DonationDetail,
  DonationSummary,
  Grant,
  List,
  Project,
} from "./types";

/**
 * DESIGN.md の API ごとの呼び出し関数。画面からは features/<name>/queries.ts 経由で使う(ステップ 3 以降)。
 * 対象は AGENTS.md §2.3 の API と、DESIGN.md(origin/main)の GET /projects/{id}/donations・
 * GET /donations/{id}/dashboard。
 */
export const api = {
  /** GET /disasters?region= */
  listDisasters: (region?: string) => request<List<Disaster>>("GET", withQuery("/disasters", { region })),
  /** GET /disasters/{disaster_id}/projects(現在立ち上がっているプロジェクト) */
  listProjects: (disasterId: string) =>
    request<List<Project>>("GET", `/disasters/${encodeURIComponent(disasterId)}/projects`),
  /** POST /projects。作成後に詳細へ遷移しないので応答は読まない */
  createProject: (body: CreateProjectRequest) => request<void>("POST", "/projects", body),

  /** POST /donations。作成後に詳細へ遷移しないので応答は読まない */
  createDonation: (body: CreateDonationRequest) => request<void>("POST", "/donations", body),
  /** GET /projects/{project_id}/donations */
  listProjectDonations: (projectId: string) =>
    request<List<DonationSummary>>("GET", `/projects/${encodeURIComponent(projectId)}/donations`),
  /** GET /donations/{donation_id} */
  getDonation: (donationId: string) => request<DonationDetail>("GET", `/donations/${encodeURIComponent(donationId)}`),
  /** GET /donations/{donation_id}/dashboard */
  getDonationDashboard: (donationId: string) =>
    request<DonationDashboard>("GET", `/donations/${encodeURIComponent(donationId)}/dashboard`),

  /** GET /me/grants */
  listMyGrants: () => request<List<Grant>>("GET", "/me/grants"),
  /** POST /accept。応答本文は未定義なので読まない */
  accept: (body: AcceptRequest) => request<void>("POST", "/accept", body),
};
