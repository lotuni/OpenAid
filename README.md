# ft_xrpl2026

## 給付APIと決済の接続

給付APIが寄付元ごとの割当を作るたびに `grant_id` を発行します。同じ住民でも、自治体とNPOからの割当は別々のIDを持ちます。

XRPLアダプターのGoインターフェースは [settlement.Service](backend/internal/settlement/service.go) です。

| 操作 | 入力 | 結果 |
| --- | --- | --- |
| `CreateEscrow` | 給付枠ID、資金元ウォレット、受取ウォレット、RLUSDの十進文字列、受取期限 | エスクローの作成元・シーケンス、取引ハッシュ、取引状態 |
| `ClaimEscrow` / `RefundEscrow` | 給付枠ID | 同じ形式で送金・取消の取引結果 |
| `Lookup` | 給付枠ID、操作 | 記録済みの結果。未送信を確認できた場合のみ `settlement.ErrNotFound` |

期限は排他的です。取引状態は `pending`、`succeeded`、`failed` のいずれかで、`succeeded` は台帳での成功確定を表します。同じ給付枠IDと操作の再送は記録済みの結果を返します。通信エラーからの復旧時は、再送する前に `Lookup` で照合します。

決済モックを単独で確認するには次を実行します。

```sh
cd backend
go test -v ./internal/settlement
```

## 住民向けAPIのローカルデモ

```sh
cd backend
go run .
```

別のターミナルで起動を確認し、架空の住民Aで一覧を取得します。住民Bのトークンは `demo-resident-b` です。

```sh
curl http://localhost:8080/
curl -sS -H 'Authorization: Bearer demo-resident-a' http://localhost:8080/me/grants
```

一覧で `claimable` の `grant_id` を選んで受取を要求します。受付は `202 Accepted` と `processing` を返し、数秒後の一覧で `received` を確認できます。

```sh
curl -i -H 'Authorization: Bearer demo-resident-a' -H 'Content-Type: application/json' \
  -d '{"grant_id":"<一覧のgrant_id>"}' http://localhost:8080/accept
```

本人の枠がない場合は `{"items":[]}` を返します。別の住民の枠は `404`、期限切れや受付済みの枠は `409`、模擬認証なしでは `401` になります。デモの認証トークンはローカル動作確認専用です。

## 洪水電文の再生と本支援の作成

起動直後の新規データには給付枠がありません。模擬自治体トークンで荒川水系のサンプル電文を再生します。緊急プロジェクトが作成され、事前プールから同じ町内の架空住民2人にそれぞれ `25.00` RLUSD が割り当てられます。再度実行すると登録済みの災害とプロジェクトが返ります。

```sh
curl -sS -X POST -H 'Authorization: Bearer demo-municipality' http://localhost:8080/demo/flood/replay
curl -sS -G --data-urlencode 'region=東京都' http://localhost:8080/disasters
curl -sS http://localhost:8080/disasters/disaster_arakawa_flood/projects
```

本支援は自治体トークンで `POST /projects` を呼び出します。本文に `disaster_ids`、`name`、`creator_id`（`municipality`）、RFC 3339形式の `opens_at` と `closes_at` を指定します。

プロジェクト内の寄付一覧は `GET /projects/{project_id}/donations` で取得します。認証なしで呼び出せます。各項目には `id`、`project_id`、`donor_id`、`donor_name`、`opens_at`、`closes_at` があり、受付開始日時の昇順で返ります。寄付が0件なら `200 OK` と `{"items":[]}`、プロジェクトが見つからなければ `404` です。予算や給付条件は寄付元向けの個別取得APIで確認します。

```sh
curl -sS http://localhost:8080/projects/project_arakawa_emergency/donations
```

作成したプロジェクトのIDで、自治体またはNPOが `POST /donations?preview=true` を呼び出すと、対象人数の `eligible_number` と必要額の `planned_budget` を確認できます。同じ本文を `POST /donations` に送ると予算の予約と給付枠の作成が一緒に保存され、ワーカーが決済を開始します。 `GET /donations/{donation_id}` で予約・使用額の `used_budget` と資金拘束が確定した件数の `donated_number` を取得できます。

