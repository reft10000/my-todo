# due_date

## 目的
Todoに期限日（due_date）を付けられるようにする。作成・更新時に任意で指定・解除でき、取得系のレスポンスで返す。

## 仕様
- 形式は日付のみ `"YYYY-MM-DD"`（例: `"2026-12-31"`）。時刻・タイムゾーンは持たない
- `POST /todos`
  - リクエスト: `{"title": "買い物", "due_date": "2026-12-31"}`。`due_date` は任意で、省略または `null` なら未設定
  - レスポンス: 201。`{"id", "title", "description", "status", "due_date"}`
- `PATCH /todos/:id`
  - `due_date` キー省略: 変更しない
  - `"due_date": "2026-12-31"`: その日付に変更する
  - `"due_date": null`: 未設定に戻す
  - `title` / `description` / `status` / `due_date` がすべて省略されたら 400（既存の ErrNoUpdateFields）。`"due_date": null` だけでも更新項目ありとみなす
  - レスポンス: 200。`due_date` を含む
- `GET /todos`, `GET /todos/:id`
  - レスポンスの各Todoに `due_date` を含む。未設定なら `null`
- バリデーション
  - `"YYYY-MM-DD"` として解釈できない値（`"2026/12/31"`, `"2026-02-30"`, `"2026-12-31T00:00:00Z"`, 数値など）は 400 `invalid due_date`
  - 過去の日付は許可する（現在時刻との比較はしない）

## 変更するレイヤー
- domain:
  - `Todo` に `DueDate *time.Time` を追加（nil = 未設定）
  - `NewTodo(title, description string, dueDate *time.Time)` に変更
  - `(*Todo).ChangeDueDate(dueDate *time.Time)` を追加（nil で解除）。検証項目がないので error は返さない
- usecase:
  - `Create(ctx, title, description string, dueDate *time.Time)` に変更
  - `UpdateInput` に `DueDate *time.Time` と `ClearDueDate bool` を追加
    - `DueDate != nil` なら変更、`ClearDueDate` なら解除
    - 更新項目なしの判定に両方を含める
- handler / router:
  - 文字列 `"YYYY-MM-DD"` → `time.Time`（UTCの0時）への変換は handler で行う（API表現の解釈のため）
  - 不正な形式は handler で `ErrInvalidDueDate`（ErrorKindInvalid, `"invalid due_date"`）を返す。APIの入力形式のエラーなので handler パッケージに置く
  - PATCH 用に「省略 / null / 値あり」を区別する型を handler に作る（`UnmarshalJSON` を実装し、呼ばれたら「キーあり」とする）
  - `createTodoRequest` に `DueDate *string` を追加
  - `updateTodoRequest` に上記の型の `DueDate` を追加
  - `createTodoResponse` に `DueDate *string`（`json:"due_date"`、omitemptyなし → 未設定で `null`）を追加
  - レスポンスの詰め替えが Create / List / Get / Update の4か所に重複し、日付整形も入るので `toTodoResponse(domain.Todo)` に切り出す
  - `TodoUsecaseInterface.Create` のシグネチャ変更
  - router はルート追加なし
- infra（スキーマ変更あり）:
  - `schema/todo.go` に `field.Time("due_date").Optional().Nillable().SchemaType(map[string]string{dialect.MySQL: "date"})` を追加
  - `make ent-generate` → `make atlas-diff` でマイグレーションを生成
  - repository: Create は `SetNillableDueDate`、Update は nil なら `ClearDueDate`・値ありなら `SetDueDate`、`toDomainTodo` で詰め替える

## 影響範囲
- `domain.NewTodo` のシグネチャ変更。呼び出し元:
  - `internal/usecase/todo_usecase.go` (Create)
  - `internal/domain/todo_test.go`（6か所）
  - `internal/infra/mysql/todo_repository_test.go`（6か所）
  - `internal/adapter/router/router_test.go`（mockのCreate内）
- `usecase.TodoUsecase.Create` / `handler.TodoUsecaseInterface.Create` のシグネチャ変更。呼び出し元・実装:
  - `internal/adapter/handler/todo_handler.go`
  - `internal/adapter/handler/todo_handler_test.go`（mock と `On("Create", ...)` 2か所）
  - `internal/adapter/router/router_test.go`（mock）
  - `internal/usecase/todo_usecase_test.go`
- `usecase.UpdateInput` はフィールド追加のみ。既存のリテラルはフィールド名指定なので修正不要
- 既存エンドポイントのレスポンス: 全Todoレスポンスに `due_date` が増える（追加のみなので後方互換）
- 既存のテスト: `router_test.go:68` が `JSONEq` でレスポンス全体を比較しているので `"due_date":null` を足す
- 既存データ: `due_date` カラムを NULL 許可で追加し、既存行は NULL（未設定）になる。生成されたSQLが `date NULL` になっていることを確認する
- 日付の往復: DATE カラムは `parseTime=true` で DSN の `loc`（デフォルトUTC）の0時として読まれる。handler もUTCの0時で作るので一致する。DSN に `loc` を指定する場合はずれうる点に注意

## ステップ
1. domain: NewTodo が due_date を受け取り保持する
   - テストケース: due_date付きで作成できる / nil で作成でき未設定になる
2. domain: ChangeDueDate
   - テストケース: 日付を設定できる / 別の日付に変更できる / nil で解除できる
3. usecase: Create で due_date を渡す
   - テストケース: due_date付きで作成され repo.Create に渡る / nil なら未設定で渡る
4. usecase: Update で due_date を更新・解除する
   - テストケース: due_dateだけ更新できる / ClearDueDate で解除できる / ClearDueDate だけでも ErrNoUpdateFields にならない / 全項目なしは ErrNoUpdateFields のまま
5. handler: Create で due_date を受け取り、全レスポンスに due_date を含める
   - テストケース: `"2026-12-31"` が time に変換されて usecase に渡りレスポンスに `"2026-12-31"` で返る / 省略・null は nil で渡りレスポンスは `null` / 不正な形式（`"2026/12/31"`, `"2026-02-30"`, RFC3339, 数値）は 400 `invalid due_date` で usecase を呼ばない / Get・List のレスポンスに due_date が含まれる（設定あり・なし）
6. handler: Update で due_date の 省略 / 値 / null を区別して UpdateInput に渡す
   - テストケース: 省略 → DueDate nil・ClearDueDate false / 値 → DueDate に変換して渡る / null → ClearDueDate true / 不正な形式は 400
7. handler（Refactor）: レスポンスの詰め替えを `toTodoResponse` にまとめる
8. router: mock のシグネチャ追従と、JSONEq の期待値に `"due_date":null` を追加（振る舞いの変更なし）
9. infra: スキーマに due_date を追加し、ent-generate・atlas-diff でマイグレーション生成、差分を確認
10. repository: Create / Update / FindByID / List で due_date を保存・取得する
    - テストケース: due_date付きで保存して FindByID で同じ日付が取れる / 未設定は nil で取れる / Update で設定・変更・解除できる / List で due_date が返る

## 対象外
- due_date での絞り込み・並び替え（期限切れ一覧、期限順ソートなど）
- 時刻・タイムゾーン付きの期限
- 過去日付の禁止、期限切れの判定
- リマインド・通知
