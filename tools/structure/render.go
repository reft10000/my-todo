package main

import (
	"strings"
)

func render(r result) string {
	var b strings.Builder
	b.WriteString("# 構造のスナップショット\n\n")
	b.WriteString("`make structure` で生成する。手で編集しない。PR ではこのファイルの差分を確認する。\n\n")

	b.WriteString("## エンドポイント\n\n")
	b.WriteString("| エンドポイント | handler | usecase | 能力 | DB操作 |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, ep := range r.endpoints {
		b.WriteString("| " + ep.method + " " + ep.path +
			" | " + ep.handler +
			" | " + joinOr(ep.usecases, ", ", "-") +
			" | " + joinOr(ep.capabilities, ", ", "-") +
			" | " + joinOr(ep.dbOps, "; ", "-") + " |\n")
	}

	b.WriteString("\n## 能力の実装\n\n")
	b.WriteString("| 能力 | 実装 | DB操作 |\n")
	b.WriteString("|---|---|---|\n")
	for _, row := range r.impls {
		b.WriteString("| " + row.capability + " | " + row.impl + " | " + row.dbOps + " |\n")
	}

	writeList(&b, "起動時の副作用", r.startup)
	writeList(&b, "goroutine の起動", r.goroutines)
	writeList(&b, "DB 以外の外部I/O", r.externalIO)
	writeList(&b, "reflect の使用", r.reflects)
	writeList(&b, "解析不能", r.unknowns)
	return b.String()
}

func writeList(b *strings.Builder, title string, items []string) {
	b.WriteString("\n## " + title + "\n\n")
	if len(items) == 0 {
		b.WriteString("- なし\n")
		return
	}
	for _, it := range items {
		b.WriteString("- " + it + "\n")
	}
}

func joinOr(items []string, sep, empty string) string {
	if len(items) == 0 {
		return empty
	}
	return strings.Join(items, sep)
}
