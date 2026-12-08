# PR前の確認: chore/structure-snapshot

- 対象: `4c14076..b1de923`（最初の確認は `4c14076..96a49e5`。修正後にツールとAIのチェックをやり直した）
- 計画書: `plan.md`

## ツールでの判定
- [x] `make check`（gofmt、ent の生成物、既存マイグレーション、atlas.sum）: OK（`check: OK`。96a49e5・b1de923 とも）
- [x] `make lint`（import の向きを depguard で確かめる）: OK（`0 issues.`。96a49e5・b1de923 とも）
- [x] `make test`: OK（`tools/structure` を含む全パッケージ ok。96a49e5・b1de923 とも。b1de923 で `go run ./tools/structure .` の出力は `docs/structure.md` と一致）

## AIのチェック

### コミットとブランチ
- [x] ブランチ名が `feature/` `fix/` `refactor/` `chore/` のどれかで始まる: OK（`chore/structure-snapshot`）
- [x] コミットの prefix が `feat` `fix` `test` `refactor` `chore` `docs` のどれか: OK（ba09c71 docs / 9dfc5db chore / e472579 test / 96a49e5 chore / 3551f83 test / 25cff82 test / 84404e7 fix / b1de923 refactor）
- [x] `(Red)` と `(Green中の変更)` のコミットが、テストファイルだけを変えている: OK（修正で足した 25cff82 (Red) は `tools/structure/structure_test.go` だけを変えている。`(Green中の変更)` はない。なお最初の実装は TDD の順を踏んでいない: 生成器を先に実装し（9dfc5db）、テストを後から足した（e472579））
- [x] `(Green中の変更)` のコミットが、対応する `(Green)` より前にある: 該当なし（`(Green中の変更)` のコミットがない）
- [x] `(Green)` のコミットでのテストファイルの変更が、コンパイルを通すためだけの修正にとどまる（期待値の変更が混ざっていたら NG）: OK（84404e7 (Green) は `tools/structure/analyze.go` だけを変えている）

### Red の失敗
`(Red)` と `(Green中の変更)` の各コミットで、テストが失敗するかを確かめる。失敗しなければ NG。理由は assert / コンパイルエラー / その他

| コミット | 失敗したか | 理由 | 失敗したテストと出力の要点 |
|---|---|---|---|
| 25cff82 | した | assert | `TestGenerate_Changes/domain_の_interface_でないフィールドは能力に出ない`（能力の列に `io.Writer` が出る）、`TestGenerate_Changes/usecase_の_Execute_以外の呼び出しは解析不能に出る`（`Validate` の呼び出しが解析不能に出ない） |

最初の実装（9dfc5db・e472579）には Red のコミットがない。代わりに、生成器を一時的に壊して（DELETE を分類しないようにして）3件のテストが失敗することを確かめた

### 計画書
- [x] ステップとテストケースがすべて実装され、テストされている: OK（修正後。3551f83・25cff82 でテストを足し、ステップ2・4は生成器の不具合だったので 84404e7 で直した）。最初の確認では NG。ステップ1〜10は実装済み。検証（dbf4679 との比較）も実施し、計画どおり `PATCH /todos/:id` の行が `domain.TodoFinder, domain.TodoUpdater | todos: SELECT; todos: UPDATE` → `domain.TodoUpdater | todos: TX { SELECT FOR UPDATE, UPDATE }` に変わる差分が出た（能力の実装の表の `TodoUpdater.Update` も `todos: UPDATE` → `TX { ... }`）。ただし次のテストケースがない
  - ステップ1: handler がメソッド値でないルートが「解析不能」に出る（`/health` の無名関数の行は golden で確認済み）
  - ステップ2: `Execute` 以外の usecase の呼び出しが「解析不能」に出る
  - ステップ4: domain の interface でないフィールドを能力として拾わない（testdata にそのようなフィールドがない）
  - ステップ7: `os/exec` とファイル操作の外部I/O（`net/http` のみテストしている）
