// Package usage は claude CLI の /usage を非対話的に取得するロジックを提供する。
package usage

import (
	"bytes"
	"io"
	"strings"
)

// ExecFunc は外部コマンドを実行し、その標準出力・標準エラーを
// 渡された Writer へ書き込む処理を抽象化する。テストで差し替え可能にする。
type ExecFunc func(name string, args []string, stdout, stderr io.Writer) error

// Command は使用量を取得するために実行するコマンド名と引数を返す。
//
// 対話セッションに入る `claude /usage` ではなく、非対話 (print) モードの
// `claude -p /usage` を使うことで、結果を標準出力へ流したうえで即座に終了する。
func Command() (string, []string) {
	return "claude", []string{"-p", "/usage"}
}

// Filter は claude の出力から、使用量の要点である
// `Current session:` および `Current week` で始まる行だけを取り出す。
func Filter(s string) string {
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "Current session:") || strings.HasPrefix(line, "Current week") {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// Fetch は Command で決まるコマンドを exec で実行し、その標準出力を
// Filter で要点だけに絞ってから stdout へ書き込む。標準エラーはそのまま
// 転送し、exec が返すエラーはそのまま伝播する。
func Fetch(exec ExecFunc, stdout, stderr io.Writer) error {
	name, args := Command()
	var raw bytes.Buffer
	err := exec(name, args, &raw, stderr)
	io.WriteString(stdout, Filter(raw.String()))
	return err
}
