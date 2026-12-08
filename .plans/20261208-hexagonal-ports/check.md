# PR前の確認: refactor/hexagonal-ports

- 対象: `bdd8923..74bd30c`
- 計画書: `plan.md`

## ツールでの判定
- [x] `make check`（gofmt、ent の生成物、既存マイグレーション、atlas.sum）: OK。`check: OK`
- [x] `make lint`（import の向きを depguard で確かめる）: OK。`0 issues.`
- [x] `make test`: OK。全パッケージ `ok`（`internal/infra/mysql` の testcontainers を含む）

## AIのチェック

### コミットとブランチ
- [x] ブランチ名が `feature/` `fix/` `refactor/` `chore/` のどれかで始まる: OK。`refactor/hexagonal-ports`
- [x] コミットの prefix が `feat` `fix` `test` `refactor` `chore` `docs` のどれか: OK。`docs` 2件（975e283, 74bd30c）、`refactor` 4件（2c5e05c, 267e370, 08ff8c4, 6561bb8）
- [x] `(Red)` と `(Green中の変更)` のコミットが、テストファイルだけを変えている: 該当なし。リファクタリングのため Red / Green のコミットはない
- [x] `(Green中の変更)` のコミットが、対応する `(Green)` より前にある: 該当なし。同上
- [x] `(Green)` のコミットでのテストファイルの変更が、コンパイルを通すためだけの修正にとどまる（期待値の変更が混ざっていたら NG）: 該当なし。`refactor` のコミットでのテストの変更も、コンストラクタ・呼び出し・モックの形の置き換えだけで、assert・期待値の変更はない。usecase と adapter のテストの PASS 数は main と同じ 92 件

### Red の失敗
`(Red)` と `(Green中の変更)` の各コミットで、テストが失敗するかを確かめる。失敗しなければ NG。理由は assert / コンパイルエラー / その他

| コミット | 失敗したか | 理由 | 失敗したテストと出力の要点 |
|---|---|---|---|
| 該当なし | - | - | リファクタリングのため Red のコミットはない |

### 計画書
- [x] ステップとテストケースがすべて実装され、テストされている: OK。ステップ1 → 2c5e05c、ステップ2 → 267e370、ステップ3〜5 → 08ff8c4、ステップ6 → 6561bb8、ステップ7 → 74bd30c。「`GetTodo` と `ListTodos` が書き込みのポートを受け取らない」は `internal/usecase/todo_usecase.go` の `NewGetTodo(finder domain.TodoFinder)` と `NewListTodos(lister domain.TodoLister)` で確認。計画書との差分は2つ: (1) usecase のテストのフェイクはポートごとに分けず、全メソッドを関数フィールドで持つ既存の `mockTodoRepository` を各ポートとして渡した。(2) 各コミットでビルドが通るよう、ステップ3〜5（handler・router のテスト・main.go）を1コミットにまとめた
- [x] 「対象外」に入るものを実装していない: OK。lost update の修正（`TodoUpdater` のシグネチャ変更）、`Schema.Create`、`Todo` のフィールドの非公開化、`FilterParams.UserID` / `SortParams` には手を入れていない

### コードとテスト
- [x] `cmd/api/main.go` に依存の組み立て以外のロジックがない: OK。追加したのは `handler.TodoUsecases` の組み立てだけ
- [x] `internal/infra/ent/` の生成コードを、schema を変えずに変えていない: OK。`git diff --name-only main..HEAD -- internal/infra/ent` が空
- [x] schema を変えていれば、マイグレーションファイルが追加されている: 該当なし。schema の変更なし
- [x] コメントは、コードからは分からない理由を日本語で書いたものだけ: OK。Go のコードに追加したコメントはない
- [x] まだ使わない interface・引数・汎用化がない: OK。domain の5つのポートは、それぞれ usecase のコンストラクタと infra の型アサーションで使っている。handler の5つの interface と `TodoUsecases` は `NewTodoHandler` と main.go・テストで使っている
- [x] テストの書き方が、同じレイヤーの既存のテストと揃っている: OK。handler は既存と同じ testify の `mock.Mock` を操作ごとの型に分けただけ。router は既存と同じ固定値のスタブ。usecase は既存の関数フィールドのモックのまま

