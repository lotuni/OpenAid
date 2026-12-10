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