- [x] 「対象外」に入るものを実装していない: OK（骨格・旗・データの対応表・`make check` への組み込みはない。lint のルール化もない）

### コードとテスト
- [x] `cmd/api/main.go` に依存の組み立て以外のロジックがない: 該当なし（`cmd/api/main.go` は変更なし）
- [x] `internal/infra/ent/` の生成コードを、schema を変えずに変えていない: OK（`internal/` の変更なし）
- [x] schema を変えていれば、マイグレーションファイルが追加されている: 該当なし（schema の変更なし）
- [x] コメントは、コードからは分からない理由を日本語で書いたものだけ: OK（修正後。b1de923 で12か所消した。残るのは理由を書いた `tools/structure/analyze.go:199-200`、`tools/structure/load.go:40`、testdata の `ent.go:1,12`、`Makefile` の `structure` の上）。最初の確認では NG: `tools/structure/main.go:1-2` と `tools/structure/structure_test.go:43` の2か所だけを挙げたが、grep で `'://'` を除いたために行頭のコメントが落ちており、関数の上の10か所（misc.go の startup・misc、analyze.go の routes・usecaseFields・wirings・capabilities、dbops.go の collectOps・chainMethods・table・isParamCall）を見落としていた
- [x] まだ使わない interface・引数・汎用化がない: OK（`generate` の `overlay` 引数はテストで使う。interface の定義はない）
- [x] テストの書き方が、同じレイヤーの既存のテストと揃っている: OK（同じレイヤーの既存テストはない。testify の `require` / `assert`、テーブル駆動、`t.Run` は既存のテストと揃っている）

## ユーザーとの確認
- [x] `(Green中の変更)` のコミット: 実装に合わせて期待値を緩めたり消したりしていないか: 該当なし（ユーザー判断。`(Green中の変更)` のコミットがない。生成器を先に書き、テストを後から足したため TDD の順を踏んでいないことは記録として残す）
- [x] Red の失敗の理由: コンパイルエラーで失敗したものが、追加した振る舞いを確かめるテストになっているか: 該当なし（ユーザー判断。`(Red)` のコミットがない。代わりに生成器の DELETE の分類を一時的に外し、3件のテストが assert で失敗することを確かめた）
- [x] リスクの高い変更: 削除・認可・DB への書き込みに関わる変更を、差分全体で見たか: OK（ユーザー判断。該当する変更なし。`git diff --stat main...HEAD -- cmd internal` は空。生成器は静的解析のみで DB につながらない。`make structure` は一時ファイル経由で `docs/structure.md` だけを書き換える）
- [x] クエリの追加・変更: インデックスが効くか、COUNT や全件取得が重くならないか: 該当なし（ユーザー判断。アプリのクエリの変更なし。testdata の repository は生成器のテスト用で DB に対して実行しない）
- [x] ツールと AI のチェックの NG: 直すか、そのままにするか: NG（ユーザー判断。2件とも直す）
  - NG①（計画書のテストケース4つの不足: ステップ1 handler がメソッド値でない / ステップ2 `Execute` 以外の呼び出し / ステップ4 domain の interface でないフィールド / ステップ7 `os/exec`・ファイル操作）: 直す。このPRで `TestGenerate_Changes` にケースを足す（ユーザー判断）
  - NG②（何をするかだけのコメント `tools/structure/main.go:1-2`、`tools/structure/structure_test.go:43`）: 直す。両方消す（ユーザー判断）。修正中に見落としの10か所が分かり、12か所すべて消すとした（ユーザー判断）
