## アーキテクチャ

### フロントエンド

React.ts(CSR)

### バックエンド

Echo (Go) のモノリス。給付 API は給付枠と予算予約を永続化し、バックグラウンドの照合処理が同じ給付枠 ID で決済を進める。デモではモック、Testnet では XRPL アダプターを同じ決済インターフェースから呼び出す。

### システム構成

```mermaid
flowchart TD
    A["Disaster<br/>災害の検出・登録"]

    A --> B["Project<br/>緊急支援・自動作成"]
    A --> C["Project<br/>本支援・管理者作成"]

    B --> D
    C --> D

    subgraph D["Donation"]
        E["支援予算・支援期間の設定"]
        F["Policy<br/>被害レベル・年齢・性別・支援金額"]
        E --> F
    end

    D --> G["EscrowCreate<br/>被支援者ごとの支援資金の拘束"]
    G --> H["Accept<br/>POST /accept"]
    H --> I["EscrowFinish<br/>XRPL上での支援金の送金"]
```

API interface(フロントエンドとバックエンド)

`GET /disasters/{disaster_id}/projects`

災害に紐づく、現在立ち上がっているプロジェクトの一覧表示

`GET /disasters`

クエリパラメータ
region

災害一覧

`POST /projects`

プロジェクトの作成を行う

```json
{
	"disaster_ids",
	"name",
	"creator_id",
	"opens_at",
	"closes_at"
}
```

`POST /donations`

寄付の作成を行う。

**donations**

```json
{
	"project_id",
	"donor_id",
	"budget",
	"policies",
	"opens_at",
	"closes_at"
}
```

**policy**

```json
{
	"grant_amount",
	"damage_level_from",
	"damage_level_to",
	"age_from",
	"age_to",
	"sex",
}
```

`grant_amount` は給付枠1件の金額を表す RLUSD 建ての十進文字列。

`damage_level_from` と `damage_level_to` は省略可能で、指定する場合は `0`〜`10` の整数とする。上下限を含み、両方を指定するときは下限が上限以下であること。範囲外の値や逆順は `400 Bad Request` を返す。

`GET /projects/{project_id}/donations`

指定したプロジェクトに属する寄付の一覧を取得する。フロントエンドは各項目の `id` を `donation_id` として、寄付詳細や寄付ダッシュボードを開く。

- 認証は不要。受付前・受付中・受付終了の寄付を含む。
- `200 OK` で `items` を返す。受付開始日時（`opens_at`）の昇順とし、同じ日時の場合は寄付ID（`id`）の昇順とする。日時はRFC 3339形式。
- プロジェクトに寄付がなければ `200 OK` と `{"items":[]}`、プロジェクトが存在しなければ `404 Not Found` を返す。
- 予算と給付条件は、閲覧権限がある寄付元が `GET /donations/{donation_id}` で取得する。

```json
{
  "items": [
    {
      "id": "donation_arakawa_pool",
      "project_id": "project_arakawa_emergency",
      "donor_id": "municipal-pool",
      "donor_name": "自治体緊急支援プール",
      "opens_at": "2026-12-11T10:00:00+09:00",
      "closes_at": "2026-12-12T10:00:00+09:00"
    }
  ]
}
```

`GET /donations/{donation_id}`

寄付の詳細の取得

寄付元の認証がなければ `401 Unauthorized`、寄付が存在しない場合または閲覧権限がない場合は `404 Not Found` を返す。

```json
{
	"id",
	"project_id",
	"donor_id",
	"budget",
	"policies",
	"opens_at",
	"closes_at",
	"donated_number",
	"used_budget"
}
```

`GET /donations/{donation_id}/dashboard`

寄付元のダッシュボードで、指定した寄付1件の予算と給付進捗を表示する。応答は集計時点のスナップショットとし、同じプロジェクト内の他の寄付を集計に含めない。

