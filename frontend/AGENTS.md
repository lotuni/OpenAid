# AGENTS.md (frontend)

`/frontend` で作業する AI エージェント(Claude 等)向けの要件・開発フロー・規約のまとめ。
元になった議論: Issue #18。仕様の正は常にリポジトリ直下の [`DESIGN.md`](../DESIGN.md)(backend 系ブランチで更新されている場合は最新を優先)。

## 1. プロジェクト概要

- 取り組み: XRPL ハッカソン(https://luma.com/l55q8bdw?locale=ja)。想定シナリオは **都心部での河川洪水**。
- 災害検出 → 支援プロジェクト作成 → ドナーが寄付(policy 付き)→ 被支援者ごとにエスクロー作成 → 受取(`/accept`)→ XRPL 上で送金、という流れ。失効・返還もある。
- 自治体(管理者)もドナーとして寄付できる。
- フロントエンドは React 19 + TypeScript 5.9 + Vite 8 の **CSR**。バックエンドは Go(echo)のモノリス。

## 2. 要件

### 2.1 ロールと模擬ID
- 認証は **模擬ID + サーバー側カストディ**。ウォレット接続(Xaman 等)は実装しない。
- `/login` は **デモ用ユーザーを選ぶだけ**。各ユーザーは 1 つのロールを持つ。

| ロール | 例 | ログイン後 |
|---|---|---|
| 管理者(自治体) | 東京都 防災担当 | `/admin/disasters` |
| ドナー | NPO法人○○ | `/donor/projects` |
| 被支援者 | 山田太郎 | `/me/grants` |

- ガードは「管理者 ⊃ ドナー」。管理者もドナー画面(募集一覧・寄付作成・寄付詳細)を使える。管理者にだけプロジェクト作成の導線を足す。
- `creator_id` / `donor_id` / `user_id` はセッションから自動入力し、画面で入力させない。
- 認証ヘッダ形式は未確定(バックエンドと要確認)。

### 2.2 優先度
管理者・ドナー側 > 被支援者 UI(余裕があれば)。

### 2.3 使える API(`DESIGN.md` 準拠)
`GET /disasters?region=`, `GET /disasters/{id}/projects`(バックエンド実装予定。それまでは MSW), `POST /projects`, `POST /donations`, `GET /donations/{id}`, `GET /me/grants`, `POST /accept`。

- `DESIGN.md` にない API は **前提にしない**。画面を現行 API の範囲に合わせる。
  - 寄付募集一覧: `GET /disasters` → `GET /disasters/{id}/projects` で組み立てる。
  - 寄付詳細: `budget` / `used_budget` / `donated_number` / `policies` のみで構成。
- `POST /projects`・`POST /donations` のレスポンス形式(最低限 `id`)、エラー形式は未確定。確定するまで型は仮置きとし、その旨をコメントに残す。

### 2.4 スコープ外(実装しない)
- ダッシュボード、エスクロー追跡(`/dashboard`, `GET /events`, `GET /donations/{id}/grants` 等)。契約が決まるまで着手しない。状況が変われば Issue #18 で言及される。
- リアルタイム試算パネル / `POST /donations/preview`。
- 失効時の返還先設定 UI。
- ウォレット接続。

## 3. アーキテクチャ(デザイン差し替え容易性が最重要)

```
src/
  api/       型付き API クライアント、型定義、MSW モック
  features/  機能単位のロジックのみ(UI を持たない)
    <name>/queries.ts  useQuery / useMutation
    <name>/schema.ts   zod によるフォーム検証
    <name>/model.ts    表示用整形の純関数(金額・期限・状態)
  ui/        見た目だけのプレゼンテーショナル部品(Button, Card, Badge, Field, Table, Layout ...)
  pages/     画面。features のフックと ui の部品を組み合わせるだけ
  app/       ルーティング、Provider、ガード
  styles/    デザイントークン(CSS 変数)
```

ルール:
1. `pages` / `features` は `ui/` の部品だけを使う。生の HTML タグ + クラス名を直接書かない。デザイン変更は `ui/` と `styles/` の差し替えで完結させる。
2. `ui/` の部品は props のみで動き、API・ルーターに依存しない。外部 UI/チャートライブラリを使う場合も `ui/` 内で包む。
3. 色・余白・フォントは CSS 変数。スタイルは CSS Modules か素の CSS。ライブラリ依存を避ける。
4. 状態の見た目は意味(variant)で指定する(例: `<StatusBadge status="claimable" />`)。色は UI 層が決める。
5. API 呼び出しは `api/` 経由のみ。モックと実 API の切替は `VITE_USE_MOCK`。

予定ライブラリ: `react-router`, `@tanstack/react-query`, `zod`, `msw`(必要に応じて `react-hook-form`)。追加する場合は PR 説明に理由を書く。

## 4. 実装規約

- **金額は文字列のまま保持**(RLUSD)。`Number` で演算しない。表示時のみ整形する。
- 日時は ISO8601 で受け、表示は `Intl.DateTimeFormat('ja-JP', { timeZone: 'Asia/Tokyo' })`。
- 給付状態は `claimable` / `processing` / `received` / `expired` を明確に区別。`processing` 中はボタン無効化(二重送信防止)。
- TanStack Query:
  - `queryKey` 例: `['disasters', {region}]`, `['projects', {disasterId}]`, `['donation', id]`, `['me','grants']`。
  - mutation 成功時に関連キーを `invalidateQueries`。
  - 状態遷移を待つ画面は `refetchInterval` でポーリングし、完了したら停止。
  - loading / error / empty は共通 `<QueryBoundary>` で扱う。エラーは `ApiError`(status, code, message)に正規化。
- 表示文言は平易な日本語(災害時利用を想定)。被支援者 UI はモバイルファースト。
- Tx ハッシュは共通の `<TxLink>` で XRPL Explorer へリンクする。

## 5. 開発フロー

各ステップを独立した PR にし、1 ステップごとにレビュー・マージする。順番:

1. **基盤**: ライブラリ追加、ディレクトリ構成、デザイントークン、`ui/` 基本部品、`ApiError` / `QueryBoundary`、`VITE_USE_MOCK` による MSW 切替
2. **型とモック**: `DESIGN.md` の API を `api/types.ts` / クライアント / MSW ハンドラに落とす
3. **模擬ログインとロールガード**: `/login`、セッション保持、`RequireRole`、ロール切替メニュー
4. **災害一覧とプロジェクト作成**(管理者)
5. **寄付募集一覧と寄付作成**(`PolicyEditor`、入力値を並べた自然文サマリの確認ステップ)
6. **寄付詳細**
7. **被支援者 UI**(余裕があれば)
8. **ダッシュボード・エスクロー追跡**(契約確定後)
9. **実バックエンド結合**(モックを外し、デモ用シードを確認)

ブランチ・PR:
- PR のベースは指示されたブランチ(例: `claude/frontend/init`)。`main` に直接向けない。
- コミットメッセージは `feat(frontend): ...` / `chore(frontend): ...` 形式(既存履歴に合わせる)。
- 依頼にない変更・スコープ外機能(§2.4)は入れない。

## 6. コマンド

Node は `.nvmrc`(`lts/*`)/ `engines: >=24`。

```bash
cd frontend
npm install
npm run dev      # http://localhost:5173 (/api -> localhost:8080 へプロキシ)
npm run build    # tsc -b && vite build
npm run lint
```

Docker:

```sh
docker compose up --build
docker compose run --rm frontend npx tsc -b
docker compose run --rm frontend npm run build
docker compose run --rm frontend npm run lint
```

プロキシ先は `VITE_API_PROXY_TARGET` で変更する(詳細は [README.md](./README.md))。

**各ステップの完了条件**: `npm run build` と `npm run lint` が通ること。

## 7. 未確定事項(バックエンド確認待ち)
- `POST /projects` / `POST /donations` のレスポンス形式
- 認証ヘッダ形式、エラー形式
- 各リソースの `status` 列挙値
- `damage_level` の定義(段階数・意味)
- ダッシュボード・エスクロー追跡用 API
