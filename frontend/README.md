# frontend

React 19 + TypeScript 5.9 + Vite 8 (CSR)

```bash
cd frontend
npm ci
npm run dev     # http://localhost:5173 (/api -> 127.0.0.1:8080 にプロキシ)
npm run build
npm run lint
```

## Docker でデバッグ

```sh
docker compose up --build        # vite dev server (http://localhost:5173)
docker compose run --rm frontend npx tsc -b       # 型チェック
docker compose run --rm frontend npm run build    # tsc + vite build
docker compose run --rm frontend npm run lint
docker compose exec frontend sh  # 起動中コンテナに入る
```

`/api` はホストの `localhost:8080` (バックエンド) へプロキシされます。変更する場合は[docker-compose.yaml](./docker-compose.yaml)で`VITE_API_PROXY_TARGET` を指定してください。

## API とモック

実 API に接続するには、[ルートの README](../README.md) の手順でバックエンドを起動します。Vite は `/api` を付けたパスのまま Go に転送します。接続先を変える場合は、`.env.example` を `.env.local` にコピーして `VITE_API_PROXY_TARGET` を設定してください。モックデータで UI を動かす場合は `VITE_USE_MOCK=true` を設定します。

## 画面選択とガード

`/login` で選んだ画面に応じて、API に `Authorization: Bearer demo-<ID>` を送ります。

| 画面 | デモ ID | API での用途 |
| --- | --- | --- |
| 管理者 | `municipality` | プロジェクトの `creator_id` と手動寄付の `donor_id` |
| ドナー | `npo` | 手動寄付の `donor_id` |
| 被支援者 | `resident-a` | 本人の給付一覧と受取要求。変更するには `VITE_DEMO_RESIDENT_ID` に PostgreSQL へ登録済みの住民 ID を指定 |

災害、受付中のプロジェクト、プロジェクトごとの寄付一覧の取得には認証が不要です。災害一覧の地域候補は API のデータから取得します。寄付詳細とダッシュボードは寄付元が閲覧でき、自治体は緊急支援プールの寄付も閲覧できます。一覧の「詳細」ボタンにはこの閲覧条件が適用されます。

`POST /api/projects` と `POST /api/donations` は作成したデータを `201 Created` で返します。`POST /api/accept` は受理した給付枠を `202 Accepted` で返します。画面はその給付枠をすぐ反映し、照合が終わるまで `GET /api/me/grants` で最新の状態を取得します。

モックは自治体と NPO の権限、および住民 A・B の本人確認を再現します。初期給付は住民 A に割り当てられます。

## 管理者画面

災害一覧・プロジェクト一覧・プロジェクト作成の説明は [docs/admin-projects.md](./docs/admin-projects.md) を参照。

## ドナー画面

寄付募集一覧・寄付の一覧・寄付作成の説明は [docs/donor-donations.md](./docs/donor-donations.md) を参照。

## 寄付詳細

寄付詳細と給付の状況の説明は [docs/donation-detail.md](./docs/donation-detail.md) を参照。

## 被支援者の画面

支援金の一覧・詳細・受け取りの説明は [docs/resident-grants.md](./docs/resident-grants.md) を参照。