- 閲覧権限は `GET /donations/{donation_id}` と同じ。認証がなければ `401 Unauthorized`、寄付が存在しない場合または閲覧権限がない場合は `404 Not Found` を返す。
- `as_of` はAPIが集計した時点のRFC 3339形式の日時。個別の取引が台帳で確定した日時とは区別する。
- `budget` は寄付の予算、`used_budget` は予約中または支払済みで現在予算を使用している額。資金拘束が確定した未受領枠は、期限切れ後の取消が成功した時点で予約を解除する。
- `totals` の各 `count` は給付枠数、`amount` は該当する給付枠の金額の合計。金額はすべてRLUSD建ての十進文字列とし、該当枠がない区分も `{"count":0,"amount":"0.00"}` を返す。
- 集計に住宅座標・住所・受取ウォレット・取引ハッシュを含めない。

| 区分             | 集計する給付枠                                                                   |
| ---------------- | -------------------------------------------------------------------------------- |
| `claimable`      | 資金拘束が確定し、受付期間内で受取可能                                           |
| `processing`     | 受取要求を受け付け、送金の結果を照合中                                           |
| `received`       | 送金の成功が確定                                                                 |
| `refund_pending` | 資金拘束が確定した未受領枠で、期限切れ後の取消を待っているか、取消の結果を照合中 |
| `refunded`       | 取消の成功が確定                                                                 |

送金が処理中の枠は、期限を過ぎても結果が確定するまでは `processing` に含める。決済の成功確定を確認してから支払・還流の実績に計上する。

```json
{
  "donation_id": "donation_001",
  "project_id": "project_001",
  "donor_id": "municipality",
  "as_of": "2026-12-11T10:15:00+09:00",
  "budget": "150.00",
  "used_budget": "100.00",
  "totals": {
    "claimable": { "count": 2, "amount": "40.00" },
    "processing": { "count": 1, "amount": "20.00" },
    "received": { "count": 1, "amount": "20.00" },
    "refund_pending": { "count": 1, "amount": "20.00" },
    "refunded": { "count": 1, "amount": "20.00" }
  }
}
```

### 決済情報の保存方針

- アプリのデータベースには、給付枠IDと寄付IDの対応、給付額、予算の予約、受取期限、給付枠の現在状態など、支援の処理と集計に必要な情報を保存する。ダッシュボードはこれらの給付枠の状態から集計する。
- 個々のXRPL取引のハッシュ、エスクロー識別子、取引本文、台帳メタデータは、アプリのデータベースに永続化しない。確定結果はXRPL台帳を参照し、アプリには処理を進めるための給付枠の状態を反映する。
- タイムアウトや再起動からの復旧時は、給付枠IDと操作で決済アダプターに照会してから再送を判断する。台帳で取引を見つけられないだけでは未送信と判断せず、照合不能な場合は処理中として扱う。

== 被支援者のUI ==

`GET /me/grants`

認証済みの被支援者に割り当てられた給付枠を取得する。給付枠がない場合は `200 OK` と空の `items` を返す。`amount` は RLUSD 建ての金額を表す文字列とする。

```json
{
  "items": [
    {
      "grant_id": "grant_001",
      "project_id": "project_001",
      "project_name": "荒川水系洪水・緊急支援",
      "donation_id": "donation_001",
      "donor_name": "自治体緊急支援プール",
      "amount": "25.00",
      "claim_deadline_at": "2026-12-12T12:00:00+09:00",
      "status": "claimable"
    }
  ]
}
```

- `claimable` は受取可能。画面に「受け取る」ボタンを表示する。
- `processing` は受取要求の受付後、XRPLで送金が確定するまでの状態。
- `received` はXRPLで送金が確定した状態。
- `expired` は受取期限が過ぎた状態。

`POST /accept`

認証済みの被支援者が、一覧で取得した `grant_id` を指定して給付の受け取りを要求する。サーバーはその給付枠が本人に割り当てられ、受取可能であることを確認する。

受取要求を保存したら `202 Accepted` と `processing` の給付枠を返す。送金確定後は `GET /me/grants` に `received` が反映される。

```json
{
  "grant_id": "grant_001"
}
```
