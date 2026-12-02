# description

## 目的
Todoに補足メモ（description）を付けられるようにする。作成・更新時に任意で指定でき、取得系のレスポンスで返す。

## 仕様
- `POST /todos`
  - リクエスト: `{"title": "買い物", "description": "牛乳と卵"}`。`description` は任意で、省略時は `""`
  - レスポンス: 201。`{"id", "title", "description", "status"}`
- `PATCH /todos/:id`
  - リクエスト: `description` は任意。省略時は変更しない。`""` を渡すと空にする
  - `title` / `status` / `description` がすべて省略されたら 400（既存の ErrNoUpdateFields）
  - レスポンス: 200。`description` を含む
- `GET /todos`, `GET /todos/:id`
  - レスポンスの各Todoに `description` を含む（未設定なら `""`）
- バリデーション
  - 1000文字（rune数）を超えたら 400 `invalid description`
  - 空文字・空白だけの文字列は許可する（titleと違って必須ではないため）

## 変更するレイヤー
- domain:
  - `Todo` に `Description string` を追加
  - `MaxDescriptionLength = 1000` を追加
  - `NewTodo(title, description string)` に変更し、descriptionも検証する
  - `(*Todo).ChangeDescription(description string) error` を追加
  - `ErrInvalidDescription`（ErrorKindInvalid）を追加
- usecase:
  - `Create(ctx, title, description string)` に変更
  - `UpdateInput` に `Description *string` を追加し、`Update` で `ChangeDescription` を呼ぶ
  - 更新項目なしの判定に `Description` を含める
- handler / router:
  - `createTodoRequest` に `Description string`（任意）を追加
  - `updateTodoRequest` に `Description *string` を追加
  - `createTodoResponse` に `Description string` を追加し、Create / List / Get / Update で詰める
  - `TodoUsecaseInterface.Create` のシグネチャ変更
  - router はルート追加なし
- infra（スキーマ変更あり）:
  - `schema/todo.go` に `field.Text("description").Default("")` を追加
  - `make ent-generate` → `make atlas-diff` でマイグレーションを生成
  - repository の Create / Update で description を保存し、List / FindByID で詰め替える

## 影響範囲
- `domain.NewTodo` のシグネチャ変更。呼び出し元:
  - `internal/usecase/todo_usecase.go` (Create)
  - `internal/domain/todo_test.go`
  - `internal/infra/mysql/todo_repository_test.go`
  - `internal/adapter/router/router_test.go`（mockのCreate内）
- `usecase.TodoUsecase.Create` / `handler.TodoUsecaseInterface.Create` のシグネチャ変更。呼び出し元・実装:
  - `internal/adapter/handler/todo_handler.go`
  - `internal/adapter/handler/todo_handler_test.go`（mock と `On("Create", ...)`）
  - `internal/adapter/router/router_test.go`（mock）
  - `internal/usecase/todo_usecase_test.go`
- 既存エンドポイントのレスポンス: 全Todoレスポンスに `description` が増える（追加のみなので後方互換）
- 既存のテスト: 上記のシグネチャ変更に追従する修正が必要。レスポンスJSONを完全一致で比較しているテストがあれば `description` を足す
- 既存データ: `description` カラムを NOT NULL で追加し、既存行は `""` になる。生成されたSQLのデフォルト値（MySQLのTEXTは式デフォルト `('')` が必要）を確認する

## ステップ
1. domain: NewTodo が description を受け取り保持する
   - テストケース: description付きで作成できる / 空文字で作成できる / 1000文字ちょうどはOK / 1001文字は ErrInvalidDescription
2. domain: ChangeDescription
   - テストケース: 変更できる / 空文字に変更できる / 1001文字は ErrInvalidDescription で値は変わらない
3. usecase: Create で description を渡す
   - テストケース: description付きで作成され repo.Create に渡る / 長すぎると ErrInvalidDescription で repo を呼ばない
4. usecase: Update で description を更新する
   - テストケース: descriptionだけ更新できる / `""` で空にできる / 長すぎると ErrInvalidDescription / 全項目nilは ErrNoUpdateFields のまま
5. handler: Create / Update のリクエストで description を受け取り、全レスポンスに description を含める
   - テストケース: Create で description が usecase に渡りレスポンスに含まれる / 省略時は `""` で渡る / Update で description が UpdateInput に渡る / Get・List のレスポンスに description が含まれる
6. router: mock のシグネチャ追従（振る舞いの変更なし）
7. infra: スキーマに description を追加し、ent-generate・atlas-diff でマイグレーション生成、差分を確認
8. repository: Create / Update / FindByID / List で description を保存・取得する
   - テストケース: description付きで保存して FindByID で取れる / Update で description が更新される / List で description が返る

## 対象外
- description での検索・絞り込み
- description の NULL 表現（未設定と空文字の区別）
- Markdown 等のフォーマット解釈
