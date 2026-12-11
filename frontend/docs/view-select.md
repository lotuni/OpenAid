# 画面選択(`/login`)とガード

AGENTS.md の開発フロー **ステップ 3** の成果物。

## 方針(決定事項)

- **認証・ログインは再現しない。** `/login` では、3 種類の画面のどれを使うかを選ぶだけ。
- API に認証情報(ヘッダ)は送らない。
- 選んだ画面は localStorage に保存する(保存できなくても動く。ログインの再現ではないので、保持は必須ではない)。
- 画面を切り替えるときは TanStack Query のキャッシュを消す(前の画面のデータを残さない)。
- どの画面からも、ヘッダーの「画面選択に戻る」で `/login` に戻れる。

## 3 種類の画面

| 画面 | 開くページ | 送る ID |
|---|---|---|
| 管理者(自治体) | `/admin/disasters` | `creator_id: "municipality"`、寄付するときは `donor_id: "municipal-pool"`(自治体緊急支援プール) |
| ドナー(NPO) | `/donor/projects` | `donor_id: "npo"` |
| 被支援者 | `/me/grants` | なし |

ID は DESIGN.md の例とモックの初期データに合わせている。定義は `src/features/view/views.ts`。

## ガード(`src/app/RequireView.tsx`)

- 画面を選んでいないとき → `/login` へ
- 別の画面のページを開いたとき → 選んでいる画面のトップへ
- 管理者はドナーのページも開ける(AGENTS.md §2.1「管理者 ⊃ ドナー」)
- `/` と存在しないパス → 選んでいる画面のトップ(未選択なら `/login`)

## 今の画面

3 つのページは**仮の画面**(「ステップ N で作る」と表示するだけ)。ステップ 4 以降で置き換える。

## ファイル

| ファイル | 内容 |
|---|---|
| `src/features/view/views.ts` | 3 種類の画面の定義(名前、トップのページ、ID) |
| `src/features/view/selection.ts` | 選んだ画面の保存と読み出し |
| `src/app/useSwitchView.ts` | 画面の切り替え(キャッシュ削除 → 保存 → 遷移) |
| `src/app/RequireView.tsx` | ガード |
| `src/app/AppShell.tsx` | 共通の枠(ヘッダーに画面名と「画面選択に戻る」) |
| `src/app/router.tsx` | ルーティング |
| `src/pages/SelectViewPage.tsx` | `/login` の画面選択 |
| `src/pages/PlaceholderPage.tsx` | 仮の画面 |
| `src/ui/Stack.tsx`、`src/ui/Text.tsx` | 追加した見た目の部品(並べる、文章) |

## 確認

```bash
cd frontend
VITE_USE_MOCK=true npm run dev
```

`npm run build` と `npm run lint` が通ることを確認した。
