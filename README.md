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
