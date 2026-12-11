import { delay, http, HttpResponse, type RequestHandler } from "msw";
import { db, MockHttpError } from "./db";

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

export const handlers: RequestHandler[] = [
  http.get(
    "/api/disasters",
    handle(({ request }) => items(db.listDisasters(new URL(request.url).searchParams.get("region") ?? undefined))),
  ),
  http.get(
    "/api/disasters/:disasterId/projects",
    handle(({ params }) => items(db.listProjects(params.disasterId))),
  ),
  // 作成系は 201、本文なし(作成後に詳細へ遷移しないので id は返さない)
  http.post(
    "/api/projects",
    handle(async ({ request }) => { db.createProject(await readJson(request)); }, 201),
  ),
  http.post(
    "/api/donations",
    handle(async ({ request }) => { db.createDonation(await readJson(request)); }, 201),
  ),
  http.get(
    "/api/projects/:projectId/donations",
    handle(({ params }) => items(db.listProjectDonations(params.projectId))),
  ),
  http.get(
    "/api/donations/:donationId",
    handle(({ params }) => db.getDonation(params.donationId)),
  ),
  http.get(
    "/api/donations/:donationId/dashboard",
    handle(({ params }) => db.getDashboard(params.donationId)),
  ),
  http.get(
    "/api/me/grants",
    handle(() => items(db.listMyGrants())),
  ),
  // 仮置き: POST /accept の応答は DESIGN.md に定義がない。本文なしの 202 とする
  http.post(
    "/api/accept",
    handle(async ({ request }) => {
      const body = await readJson<{ grant_id: string }>(request);
      db.accept(body.grant_id);
      return undefined;
    }, 202),
  ),
];
