# PR前の確認: feature/list-status-filter

- 対象: `b83588e..dcb1a52`（最初の確認は `..7f27bab`。ユーザーとの確認で直した 5e26c50・dcb1a52 の後に、ツールでの判定と AI のチェックをやり直した）
- 計画書: `plan.md`

## ツールでの判定
- [x] `make check`（gofmt、ent の生成物、既存マイグレーション、atlas.sum）: OK（`check: OK`。dcb1a52 でも OK）
- [x] `make lint`（import の向きを depguard で確かめる）: OK（`0 issues.`。dcb1a52 でも OK）
- [x] `make test`: OK（全パッケージ ok。dcb1a52 でも OK）

## AIのチェック

### コミットとブランチ
- [x] ブランチ名が `feature/` `fix/` `refactor/` `chore/` のどれかで始まる: OK（`feature/list-status-filter`）
- [x] コミットの prefix が `feat` `fix` `test` `refactor` `chore` `docs` のどれか: OK（13コミットすべて `docs` / `test` / `feat`）
- [x] `(Red)` と `(Green中の変更)` のコミットが、テストファイルだけを変えている: OK（d85dba0, 0d6987c, b1cb096, 0c67779 はいずれも `_test.go` 1ファイルのみ）
- [x] `(Green中の変更)` のコミットが、対応する `(Green)` より前にある: 該当なし（`(Green中の変更)` のコミットなし）
- [x] `(Green)` のコミットでのテストファイルの変更が、コンパイルを通すためだけの修正にとどまる（期待値の変更が混ざっていたら NG）: OK（0ee27ce, dd70681, c2c44df, 0795178 はいずれもテストファイルを変えていない）

### Red の失敗
`(Red)` と `(Green中の変更)` の各コミットで、テストが失敗するかを確かめる。失敗しなければ NG。理由は assert / コンパイルエラー / その他

| コミット | 失敗したか | 理由 | 失敗したテストと出力の要点 |
|---|---|---|---|
| d85dba0 ParseStatus | 失敗した | コンパイルエラー | `undefined: ParseStatus` |
| 0d6987c usecase List | 失敗した | コンパイルエラー | `unknown field Status in struct literal of type usecase.ListInput` |
| b1cb096 handler List | 失敗した | その他（mock の引数不一致で panic） | `TestTodoHandler_List_Status/pending`: `mock: Unexpected Method Call`、`ListInput={1 20 <nil>}` != `{1 20 0x...}`（status が渡っていない） |
| 0c67779 repository List | 失敗した | assert | `pendingで絞り込む`: Total expected 2 / actual 3、`該当なし`: Total expected 0 / actual 3（絞り込まれていない） |

### 計画書
- [x] ステップとテストケースがすべて実装され、テストされている: OK（ステップ1〜5を実装。ステップ5の EXPLAIN は下の「クエリの追加・変更」に記録）
- [x] 「対象外」に入るものを実装していない: OK（overdue、複数ステータス、未絞り込み時の index、`UserID` / `SortParams` の削除はいずれも手を付けていない）

### コードとテスト
- [x] `cmd/api/main.go` に依存の組み立て以外のロジックがない: 該当なし（変更なし）
- [x] `internal/infra/ent/` の生成コードを、schema を変えずに変えていない: OK（生成コードの変更は 669ebc2 のみで、同じコミットで `schema/todo.go` を変えている）
- [x] schema を変えていれば、マイグレーションファイルが追加されている: OK（`20261202075211.sql`: `ADD INDEX todo_status_created_at (status, created_at)`）
- [x] コメントは、コードからは分からない理由を日本語で書いたものだけ: OK（追加は `schema/todo.go` の index の理由1行のみ）
- [x] まだ使わない interface・引数・汎用化がない: OK（追加した `ParseStatus`・`ListInput.Status` はどちらも使われている。既存の未使用の `FilterParams.UserID`・`SortParams` は計画書で対象外）
- [x] テストの書き方が、同じレイヤーの既存のテストと揃っている: OK（各レイヤーとも既存と同じテーブル駆動・同じ mock を使用）

