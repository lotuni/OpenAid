import { delay, http, HttpResponse, type RequestHandler } from "msw";
import { db, MockHttpError } from "./db";
import type { AcceptRequest, CreateDonationRequest, CreateProjectRequest } from "../types";

/**
 * MSW ハンドラ(VITE_USE_MOCK=true のときだけ有効)。
 * パスは DESIGN.md の API に、クライアントが付ける `/api` を前置したもの。
 */

/** 少し待ってから実行し、MockHttpError を { message } のエラー応答にする */
function handle(
  fn: (args: { request: Request; params: Record<string, string> }) => unknown | Promise<unknown>,
  status = 200,
) {
  return async ({ request, params }: { request: Request; params: Record<string, string | readonly string[] | undefined> }) => {
    await delay(200);
    try {
      const body = await fn({ request, params: params as Record<string, string> });
      return body === undefined ? new HttpResponse(null, { status }) : HttpResponse.json(body as object, { status });
    } catch (e) {
      if (e instanceof MockHttpError) return HttpResponse.json({ message: e.message }, { status: e.status });
      throw e;
    }
  };
}

async function readJson<T>(request: Request): Promise<Partial<T>> {
  try {
    return (await request.json()) as Partial<T>;
  } catch {
    throw new MockHttpError(400, "invalid json");
  }
}

const items = <T,>(list: T[]) => ({ items: list });

function requireDemoUser(request: Request, ids: readonly string[], message: string): string {
  const id = ids.find((id) => request.headers.get("Authorization") === `Bearer demo-${id}`);
  if (!id) throw new MockHttpError(401, message);
  return id;
}

const staff = (request: Request) => requireDemoUser(request, ["municipality", "npo"], "donor authentication required");
const resident = (request: Request) =>
  requireDemoUser(request, ["resident-a", "resident-b"], "demo authentication required");

export const handlers: RequestHandler[] = [
  http.get(
    "/api/disasters",
    handle(({ request }) => items(db.listDisasters(new URL(request.url).searchParams.get("region") ?? undefined))),
  ),
  http.get(
    "/api/disasters/:disasterId/projects",
    handle(({ params }) => items(db.listProjects(params.disasterId))),
  ),
  http.post(
    "/api/projects",
    handle(async ({ request }) => {
      requireDemoUser(request, ["municipality"], "municipal authentication required");
      return db.createProject(await readJson<CreateProjectRequest>(request));
    }, 201),
  ),
  http.post(
    "/api/donations",
    handle(async ({ request }) => {
      const owner = staff(request);
      const body = await readJson<CreateDonationRequest>(request);
      if (body.donor_id !== owner) throw new MockHttpError(403, "donor_id does not match requester");
      return db.createDonation(body);
    }, 201),
  ),
  http.get(
    "/api/projects/:projectId/donations",
    handle(({ params }) => items(db.listProjectDonations(params.projectId))),
  ),
  http.get(
    "/api/donations/:donationId",
    handle(({ request, params }) => db.getDonation(params.donationId, staff(request))),
  ),
  http.get(
    "/api/donations/:donationId/dashboard",
    handle(({ request, params }) => db.getDashboard(params.donationId, staff(request))),
  ),
  http.get(
    "/api/me/grants",
    handle(({ request }) => items(db.listMyGrants(resident(request)))),
  ),
  http.post(
    "/api/accept",
    handle(async ({ request }) => {
      const id = resident(request);
      const body = await readJson<AcceptRequest>(request);
      return db.accept(id, body.grant_id);
    }, 202),
  ),
];
