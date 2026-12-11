# ft_xrpl2026

## バックエンドの起動

`backend` で `go run .` を実行すると、Echo API と照合処理がポート 8080 で起動します。標準設定では永続モックが XRPL の確定を再現します。状態は `demo-data/state.json` と `demo-data/state.json.settlement` に保存されます。

Vite の開発プロキシは `/api` を付けたまま転送します。Echo では `/api/me/grants` のようなプロキシ経由のパスと、`/me/grants` のような直接呼び出し用のパスをどちらも使えます。

`Authorization: Bearer demo-municipality` を付けて `POST /demo/flood/replay` を呼ぶと、デモの洪水を登録できます。被支援者は `Authorization: Bearer demo-resident-a` を付けて `GET /me/grants` を呼び、受取可能な `grant_id` を `POST /accept` に渡します。寄付元は `demo-municipality` または `demo-npo` を使って、自分に閲覧権限のある寄付の詳細とダッシュボードを開けます。

### XRPL Testnet

給付 API と決済アダプターを同じプロセスで起動するには、以下を設定して `backend` で `go run .` を実行します。Testnet モードは `127.0.0.1:8080` で待ち受けます。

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
