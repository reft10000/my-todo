# 構造のスナップショット

## 目的
AIが書いたコードに対して、人がコードを全部読まずに責任を持てるようにする。コードから「構造」を決定的に抽出したスナップショット（`docs/structure.md`）をコミットしておき、PRではその差分だけを人が判断する。

役割の分担は次のとおり。

| 担保するもの | 手段 |
|---|---|
| 振る舞い・値の正しさ | テスト |
| 設計方針から分かっているルール（依存の向き、エラーの握りつぶし など） | lint（depguard・errcheck など） |
| 意図の判断が必要な構造（どの操作がどの副作用を持つか、境界をどのデータが越えるか など） | **このスナップショットの差分を人が判断する** |

信頼の根拠は「生成器」に置く。生成器は小さく変更も少ないので、人が読み、テストで担保する。生成器が次の性質を満たせば、人は差分だけを見ればよい。

- 決定性: 同じコードからは同じ出力が出る
- 完全性: 選んだ観点について漏れがない。規約通りに読めないものは「解析不能」として出力に出し、黙って落とさない
- 健全性: 出力にあるものはコードに実在する（過大近似は許容する）
- 追跡性: 各要素がコードの位置に対応する

## 前提
- リファクタリング（#44）と lost update の修正（#46）はマージ済み。生成器は次の規約に乗って解析する
  - router: `SetupRouter` の中で `router.GET("/todos", todoHandler.List)` のように、gin のメソッドにパスの文字列リテラルと handler のメソッドを渡す
  - handler: `h.usecases.<フィールド>.Execute(...)` で usecase を呼ぶ。フィールドは `handler.TodoUsecases` のもの
  - cmd/api/main.go: `handler.TodoUsecases{Create: usecase.NewCreateTodo(repo), ...}` の構造体リテラルで、フィールドに usecase のコンストラクタの戻り値を入れる
  - usecase: 操作ごとの構造体で、`Execute` メソッドを1つ持つ。持つ能力は、型が domain の interface（ポート）であるフィールド
  - ポートの実装: main.go でコンストラクタに渡した値の型（例: `*mysql.TodoRepository`）のメソッド。DB へのアクセスは ent のビルダー経由
- 規約から外れたコードは「解析不能」として出力に出し、黙って落とさない

## 仕様
### 出力（`docs/structure.md`）
次の5つの節を、決まった順序で出力する。各節の行は名前順に並べる。行番号は出力に含めない（無関係な変更で差分が揺れないように）。

1. エンドポイントの表

   | エンドポイント | usecase | 能力 | DB操作 | 旗 |
   |---|---|---|---|---|
   | PATCH /todos/:id | UpdateTodo | TodoUpdater | todos: TX { SELECT FOR UPDATE, UPDATE } | |

2. 能力の実装の表

   | 能力 | 実装 | DB操作 |
   |---|---|---|
   | TodoLister.List | mysql.TodoRepository.List | todos: COUNT, SELECT (LIMITあり) |

3. 骨格（usecase ごと）。能力の呼び出しと、それを囲む `if` / `for` / `switch` / `go` / コールバックだけを残す。条件式の中身、ドメインのメソッドの呼び出し、代入、エラーの包み直しは消す

   ```
   UpdateTodo.Execute
     1. TodoUpdater.Update
   ```

4. 境界でのデータの対応表（リクエスト → usecaseの入力 → ドメイン、ドメイン → DB、DB → ドメイン、ドメイン → レスポンス）
5. その他の一覧。該当がなくても「なし」と出す
   - 起動時の副作用（`main` から呼ばれる初期化での DB 操作。例: `Schema.Create`）
   - goroutine の起動（`go` 文）
   - DB 以外の外部I/O（`net/http` のクライアント、`os/exec`、ファイル操作 など）
   - 解析不能な呼び出し（usecase の中で、能力でもドメインでもないものの呼び出し、分類できない ent の呼び出し、`reflect` の使用）

### 旗
エンドポイントの表に、骨格から計算した旗を出す。旗が立った行は骨格を重点的に見る。
- 条件付き: 能力の呼び出しが `if` / `switch` の中にある
- 繰り返し: 能力の呼び出しが `for` の中にある
- 書き込み後に別の能力: 書き込みの能力の後に、別の能力を呼んでいる

### コマンド
- `go run ./tools/structure <モジュールのルート>`: 指定したディレクトリのコードを解析し、Markdown を標準出力に書く。ルートを引数で受け取るのは、別のコミットを worktree に取り出して比べられるようにするため
- `make structure`: `docs/structure.md` を生成する
- `make check`: 生成し直して `docs/structure.md` に差分があれば失敗する

## 変更する箇所
- `tools/structure/`（新規）: 生成器。アプリのレイヤーとは独立させ、depguard の対象（`internal/**`）に入れない
  - `golang.org/x/tools/go/packages` で型情報付きのASTを読む。解析は静的に行い、アプリのパッケージを import して実行しない（別のコミットのコードも解析できるようにするため）
- `tools/structure/testdata/`（新規）: 生成器のテスト用の小さなパッケージ
- `docs/structure.md`（新規）: 生成物。手で編集しない
- `Makefile`: `structure` を追加し、`check` に差分の確認を足す
- `go.mod`: `golang.org/x/tools` を追加
- `CLAUDE.md`: コマンドに `make structure` を追記し、「`docs/structure.md` は生成物なので手で編集しない」「PRでは差分を確認する」を書く