自治体の模擬トークンは `demo-municipality`、NPOの模擬トークンは `demo-npo` です。本文例のプロジェクトIDと日時は作成したプロジェクトの支援期間に合わせます。

```json
{
  "project_id": "<本支援プロジェクトのid>",
  "donor_id": "municipality",
  "budget": "100.00",
  "policies": [
    {"grant_amount": "40.00", "damage_level_from": 2},
    {"grant_amount": "50.00", "damage_level_from": 2, "age_from": 40}
  ],
  "opens_at": "2026-12-11T10:00:00+09:00",
  "closes_at": "2026-12-12T10:00:00+09:00"
}
```

同じ町内の住民Aは浸水推定範囲内（被害レベル2）、住民Bは範囲外（レベル0）です。寄付条件の `damage_level_from` と `damage_level_to` は `0`〜`10` の整数で、上下限を含みます。範囲外の値や上下限が逆の指定には `400` を返します。条件に複数一致した住民には最大の `grant_amount` を適用します。`sex` には `female` または `male` を指定できます。省略した条件は対象を絞りません。全対象者を賄えない場合は `409` を返し、割当は作成しません。

給付枠・資金元・期限・決済の状態と判定に用いた架空の住宅座標・根拠・時刻は、既定で `backend/demo-data/state.json` に保存されます。決済モックの取引情報は同じパスに `.settlement` を付けた決済アダプター用ファイルに保存されます。旧形式のアプリ状態ファイルは、起動時に状態を引き継ぎ、取引識別子を除いた形式に更新します。別のデモデータを使うには `XRPL_API_STATE` に別のパスを指定し、各パスにつきサーバー1プロセスで動かします。

## 失効・還流と寄付元別の確認

短い `closes_at` で別の寄付を作成し、受取をせずに期限を過ぎると、住民向け一覧では `expired` になり受取要求は `409` を返します。取消が処理中の間は予算が予約され、成功確定後に同じ資金元の利用可能額へ戻ります。

```sh
curl -sS -H 'Authorization: Bearer demo-npo' http://localhost:8080/donors/me/summary
curl -sS -H 'Authorization: Bearer demo-npo' 'http://localhost:8080/donations/<寄付ID>/transactions'
```

`GET /donations/{donation_id}/dashboard` は、指定した寄付の予算、使用額、集計時刻、給付の5区分ごとの件数とRLUSD額を返します。 `/donors/me/summary` は資金元ごとに `available_budget` と地域別の支払・還流件数およびRLUSD額を返します。自治体は本支援と緊急支援プールの内訳をそれぞれ確認できます。 `/donations/{donation_id}/transactions` は、決済アダプターに照会した作成、送金、取消の状態、取引ハッシュ、エスクローの作成元とシーケンスを返します。照会できない場合は `503 Service Unavailable` を返します。

自治体とNPOから住民Aへの送金2件、別枠の期限切れ、取消確定後の予算還流、取引ハッシュを一括で確認するには次を実行します。このテストでは決済モックと操作可能な時計を使います。

```sh
cd backend
go test -v ./internal/api -run 'TestTwoDonorsAndExpiredGrantRefund|TestClaimTimeoutReconcilesBeforeRetry'
```

## XRPL Testnetアダプターへの接続

Bのアダプターを起動し、決済URL、ウォレット設定ファイル、Testnet専用の状態ファイルを指定します。既定では決済モックが動作します。アダプター接続時のAPIは、模擬認証での実演に使うため `127.0.0.1:8080` で待ち受けます。

```sh
cd backend
XRPL_SETTLEMENT_URL=http://localhost:8090 \
XRPL_WALLET_CONFIG=/path/to/testnet-wallets.json \
XRPL_API_STATE=demo-data/testnet.json \
go run .
```

ウォレット設定例の値を資金と設定を用意したTestnetの公開アドレスに置き換えます。 `budget` はAPIが割当に使用できる上限です。署名はBのアダプターで行います。必要に応じて `XRPL_SETTLEMENT_TOKEN` にアダプターのBearerトークンを指定します。

