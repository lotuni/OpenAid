## アーキテクチャ

### フロントエンド

React.ts(CSR)

### バックエンド

並列処理したい
echo(Go)
モノリス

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

`GET /projects/{project_id}/donations`

指定したプロジェクト内の寄付を、受付開始日時の昇順で `{"items":[...]}` として返す。認証は不要。存在するプロジェクトに寄付がなければ `{"items":[]}`、存在しないプロジェクトは `404` を返す。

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

```json
{
  "grant_id": "grant_001"
}
```
