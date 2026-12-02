---
name: tdd
description: 機能追加・バグ修正をTDD（Red → Green → Refactor）で進めるときに使う
---

# TDD

振る舞いを1つずつ、次のサイクルで進める。

1. 次に作る振る舞いを1つ決め、テストケースを挙げてユーザーに確認する
2. **Red**: テストだけを書き、`make test` で期待した理由で失敗することを確認する → `test: 〜 (Red)` でコミット
3. **Green**: テストが通る最小限の実装をする → `feat: 〜 (Green)`（バグ修正なら `fix:`）でコミット
4. **Refactor**: 必要なときだけ、テストが通ったまま整理する → `refactor: 〜` でコミット

- `.plans/` に該当する計画書があれば、そのステップとテストケースに従う
- レイヤーは domain → usecase → handler → router → repository の順に進める
- テストの書き方は、同じレイヤーにある既存のテストに合わせる
