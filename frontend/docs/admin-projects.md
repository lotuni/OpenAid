# 管理者画面: 災害一覧・プロジェクト一覧・プロジェクト作成

AGENTS.md の開発フロー **ステップ 4** の成果物。管理者(自治体)の画面を選んだときに使う。

## ページ

| ページ | 内容 | 使う API |
|---|---|---|
| `/admin/disasters` | 災害一覧。地域で絞り込める。各行の「この災害でプロジェクトを作成」で作成ページへ | `GET /disasters?region=` |
| `/admin/projects` | 受付中のプロジェクト一覧(プロジェクト名、対象の災害、受付期間) | `GET /disasters` → 災害ごとに `GET /disasters/{id}/projects` |
| `/admin/projects/new` | プロジェクト作成。成功するとプロジェクト一覧に戻り、一覧を取り直す | `POST /projects` |

ヘッダーに 3 ページへのナビゲーションがある(管理者の画面のときだけ)。

## 決定事項

- **作成後**は一覧を取り直す。作成 API の応答(`id`)は使わない。受付開始前(未来)のプロジェクトは一覧に出なくてよい。
- **プロジェクト一覧の取り方**: DESIGN.md に `GET /projects`(全件一覧)はない。そのため、全災害について `GET /disasters/{id}/projects` を呼び、結果をまとめて同じ ID のプロジェクトを 1 つにしている(複数の災害に紐づくプロジェクトがあるため)。API は受付中のものだけを返すので、一覧も受付中だけになる。`GET /projects` が DESIGN.md に追加されたら置き換える。
- **プロジェクトの詳細ページ**は作らない(このステップは一覧まで)。
- **地域の絞り込み候補**は「大阪府」「神奈川県」「東京都」と「すべての地域」(`src/features/disasters/model.ts`)。
- **緊急支援と本支援**は画面で区別しない。
- 災害一覧に出す項目は、災害名・地域・発生日時(`event_id` は出さない)。

## 作成フォーム

| 項目 | 送る値 |
|---|---|
| プロジェクト名 | `name`(前後の空白は除く) |
| 対象の災害(複数選択) | `disaster_ids`。災害一覧から来た場合はその災害を選んだ状態で開く |
| 受付開始・受付終了(日本時間) | `opens_at` / `closes_at`。入力値に `:00+09:00` を付けて RFC 3339 にする |
| (自動) | `creator_id: "municipality"`(選んだ画面の ID) |

入力チェック(DESIGN.md に決まりはないので最低限): 名前が空でない、災害を 1 つ以上選ぶ、開始・終了の日時がある、終了が開始より後。
送信に失敗したときは、種類を区別せず「エラーが発生しました」と表示する。

## ファイル

| ファイル | 内容 |
|---|---|
| `src/pages/admin/DisastersPage.tsx` | 災害一覧 |
| `src/pages/admin/ProjectsPage.tsx` | プロジェクト一覧 |
| `src/pages/admin/ProjectNewPage.tsx` | プロジェクト作成 |
| `src/features/disasters/queries.ts` | `useDisasters`、`useOpenProjects`(災害ごとの一覧をまとめる)、`useCreateProject` |
| `src/features/disasters/schema.ts` | 作成フォームの入力チェック(zod) |
| `src/features/disasters/model.ts` | 地域の候補 |
| `src/features/common/model.ts` | 日時の表示と変換 |
| `src/features/view/views.ts` | 画面ごとのナビゲーション(`nav`)を追加 |
| `src/app/AppShell.tsx` | ヘッダーにナビゲーションを表示 |
| `src/ui/Inputs.tsx` | `TextInput`、`DateTimeInput`、`Select`、`CheckboxGroup` |
| `src/ui/Notice.tsx` | 成功・エラーのお知らせ |

## 確認

```bash
cd frontend
VITE_USE_MOCK=true npm run dev
```

1. `/login` で「管理者(自治体)」を選ぶ → 災害一覧に「荒川水系洪水」が出る。地域を「大阪府」にすると空になる
2. 「この災害でプロジェクトを作成」→ 災害が選ばれた状態で作成ページが開く
3. 何も入れずに「作成する」→ 各項目にエラーが出る
4. 受付開始を今より前、終了を後にして作成 → プロジェクト一覧に戻り、「作成しました」と新しいプロジェクトが出る
5. 受付開始を未来にして作成 → 一覧には出ない(受付中のものだけ出るため)

実施した確認: `npm run build` と `npm run lint` が通る。入力チェック、日時の変換、フォームの値でモックの `POST /projects` を呼んだときの一覧への反映(受付中は出る、未来は出ない、まとめたときに重複しない)、地域の絞り込みを Node 上のテスト(10 項目)で確認した。ブラウザでの操作確認はしていない。
