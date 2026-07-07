package usage

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestCommand(t *testing.T) {
	name, args := Command()
	if name != "claude" {
		t.Errorf("コマンド名が想定と異なる: got %q, want %q", name, "claude")
	}
	want := []string{"-p", "/usage"}
	if len(args) != len(want) {
		t.Fatalf("引数の数が想定と異なる: got %v, want %v", args, want)
	}
	for i := range want {
		if args[i] != want[i] {
			t.Errorf("引数[%d]が想定と異なる: got %q, want %q", i, args[i], want[i])
		}
	}
}

func TestFetchForwardsStdout(t *testing.T) {
	var gotName string
	var gotArgs []string
	exec := func(name string, args []string, stdout, stderr io.Writer) error {
		gotName = name
		gotArgs = args
		stdout.Write([]byte("Current session: 12% used\n"))
		return nil
	}

	var out, errOut bytes.Buffer
	if err := Fetch(exec, &out, &errOut); err != nil {
		t.Fatalf("Fetch がエラーを返した: %v", err)
	}

	if gotName != "claude" {
		t.Errorf("exec に渡されたコマンド名が想定と異なる: got %q", gotName)
	}
	if len(gotArgs) != 2 || gotArgs[0] != "-p" || gotArgs[1] != "/usage" {
		t.Errorf("exec に渡された引数が想定と異なる: got %v", gotArgs)
	}
	if !strings.Contains(out.String(), "12% used") {
		t.Errorf("標準出力が転送されていない: got %q", out.String())
	}
}

func TestFilterKeepsOnlyCurrentLines(t *testing.T) {
	in := `You are currently using your subscription to power your Claude Code usage

Current session: 15% used · resets Jul 7, 1:20pm (Asia/Tokyo)
Current week (all models): 25% used · resets Jul 9, 2pm (Asia/Tokyo)
Current week (Fable): 26% used · resets Jul 9, 2pm (Asia/Tokyo)

What's contributing to your limits usage?
Last 24h · 311 requests · 14 sessions
`
	want := `Current session: 15% used · resets Jul 7, 1:20pm (Asia/Tokyo)
Current week (all models): 25% used · resets Jul 9, 2pm (Asia/Tokyo)
Current week (Fable): 26% used · resets Jul 9, 2pm (Asia/Tokyo)
`
	got := Filter(in)
	if got != want {
		t.Errorf("フィルタ結果が想定と異なる:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestFetchFiltersOutput(t *testing.T) {
	exec := func(name string, args []string, stdout, stderr io.Writer) error {
		stdout.Write([]byte("noise line\nCurrent session: 12% used\nmore noise\n"))
		return nil
	}
	var out, errOut bytes.Buffer
	if err := Fetch(exec, &out, &errOut); err != nil {
		t.Fatalf("Fetch がエラーを返した: %v", err)
	}
	if out.String() != "Current session: 12% used\n" {
		t.Errorf("Fetch の出力がフィルタされていない: got %q", out.String())
	}
}

func TestFetchPropagatesError(t *testing.T) {
	wantErr := errors.New("claude が見つからない")
	exec := func(name string, args []string, stdout, stderr io.Writer) error {
		return wantErr
	}

	var out, errOut bytes.Buffer
	err := Fetch(exec, &out, &errOut)
	if !errors.Is(err, wantErr) {
		t.Errorf("エラーが伝播されていない: got %v, want %v", err, wantErr)
	}
}