## ユーザーとの確認
- [x] `(Green中の変更)` のコミット: 実装に合わせて期待値を緩めたり消したりしていないか: 該当なし（ユーザー確認）。リファクタリングのため該当コミットなし。テストの変更はコンストラクタ・呼び出し・モックの形の置き換えだけで、PASS 数は main と同じ 92 件
- [x] Red の失敗の理由: コンパイルエラーで失敗したものが、追加した振る舞いを確かめるテストになっているか: 該当なし（ユーザー確認）。Red のコミットなし
- [x] リスクの高い変更: 削除・認可・DB への書き込みに関わる変更を、差分全体で見たか: OK（ユーザー確認）。書き込み・削除の呼び出しは受け手が `u.repo` から `u.creator` / `u.updater` / `u.deleter` に変わっただけ。infra の実装は変更なし。認可はもともとない。handler のフィールドの取り違えは `Execute` のシグネチャの違いでコンパイルエラーになる
- [x] クエリの追加・変更: インデックスが効くか、COUNT や全件取得が重くならないか: 該当なし（ユーザー確認）。infra の差分は型アサーションの置き換えだけで、クエリを組み立てるメソッドと schema・インデックスは変更なし
- [x] ツールと AI のチェックの NG: 直すか、そのままにするか: 該当なし（ユーザー確認）。NG は0件
- [x] 仕様の判断: 計画書になく、実装中に AI が決めたこと（エラーの扱い、境界値、レスポンスの形など）: OK（ユーザー確認）。外部の振る舞いの変更なし。コードの形について次の判断をし、ユーザーが了承: (a) usecase のテストのフェイクは分けず既存の `mockTodoRepository` を各ポートとして渡す (b) ステップ3〜5を1コミットにまとめる（ビルドを通すため） (c) `NewTodoHandler` の引数を名前付きフィールドの `handler.TodoUsecases` にする (d) handler 側の interface を公開する (e) usecase は `todo_usecase.go` の1ファイルのまま、テスト関数名は `TestCreateTodo` などに変える
- [x] テストケースの過不足: 足りない失敗ケースや境界値がないか: OK（ユーザー確認）。追加なし。新しい保証（読み取りの usecase は書き込めない、infra がポートを満たす、handler のフィールドの取り違えがない）は型とコンパイルで担保。振る舞いは変えておらず、既存テストが回帰テストになる。main.go の組み立てを通しで確かめるテストがないのは、このPRより前からの状態

## 結果
- ツール: OK 3件 / NG 0件
- AI: OK 9件 / NG 0件（該当なし 4件）
- ユーザー: OK 3件 / NG 0件（該当なし 4件）
- 直したコミット: なし
- 直さなかった NG と理由: なし

## issue にするか
| 項目 | 出どころ | 判断 | 理由 | issue のタイトル（する場合） |
|---|---|---|---|---|
| PATCH の lost update（FindByID → 変更 → Update の間にロックがない） | 作業中に見つけた既存の問題（計画書の「次のPR」） | しない | 次の `fix/lost-update` ですぐ直すため（ユーザー判断） | |
| `domain.Todo` のフィールドが公開されていて、検証を通さずに書き換えられる | 作業中に見つけた既存の問題（計画書の「対象外」の判断待ち） | する | 非公開にするかは判断待ちのままで、ほかに記録がないため | Todoのフィールドを非公開にして、検証を通さない変更を防ぐか決める |
| 起動時の `client.Schema.Create` | 作業中に見つけた既存の問題 | しない | 既存の #20 と同じ | |
| `main.go` の組み立てを通しで確かめるテストがない | ユーザーとの確認（テストケースの過不足） | しない | 既存の #41（e2e テスト）に含まれる | |
| 構造のスナップショット | 計画書の「次のPR」 | しない | 計画書 `.plans/20261208-structure-snapshot/plan.md` で管理する | |
| usecase でのポートの型アサーションを禁止する lint | 計画書の「次のPR」 | しない | 実装が難しいため、一旦見送る（ユーザー判断）。設計の保証の穴として残ることは承知の上 | |