## 影響範囲
- アプリのコード（`cmd/api`・`internal/`）の変更はない
- 既存のエンドポイント・データへの影響はない
- `make check` が `docs/structure.md` の差分でも失敗するようになる。以降、構造が変わるPRでは `make structure` の実行が必要になる

## PRの分け方とステップ
段階ごとに1PRにする。

### PR1: エンドポイントの表・能力の実装の表・その他の一覧（このPR）
testdata には、規約どおりの小さなモジュール（router・handler・main・usecase・domain・infra と ent のビルダーを模したもの）を置き、各ステップはそれに対して出力を確かめる。

1. エンドポイント → handler: router の中の gin のメソッド呼び出し（`GET` / `POST` / `PUT` / `PATCH` / `DELETE`）から、メソッド・パス・handler のメソッドを拾う
   - テストケース: 5つのルートが拾える / パスが文字列リテラルでない・handler がメソッド値でないものは「解析不能」に出る / handler のメソッドでない関数（`/health` の無名関数）は usecase なしの行として出る
2. handler → usecase のフィールド: handler のメソッドの中の `h.usecases.<フィールド>.Execute` を拾う
   - テストケース: 各メソッドで1つ拾える / `Execute` 以外の呼び出しや、フィールドが辿れないものは「解析不能」に出る
3. フィールド → usecase: main.go の `handler.TodoUsecases{...}` の構造体リテラルから、フィールドに入るコンストラクタを拾い、その戻り値の型を usecase とする
   - テストケース: 5つの対応が取れる / コンストラクタの呼び出しでない値は「解析不能」に出る
4. usecase → 能力: usecase の構造体のフィールドのうち、型が domain の interface のものを拾う
   - テストケース: 1つ持つ / 2つ持つ / domain の interface でないフィールドは拾わない
5. 能力 → 実装: main.go でコンストラクタに渡した引数の型から、ポートのメソッドの実装（例: `mysql.TodoRepository.Update`）を決める
   - テストケース: 対応が取れる / 引数の型が具体的な型でない（interface のまま）ものは「解析不能」に出る
6. 実装 → DB操作: 実装のメソッドの中の ent の呼び出しを分類する。テーブル名は ent の生成コードの `Table` 定数から取る
   - `Create` → INSERT、`Query`+`All` / `Get` / `Only` → SELECT、`Count` → COUNT、`UpdateOneID` / `Update` → UPDATE、`DeleteOneID` / `Delete` → DELETE、`Tx` → TX { ... }、`ForUpdate` → FOR UPDATE、`All` に `Limit` があれば「LIMITあり」
   - テストケース: 各分類 / `Limit` なしの `All` は「LIMITなし」/ トランザクションの中の操作は TX { } の中に出る / 分類できない ent の呼び出しは「解析不能」に出る
7. その他の一覧: `go` 文、外部I/O の import（`net/http` のクライアント、`os/exec`、`os` のファイル操作）、main から呼ばれる初期化での ent の呼び出し（`Schema.Create`）、`reflect` の使用を拾う
   - テストケース: 該当があれば出る / 該当なしのときに「なし」と出る
8. 出力: 決まった順序で Markdown を書き出す
   - テストケース: 同じ入力から2回生成して、出力が一致する（決定性）
9. 生成器の完全性のテスト: testdata のコードに書き込みを1つ足した版を用意し、出力の差分にその書き込みが必ず現れることを確かめる
10. `make structure` を追加し、このリポジトリの `docs/structure.md` を生成してコミットする。CLAUDE.md のコマンドに `make structure` を追記し、「`docs/structure.md` は生成物なので手で編集しない」を書く

### PR2: 骨格と旗
1. `Execute` の本体を辿り、能力の呼び出しと、それを囲む構造を記録する
   - テストケース: 直列 / `if` の中 / `for` の中 / `go` の中 / コールバックの中
2. 骨格から旗を計算し、エンドポイントの表に出す

### PR3: 境界でのデータの対応表
1. リクエスト構造体の `json` タグ → usecase の入力への詰め替え（handler の構造体リテラル）
2. usecase の入力 → ドメインのメソッドの引数
3. ドメイン ↔ DB（repository の `Set*` の呼び出し、`toDomainTodo`）
4. ドメイン → レスポンス（`toTodoResponse`）
   - テストケース: フィールドを1つ足したら、対応表の差分に現れる

### PR4: CI への組み込み
1. `make check` で再生成し、差分があれば失敗させる
2. CLAUDE.md を更新する

## 検証
lost update の修正（#46）の前のコミット（`dbf4679`）を worktree に取り出して生成し、今の main の出力と比べる。エンドポイントの表の `PATCH /todos/:id` の行で、能力から `TodoFinder` が消え、DB操作が `todos: SELECT, UPDATE` から `todos: TX { SELECT FOR UPDATE, UPDATE }` に変わる差分が出ることを確かめる。結果は check.md に書く。これを、このアイデアが機能するかの最初の検証にする。

## 対象外
- 制御フロー全体・値の流れ（テストの担当）
- 依存の向き・エラーの握りつぶし（lint の担当）
- Mermaid などの図の生成（同じデータから全体を眺める用に、必要になったら足す）
- lint として止めるルール（usecase での能力の型アサーション、ループ内の能力呼び出し、usecase での `go` 文、書き込みの能力は1つまで）。旗で見て運用が固まってから、別のPRで機械化する
- 判断待ち: `domain.Todo` のフィールドの非公開化（Parse, don't validate を効かせるため）。データの対応表とは独立に決める
