// claude-usage は `claude /usage` の対話画面に入り込まずに、
// 使用量サマリを標準出力へ表示するだけのコマンド。
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"claude-usage/internal/usage"
)

// realExec は claude CLI を実際に起動し、その出力をそのまま転送する。
func realExec(name string, args []string, stdout, stderr io.Writer) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Stdin = nil // 対話入力を与えず、非対話モードで完結させる。
	return cmd.Run()
}

func main() {
	if err := usage.Fetch(realExec, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "claude-usage: 使用量の取得に失敗しました: %v\n", err)
		os.Exit(1)
	}
}
