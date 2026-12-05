package writer

import (
	"os"
	"path/filepath"
	"testing"

	"siguma0013/reskk-dictionary/internal/model"
)

// TestNewJsonFilePath は、出力先ディレクトリの検証と絶対パスへの正規化を確認する。
func TestNewJsonFilePath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "subdir", "..", "out.json")

	got, err := NewJsonFilePath(path)
	if err != nil {
		t.Fatalf("NewJsonFilePath() error = %v", err)
	}

	want, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("filepath.Abs() error = %v", err)
	}
	if got.String() != want {
		t.Errorf("NewJsonFilePath() = %q, want %q", got.String(), want)
	}
}

// TestNewJsonFilePathErrors は、出力先ディレクトリが存在しない場合とディレクトリでない場合にエラーとなることを確認する。
func TestNewJsonFilePathErrors(t *testing.T) {
	t.Run("出力先ディレクトリが存在しない", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing", "out.json")
		if _, err := NewJsonFilePath(path); err == nil {
			t.Fatal("NewJsonFilePath() error = nil, want error")
		}
	})

	t.Run("出力先がディレクトリでない", func(t *testing.T) {
		dir := t.TempDir()
		file := filepath.Join(dir, "not-a-directory")
		if err := os.WriteFile(file, []byte(""), 0o644); err != nil {
			t.Fatalf("テスト用ファイルの作成に失敗: %v", err)
		}

		path := filepath.Join(file, "out.json")
		if _, err := NewJsonFilePath(path); err == nil {
			t.Fatal("NewJsonFilePath() error = nil, want error")
		}
	})
}

// TestWriteJSON は、既存ファイルを上書きし、キー順・値・末尾改行を含むJSONを出力することを確認する。
func TestWriteJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.json")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatalf("テスト用ファイルの作成に失敗: %v", err)
	}
	jsonPath, err := NewJsonFilePath(path)
	if err != nil {
		t.Fatalf("NewJsonFilePath() error = %v", err)
	}

	dict := model.Dictionary{"はし": {"橋", "箸"}, "あい": {"愛"}}
	if err := WriteJson(dict, jsonPath); err != nil {
		t.Fatalf("WriteJson() error = %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("出力ファイルの読み込みに失敗: %v", err)
	}
	want := "{\"あい\":[\"愛\"],\"はし\":[\"橋\",\"箸\"]}\n"
	if string(got) != want {
		t.Errorf("WriteJson() = %q, want %q", got, want)
	}
}

// TestWriteJSONNil は、nil辞書がnullではなく空のJSONオブジェクトとして出力されることを確認する。
func TestWriteJSONNil(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.json")
	jsonPath, err := NewJsonFilePath(path)
	if err != nil {
		t.Fatalf("NewJsonFilePath() error = %v", err)
	}
	if err := WriteJson(nil, jsonPath); err != nil {
		t.Fatalf("WriteJson() error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("出力ファイルの読み込みに失敗: %v", err)
	}
	if string(got) != "{}\n" {
		t.Errorf("WriteJson(nil) = %q, want %q", got, "{}\n")
	}
}
