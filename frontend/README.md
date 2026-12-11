# frontend

React 19 + TypeScript 5.9 + Vite 8 (CSR)

```bash
cd frontend
npm install
npm run dev     # http://localhost:5173 (/api -> localhost:8080 にプロキシ)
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

API の型・クライアント・モック(MSW)の説明、初期データ、決定事項は [docs/api-mock.md](./docs/api-mock.md) を参照。

## 画面選択とガード

`/login` の画面選択(認証は再現しない)とガードの説明は [docs/view-select.md](./docs/view-select.md) を参照。

## 管理者画面

災害一覧・プロジェクト一覧・プロジェクト作成の説明は [docs/admin-projects.md](./docs/admin-projects.md) を参照。

## ドナー画面

寄付募集一覧・寄付の一覧・寄付作成の説明は [docs/donor-donations.md](./docs/donor-donations.md) を参照。

## 寄付詳細

寄付詳細と給付の状況の説明は [docs/donation-detail.md](./docs/donation-detail.md) を参照。

## 被支援者の画面

支援金の一覧・詳細・受け取りの説明は [docs/resident-grants.md](./docs/resident-grants.md) を参照。
