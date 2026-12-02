# 一覧のステータス絞り込み

## 目的
`GET /todos` で、指定したステータスの Todo だけを取得できるようにする。未着手のものだけを見る、などの使い方を想定する。

## 仕様
- `GET /todos?status=pending`
  - `status` は `pending` / `in_progress` / `done` のどれか1つ
  - `status` を省略したら、これまでどおり全件が対象
  - `page` / `limit` と組み合わせられる。`total` と `has_next` は、絞り込んだ後の件数で計算する
  - 該当する Todo がなければ 200 で `todos: []`、`total: 0`
- バリデーション
  - 上記の3つ以外の値（`unknown`、大文字の `DONE` など）は 400 `invalid status`（既存の `ErrInvalidStatus`）
  - `status=`（キーはあるが値が空）も 400。省略とは区別する
  - 複数指定（`status=pending&status=done`）は最初の値だけを使う（gin の `c.GetQuery` の動作）

## 変更するレイヤー
- domain:
  - `ParseStatus(s string) (Status, error)` を追加。不正なら `ErrInvalidStatus`
  - `FilterParams.Status` を `*string` から `*Status` に変える
- usecase:
  - `ListInput` に `Status *string` を追加（nil = 絞り込まない）
  - `List` で `ParseStatus` し、`ListParams.Filter` に詰める。不正なら repository を呼ばずに `ErrInvalidStatus` を返す
- handler / router:
  - `List` で `c.GetQuery("status")` を使い、キーがあれば値を `ListInput.Status` に渡す（値の検証は usecase / domain に任せる）
  - router はルート追加なし
- infra（スキーマ変更あり）:
  - `schema/todo.go` に `index.Fields("status", "created_at")` を追加し、`make ent-generate` → `make atlas-diff` でマイグレーションを生成
    - 絞り込んだときの `WHERE status = ? ORDER BY created_at LIMIT ?` と `COUNT(*) WHERE status = ?` の両方で使うため、`created_at` まで含めた複合 index にする
  - repository の `List` で、`Filter.Status` があれば Count と取得の両方に `Where(status = ?)` を付ける

## 影響範囲
- `domain.FilterParams.Status` の型変更。今は使っている箇所がないので、呼び出し元の修正はない
- `usecase.ListInput` はフィールド追加のみ。既存のリテラルはフィールド名指定なので修正不要
- handler のテストの `usecase.ListInput{Page: 1, Limit: 20}` は、`status` を指定しなければ `Status: nil` のままなので変わらない
- 既存エンドポイントのレスポンス: 変更なし（`status` を省略したときの結果は今と同じ）
- 既存データへの影響: index の追加のみ。データの変更はない

## ステップ
1. domain: `ParseStatus` で文字列をステータスに変換する
   - テストケース: `pending` / `in_progress` / `done` はそれぞれの `Status` を返す。`""`・`unknown`・`DONE` は `ErrInvalidStatus`
2. usecase: `List` でステータスを絞り込み条件に渡す
   - テストケース:
     - `Status: nil` → `ListParams.Filter` が nil
     - `Status: "done"` → `ListParams.Filter.Status` が `StatusDone`
     - `Status: "unknown"` → `ErrInvalidStatus`、repository は呼ばれない
3. handler: `List` で `status` クエリを `ListInput` に渡す
   - テストケース:
     - `?status=pending` → `ListInput{Page: 1, Limit: 20, Status: "pending"}` で usecase が呼ばれる
     - `?status=` → `Status: ""` で usecase が呼ばれる（空を省略と区別する）
     - 省略 → `Status: nil`（既存のテストのまま）
     - usecase が `ErrInvalidStatus` を返したら、そのエラーを `c.Error` に積む
4. infra: `todos` に `(status, created_at)` の index を追加する（schema → `make ent-generate` → `make atlas-diff`）
5. repository: `List` でステータスを絞り込む
   - テストケース:
     - pending 2件・done 1件を作り、`Filter.Status = pending`・`limit=1` → 1件、`Total` 2、`HasNext` true。返った Todo の `Status` がすべて pending
     - `Filter.Status = in_progress`（該当なし）→ 0件、`Total` 0、`HasNext` false
     - `Filter` が nil → 3件すべて（既存のテストで確認済み）
   - 確認: ローカルの DB で `EXPLAIN` し、絞り込みの取得と COUNT の両方で index が使われることを確かめる（結果は check.md に書く）

## 対象外
- 期限切れでの絞り込み（`overdue=true`）。現在日付の扱いを決める必要があるので、別の機能にする
- 複数ステータスの同時指定（`status=pending,in_progress`）
- `status` を省略したときの `ORDER BY created_at` に効く index。今回の絞り込みとは別の性能改善なので扱わない
- 使われていない `FilterParams.UserID` と `SortParams` の削除。今回の機能とは別の整理なので、別の `refactor/` ブランチで行う
