# ft_xrpl2026(OpenAid)

Go API と React UI で、洪水時の支援プロジェクト、寄付、給付の受け取りをデモします。

## 起動方法

### 必要なもの

- Git
- Docker(Docker Compose を含む)
- Node.js 24 以上と npm

### 1. コードを取得する

```sh
git clone git@github.com:kasa-kasa-kasa/ft_xrpl2026.git
cd ft_xrpl2026
```

clone 済みの場合は `git pull` で最新にします。PR のブランチを試す場合は `git fetch origin` の後に `git switch <ブランチ名>` で切り替えます。

### 2. バックエンドを起動する(PostgreSQL と API)

リポジトリのルートで実行します。

```sh
docker compose -f backend/compose.yaml up --build -d
curl -fsS http://127.0.0.1:8080/        # 応答があれば起動完了
```

- 初回はデモ住民(約 35 万人)を取り込むため、数分かかります。
- compose ファイルは `backend/compose.yaml` にあります。ルートで `-f` を付けずに `docker compose up` を実行すると、「compose.yaml がない」というエラーになります。`backend` フォルダに移動して `docker compose up --build -d` を実行しても同じです。

### 3. デモの洪水を登録する

```sh
curl -X POST http://127.0.0.1:8080/api/demo/flood/replay -H "Authorization: Bearer demo-municipality"
```

洪水の再生後、災害と緊急支援プロジェクトを UI で確認できます。被支援者(住民 A)の給付枠は、バックエンドの決済照合が進むと表示されます。Windows PowerShell では `curl` の代わりに `curl.exe` を使ってください。

### 4. フロントエンドを起動する

```sh
cd frontend
npm ci
npm run dev
```

[http://localhost:5173](http://localhost:5173) を開き、最初の画面で役割を選びます。

| 役割 | できること |
| --- | --- |
| 管理者(自治体) | 災害一覧 → プロジェクト作成 |
| ドナー(NPO) | 寄付募集一覧 → 寄付の作成 → 寄付の詳細 |
| 被支援者 | 支援金の確認 → 受け取り |

接続先やデモ用 ID は [フロントエンドの README](frontend/README.md) を参照してください。

### バックエンドなしで画面だけ見る場合

```sh
cd frontend
npm ci
VITE_USE_MOCK=true npm run dev
```

ブラウザ内の模擬データで動きます。再読み込みするとデータは初期状態に戻ります。

### 終了するとき

```sh
docker compose -f backend/compose.yaml down        # 止める
docker compose -f backend/compose.yaml down -v     # データも消す
```
