package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func compileFixture(t *testing.T, root, category, subcategory, content string) string {
	t.Helper()
	dir := filepath.Join(root, category, subcategory)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "01-あ.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func runCompile(args ...string) error {
	command := newCompileCommand()
	command.SilenceUsage = true
	command.SilenceErrors = true
	command.SetArgs(args)
	return command.Execute()
}

func TestCompile(t *testing.T) {
	dir := t.TempDir()
	characters := compileFixture(t, dir, "単漢字", "常用漢字", `entries:
  - 漢字: 愛
    音読み: [あい]
    訓読み: [いと]
  - 漢字: 藍
    音読み: [あい]
    訓読み: []
`)
	words := compileFixture(t, dir, "熟語", "二字熟語", `entries:
  - 漢字: 愛情
    読み: [あい, あい, あいじょう]
`)
	output := filepath.Join(dir, "dictionary.json")
	if err := runCompile("-o", output, words, characters); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	want := "{\"あい\":[\"愛情\",\"愛情\",\"愛\",\"藍\"],\"あいじょう\":[\"愛情\"],\"いと\":[\"愛\"]}\n"
	if string(got) != want {
		t.Errorf("出力 = %q, want %q", got, want)
	}
}

func TestCompileEmptyDictionary(t *testing.T) {
	dir := t.TempDir()
	input := compileFixture(t, dir, "単漢字", "常用漢字", "entries: []\n")
	output := filepath.Join(dir, "dictionary.json")
	if err := runCompile("-o", output, input); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "{}\n" {
		t.Errorf("出力 = %q, want empty object", got)
	}
}

func TestCompileRelativeInputPath(t *testing.T) {
	dir := t.TempDir()
	input := compileFixture(t, dir, "単漢字", "常用漢字", "entries: []\n")
	output := filepath.Join(dir, "dictionary.json")
	t.Chdir(filepath.Dir(input))

	if err := runCompile("-o", output, filepath.Base(input)); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "{}\n" {
		t.Errorf("出力 = %q, want empty object", got)
	}
}

func TestCompileFailuresKeepOutput(t *testing.T) {
	dir := t.TempDir()
	valid := compileFixture(t, dir, "単漢字", "常用漢字", "entries: []\n")
	invalid := compileFixture(t, dir, "熟語", "二字熟語", "entries:\n  - 漢字: 愛\n    読み: [あい]\n")
	malformed := compileFixture(t, filepath.Join(dir, "other"), "熟語", "二字熟語", "entries: [\n")
	output := filepath.Join(dir, "dictionary.json")
	if err := os.WriteFile(output, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	unmanaged := filepath.Join(dir, "unmanaged.yaml")
	if err := os.WriteFile(unmanaged, []byte("entries: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		args []string
	}{
		{"検証エラー", []string{"-o", output, valid, invalid}},
		{"不正なYAML", []string{"-o", output, valid, malformed}},
		{"入力なし", []string{"-o", output}},
		{"出力指定なし", []string{valid}},
		{"存在しない入力", []string{"-o", output, valid, filepath.Join(dir, "missing.yaml")}},
		{"管理対象外の配置", []string{"-o", output, unmanaged}},
		{"ディレクトリ", []string{"-o", output, dir}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := runCompile(tt.args...); err == nil {
				t.Fatal("エラーがありません")
			}
			got, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != "original" {
				t.Errorf("出力が変更されました: %q", got)
			}
		})
	}
}

// TestCompileRejectsInputAsOutput は、出力先が入力ファイル本体またはそのシンボリックリンクの場合に、
// 重複エラーへ入力・出力パスが含まれ、入力ファイルの内容が保持されることを確認する。
func TestCompileRejectsInputAsOutput(t *testing.T) {
	dir := t.TempDir()
	input := compileFixture(t, dir, "単漢字", "常用漢字", "entries: []\n")
	alias := filepath.Join(dir, "alias")
	if err := os.Symlink(input, alias); err != nil {
		t.Fatal(err)
	}
	for _, output := range []string{input, alias} {
		err := runCompile("-o", output, input)
		if err == nil {
			t.Errorf("出力先 %q: error = %v", output, err)
			continue
		}
		for _, want := range []string{
			"入力ファイルと出力ファイルが重複しています",
			"input : \"" + input + "\"",
			"output : \"" + output + "\"",
		} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("出力先 %q: error = %v, want it to contain %q", output, err, want)
			}
		}
		got, err := os.ReadFile(input)
		if err != nil || string(got) != "entries: []\n" {
			t.Fatalf("入力が変更されました: %q, %v", got, err)
		}
	}
}
