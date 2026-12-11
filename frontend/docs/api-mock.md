# API の型・クライアント・モック(`frontend/src/api/`)

AGENTS.md の開発フロー **ステップ 2「型とモック」** の成果物。
仕様の正は **main ブランチの DESIGN.md**(2026-12-11 時点、PR #26 マージ後)。このブランチの DESIGN.md も main の版に差し替えてある。

## ファイル

| ファイル(`frontend/src/api/` 以下) | 内容 |
|---|---|
| `types.ts` | DESIGN.md の API の型と、下の「決定事項」 |
| `client.ts` | `fetch` のラッパー。パスの前に `/api` を付け、失敗時は `ApiError` を投げる |
| `endpoints.ts` | API ごとの呼び出し関数(`api.listDisasters()` など) |
| `ApiError.ts` | エラーの正規化(ステップ 1 のまま) |
| `mocks/db.ts` | モックのインメモリ DB(初期データと振る舞い) |
| `mocks/handlers.ts` | MSW のハンドラ |
| `mocks/index.ts` | `VITE_USE_MOCK=true` のときだけ MSW を起動する(ステップ 1 のまま) |

## 対象の API

AGENTS.md §2.3 の 7 本と、DESIGN.md(origin/main)にある `GET /projects/{id}/donations`・`GET /donations/{id}/dashboard`。

| API | 関数 |
|---|---|
| `GET /disasters?region=` | `api.listDisasters(region?)` |
| `GET /disasters/{id}/projects` | `api.listProjects(disasterId)` |
| `POST /projects` | `api.createProject(body)` |
| `POST /donations` | `api.createDonation(body)` |
| `GET /projects/{id}/donations` | `api.listProjectDonations(projectId)` |
| `GET /donations/{id}` | `api.getDonation(id)` |
| `GET /donations/{id}/dashboard` | `api.getDonationDashboard(id)` |
| `GET /me/grants` | `api.listMyGrants()` |
| `POST /accept` | `api.accept({ grant_id })` |

ダッシュボードは AGENTS.md §2.4 ではスコープ外だが、契約が DESIGN.md(origin/main)で決まっているため、指示を受けて含めた。

**閲覧権限は扱わない**(方針)。支援者側の UI では、寄付詳細・ダッシュボードなどの閲覧権限を実装しない。モックも権限を確認しない。

## モックの使い方

```bash
cd frontend
VITE_USE_MOCK=true npm run dev
```

初期データ(DESIGN.md の応答例がもと。期間は「今」を基準にずらしてある):

- 災害: `disaster_arakawa_flood`(荒川水系洪水、東京都)
- プロジェクト: `project_arakawa_emergency`(荒川水系洪水・緊急支援、受付中)
- 寄付: `donation_arakawa_pool`(自治体緊急支援プール、予算 150.00、使用額 100.00)
- 給付枠: すべて 25.00。`/me/grants` の 4 状態と、ダッシュボードの 5 区分がすべて出るようにしてある

| grant_id | `/me/grants` | ダッシュボード | 説明 |
|---|---|---|---|
| `grant_001` | `claimable` | `claimable` | 受け取ると `processing` になり、2 秒後に `received` になる |
| `grant_002` | `received` | `received` | 受取済み |
| `grant_004` | `processing` | `processing` | 処理中のまま変わらない(見た目の確認用) |
| `grant_003` | `expired` | `refund_pending` | 期限切れで、取消が確定しないまま残る(見た目の確認用) |
| `grant_005` | `expired` | `refunded` | 期限切れで、取消済み |

時間経過の動き(バックエンドの照合処理のまね):

- 受取 → `processing` → 2 秒後に `received`
- 受取可能のまま期限を過ぎる → `/me/grants` では `expired`、ダッシュボードでは `refund_pending` → 3 秒後に `refunded`。`refunded` になると `used_budget` から外れる
- `processing` の枠は期限を過ぎても、確定するまで `processing` のまま(DESIGN.md のとおり)

その他:

- 寄付詳細の `donated_number`(給付枠の数)と `used_budget`、ダッシュボードの数字は、どれも給付枠の状態から計算するので食い違わない。
- データはページを再読み込みすると初期状態に戻る。
- 作成した寄付の policy は上の決定事項どおりに検証し、外れていれば 400 を返す。
- 作成した寄付に対象者の割り当て(エスクロー作成)は起きない。作成直後は `donated_number: 0`、`used_budget: "0.00"`、ダッシュボードはすべて 0。

## 決定事項(DESIGN.md に書かれていないもの)

| 項目 | 内容 |
|---|---|
| 災害の項目 | `id` / `event_id` / `name` / `region` / `observed_at`(例: `{"id":"disaster_arakawa_flood","event_id":"arakawa-demo-20261211-001","name":"荒川水系洪水","region":"東京都","observed_at":"2026-12-11T09:00:00+09:00"}`) |
| policy の金額 | `grant_amount`。単位は RLUSD、省略しない |
| policy の `sex` | `male` / `female`。空(`""`)なら性別の条件なしで給付 |
| `damage_level` | 0〜10(`damage_level_from` ≤ `damage_level_to`) |
| policy の年齢 | `age_from` / `age_to` は省略可。省略した側は条件なし |
| policy の数 | 1 つの寄付に複数付けられる。重なったときの扱いはバックエンドが決める |
| `POST /projects`・`POST /donations` の応答 | 作成後に詳細画面へ自動で遷移しないので、`id` は不要。クライアントは応答を読まない(モックは本文なしの `201`) |
| エラー | 形式は作り込まない。画面では種類を区別せず一律「エラー」として扱う(モックは `{ "message" }` を返すが、画面は使わない前提) |
| 閲覧権限 | 支援者側の UI では扱わない |

## 後回しにした点

| 項目 | 今の扱い |
|---|---|
| 認証ヘッダの形式(被支援者 UI で本人を区別するため) | 支援者 UI を優先するので後回し。`client.ts` に `setAuthHeaderProvider` だけ用意してある。モックの `/me/grants` は本人を区別せず全件返す |
| `POST /accept` の応答 | 本文なしの `202` と仮置き。受取後は一覧を取り直して状態を確かめる |

## 確認方法

- `npm run build` と `npm run lint` が通る。
- MSW のハンドラを `msw/node` で動かし、`endpoints.ts` 経由で全 API を呼ぶテスト(33 項目)を実施した。全件の応答、災害の項目、policy の検証(`damage_level` 0〜10、`sex`、`grant_amount` 必須、from ≤ to)、作成 API が本文なしで返ること、404 / 400 / 409、受取 → `processing` → `received`、ダッシュボードの 5 区分と寄付詳細の一致、期限切れ → `refund_pending` → `refunded` で `used_budget` が減ること、期限後も `processing` が残ることを確認した。テストスクリプトはリポジトリには含めていない。
