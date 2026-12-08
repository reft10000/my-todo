# 同時更新で変更が消えないようにする（lost update の修正）

## 目的
`PATCH /todos/:id` を同じ Todo に対して同時に送ったとき、片方の変更が消えないようにする。

今は `UpdateTodo` が `FindByID` → ドメイン操作 → `Update` を別々に呼び、その間にトランザクションもロックもない。`Update` は全フィールドを上書きするので、次のように重なると A の変更が消える。

```
A: FindByID（title=買い物, status=pending）
B: FindByID（title=買い物, status=pending）
A: ChangeTitle(掃除) → Update（title=掃除, status=pending）
B: ChangeStatus(done) → Update（title=買い物, status=done）  ← A の title が消える
```

直し方は、読み込みと書き込みを1つの能力（ポート）にまとめ、infra でトランザクションと行ロックの中で行う形にする。usecase は「読んでから別々に書く」書き方自体ができなくなる（設計で不可能にする）。

## 仕様
- エンドポイント・リクエスト・レスポンス・ステータスコードは変えない
- 同じ Todo への更新は直列化される。後から来た更新は、先の更新がコミットされた後の状態に対して変更を適用する
- エラーの扱いは今と同じ
  - Todo がなければ 404（`domain.ErrNotFound`）
  - 検証エラー（`ErrInvalidTitle` など）は 400。このとき DB は変更しない（ロールバックする）
  - 更新するフィールドが1つもなければ 400（`ErrNoUpdateFields`）。DB にはアクセスしない

## 変更するレイヤー
- domain:
  - `TodoUpdater` のシグネチャを `Update(ctx, id uuid.UUID, fn func(*Todo) error) error` に変える
    - 実装は、id の Todo を読み、`fn` で変更し、保存する。`fn` がエラーを返したら保存せず、そのエラーを返す
    - `fn` の中ではドメインのメソッドだけを呼ぶ（I/O をするとロックの時間が延びる）
- usecase:
  - `UpdateTodo` は `TodoUpdater` だけを受け取る（`TodoFinder` を外す）
  - 入力の変更（`ChangeTitle` など）を `fn` の中で行う
- handler / router: 変更なし
- infra:
  - `generate.go` で ent の `sql/lock` フィーチャーを有効にし、`make ent-generate` で生成し直す（`ForUpdate` を使うため）。schema の変更はないので、マイグレーションは不要
  - `TodoRepository.Update` を、トランザクションの中で `SELECT ... FOR UPDATE` → `fn` → `UPDATE` → コミットする形にする。途中でエラーならロールバックする
- cmd/api/main.go: `usecase.NewUpdateTodo(repo)` にする
- CLAUDE.md: 「読み込んでから書き込む更新は、読み込みと書き込みをまとめたポートにし、infra でトランザクションの中で行う」を追記する

## 影響範囲
- `domain.TodoUpdater.Update` のシグネチャ変更
  - 実装: `internal/infra/mysql/todo_repository.go`
  - 呼び出し元: `internal/usecase/todo_usecase.go`（`UpdateTodo`）
- `usecase.NewUpdateTodo` の引数変更
  - 呼び出し元: `cmd/api/main.go`、`internal/usecase/todo_usecase_test.go`
- 修正が必要な既存のテスト
  - usecase の `TestUpdateTodo`: モックの `UpdateFunc` を新しいシグネチャにする。モックは「`fn` を呼び、エラーなら保存せずに返す」という repository と同じ動きをさせ、既存の `wantUpdate`（保存されたか）の意味を保つ。`findErr` のケースは、モックが `fn` を呼ばずにエラーを返す形にする
  - repository の `TestTodoRepository_Update`: `repo.Update(ctx, todo)` を `repo.Update(ctx, id, fn)` の形にする
- 既存のエンドポイント: 振る舞いの変更なし（同時更新のときだけ結果が変わる）
- 生成コード: `sql/lock` フィーチャーの有効化で `internal/infra/ent/` 以下に `ForUpdate` などが追加される
- 既存データ: 影響なし

## ステップ
1. refactor: `TodoUpdater` を `Update(ctx, id, fn)` に変え、usecase・infra・main.go・テストを合わせる。infra はこの時点ではロックなし（`Get` → `fn` → `UpdateOneID`）で、振る舞いは今と同じ（lost update も残る）
   - usecase のテストケース（中身は変えない）:
     - タイトルのみ / ステータスのみ / 両方 / description / due_date / due_date解除 → 保存され、各フィールドが期待どおり
     - すべて未指定 → `ErrNoUpdateFields`、updater は呼ばれない
     - タイトル不正 / ステータス不正 / description不正 → 各エラー、保存されない
     - not found → `ErrNotFound`、保存されない
     - DB error → エラー、保存が試みられる
   - repository のテストケース（既存）: 正常系 / due_date変更 / due_date解除 / not found
   - repository に追加: `fn` がエラーを返したら、そのエラーが返り、DB は変更されない
2. Red: repository で、同じ Todo への同時更新の両方が反映されることを確かめるテストを書く
   - テストケース: A が `fn` の中にいる間に B が `Update` を始める。A は title を、B は status を変える。両方終わった後、title と status の両方が変わっている
   - 決定的に失敗させるため、A の `fn` は「B の `fn` が呼ばれる」か「一定時間経つ」まで待つ。ロックがなければ B の `fn` が先に呼ばれて A の変更が消え、ロックがあれば B は A のコミットまで待たされる
3. Green: `generate.go` に `--feature sql/lock` を足して `make ent-generate` し、`TodoRepository.Update` をトランザクション＋`ForUpdate` にする
4. CLAUDE.md を更新する

## 対象外
- 楽観ロック（version カラム）。行ロックで足りるので使わない。複数のサーバや長い編集セッションで必要になったら検討する
- 構造のスナップショット（別の計画書 `.plans/20261208-structure-snapshot/plan.md`）
- 他の操作のトランザクション化（`Create` / `Delete` は1文なので不要）
