/** API エラーの正規化形。エラー形式はバックエンド未確定のため仮置き */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }

  static async fromResponse(res: Response): Promise<ApiError> {
    // TODO: エラー本文の形式が確定したら合わせる(現状は { code?, message? } を仮定)
    const body = (await res.json().catch(() => ({}))) as { code?: string; message?: string };
    return new ApiError(res.status, body.code ?? "unknown", body.message ?? res.statusText);
  }

  static from(e: unknown): ApiError {
    if (e instanceof ApiError) return e;
    return new ApiError(0, "network", e instanceof Error ? e.message : "通信に失敗しました");
  }
}
