# バックエンド

## Docker Compose で起動

`backend` ディレクトリで実行します。PostgreSQL、デモ住民の初回取り込み、Echo API が順に起動します。

```sh
docker compose up --build -d
curl -fsS http://127.0.0.1:8080/
```

API はホストの `127.0.0.1:8080`、PostgreSQL は `127.0.0.1:5432` で利用できます。ホスト側のポートは `BACKEND_PORT` と `POSTGRES_PORT` で変更できます。住民と郵便番号のデータは `postgres-data`、給付状態とモック決済の状態は `backend-data` に永続化します。PostgreSQL の Compose 設定はローカル実演用です。

### 郵便番号から居住エリアを登録

[HeartRails Geo API](https://geoapi.heartrails.com/api.html#postal) の `searchByPostal` に郵便番号を渡し、町域名と代表点の緯度・経度を取得します。対応する町域・代表点は PostgreSQL の `postal_areas` に、住民 ID・郵便番号・年齢・性別・受取ウォレットは `residents` に保存します。API は起動時に取り込んだデータを読み込みます。

郵便番号で特定できる位置の粒度は町域です。API が同じ町域について複数の代表点を返した場合、すべて浸水範囲内なら被害レベル 2、すべて範囲外ならレベル 0 と判定します。内外が混在する場合は給付対象から保留し、判定記録に `LocationUncertain` を残します。郵便番号が複数の町域に対応する場合や代表点が見つからない場合、取り込みはエラーになります。

デモ住民は `demo-residents.json` に郵便番号で定義しています。荒川水系の洪水再生は、川越市下老袋（350-0848）の住民Aと鴨田（350-0844）の住民Bで判定が分かれる構成です。初回取り込みには HeartRails Geo API への接続が必要です。外部 API に送る住民データは郵便番号だけです。

出典：「位置参照情報ダウンロードサービス」（国土交通省）を加工して作成

登録内容を更新する場合は、同形式の JSON を用意します。住民 ID が既存なら上書きします。デモ認証トークンは `demo-<住民ID>` です。

```sh
docker compose run --rm -v "$PWD/residents.json:/input/residents.json:ro" \
  resident-import resident-import -file /input/residents.json
docker compose restart backend
```

#### ホストから Go を実行する場合

```sh
docker compose up -d --wait postgres
export DATABASE_URL='postgres://grants:grants@127.0.0.1:5432/grants?sslmode=disable'
go run ./cmd/resident-import -if-empty
go run .
```

ホスト実行時の給付状態の既定値は `demo-data/state.json`、モック決済の状態は `demo-data/state.json.settlement` です。

Vite の開発プロキシは `/api` を付けたまま転送します。Echo では `/api/me/grants` のようなプロキシ経由のパスと、`/me/grants` のような直接呼び出し用のパスをどちらも使えます。

`Authorization: Bearer demo-municipality` を付けて `POST /demo/flood/replay` を呼ぶと、デモの洪水を登録できます。被支援者は `Authorization: Bearer demo-resident-a` を付けて `GET /me/grants` を呼び、受取可能な `grant_id` を `POST /accept` に渡します。寄付元は `demo-municipality` または `demo-npo` を使って、自分に閲覧権限のある寄付の詳細とダッシュボードを開けます。

### XRPL Testnet

給付 API と決済アダプターを同じプロセスで起動するには、前節の `DATABASE_URL` と住民の取り込みに加えて、以下を設定し、ホストの `backend` で `go run .` を実行します。Docker 側の `backend` を起動済みの場合は先に `docker compose stop backend` でポートを空けます。Testnet モードは `127.0.0.1:8080` で待ち受けます。

| 環境変数 | 設定 |
| --- | --- |
| `XRPL_SETTLEMENT_MODE` | `testnet` |
| `XRPL_SETTLEMENT_SEEDS` | 資金元の Testnet シードの JSON 配列 |
| `XRPL_WALLET_CONFIG` | 公開アドレス設定 JSON のパス |
| `XRPL_API_STATE` | Testnet 専用の給付 API 状態ファイル |
| `XRPL_SETTLEMENT_STATE` | 決済ジャーナルのパス。既定値は `demo-data/escrow.json` |

公開アドレス設定には `donors`（`municipality`、`npo`、`municipal-pool` ごとの `wallet` と文字列の `budget`）と `residents`（`resident-a`、`resident-b` のウォレット）を指定します。資金元には XRP と Testnet RLUSD を用意し、受取先には対応する RLUSD トラストラインを設定します。`go run ./cmd/settlement check` で取引を送信せずに設定を確認できます。

給付 API の状態と決済ジャーナルには異なるパスを指定し、再起動後も同じ組を使います。決済ジャーナルには暗号条件の秘密値が含まれるため、アクセスを制限して Git の管理対象から外してください。

取消取引の有効期限が切れ、対象の台帳範囲に取引が存在しないと確認できた場合は、同じ給付枠に対して新しい取消取引を作成します。台帳で失敗が確定した場合、枠は `refund_pending` に残り、寄付元は `GET /donations/{donation_id}/transactions` の `failure_reason` で理由を確認できます。予算の予約は取消が成功確定した時点で解除します。

既存の分離起動では、`XRPL_SETTLEMENT_MODE` を未設定にし、`go run ./cmd/settlement` でアダプターを起動してから、API に `XRPL_SETTLEMENT_URL=http://127.0.0.1:8090` を設定します。`XRPL_SETTLEMENT_TOKEN` を使う場合は両プロセスに同じ値を設定します。同一プロセスに移行する場合は分離起動を停止して URL を解除し、既存の状態ファイルを引き継ぎます。
