# ft_xrpl2026

Go API と React UI で、洪水時の支援プロジェクト、寄付、給付の受け取りをデモします。

リポジトリのルートから、PostgreSQL とデモ用の住民データを含むバックエンドを起動します。

```sh
docker compose -f backend/compose.yaml up --build -d
curl -X POST http://127.0.0.1:8080/api/demo/flood/replay -H "Authorization: Bearer demo-municipality"
```

洪水の再生後、災害と緊急支援プロジェクトを UI で確認できます。給付枠はバックエンドの決済照合が進むと表示されます。

Node.js 24 以上でフロントエンドを起動します。

```sh
cd frontend
npm ci
npm run dev
```

[http://localhost:5173](http://localhost:5173) で画面を選択します。Windows PowerShell で再生コマンドを実行する場合は `curl.exe` を使ってください。

接続先やデモ用 ID は [フロントエンドの README](frontend/README.md) を参照してください。
