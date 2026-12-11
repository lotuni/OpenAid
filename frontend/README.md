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
