# CLAUDE.md

## プロジェクト概要

Go製のTodo REST API。レイヤードアーキテクチャ（クリーンアーキテクチャ寄り）の学習を目的としている。

- Go / Gin / ent / MySQL 8.0 / Atlas / testify / testcontainers

## コマンド

```bash
docker-compose up -d   # MySQL起動
make atlas-apply       # マイグレーション適用
make run               # サーバ起動 (:8080)
make test              # 全テスト（repositoryのテストはtestcontainersでDockerを使う）
make lint              # golangci-lint（depguard で import の向きも確かめる）
make check             # gofmt・entの生成物・既存マイグレーション・atlas.sum の確認（コミット済みの状態で実行する）
make fmt               # gofmt
make ent-generate      # entのコード生成
make atlas-diff        # schemaの差分からマイグレーションファイルを生成
make structure         # コードから構造を抽出して docs/structure.md を生成
```

変更後は `make fmt` と `make test` が通ることを確認する。

エンドポイント・usecase・ポート・DB操作が変わったら `make structure` で `docs/structure.md` を生成し直し、差分が意図どおりかを確かめる。`docs/structure.md` は生成物なので手で編集しない。

## アーキテクチャ

```
cmd/api/main.go     依存の組み立て（DI）のみ。ロジックを書かない
internal/
  domain/           エンティティ・値・ポート（操作ごとの小さなinterface）・ドメインエラー
  usecase/          操作ごとの構造体。必要なポートだけを受け取り、Execute で処理する
  adapter/
    handler/        HTTPリクエストの解釈・入力チェック・レスポンス整形
    middleware/     エラー → HTTPレスポンスへの変換
    router/         ルーティング定義
  infra/
    mysql/          ポートの実装（ent ↔ domain の詰め替え）
    ent/            entの生成コード・schema・マイグレーション
tools/
  structure/        docs/structure.md の生成器（アプリのレイヤーには含めない）
```

- 依存の向きは `adapter → usecase → domain ← infra`。domainは他のどのパッケージにも依存しない
- usecase / domain から gin・ent をimportしない
- entの型をinfraの外に出さず、repositoryで domain.Todo に詰め替える
- ポートは操作単位で domain に定義する（`TodoFinder`、`TodoUpdater` など）。全操作をまとめた interface は作らない
- usecase は操作ごとに分け、コンストラクタで必要なポートだけを受け取る。読み取りの usecase に書き込みのポートを渡さない
  - どの usecase がどのポートを持つかで、副作用の範囲が型から分かるようにするため
- 読み込んでから書き込む更新は、読み込みと書き込みをまとめたポート（`TodoUpdater.Update(ctx, id, fn)`）にし、infra でトランザクションと行ロックの中で行う。usecase で読み込みと書き込みを別々に呼ばない
  - `fn` の中ではドメインのメソッドだけを呼ぶ。I/O をするとロックの時間が延びる

## DBスキーマの変更手順

1. `internal/infra/ent/schema/` を編集する
2. `make ent-generate` を実行する
3. `make atlas-diff` でマイグレーションファイルを生成する
4. 生成された差分を確認する

`internal/infra/ent/` 以下は `schema/` と `generate.go` 以外すべて生成コードなので、**手で編集しない**。
既存のマイグレーションファイルや `atlas.sum` も手で書き換えない。

## コーディング

- コメントは基本的に書かない。コードを読んでも分からない理由や背景があるときだけ、日本語で書く
- 長くてコメントなしでは読みにくい関数は、処理のまとまりごとに切り出し、関数名で意図を表す
- 呼び出し元が1か所の短い処理は、関数に切り出さない
- まだ使わない抽象化（interface、引数、汎用化）を先に作らない

## Git / PR の運用

- 作業は `main` から切ったブランチで行う。ブランチ名は `feature/xxx`, `fix/xxx`, `refactor/xxx`, `chore/xxx`
- 1つの機能・1つのバグ修正につき1ブランチ・1PR
