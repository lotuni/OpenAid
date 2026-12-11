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

/** 既存画面が利用する Go API。画面からは features/<name>/queries.ts 経由で呼ぶ。 */
export const api = {
  /** GET /disasters?region= */
  listDisasters: (region?: string) => request<List<Disaster>>("GET", withQuery("/disasters", { region })),
  /** GET /disasters/{disaster_id}/projects(現在立ち上がっているプロジェクト) */
  listProjects: (disasterId: string) =>
    request<List<Project>>("GET", `/disasters/${encodeURIComponent(disasterId)}/projects`),
  /** POST /projects → 201 */
  createProject: (body: CreateProjectRequest) => request<Project>("POST", "/projects", body),

  /** POST /donations → 201 */
  createDonation: (body: CreateDonationRequest) => request<DonationDetail>("POST", "/donations", body),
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
  /** POST /accept → 202 */
  accept: (body: AcceptRequest) => request<Grant>("POST", "/accept", body),
};