```json
{
  "donors": {
    "municipal-pool": {"wallet":"<Testnet公開アドレス>", "budget":"100.00"},
    "municipality": {"wallet":"<Testnet公開アドレス>", "budget":"1000.00"},
    "npo": {"wallet":"<Testnet公開アドレス>", "budget":"1000.00"}
  },
  "residents": {
    "resident-a":"<Testnet公開アドレス>",
    "resident-b":"<Testnet公開アドレス>"
  }
}
```

別プロセスで動くアダプター向けのHTTP契約は次のとおりです。同じGoプロセスに組み込む場合、`api.NewConnected` は `settlement.Service` の実装を受け取ります。

- `PUT /v1/grants/{grant_id}/create` のJSON本文は `grant_id`、`funding_wallet`、`recipient_wallet`、`amount_rlusd`、`claim_deadline_at` です。
- `PUT /v1/grants/{grant_id}/claim` と `PUT /v1/grants/{grant_id}/refund` はパスで給付枠を指定します。
- `GET /v1/grants/{grant_id}/{operation}` で記録済みの状態を照合します。アダプターが未送信を確認できた場合のみ `404` を返します。タイムアウトなどで未送信か判断できない場合はエラーを返します。
- 各成功応答は `{"escrow":{"owner":"r…","sequence":123},"tx_hash":"…","status":"succeeded","failure_reason":""}` の形式です。`succeeded` は台帳確定後に返します。既に記録済みの同じ枠・操作の要求はその結果を再利用します。

Testnet実演では、洪水電文の再生、本支援の作成、自治体とNPOによる住民Aへの支給、別の短期限枠の失効を順に実施します。取引一覧のそれぞれのハッシュをTestnet上で照合し、ドナー集計の支払と還流を確認します。現時点の確認は決済モックまでです。

### 取引ハッシュを台帳と照合する

実演では住民Aだけが該当する条件で、自治体の受取枠、NPOの受取枠、短期限の取消枠をそれぞれ1件ずつ作ります。各寄付の `GET /donations/{donation_id}/transactions` の応答を、寄付元のトークンを使って別々のJSONファイルに保存します。短期限の枠は自治体またはNPOの寄付として用意します。

```sh
cd backend
python3 scripts/verify_testnet.py \
  --rpc "$XRPL_TESTNET_RPC" --wallet-config "$XRPL_WALLET_CONFIG" \
  --issuer "$XRPL_TESTNET_RLUSD_ISSUER" \
  --municipality /tmp/municipality-transactions.json 40.00 \
  --npo /tmp/npo-transactions.json 30.00 \
  --refund /tmp/refund-transactions.json 10.00 --refund-donor npo
```

金額と取消元は実演に合わせます。コマンドは照合だけを行い、XRPLの [`tx` API](https://xrpl.org/docs/references/http-websocket-apis/public-api-methods/transaction-methods/tx) が返す確定状態と結果コードを確認します。資金元、受取先、RLUSDの発行元と金額に加え、各送金・取消が対応する作成取引のエスクローを参照していることを検証します。

### Testnetの発行元を接続前に確認する

RLUSDのようなトラストライン型トークンをエスクローに入れるには、Testnetで `TokenEscrow` が有効で、Bが使用する発行元の `account_flags.allowTrustLineLocking` が `true` である必要があります。 [XRPLのEscrowCreate仕様](https://xrpl.org/docs/references/protocol/transactions/types/escrowcreate)

```sh
curl -fsS -H 'Content-Type: application/json' "$XRPL_TESTNET_RPC" \
  -d '{"method":"feature","params":[{"feature":"TokenEscrow"}]}'
jq -n --arg account "$XRPL_TESTNET_RLUSD_ISSUER" \
  '{method:"account_info",params:[{account:$account,ledger_index:"validated",api_version:2}]}' |
  curl -fsS -H 'Content-Type: application/json' "$XRPL_TESTNET_RPC" --data-binary @-
```

`feature` の `enabled` と、`account_info` の `result.validated` および `result.account_flags.allowTrustLineLocking` がいずれも `true` であることを確認してから実演を開始します。
