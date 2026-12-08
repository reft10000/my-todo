# ポートを操作単位に分ける（ヘキサゴナル化）

## 目的
AIが書いたコードに対して、人が確認する範囲を最小にする。そのために、保証したい性質をできるだけ「設計で不可能にする」「機械で止める」側に移し、人が見るものを「どの操作が、どの能力（ポート）を持っているか」の表に絞る。

今の構成では `TodoUsecase` と `TodoRepository` が全操作の共有物になっており、どの操作がどの副作用を起こすかは本体を読まないと分からない。ポートを操作単位に分け、各usecaseが必要な能力だけを受け取るようにすると、次のことが型から分かる・保証される。

- 読み取り系の操作（Get・List）は、書き込みの能力を持たないので書き込めない
- 各操作が持つ能力は、コンストラクタの引数を見れば漏れなく分かる
- ある操作の変更が、無関係な操作に波及しない

## アーキテクチャの決定
軸ごとに評価し、次の組み合わせにした。

| 軸 | 採用 | 不採用・保留 |
|---|---|---|
| 全体の分割 | ヘキサゴナル（層分割を維持し、ポートを操作単位に細かくする） | Vertical Slice（層ごとの確認と機械化を優先する）、宣言的ワークフロー（実行エンジンを作るコストが大きい） |
| 副作用の扱い | 能力の受け渡し（狭いinterface）＋ Functional Core, Imperative Shell（ドメインのメソッドは純粋なまま維持） | 副作用を値で返す（保守性とコストで負ける。複雑な書き込み処理が出てきたら、その処理だけに検討する） |
| 読み取りと書き込み | 分けない | 軽いCQRS（`TodoLister` を分ければ結合の大部分は切れる。読み取りが複雑になったら検討する） |

横方向の結合は、知識の共有（検証ルール、ステータスの定義、ent ↔ domain の詰め替え）なら許容する。都合による共有（全操作を1つの構造体に入れる、など）は切る。

## 仕様
- 外部から見た振る舞いは変えない（リファクタリング）。エンドポイント・リクエスト・レスポンス・ステータスコードはすべて今のまま
- lost update の修正は振る舞いが変わるので、このPRでは行わない（「次のPR」を参照）

## 変更するレイヤー
- domain:
  - `TodoRepository` を、操作ごとのポートに分ける
    - `TodoCreator`: `Create(ctx, *Todo) error`
    - `TodoLister`: `List(ctx, ListParams) (ListResult[Todo], error)`
    - `TodoFinder`: `FindByID(ctx, uuid.UUID) (*Todo, error)`
    - `TodoUpdater`: `Update(ctx, *Todo) error`（このPRではシグネチャを変えない）
    - `TodoDeleter`: `Delete(ctx, uuid.UUID) error`
  - `TodoRepository` は削除する
- usecase:
  - `TodoUsecase` を操作ごとの構造体に分ける。メソッドは `Execute`
  - 各構造体が受け取る能力

    | | CreateTodo | ListTodos | GetTodo | UpdateTodo | DeleteTodo |
    |---|---|---|---|---|---|
    | TodoCreator | ✓ | | | | |
    | TodoLister | | ✓ | | | |
    | TodoFinder | | | ✓ | ✓ | |
    | TodoUpdater | | | | ✓ | |
    | TodoDeleter | | | | | ✓ |

  - `ListInput` / `UpdateInput` / `ErrNoUpdateFields` はそのまま
- handler / router:
  - `TodoUsecaseInterface` を削除し、handler側で操作ごとの小さなinterface（`Execute` を1つだけ持つ）を定義する
  - `NewTodoHandler` は操作ごとのusecaseを受け取る
  - router はルートの変更なし
- infra:
  - `TodoRepository` の実装は変えない
  - `var _ domain.TodoRepository = ...` を、5つのポートそれぞれのアサーションに置き換える
  - スキーマ変更なし
- cmd/api/main.go:
  - 1つのrepositoryを、5つのusecaseにそれぞれ必要な能力として渡す
- CLAUDE.md:
  - アーキテクチャの節に「usecaseは操作ごとに分け、必要なポートだけを受け取る」「ポートは操作単位で domain に定義する」を追記する

