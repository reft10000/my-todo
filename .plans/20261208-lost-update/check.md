# PR前の確認: fix/lost-update

- 対象: `dbf4679..0955957`
- 計画書: `plan.md`

## ツールでの判定
- [x] `make check`（gofmt、ent の生成物、既存マイグレーション、atlas.sum）: OK（修正後の 0955957 でもやり直し）。`check: OK`（`sql/lock` を有効にした生成物が `generate.go` と一致）
- [x] `make lint`（import の向きを depguard で確かめる）: OK（0955957 でもやり直し）。`0 issues.`
- [x] `make test`: OK（0955957 でもやり直し）。全パッケージ `ok`（`internal/infra/mysql` の testcontainers を含む）

## AIのチェック

### コミットとブランチ
- [x] ブランチ名が `feature/` `fix/` `refactor/` `chore/` のどれかで始まる: OK。`fix/lost-update`
- [x] コミットの prefix が `feat` `fix` `test` `refactor` `chore` `docs` のどれか: OK。`docs`（6462b9c, dd25e5b）、`refactor`（43813fa）、`test`（e69a56b, 46a6e8f）、`fix`（49df431, 0955957）
- [x] `(Red)` と `(Green中の変更)` のコミットが、テストファイルだけを変えている: OK。e69a56b と 46a6e8f は `internal/infra/mysql/todo_repository_test.go` のみ
- [x] `(Green中の変更)` のコミットが、対応する `(Green)` より前にある: 該当なし。`(Green中の変更)` のコミットはない
- [x] `(Green)` のコミットでのテストファイルの変更が、コンパイルを通すためだけの修正にとどまる（期待値の変更が混ざっていたら NG）: OK。49df431 はテストファイルを変えていない（`generate.go`・`todo_query.go`・`todo_repository.go` のみ）。0955957 も `todo_repository.go` のみ

### Red の失敗
`(Red)` と `(Green中の変更)` の各コミットで、テストが失敗するかを確かめる。失敗しなければ NG。理由は assert / コンパイルエラー / その他

| コミット | 失敗したか | 理由 | 失敗したテストと出力の要点 |
|---|---|---|---|
| e69a56b | 失敗した | assert | `TestTodoRepository_Update_Concurrent`: `expected: "done"` / `actual: "pending"`。B の status の変更が A の保存で消えた |
| 46a6e8f | 失敗した | assert | `TestTodoRepository_Update/fnの中でIDを書き換えても引数のIDの行を更新する`: 更新対象が `expected: "書き換え"` / `actual: "掃除"`、別の Todo が `expected: "別のTodo"` / `actual: "書き換え"`。ロックしていない別の行が更新された |

### 計画書
- [x] ステップとテストケースがすべて実装され、テストされている: OK。ステップ1 → 43813fa（usecase の `TestUpdateTodo` のケースは中身を変えずに移行、repository に「fnがエラーなら保存しない」を追加）、ステップ2 → e69a56b、ステップ3 → 49df431、ステップ4 → dd25e5b。PR前の確認での修正 → 46a6e8f（Red）, 0955957（Green）。`UpdateTodo` が `TodoUpdater` だけを受け取ることは `internal/usecase/todo_usecase.go` の `NewUpdateTodo(updater domain.TodoUpdater)` で確認
- [x] 「対象外」に入るものを実装していない: OK。楽観ロック（version カラム）・構造のスナップショット・`Create` / `Delete` のトランザクション化はしていない

### コードとテスト
- [x] `cmd/api/main.go` に依存の組み立て以外のロジックがない: OK。変更は `usecase.NewUpdateTodo(repo)` の引数だけ
- [x] `internal/infra/ent/` の生成コードを、schema を変えずに変えていない: OK。生成コードの変更（`todo_query.go` に `ForUpdate` などを追加）は、`generate.go` の `--feature sql/lock` から `make ent-generate` で生成したもの。手での編集はなく、`make check` で生成物の一致を確認
- [x] schema を変えていれば、マイグレーションファイルが追加されている: 該当なし。schema の変更なし
- [x] コメントは、コードからは分からない理由を日本語で書いたものだけ: OK。追加したコメントは4か所で、すべて理由を書いたもの。`todo_repository.go` の defer の Rollback（コミット後は何もしない）と行ロック（割り込み防止）、`todo_repository_test.go` の同時更新のテストで待つ理由、`todo_usecase_test.go` のモックが repository と同じ順に動く理由
- [x] まだ使わない interface・引数・汎用化がない: OK。`fn` は `UpdateTodo` で使っている。トランザクションの汎用ヘルパーは作らず、`Update` の中に書いた
- [x] テストの書き方が、同じレイヤーの既存のテストと揃っている: OK。repository のテストは既存と同じ `SetupTestDB` と `require` / `assert`。同時更新のテストの goroutine とチャネルは、既存に同種のテストがないため新しく導入した

