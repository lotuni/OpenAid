# ドナー画面: 寄付募集一覧・寄付の一覧・寄付作成

AGENTS.md の開発フロー **ステップ 5** の成果物。ドナー(NPO)の画面と、管理者(自治体)の画面から使う。

## ページ

| ページ | 内容 | 使う API |
|---|---|---|
| `/donor/projects` | 寄付募集一覧(受付中のプロジェクト)。各行に「寄付の一覧」「寄付する」 | `GET /disasters` → 災害ごとに `GET /disasters/{id}/projects` |
| `/donor/projects/:projectId/donations` | そのプロジェクトに属する寄付の一覧(寄付者、受付期間、受付前・受付中・受付終了)。管理者のプロジェクト一覧の「寄付の一覧」からも開ける | `GET /projects/{id}/donations` |
| `/donor/projects/:projectId/donate` | 寄付作成。**入力 → 確認 → 送信**の 2 段階。成功すると寄付募集一覧に戻り「作成しました」を出す | `POST /donations` |

- ヘッダーのナビゲーションに「寄付募集一覧」を追加した(ドナー、管理者の両方)。
- 管理者が寄付するときの `donor_id` は `municipal-pool`(自治体緊急支援プール)、ドナーは `npo`。選んだ画面から自動で入れる。
- プロジェクトの名前・期間は、DESIGN.md に `GET /projects/{id}` がないので、受付中のプロジェクト一覧から ID で探して表示する(`src/features/disasters/useProject.ts`)。受付中でないプロジェクトには寄付できない。

## 決定事項

- **給付条件(policy)は複数付けられる。** 1 人が複数の条件に当てはまったときの扱いはバックエンドが決める(画面は考慮しない)。
- **年齢(`age_from` / `age_to`)は省略できる。** 空欄なら送らず、条件なしになる。片方だけでもよい。
- **性別**は「指定なし」(`""`)・女性(`female`)・男性(`male`)。
- **被害レベル**は 0〜10。
- **寄付の受付期間はプロジェクトの受付期間内**であることをチェックする。
- 作成 API の応答(`id`)は使わない。寄付の詳細はステップ 6。
- 対象人数・必要額の試算は出さない(API がない。AGENTS.md §2.4 でスコープ外)。

## 入力チェック

| 項目 | ルール |
|---|---|
| 予算、1 人あたりの給付額 | RLUSD の十進文字列。0 より大きく、小数 2 桁まで。文字列のまま送る |
| 被害レベル | 0〜10 の整数、下限 ≤ 上限 |
| 年齢 | 空なら条件なし。入れるなら 0 以上の整数、下限 ≤ 上限 |
| 受付期間 | 開始・終了がある、終了 > 開始、プロジェクトの受付期間内 |
| 給付条件 | 1 つ以上 |

送信に失敗したときは、種類を区別せず「エラーが発生しました」と表示する。

## 確認ステップの文章

入力値を並べた自然文を出す(`src/features/donations/model.ts`)。例:

> 予算は 100.00 RLUSD、受付は 2026/12/11 10:00〜2026/12/11 15:00 です。
> 条件 1: 被害レベル 2〜10、年齢 指定なし、性別 指定なしの方に、1 人あたり 25.00 RLUSD を給付します。

## ファイル

| ファイル | 内容 |
|---|---|
| `src/pages/donor/DonorProjectsPage.tsx` | 寄付募集一覧 |
| `src/pages/donor/ProjectDonationsPage.tsx` | プロジェクトの寄付一覧 |
| `src/pages/donor/DonatePage.tsx` | 寄付作成(入力・確認) |
| `src/pages/donor/PolicyEditor.tsx` | 給付条件の編集(追加・削除) |
| `src/features/donations/schema.ts` | 入力チェック、フォームの値 → `POST /donations` の本文 |
| `src/features/donations/model.ts` | 金額のチェック・表示、確認ステップの文章 |
| `src/features/donations/queries.ts` | `useProjectDonations`、`useCreateDonation` |
| `src/features/disasters/useProject.ts` | ID からプロジェクトを探す |
| `src/ui/Inputs.tsx` | `NumberInput` を追加 |
| `src/api/types.ts`、`src/api/mocks/db.ts` | 年齢を省略可に変更 |

## 確認

```bash
cd frontend
VITE_USE_MOCK=true npm run dev
```

1. `/login` で「ドナー(NPO)」を選ぶ → 寄付募集一覧に「荒川水系洪水・緊急支援」が出る
2. 「寄付の一覧」→ 自治体緊急支援プールの寄付が出る
3. 「寄付する」→ 何も入れずに「確認へ進む」→ エラーが出る
4. 予算・期間(プロジェクトの期間内)・給付条件を入れて「確認へ進む」→ 確認の文章が出る → 「この内容で寄付する」→ 寄付募集一覧に戻り「作成しました」
5. 「寄付の一覧」に NPO の寄付が増えている
6. 管理者を選んだ場合も、ナビゲーションの「寄付募集一覧」とプロジェクト一覧の「寄付の一覧」から同じページに行ける

実施した確認: `npm run build` と `npm run lint` が通る。入力チェック、フォームの値 → リクエストの変換(年齢の省略を含む)、確認の文章、モックの `POST /donations` → 寄付一覧への反映を Node 上のテスト(17 項目)で確認した。ブラウザでの操作確認はしていない。
