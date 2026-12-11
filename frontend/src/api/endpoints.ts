import { request, withQuery } from "./client";
import type {
  AcceptRequest,
  CreateDonationRequest,
  CreateDonationResponse,
  CreateProjectRequest,
  CreateProjectResponse,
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
  /** POST /projects */
  createProject: (body: CreateProjectRequest) => request<CreateProjectResponse>("POST", "/projects", body),

  /** POST /donations */
  createDonation: (body: CreateDonationRequest) => request<CreateDonationResponse>("POST", "/donations", body),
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