## ユーザーとの確認
- [x] `(Green中の変更)` のコミット: 実装に合わせて期待値を緩めたり消したりしていないか: 該当なし（ユーザー確認）。`(Green中の変更)` のコミットなし。既存テストに触れた 43813fa も、usecase の `TestUpdateTodo` はモックの形だけ変えて `wantUpdate` を含む期待値は全ケースそのまま。repository の not found は入力を `uuid.New()` に変え、`fn` が呼ばれない確認を足しただけ
- [x] Red の失敗の理由: コンパイルエラーで失敗したものが、追加した振る舞いを確かめるテストになっているか: 該当なし（ユーザー確認）。e69a56b は assert で失敗（`expected: "done"` / `actual: "pending"`）し、lost update そのものを再現している
- [x] リスクの高い変更: 削除・認可・DB への書き込みに関わる変更を、差分全体で見たか: NG（ユーザー確認）。書き込みの経路（エラー時の Rollback、1行だけのロック、ctx キャンセル時のロールバック）は問題なし。ただし `internal/infra/mysql/todo_repository.go` の `UpdateOneID(todo.ID)` は fn を通った後の ID を使うため、fn の中で `todo.ID` を書き換えるとロックしていない別の行を更新できる（`Todo` のフィールドが公開されているため、#45）。引数の `id` を使うよう直す
- [x] クエリの追加・変更: インデックスが効くか、COUNT や全件取得が重くならないか: OK（ユーザー確認）。更新が `BEGIN` → `SELECT ... WHERE id = ? FOR UPDATE` → `UPDATE ... WHERE id = ?` → `COMMIT` になった。主キーの等価検索なのでロックはその1行だけ。ロックを持つのは fn（ドメインのメソッドのみ）と UPDATE 1文の間だけ。COUNT・全件取得の変更なし
- [x] ツールと AI のチェックの NG: 直すか、そのままにするか: 該当なし（ユーザー確認）。ツールと AI のチェックの NG は0件
- [x] 仕様の判断: 計画書になく、実装中に AI が決めたこと（エラーの扱い、境界値、レスポンスの形など）: OK（ユーザー確認）。(a) fn の中の検証エラーを `failed to update todo: %w` で包む（middleware は `errors.As` で取り出すのでレスポンスは不変） (b) トランザクションの汎用ヘルパーは作らず `Update` に直接書く (c) 同時更新のテストで A が待つ時間は 500ms (d) `failed to begin transaction` / `failed to commit transaction` のメッセージを足す（ログのみ、レスポンスは不変）
- [x] テストケースの過不足: 足りない失敗ケースや境界値がないか: OK（ユーザー確認）。項目3の修正で「fn の中で ID を書き換えても、引数の ID の行だけが更新される」を Red として足す以外は追加なし。fn がエラーのときのロックの解放は MySQL の Rollback の仕様で、保存しないことは既にテスト済み

## 結果
- ツール: OK 3件 / NG 0件
- AI: OK 11件 / NG 0件（該当なし 2件）
- ユーザー: OK 3件 / NG 1件（該当なし 3件）
- 直したコミット:
  - リスクの高い変更: `UpdateOneID(todo.ID)` で、fn の中で ID を書き換えるとロックしていない別の行を更新できる → 46a6e8f（Red）, 0955957（Green）。`UpdateOneID(id)` にした
- 直さなかった NG と理由: なし

## issue にするか
| 項目 | 出どころ | 判断 | 理由 | issue のタイトル（する場合） |
|---|---|---|---|---|
| なし | - | - | このPRで直さなかったものはない。fn の中で ID を書き換えられる原因（`Todo` のフィールドが公開されている）は既存の #45 で扱う | |