## 影響範囲
- `domain.TodoRepository` の参照元
  - `internal/usecase/todo_usecase.go`（`TodoUsecase.repo`）
  - `internal/infra/mysql/todo_repository.go`（型アサーション）
- `usecase.NewTodoUsecase` / `usecase.TodoUsecase` の参照元
  - `cmd/api/main.go`
  - `internal/usecase/todo_usecase_test.go`
- `handler.TodoUsecaseInterface` / `handler.NewTodoHandler` の参照元
  - `cmd/api/main.go`
  - `internal/adapter/handler/todo_handler_test.go`（`mockTodoUsecase`）
  - `internal/adapter/router/router_test.go`（`mockTodoUsecase`）
- 修正が必要な既存のテスト
  - usecase: `mockTodoRepository` を、ポートごとのフェイク（関数フィールドを持つ構造体）に分ける。テストケースの中身は変えない
  - handler: `mockTodoUsecase` を操作ごとのモックに分ける。テストケースの中身は変えない
  - router: モックを操作ごとに分ける
  - repository: 変更なし
- 既存のエンドポイント: 振る舞いの変更なし
- 既存データ: 影響なし

## ステップ
リファクタリングなので、各ステップで既存のテストが通り続けることを確認しながら進める。

1. domain: `TodoRepository` と並べて、操作ごとのポートを追加する（この時点では `TodoRepository` は残す）
   - 確認: `make test` が通る
2. usecase: 操作ごとの構造体（`CreateTodo` / `ListTodos` / `GetTodo` / `UpdateTodo` / `DeleteTodo`）に分け、必要なポートだけを受け取るようにする
   - テスト: 既存の `TestTodoUsecase_*` を、操作ごとの構造体とポートごとのフェイクに置き換える。ケースの中身は変えない
   - 確認: `GetTodo` と `ListTodos` のコンストラクタが、書き込みのポートを受け取らないこと
3. handler: `TodoUsecaseInterface` を操作ごとの小さなinterfaceに分け、`NewTodoHandler` の引数を変える
   - テスト: 既存の `TestTodoHandler_*` のモックを操作ごとに分ける。ケースの中身は変えない
4. router: テストのモックを操作ごとに分ける
5. cmd/api/main.go: 5つのusecaseを組み立てて handler に渡す
6. infra: 型アサーションを5つのポートに置き換え、`domain.TodoRepository` と `usecase.TodoUsecase` を削除する
   - 確認: `make lint`（depguard）、`make test` が通る
7. CLAUDE.md: アーキテクチャの節を更新する

## 次のPR（このPRではやらない）
1. `fix/lost-update`: 同時更新で変更が消えないようにする
   - `TodoUpdater` を `Update(ctx, id, fn func(*Todo) error) error` に変え、infraでトランザクションの中で `SELECT ... FOR UPDATE` → `fn` → 保存を行う
   - ent の `sql/lock` フィーチャーを `generate.go` で有効にする
   - `UpdateTodo` は `TodoFinder` を受け取らなくなる（能力の表の差分として現れる）
   - `fn` の中ではドメインのメソッドだけを呼ぶ（トランザクションを長くしない）
   - テスト: repository のテストで、同じTodoへの並行した更新が両方反映されることを確かめる
2. 能力の表の抽出: usecaseのコンストラクタの引数から「操作×ポート」の表を生成し、スナップショットとしてコミットする。CIで再生成して差分があれば失敗させ、PRで人が差分を判断する
3. usecaseでのポートの型アサーション（`finder.(domain.TodoUpdater)` など）を禁止するlint。持っていない能力を取り出す抜け道になるため

## 対象外
- 判断待ちのもの（このPRとは別に意図を決める）
  - 起動時の `client.Schema.Create`（`internal/infra/mysql/db.go`）。Atlasでマイグレーションを管理する方針と重なっている
  - `domain.Todo` のフィールドの非公開化。検証を通さずに値を書き換えられるのを設計で防げるが、infraでの詰め替えに再構築用のコンストラクタが必要になる
- 使われていない `FilterParams.UserID` と `SortParams` の削除（別の `refactor/` ブランチで行う）
- 副作用を値で返す形・CQRS（上の決定のとおり、必要になったら検討する）