- [x] 仕様の判断: 計画書になく、実装中に AI が決めたこと（エラーの扱い、境界値、レスポンスの形など）: OK（ユーザー判断。すべてこのままでよい）
  - a. エンドポイントの表に handler の列を足した。旗の列は PR2 で足す
  - b. ent の呼び出しは、`entgo.io/ent` を import する `ent` パッケージとその下のパッケージのメソッドで見分ける
  - c. `Limit` / `ForUpdate` は同じ呼び出しの連なりにあるときだけ認識する。別の文の `Limit` は「LIMITなし」と出る（過剰に警告する側）
  - d. トランザクションの範囲は `Tx()` から `Commit()` までのソース上の順序で決める
  - e. 能力の実装は、コンストラクタの引数のうちフィールドと同じ型のものに渡した値の型で決める
  - f. 能力を2つ持つ usecase の DB操作は、能力ごとに `; ` で区切る
  - g. 起動時の副作用に `Schema.Create` に加えて DB接続（`ent.Open`）も出す
  - h. `reflect` の使用はパッケージ単位で出す
  - i. 解析の範囲は `./cmd/...` から辿れるパッケージに限る
- [x] テストケースの過不足: 足りない失敗ケースや境界値がないか: NG（ユーザー判断）
  - 足す: 別の文で付けた `Limit` が「LIMITなし」と出る（過剰に警告する側に倒した挙動を固定する）
  - 足さない: 分岐の中で `Commit()` するトランザクション（規約から外れる書き方で、正しく読めないと分かっている）
  - 足さない: handler が usecase を2つ呼ぶ（今の規約にない形で、該当するコードがない）

## 結果
- ツール: OK 3件 / NG 0件
- AI: OK 10件 / NG 0件 / 該当なし 3件（修正後。最初の確認では NG 2件: 計画書のテストケースの不足、何をするかだけのコメント）
- ユーザー: OK 2件 / NG 2件 / 該当なし 3件
- 直したコミット:
  - 3551f83 test: 生成器の既存の挙動を確かめるテストケースを足す（handler がメソッドでないルート、別の文の Limit、os/exec、ファイル操作。今の生成器のままで通る）
  - 25cff82 test: Execute 以外の usecase の呼び出しと domain 以外の interface のフィールドのテストを足す (Red)
  - 84404e7 fix: Execute 以外の usecase の呼び出しを解析不能に出し、domain の interface だけを能力とする (Green)
    - Execute 以外の呼び出しは「レシーバーから2段のフィールドを辿った先のメソッド」（`h.usecases.Get.Validate(...)`）を usecase の呼び出しとみなす。`c.Request.Context()` のようにレシーバー以外から辿るものは拾わない
    - 能力は、解析の範囲内にある `domain` という名前のパッケージの interface に限る（`error` のように Pkg が nil の型でも panic しない順序にした）
  - b1de923 refactor: 何をするかだけを書いたコメントを消す
- 直さなかった NG と理由:
  - 分岐の中で `Commit()` するトランザクションのテスト: 規約から外れる書き方で、正しく読めないと分かっている（ユーザー判断）
  - handler が usecase を2つ呼ぶテスト: 今の規約にない形で、該当するコードがない（ユーザー判断）

## issue にするか
| 項目 | 出どころ | 判断 | 理由 | issue のタイトル（する場合） |
|---|---|---|---|---|
| 分岐の中で `Commit()` するトランザクションを、生成器がソース上の順序で範囲を決めるため正しく読めない | ユーザーとの確認（テストケースの過不足・仕様の判断 d） | する（ユーザー判断） | 今のコードにはないが、書かれたときに誤った TX の範囲が黙って出力され、「読めないものは解析不能に出す」という完全性を破る | 構造のスナップショット: 分岐の中の Commit を含むトランザクションを解析不能として出す |
| handler が usecase を2つ呼ぶケースのテストがない | ユーザーとの確認（テストケースの過不足） | しない（ユーザー判断） | 今の規約にない形。生成器は2つ目も拾って並べるので黙って落とさない | - |
| 最初の実装（9dfc5db・e472579）が TDD の順を踏んでいない | AIのチェック（コミットとブランチ） | しない（ユーザー判断） | 進め方の記録で、コードに残る問題ではない。check.md に記録済み | - |
