## アーキテクチャ

### フロントエンド

React.ts(CSR)

### バックエンド

並列処理したい
echo(Go)
モノリス

### システム構成

API interface(フロントエンドとバックエンド)

`GET /projects/{disasterID}`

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
	"programme_id",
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

寄付の一覧取得

```json
{
	"id",
	"programme_id",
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