## ユーザーとの確認
- [x] `(Green中の変更)` のコミット: 実装に合わせて期待値を緩めたり消したりしていないか: 該当なし（`(Green中の変更)` のコミットなし）
- [x] Red の失敗の理由: コンパイルエラーで失敗したものが、追加した振る舞いを確かめるテストになっているか: OK（ユーザー確認。d85dba0 は戻り値とエラーの両方、0d6987c は repository に渡る Filter と repository を呼ばないことを確かめており、関数・フィールドを足すだけでは通らない）
- [x] リスクの高い変更: 削除・認可・DB への書き込みに関わる変更を、差分全体で見たか: OK（ユーザー確認。アプリの削除・認可・書き込みの変更なし。DB の変更は `20261202075211.sql` の `ADD INDEX todo_status_created_at (status, created_at)` と `atlas.sum` のみで、差分全体を確認。データの変更なし）
- [x] クエリの追加・変更: インデックスが効くか、COUNT や全件取得が重くならないか: OK（ユーザー確認。使い捨ての mysql:8.0 に3万件（pending 6000 / in_progress 3000 / done 21000）を入れて EXPLAIN。COUNT・取得とも `todo_status_created_at` を使用（type=ref）。COUNT は Using index、取得は filesort なし。COUNT が該当件数に比例すること、OFFSET の読み飛ばし、status なしの一覧に index がないことは今の規模では許容し、必要になったら別の機能で扱う）
- [x] ツールと AI のチェックの NG: 直すか、そのままにするか: ツール・AI のチェックの NG は0件。コードレビューで「直さない」にした4件をユーザーが判断
  - `todo_repository_test.go` で `assert.Len` の後に `Todos[0]` を読み、失敗時に panic する（nit）: 直す → 5e26c50（`require.NoError`・`require.Len` に変更）
  - Todo を作る順番を入れ替えても limit=1 の並び順は決まらない（nit）: 直さない。取得の絞り込みは limit=20 のケースで確かめている（絞り込みを外すと落ちることを確認済み）
  - `created_at` だけの並びで、ページをまたいで重複・欠落する（pre_existing）: このPRでは直さず、別の `fix/` のPRで `Order(created_at, id)` にする
  - COUNT と取得が別クエリで `total` がずれうる（pre_existing）: 直さない。Todo アプリでは許容する
- [x] 仕様の判断: 計画書になく、実装中に AI が決めたこと（エラーの扱い、境界値、レスポンスの形など）: OK（ユーザー確認）
  - page・limit と status がどちらも不正なら、先に判定する page・limit の `bad request` を返す（どちらも 400）
  - 不正な status の `ErrInvalidStatus` は usecase で包まずに返す（Update と同じ）
  - レスポンスに絞り込んだ status は含めない（形は変えない）
- [x] テストケースの過不足: 足りない失敗ケースや境界値がないか: ユーザー確認
  - `status` の複数指定で最初の値を使うテストがない: 足す → dcb1a52（最後の値を使う実装にすると落ちることを確認）
  - 不正な status で HTTP 400 `invalid status` が返ることを、リクエストからレスポンスまで通して確かめるテストがない: このPRでは足さず、e2e テストを別のPRで用意する

## 結果
- ツール: OK 3件 / NG 0件
- AI: OK 15件 / NG 0件 / 該当なし 2件（Red の失敗の表4行を含む）
- ユーザー: OK 4件（Red の失敗の理由、リスクの高い変更、クエリ、仕様の判断）/ 対応あり 2件（レビューで直さないとした指摘、テストケースの過不足）/ 該当なし 1件（Green中の変更）
- 直したコミット:
  - 5e26c50 test: repositoryのステータス絞り込みのテストで、件数を確かめてからTodoを読む
  - dcb1a52 test: handlerのListでstatusを複数指定したら最初の値を使うことを確かめる
- 直さなかった NG と理由:
  - limit=1 のケースで並び順が決まらない（nit）: 取得の絞り込みは limit=20 のケースで確かめている
  - `created_at` だけの並びでページをまたいで重複・欠落する（pre_existing）: 別の `fix/` のPRで直す
  - COUNT と取得が別クエリで `total` がずれうる（pre_existing）: Todo アプリでは許容する
  - リクエストからレスポンスまでを通すテストがない: 別のPRで e2e テストを用意する

## issue にするか
| 項目 | 出どころ | 判断 | 理由 | issue のタイトル（する場合） |
|---|---|---|---|---|
| `created_at` だけの並びで、ページをまたいで重複・欠落する | レビュー（1・2回目、pre_existing） | する | 実際に起きる既存のバグ。1バグ1PRのため別の `fix/` で直す | 一覧の並びが created_at だけで、ページをまたいで Todo が重複・欠落する |
| リクエストからレスポンスまでを通すテストがない | ユーザーとの確認（テストケースの過不足） | する | レイヤーをまたぐ仕様（不正な status で 400 など）を確かめる場所がない。テスト基盤の追加なので別PRにし、plan-k で計画する | e2e テストを用意する |
| 使われていない `FilterParams.UserID`・`SortParams` | 計画時に発見（CLAUDE.md の「まだ使わない抽象化」に反する） | する | 既存のルール違反。機能とは別の整理なので `refactor/` で消す | 使われていない FilterParams.UserID と SortParams を削除する |
| `make atlas-diff` で `go.sum` に ent の依存が書き足される | 作業中に発見 | する | 実行するたびに `go.sum` を手で戻す必要がある。`make check` と同じく元に戻す処理を入れるか決める | make atlas-diff を実行すると go.sum が書き換わる |
| 開発用 DB が atlas の管理外で `make atlas-apply` が失敗する | 作業中に発見 | しない | リポジトリではなく手元の DB の状態の問題（atlas 導入前に作られたテーブルが残っている）。新しく作った DB では起きないので、手元で baseline を設定するか作り直せばよい | |
| COUNT と取得が別クエリで `total` がずれうる | レビュー（1・2回目、pre_existing） | しない | Todo アプリでは許容すると判断済み。やらないことを issue にすると開いたまま残る | |
| limit=1 のケースで並び順が決まらない | レビュー（2回目、nit） | しない | 取得の絞り込みは limit=20 のケースで確かめていて、テストの目的は満たしている | |
