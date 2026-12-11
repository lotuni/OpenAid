# バックエンド

## Docker Compose で起動

`backend` ディレクトリで実行します。PostgreSQL、デモ住民の初回取り込み、Echo API が順に起動します。

```sh
docker compose up --build -d
curl -fsS http://127.0.0.1:8080/
```

API はホストの `127.0.0.1:8080`、PostgreSQL は `127.0.0.1:5432` で利用できます。ホスト側のポートは `BACKEND_PORT` と `POSTGRES_PORT` で変更できます。住民と郵便番号のデータは `postgres-data`、給付状態とモック決済の状態は `backend-data` に永続化します。PostgreSQL の Compose 設定はローカル実演用です。

### 住民と住宅の座標を登録

[HeartRails Geo API](https://geoapi.heartrails.com/api.html#postal) の `searchByPostal` で町域名と代表点を取得し、PostgreSQL の `postal_areas` に保存します。住民 ID・郵便番号・年齢・性別・受取ウォレットは `residents` に、住宅の座標は住民 ID に紐づく `resident_homes` に保存します。API は起動時に PostgreSQL から読み込みます。

給付判定には、住宅ごとに登録した座標（`home.latitude`、`home.longitude`）と浸水 GeoJSON を使います。住宅が浸水範囲の内側にあれば被害レベル 2 となり、給付条件の審査対象になります。範囲外、境界上、位置未登録の住宅は給付枠を作成しません。郵便番号の代表点は町域情報として保存します。既存の町域単位の判定記録も、新しい給付枠の作成には使用しません。

Compose の初回起動では、川越市が公表した 2026 年 12 月 1 日時点の町字別人口を使い、人口のある 234 町字に計 353,163 人の架空住民を生成します。複数の地区に分かれた同じ町字は合算し、再掲分は除きます。人口の入力は [`kawagoe-population.json`](cmd/resident-import/kawagoe-population.json) に収録しています。[川越市の町字別人口](https://www.city.kawagoe.saitama.jp/shisei/tokei/1007912/1007916.html)

各町字の男女別人数と、市全体の各歳・男女別人数を公表値に合わせます。年齢は同じ性別の住民間で再現可能な順序で割り当てます。100 歳以上は `age = 100`、性別不詳は `sex = 'unknown'` として保存します。年齢別人口の入力は [`kawagoe-ages.json`](cmd/resident-import/kawagoe-ages.json) に収録しています。[川越市の年齢別・男女別人口](https://www.city.kawagoe.saitama.jp/shisei/tokei/1007912/1007917.html)

`demo-residents.json` の架空住宅 A・B は、鴨田（350-0844）の人口に含まれます。生成した他の住民は住宅座標が未登録です。2019 年の浸水 GeoJSON を再生すると、約 44 m 離れた住宅 A と B のうち、範囲内の A に緊急支援枠が作られます。`-kawagoe-demo` では収録済みの郵便番号と代表点を使います。通常の JSON 取り込みでは、郵便番号を HeartRails Geo API に送ります。

出典：[日本郵便の郵便番号データ](https://www.post.japanpost.jp/service/search/zipcode/download/utf-zip.html)、[Geolonia 住所データ](https://geolonia.github.io/japanese-addresses/)、[CODH 国勢調査町丁・字等別境界データセット](https://geoshape.ex.nii.ac.jp/ka/resource/11201.html)（e-Stat の令和 2 年国勢調査を加工）

出典：「位置参照情報ダウンロードサービス」（国土交通省）を加工して作成

既存のデモ DB に町字別の配分を取り込むには、同じ住民 ID で再生成してから API を再起動します。

```sh
docker compose run --build --rm resident-import \
  resident-import -kawagoe-demo -file /opt/grant-api/demo-residents.json
docker compose up --build -d --no-deps --force-recreate backend
```

登録内容を更新する場合は、同形式の JSON を用意します。住民 ID が既存なら上書きし、`home` を省略した住民の住宅座標は削除します。デモ認証トークンは `demo-<住民ID>` です。

```sh
docker compose run --rm -v "$PWD/residents.json:/input/residents.json:ro" \
  resident-import resident-import -file /input/residents.json
docker compose restart backend
```

以前のデモを実行済みの環境で、新しい住宅座標による判定を確認するには、別の Compose プロジェクトで起動します。再生済みの災害は、重複給付を防ぐため再判定せず既存の結果を返します。

```sh
BACKEND_PORT=18084 POSTGRES_PORT=15434 docker compose -p xrpl-house-demo up --build -d
curl -fsS -X POST -H 'Authorization: Bearer demo-municipality' http://127.0.0.1:18084/demo/flood/replay
curl -fsS -H 'Authorization: Bearer demo-resident-a' http://127.0.0.1:18084/me/grants
curl -fsS -H 'Authorization: Bearer demo-resident-b' http://127.0.0.1:18084/me/grants
```

資金拘束のモック照合後、Aの一覧には `claimable` の枠が1件表示され、Bの一覧は空です。

#### ホストから Go を実行する場合

```sh
docker compose up -d --wait postgres
export DATABASE_URL='postgres://grants:grants@127.0.0.1:5432/grants?sslmode=disable'
go run ./cmd/resident-import -if-empty -kawagoe-demo
go run .
```

ホスト実行時の給付状態の既定値は `demo-data/state.json`、モック決済の状態は `demo-data/state.json.settlement` です。

Vite の開発プロキシは `/api` を付けたまま転送します。Echo では `/api/me/grants` のようなプロキシ経由のパスと、`/me/grants` のような直接呼び出し用のパスをどちらも使えます。

`Authorization: Bearer demo-municipality` を付けて `POST /demo/flood/replay` を呼ぶと、デモの洪水を登録できます。被支援者は `Authorization: Bearer demo-resident-a` を付けて `GET /me/grants` を呼び、受取可能な `grant_id` を `POST /accept` に渡します。寄付元は `demo-municipality` または `demo-npo` を使って、自分に閲覧権限のある寄付の詳細とダッシュボードを開けます。

### 100 RLUSD の少人数デモ

[`demo-residents-small.json`](demo-residents-small.json) は、標準の住民 A・B と、川越市の合成住民から選んだ 74 歳の女性と 19 歳の男性の計 4 人です。住宅座標は浸水範囲の内外を検証するために置いた架空の位置です。洪水再生で範囲内の A と 74 歳の住民に 25 RLUSD ずつ、計 50 RLUSD を拘束します。範囲外の 2 人には給付枠がありません。A が受け取り、もう一人が期限まで受け取らなければ、25 RLUSD が緊急支援プールに戻ります。

`backend` ディレクトリで、少人数用の PostgreSQL とモック API を別の Compose プロジェクトで起動します。

```sh
export BACKEND_PORT=18086 POSTGRES_PORT=15436
docker compose -p ft-xrpl-kawagoe-small up -d --wait postgres
docker compose -p ft-xrpl-kawagoe-small run --build --rm \
  -v "$PWD/demo-residents-small.json:/input/residents.json:ro" \
  resident-import resident-import -if-empty -file /input/residents.json
docker compose -p ft-xrpl-kawagoe-small up -d --no-deps backend
curl -fsS -X POST -H 'Authorization: Bearer demo-municipality' http://127.0.0.1:18086/demo/flood/replay
```

通常の受取期限は 24 時間です。`go test ./internal/api -run TestSmallKawagoeFloodDemo` はモックの時計を進め、受取・取消・予算の回復まで検証します。XRPL Testnet でこの住民構成を使う場合は、少人数用 DB と以下の Testnet 用状態ファイルを使い、4 人分の公開アドレスを設定します。予算の一例は `municipal-pool` に 50 RLUSD、`municipality` と `npo` に各 25 RLUSD です。

### 1,000 人の抽出デモ

川越市の合成住民を町字順に並べ、等しい人数の区間から 1 人ずつ抽出します。町字の人口が多いほど抽出される人数が増えます。標準の住民 A・B を含めた計 1,000 人で、抽出元の年齢・性別を使います。抽出住民の住宅座標は、町字の代表点付近に置いた検証用の点です。

`backend` ディレクトリで、専用の PostgreSQL に抽出住民を登録してモック API を起動します。1 人 0.10 RLUSD なら、1,000 人全員が対象になっても、100 RLUSD の緊急支援プールの予算内です。

```sh
export BACKEND_PORT=18087 POSTGRES_PORT=15437 XRPL_FLOOD_GRANT_AMOUNT=0.10
docker compose -p ft-xrpl-kawagoe-1000 up -d --wait postgres
docker compose -p ft-xrpl-kawagoe-1000 run --build --rm resident-import \
  resident-import -kawagoe-sample 1000 -file /opt/grant-api/demo-residents.json
docker compose -p ft-xrpl-kawagoe-1000 up -d --no-deps backend
curl -fsS -X POST -H 'Authorization: Bearer demo-municipality' http://127.0.0.1:18087/demo/flood/replay
```

`XRPL_FLOOD_GRANT_AMOUNT` は、新しい緊急支援枠の 1 人あたり金額です。未指定時は 25 RLUSD です。

### XRPL Testnet

Testnet では専用の PostgreSQL データベースを `DATABASE_URL` に指定し、`go run ./cmd/resident-import -if-empty` で住民 A・B を取り込みます。以下を設定し、ホストの `backend` で `go run .` を実行します。Docker 側の `backend` を起動済みの場合は先に `docker compose stop backend` でポートを空けます。Testnet モードは `127.0.0.1:8080` で待ち受けます。

| 環境変数                | 設定                                                   |
| ----------------------- | ------------------------------------------------------ |
| `XRPL_SETTLEMENT_MODE`  | `testnet`                                              |
| `XRPL_SETTLEMENT_SEEDS` | 資金元の Testnet シードの JSON 配列                    |
| `XRPL_WALLET_CONFIG`    | 公開アドレス設定 JSON のパス                           |
| `XRPL_API_STATE`        | Testnet 専用の給付 API 状態ファイル                    |
| `XRPL_SETTLEMENT_STATE` | 決済ジャーナルのパス。既定値は `demo-data/escrow.json` |

公開アドレス設定には `donors`（`municipality`、`npo`、`municipal-pool` ごとの `wallet` と文字列の `budget`）と `residents`（`resident-a`、`resident-b` と追加した住民のウォレット）を指定します。資金元には XRP と Testnet RLUSD を用意し、受取先には対応する RLUSD トラストラインを設定します。`go run ./cmd/settlement check` で取引を送信せずに設定を確認できます。

給付 API の状態と決済ジャーナルには異なるパスを指定し、再起動後も同じ組を使います。決済ジャーナルには暗号条件の秘密値が含まれるため、アクセスを制限して Git の管理対象から外してください。

取消取引の有効期限が切れ、対象の台帳範囲に取引が存在しないと確認できた場合は、同じ給付枠に対して新しい取消取引を作成します。台帳で失敗が確定した場合、枠は `refund_pending` に残り、寄付元は `GET /donations/{donation_id}/transactions` の `failure_reason` で理由を確認できます。予算の予約は取消が成功確定した時点で解除します。

既存の分離起動では、`XRPL_SETTLEMENT_MODE` を未設定にし、`go run ./cmd/settlement` でアダプターを起動してから、API に `XRPL_SETTLEMENT_URL=http://127.0.0.1:8090` を設定します。`XRPL_SETTLEMENT_TOKEN` を使う場合は両プロセスに同じ値を設定します。同一プロセスに移行する場合は分離起動を停止して URL を解除し、既存の状態ファイルを引き継ぎます。

## 給付 API のエンドポイント

以下のパスはポート 8080 に対するものです。`GET /` を除き、先頭に `/api` を付けても同じハンドラを呼び出せます。リクエストボディがある場合は `Content-Type: application/json` を指定します。日時は RFC 3339 形式、金額は RLUSD 建ての十進文字列です。リソース一覧は `{"items":[...]}` で返し、該当項目がなければ `{"items":[]}` になります。

認証が必要な操作では `Authorization: Bearer <token>` を送ります。

| 利用者   | トークン                                   |
| -------- | ------------------------------------------ |
| 被支援者 | `demo-resident-a` または `demo-resident-b` |
| 自治体   | `demo-municipality`                        |
| NPO      | `demo-npo`                                 |

一般的なエラー応答は `{"message":"..."}` です。状態の保存などに失敗した場合は `500 Internal Server Error` を返します。寄付作成の予算不足時は、エラー応答に試算も含まれます。

### `GET /`

`main` 内のハンドラが `200 OK` でプレーンテキストの `Hello, Echo!` を返します。認証と入力は不要です。

### `GET /me/grants`

`listGrants` が認証された被支援者本人の給付枠を `200 OK` で返します。受付開始済みの枠が対象です。受取可能な枠でも受取期限に達すると、応答の状態は `expired` になります。

各項目は `grant_id`、`project_id`、`project_name`、`donation_id`、`donor_name`、`amount`、`claim_deadline_at`、`status` を持ちます。公開される状態は `claimable`（受取可能）、`processing`（受取処理中）、`received`（受領済み）、`expired`（期限切れ）です。デモの緊急給付で現在の被害条件を満たさない枠は、受取処理中または受領済みの場合に表示されます。被支援者の認証が無効なら `401` です。

### `POST /accept`

`accept` が被支援者本人の受取要求を受け付けます。ボディに `{"grant_id":"grant_..."}` を指定します。対象が受付期間内の `claimable` 状態であれば、状態を `processing` として保存し、`202 Accepted` で給付枠オブジェクトを返します。送金の確定はバックグラウンドで照合され、結果は `GET /me/grants` で確認できます。

- `400` はボディが不正、または `grant_id` が空の場合です。
- `401` は被支援者の認証が無効な場合です。
- `404` は枠が存在しない、他の被支援者の枠、または内部状態が `creating`・`failed` の場合です。
- `409` は期限切れ、受付開始前、受取可能な状態にない、またはデモ緊急給付の被害条件を満たさない場合です。

### `POST /demo/flood/replay`

`replayFlood` が自治体の認証でデモ洪水を登録し、被害判定、24 時間の緊急支援プロジェクト、緊急支援プールからの給付枠を作成します。被害レベル 2 以上の対象者に 1 人あたり `XRPL_FLOOD_GRANT_AMOUNT`（既定値 `25.00`）の RLUSD を予約します。ボディは不要です。

初回は `201 Created`、登録済みの場合は `200 OK` で `{"disaster":{...},"project":{...}}` を返します。オブジェクトの形式は下記の災害一覧とプロジェクト一覧と同じです。自治体の認証が無効なら `401`、緊急支援プールの利用可能額で対象者全員を賄えなければ `409` です。

### `GET /disasters`

`listDisasters` が災害一覧を `200 OK` で返します。認証は不要です。クエリ `region` に地域を指定すると完全一致で絞り込み、省略または空文字の場合は全地域を返します。並び順は未指定です。

各項目の基本フィールドは `id`、`event_id`、`name`、`region`、`observed_at` です。記録に応じて `assessment_status`（`awaiting_inundation`、`assessed`、`cancelled`）、`bulletin_url`、`flood_confirmed_through`、`inundation_source`、`inundation_download`、`inundation_observed_at`、`inundation_archive_member`、`inundation_evidence`（文字列配列）が含まれます。

### `GET /disasters/{disaster_id}/projects`

`listProjects` が指定した災害に紐づく受付中のプロジェクトを、`opens_at` の昇順で `200 OK` として返します。受付中の範囲は `opens_at <= 現在時刻 < closes_at` です。認証は不要です。`disaster_id` が存在しなければ `404` です。

各項目は `id`、`disaster_ids`（文字列配列）、`name`、`creator_id`、`opens_at`、`closes_at` を持ちます。

### `POST /projects`

`createProject` が自治体の認証でプロジェクトを作成します。ボディに `disaster_ids`（既存の災害 ID を 1 件以上含む配列）、空でない `name`、`creator_id`（`municipality`）、`opens_at`、`closes_at` を指定します。開始日時は終了日時より前で、終了日時は未来である必要があります。成功すると `201 Created` で、サーバーが発行した `id` を含むプロジェクトオブジェクトを返します。

- `400` は入力条件を満たさない、または災害 ID が存在しない場合です。
- `401` は自治体の認証が無効な場合です。
- `409` は指定した災害の浸水判定が未完了（`awaiting_inundation`）、または取り消されている（`cancelled`）場合です。

### `POST /donations`

`createDonation` が自治体または NPO の認証で寄付を作成し、対象者の給付枠と予算を予約します。ボディに既存の `project_id`、認証と一致する `donor_id`（`municipality` または `npo`）、`budget`、1 件以上の `policies`、`opens_at`、`closes_at` を指定します。寄付の受付期間はプロジェクトの期間内に収め、開始日時を終了日時より前、終了日時を未来に設定します。

| Policy のフィールド                    | 指定方法                                                         |
| -------------------------------------- | ---------------------------------------------------------------- |
| `grant_amount`                         | 必須。対象者 1 人あたりの金額。                                  |
| `damage_level_from`、`damage_level_to` | 任意。被害レベルの下限・上限。指定できる値は 0〜10 の整数。      |
| `age_from`、`age_to`                   | 任意。年齢の下限・上限。指定できる値は 0 以上の整数。            |
| `sex`                                  | 任意。`female` または `male`。省略または空文字で性別を問わない。 |

`budget` と `grant_amount` は `0.01` 以上 `100000000.00` 以下で、小数部は最大 2 桁の文字列です。上下限は境界値を含み、両方指定するときは下限が上限以下になるように設定します。省略または `null` の境界は適用されません。年齢を問わない場合は `age_from` と `age_to` を両方省略するか、両方に `null` を指定します。

対象者には、プロジェクト内の災害で住宅が浸水範囲に入っているという判定記録が必要です。ルール内の条件はすべて満たす必要があり、複数のルールや災害で該当した場合は最高額を 1 人分として採用します。以下は年齢を問わず、被害レベル 2 以上に `25.00` RLUSD を割り当てる例です。実際に送信するときは、作成済みのプロジェクト ID とその受付期間内の日時を使います。

```json
{
  "project_id": "project_arakawa_emergency",
  "donor_id": "municipality",
  "budget": "100.00",
  "policies": [
    {
      "grant_amount": "25.00",
      "damage_level_from": 2
    }
  ],
  "opens_at": "2026-12-11T10:00:00+09:00",
  "closes_at": "2026-12-12T10:00:00+09:00"
}
```

- `201 Created` は予約を保存した結果です。入力フィールドに加えて `id`、`eligible_number`（対象人数）、`planned_budget`（給付予定総額）、`donated_number`（作成直後は 0）、`used_budget`（作成直後は予約額）を返します。
- `200 OK` はクエリに `preview=true` を指定したときの試算結果です。予約は作成せず、`id` は省略され、`used_budget` は `"0.00"` です。
- `400` はボディ、金額、Policy、受付期間が不正な場合です。`401` は寄付元の認証が無効、`403` は `donor_id` が認証と不一致、`404` はプロジェクトが存在しない場合です。
- `409` は給付予定総額が寄付の予算または寄付元の利用可能額を超えた場合です。試算と `message` を返します。この予算チェックはプレビューにも適用されます。

### `GET /projects/{project_id}/donations`

`listProjectDonations` が指定したプロジェクトの寄付を受付状態に関係なく `200 OK` で返します。認証は不要です。各項目は `id`、`project_id`、`donor_id`、`donor_name`、`opens_at`、`closes_at` を持ちます。`opens_at` の昇順で、同時刻の場合は `id` の昇順です。プロジェクトが存在しなければ `404` です。

### `GET /donations/{donation_id}`

`getDonation` が寄付詳細を `200 OK` で返します。自治体と NPO は自分の寄付を閲覧でき、自治体は緊急支援プール（`municipal-pool`）の寄付も閲覧できます。寄付元の認証が無効なら `401`、寄付が存在しないか閲覧権限がなければ `404` です。この権限とエラーはダッシュボードと取引一覧にも共通します。

応答は寄付作成時と同じフィールドを持ちます。`eligible_number` と `planned_budget` は登録時の対象人数と給付予定総額、`donated_number` はエスクロー作成の成功が確定した枠数、`used_budget` は現在の予約分と支払済み分の合計です。作成が確定せず失敗した枠と、取消の成功が確定した枠は使用額から外れます。

### `GET /donations/{donation_id}/dashboard`

`donationDashboard` が指定した寄付 1 件の進捗を `200 OK` で返します。応答には `donation_id`、`project_id`、`donor_id`、`as_of`（集計時刻）、`budget`、`used_budget`、`totals` が含まれます。認証と閲覧権限のエラーは寄付詳細と同じです。

`totals` は下表の 5 キーを常に持ち、それぞれ給付枠数 `count` と合計額 `amount` を返します。該当枠がない区分は `{"count":0,"amount":"0.00"}` です。資金拘束の確定前や受付開始前など、どの区分にも当てはまらない枠は集計から外れます。

| 区分             | 集計する給付枠                                                   |
| ---------------- | ---------------------------------------------------------------- |
| `claimable`      | エスクロー作成が確定し、受付期間内で受取可能。                   |
| `processing`     | 受取要求を受け付け、結果を確認中。                               |
| `received`       | 受取取引の成功が確定。                                           |
| `refund_pending` | エスクロー作成が確定した期限切れの未受領枠で、取消成功の確定前。 |
| `refunded`       | 取消取引の成功が確定。                                           |

### `GET /donations/{donation_id}/transactions`

`donationTransactions` が指定した寄付の給付枠について、照合処理で記録済みの操作を `200 OK` で返します。各項目は `grant_id`、`operation`（`create`、`claim`、`refund`）、`status`（`pending`、`succeeded`、`failed`）、`tx_hash`、`escrow_owner`、`escrow_sequence` を持ちます。失敗理由がある場合は `failure_reason` も返します。

認証と閲覧権限のエラーは寄付詳細と同じです。項目が存在する場合は決済サービスを照会し、取引の再送を行わずに状態と取引情報を取得します。照会機能がない、または取引情報を取得できない場合は `503 Service Unavailable` です。

### `GET /donors/me/summary`

`donorSummary` が認証された寄付元の予算残高と地域別集計を `200 OK` で返します。自治体の場合は自治体の資金元と緊急支援プールの 2 件、NPO の場合は NPO の資金元 1 件を返します。寄付元の認証が無効なら `401` です。

各項目は `donor_id`、`available_budget`（予算から使用中の額を引いた利用可能額）、`regions` を持ちます。地域別の項目は `region`、`received_count`、`received_amount`、`refunded_count`、`refunded_amount` で、受取・取消の成功が確定した取引をそれぞれ集計し、`region` の昇順で返します。

## 分離起動時の決済 API エンドポイント

`go run ./cmd/settlement` で分離起動した場合、給付 API は `127.0.0.1:8090` の以下のルートを使用します。`XRPL_SETTLEMENT_TOKEN` が設定されている場合は、全ルートで `Authorization: Bearer <token>` が必要です。未指定または不一致なら `401 Unauthorized` です。同一プロセス構成では給付 API が決済サービスを直接呼び出します。決済 API の GET ルートは Go の HTTP ルーターで HEAD にも対応します。

`{id}` は給付枠の `grant_id` です。各操作は給付枠 ID と操作名をキーに記録されます。同じ要求の再試行では記録済みの操作を照合します。取消については、期限切れの取引が台帳に存在しないと確認した場合に限り、再試行で代替取引を作成することがあります。

各ルートの正常応答は `200 OK` の JSON で、`escrow`（`owner` と `sequence`）、操作の `tx_hash`、`status`、`failure_reason` を返します。`status` は `pending`（確定待ち）、`succeeded`（成功確定）、`failed`（失敗確定）のいずれかで、失敗理由がなければ `failure_reason` は空文字です。HTTP エラー本文はプレーンテキストです。決済サービスや台帳への接続などで一時的なエラーが起きた場合は `503 Service Unavailable` を返します。

| メソッドとパス                            | 呼び出す関数   | 入力と動作                                                                                                                                            | 主なエラー                                                                                                                           |
| ----------------------------------------- | -------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `PUT /v1/grants/{id}/create`              | `CreateEscrow` | JSON に `grant_id`、`funding_wallet`、`recipient_wallet`、`amount_rlusd`、`claim_deadline_at` を指定。資金元から受取先へのエスクローを作成する。      | `400` は不正なボディや給付条件。`409` は同じ ID に登録済みの条件と異なる、または操作を開始できない場合。                             |
| `PUT /v1/grants/{id}/claim`               | `ClaimEscrow`  | ボディ不要。作成成功が確定したエスクローの受取取引を、受取期限より前に開始する。                                                                      | `404` は給付枠が未登録。`409` は作成未確定、期限切れ、取消操作があるなど、受取を開始できない場合。                                   |
| `PUT /v1/grants/{id}/refund`              | `RefundEscrow` | ボディ不要。作成成功が確定した未受領のエスクローを、確定台帳の終了時刻が受取期限を過ぎた後に取り消す。                                                | `404` は給付枠が未登録。`409` は作成未確定、確定台帳の終了時刻が期限以下、受取の確定待ちまたは成功済みなど、取消を開始できない場合。 |
| `GET /v1/grants/{id}/{operation}`         | `Lookup`       | ボディ不要。`operation` に `create`、`claim`、`refund` のいずれかを指定して記録済みの操作を照合する。必要に応じて既存の署名済み取引を台帳に再送する。 | `404` は未記録の操作または未対応の操作名。                                                                                           |
| `GET /v1/grants/{id}/{operation}/inspect` | `Inspect`      | ボディ不要。`Lookup` と同じ操作名を使用する。取引を再送せずに照合し、対応する操作では `X-Settlement-Inspection: true` ヘッダーを返す。                | `404` は未記録の操作または未対応の操作名。`501` は決済サービスが `Inspect` を提供しない場合。                                        |

`create` のボディは最大 8192 バイトの JSON オブジェクト 1 個です。未知のフィールドは拒否され、`grant_id` はパスの ID と一致する必要があります。Testnet アダプターは、登録済みの署名用資金元、有効な受取先の XRPL クラシックアドレス、互いに異なる資金元と受取先、正の十進文字列の金額、未来かつ台帳で表現できる受取期限を要求します。金額の整数部は最大 16 桁、小数部は最大 2 桁です。整数部が 0 の場合を除き、先頭に 0 は付けられません。
