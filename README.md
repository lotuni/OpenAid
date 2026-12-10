# ft_xrpl2026

## 給付APIと決済の接続

給付APIが寄付元ごとの割当を作るたびに `grant_id` を発行します。同じ住民でも、自治体とNPOからの割当は別々のIDを持ちます。

XRPLアダプターのGoインターフェースは [settlement.Service](backend/internal/settlement/service.go) です。

| 操作 | 入力 | 結果 |
| --- | --- | --- |
| `CreateEscrow` | 給付枠ID、資金元ウォレット、受取ウォレット、RLUSDの十進文字列、受取期限 | エスクローの作成元・シーケンス、取引ハッシュ、取引状態 |
| `ClaimEscrow` / `RefundEscrow` | 給付枠ID | 同じ形式で送金・取消の取引結果 |
| `Lookup` | 給付枠ID、操作 | 記録済みの結果。未記録なら `settlement.ErrNotFound` |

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

同じ町内の住民Aは浸水推定範囲内（被害レベル2）、住民Bは範囲外（レベル0）です。条件に複数一致した住民には最大の `grant_amount` を適用します。範囲条件の上下限を含み、`sex` に `female` または `male` を指定できます。省略した条件は対象を絞りません。全対象者を賄えない場合は `409` を返し、割当は作成しません。

給付枠・資金元・期限・処理結果と判定に用いた架空の住宅座標・根拠・時刻は、既定で `backend/demo-data/state.json` に保存されます。決済モックは同じパスに `.settlement` を付けたファイルに取引を保存します。別のデモデータを使うには `XRPL_API_STATE` に別のパスを指定し、各パスにつきサーバー1プロセスで動かします。
