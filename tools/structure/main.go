// structure は、規約に沿って書かれたコードから構造（エンドポイントごとの能力と DB 操作など）を抽出し、
// Markdown で標準出力に書く。PR ではこの出力の差分を人が確認する
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/structure <モジュールのルート>")
		os.Exit(2)
	}
	out, err := generate(os.Args[1], nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(out)
}

func generate(root string, overlay map[string][]byte) (string, error) {
	a, err := load(root, overlay)
	if err != nil {
		return "", err
	}
	return render(a.analyze()), nil
}
