import { ApiError } from "./ApiError";

/**
 * 型付き fetch ラッパー。API 呼び出しは必ずここを通す(AGENTS.md §3 ルール 5)。
 * - パスは DESIGN.md のもの(例 /disasters)を渡す。ここで `/api` を前に付ける
 *   (開発時は vite のプロキシが /api を localhost:8080 へ転送する。AGENTS.md §6)
 * - 認証ヘッダの形式は未確定(AGENTS.md §7)。ステップ 3 の模擬ログインで setAuthHeaderProvider を設定する
 */
const BASE = "/api";

let authHeaderProvider: () => Record<string, string> = () => ({});

/** 認証ヘッダを返す関数を登録する。api/ が features/ に依存しないよう外から渡す */
export function setAuthHeaderProvider(provider: () => Record<string, string>): void {
  authHeaderProvider = provider;
}

type Method = "GET" | "POST";

export async function request<T>(method: Method, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json", ...authHeaderProvider() };
  if (body !== undefined) headers["Content-Type"] = "application/json";

  let res: Response;
  try {
    res = await fetch(`${BASE}${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch (e) {
    throw ApiError.from(e);
  }

  if (!res.ok) throw await ApiError.fromResponse(res);
  // 応答本文がない・形式が未定義の API(POST /accept など)もあるので、空なら undefined を返す
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

/** クエリ文字列を組み立てる。undefined / 空文字の値は省く */
export function withQuery(path: string, params: Record<string, string | undefined>): string {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) if (v) q.set(k, v);
  const s = q.toString();
  return s ? `${path}?${s}` : path;
}
