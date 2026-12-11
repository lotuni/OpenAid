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
- 認証ヘッダは `Authorization: Bearer demo-<id>`(バックエンドの実装に合わせる)。`<id>` は `municipality`(自治体)/ `npo` / `municipal-pool`(自治体緊急支援プール)/ `resident-a` / `resident-b`。

### 2.2 優先度
デモで見せる流れを最優先にする: 寄付作成 → 寄付詳細・ダッシュボード → 被支援者の受取 → 失効・返還がダッシュボードに表示される。
その次が災害一覧とプロジェクト作成。ハッカソンの審査では、配分・失効・返還を表示するダッシュボードと、失効・返還を実際に見せるデモが求められている。

### 2.3 使える API
実装は `backend/make-escrow` ブランチ(PR #28)にある(2026-12-11 時点で main には未マージ)。仕様は `DESIGN.md` を正とする。

| API | 用途 |
|---|---|
| `GET /disasters?region=`, `GET /disasters/{id}/projects` | 災害一覧、プロジェクト一覧 |
| `POST /projects` | プロジェクト作成。`201` で作成したプロジェクトを返す |
| `POST /donations` | 寄付作成。`201` で寄付詳細(`GET /donations/{id}` と同じ形)を返す |
| `GET /projects/{id}/donations` | プロジェクト内の寄付一覧 |
| `GET /donations/{id}` | 寄付詳細(`budget` / `used_budget` / `donated_number` / `policies`) |
| `GET /donations/{id}/dashboard` | 寄付単位のダッシュボード。状態別の件数・金額 |
| `GET /donations/{id}/transactions` | 給付枠ごとの XRPL 取引ハッシュ(Explorer へのリンク用) |
| `GET /donors/me/summary` | ログイン中のドナーの集計 |
| `GET /me/grants`, `POST /accept` | 被支援者の給付一覧、受取(`202` を返し、状態は `processing` になる) |
| `POST /demo/flood/replay` | デモ用。洪水の速報を再生して、災害と緊急支援プロジェクトを作る |

- policy の金額フィールドは **`grant_amount`**(main の DESIGN.md には `grant?` とあるが、実装に合わせる)。
- バックエンドのルートには `/api` が付かない。vite のプロキシで `/api` を外す(`rewrite: (p) => p.replace(/^\/api/, '')`)。
- 上の表にない API は前提にしない。必要になったら、バックエンドの担当者と合意して DESIGN.md に追記してから使う。

### 2.4 スコープ外(実装しない)
- `GET /events` などのイベントタイムライン、プロジェクト単位のダッシュボード(`GET /projects/{id}/dashboard` は未実装)。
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
- 被支援者の給付状態(`/me/grants`)は `claimable` / `processing` / `received` / `expired` を明確に区別する。`processing` 中はボタンを無効にする(二重送信防止)。
- ダッシュボードの区分は `claimable` / `processing` / `received` / `refund_pending` / `refunded`。処理中と確定は分けて表示する。
- TanStack Query:
  - `queryKey` 例: `['disasters', {region}]`, `['projects', {disasterId}]`, `['donation', id]`, `['me','grants']`。
  - mutation 成功時に関連キーを `invalidateQueries`。
  - 状態遷移を待つ画面は `refetchInterval` でポーリングし、完了したら停止。
  - loading / error / empty は共通 `<QueryBoundary>` で扱う。エラーは `ApiError`(status, code, message)に正規化。
- 表示文言は平易な日本語(災害時利用を想定)。被支援者 UI はモバイルファースト。
- Tx ハッシュは共通の `<TxLink>` で XRPL Explorer へリンクする。

## 5. 開発フロー

各ステップを独立した PR にし、1 ステップごとにレビュー・マージする。順番:

1. ~~**基盤**~~(完了、PR #29)
2. **型とモック、模擬ログイン**(`frontend/api-mock`): §2.3 の API を `api/types.ts` / クライアント / MSW ハンドラにする。`/login`、セッション、`RequireRole`、ロール切替、認証ヘッダ、`/api` を外す rewrite
3. **寄付募集一覧と寄付作成**(`PolicyEditor`、入力値を並べた自然文サマリの確認ステップ)
4. **寄付詳細とダッシュボード**(状態別の件数・金額、`used_budget`、取引ハッシュから Explorer へのリンク)
5. **被支援者 UI**(`/me/grants` → 受け取る → ポーリングで `received` まで)
6. **災害一覧とプロジェクト作成**(管理者)
7. **実バックエンド結合**(モックを外し、デモ用シードと `POST /demo/flood/replay` で通しで確認する)

ブランチ・PR:
- **1 機能 = 1 ブランチ = 1 PR**。ブランチは最新の `origin/frontend/main` から `frontend/<機能名>` という名前で作り、PR のマージ先は `frontend/main` にする。`main` に直接向けない。
- 前の機能がまだマージされておらず、その変更が必要なときは、前の機能のブランチから作る(PR のマージ先は `frontend/main` のまま)。
- マージは merge commit か rebase で行う。**squash しない**(後続のブランチでコンフリクトが起きるため)。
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

実バックエンドをローカルで動かす(`backend/make-escrow` ブランチをチェックアウトして):

```bash
cd backend
go run .         # 給付 API(:8080)。Testnet につなぐ場合の環境変数はリポジトリ直下の README.md を参照
```

**各ステップの完了条件**: `npm run build` と `npm run lint` が通ること。

## 7. 未確定事項(バックエンド確認待ち)
- エラー形式(`{"message": "..."}` が返る箇所はあるが、統一されているかは未確認)
- `damage_level` の定義(README には「被害レベル 2 以上が緊急支援の対象」とだけある)
- 災害・プロジェクトのレスポンスの項目

決まったら、仕様は `DESIGN.md`(バックエンドと合意する)に、フロントの方針はこのファイルに書き戻す。会話の中にしかない決定は、次の人に伝わらない。

## 8. Claude Code の使い方

### どこで動かすか
- **実装はローカルの Claude Code** で、機能ブランチの worktree を使って行う。
  ```bash
  git fetch origin
  git worktree add ../xrpl2026-fe -b frontend/<機能名> origin/frontend/main
  cd ../xrpl2026-fe && claude
  ```
  2 つ目以降の機能は、同じ worktree で `git switch -c frontend/<次の機能> origin/frontend/main` する。
- **GitHub の `@claude`** は相談とレビューだけに使う。ブランチは Action が自動で作る(`claude/issue-<番号>-<日時>`)ので、指定したブランチでは作業できない(Issue #10)。

### プロンプト
このファイルは `frontend/CLAUDE.md` 経由で自動で読まれる。規約を毎回書く必要はない。プロンプトには、その作業に固有のことだけを書く。

```
目的: <何ができるようになればよいか。デモで何を見せたいか>
ブランチ: frontend/<機能名>(これ以外のブランチと backend/ は触らない)
参照: <使う API(§2.3)>
スコープ外: <今回はやらないこと>
完了条件: npm run build と npm run lint が通る。MSW のモックで画面を一通り操作できる。
          コミットして push し、frontend/main 向けの Draft PR を作る
```

- **1 機能 1 会話**。機能が変わったら `/clear` する。
- **大きめの機能は先に計画させる**。plan mode(Shift+Tab)で、変更するファイルと手順を出させてから実装させる。
- 画面名、API、状態は名前で具体的に指定する。

### サブエージェント
別の Claude に仕事を任せ、結果の要約だけを受け取る仕組み。毎回ゼロから文脈を読み直すので、時間とコストがかかる。

- **使う**: 広い調査(例:「サブエージェント(Explore)で origin/backend/make-escrow の backend/internal/api を調べて、各 API の JSON 形式を表にして。ファイルは変更しないで」)、実装前の設計(Plan)、互いに独立した画面を別々の worktree で並行して作るとき。
- **使わない**: 1〜2 ファイルの修正、今の会話の文脈に依存する作業、同じファイルを触る作業の並行。

### ループ(`/loop`)
同じ依頼を一定間隔で繰り返す。**実装そのものには使わず**、待ちが発生する確認に使う。

- `/loop 10m PR #<番号> のレビューコメントと CI を確認し、指摘があれば修正して push`
- `/loop 30m origin/backend/make-escrow の DESIGN.md と API の変更を確認し、フロントの型とずれていれば報告`
- 間隔は待っている対象の速さに合わせる。使い終わったら止める。

### PR を出す前
`npm run build` と `npm run lint` を通す。`/code-review` で差分のバグを確認し、`/simplify` で重複を整理する。PR の説明には、仮置きの型や未確定の仕様を書く。
