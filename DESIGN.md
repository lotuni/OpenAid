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
	"grant?",
	"damage_level_from",
	"damage_level_to",
	"age_from",
	"age_to",
	"sex",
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

`POST /accept`

被支援者が寄付を受理する。

```json
{
	"user_id",
	"donation_id"
}
```
