package writer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"siguma0013/reskk-dictionary/internal/model"
)

type JsonFilePath struct {
	value string
}

func (e JsonFilePath) String() string {
	return e.value
}

// NewJsonFilePath : 入力された出力ファイルパスを検証して正規化
//
// 実際に書き込めるかはここでは検証せずに書込処理でハンドリングする
func NewJsonFilePath(path string) (JsonFilePath, error) {
	// 絶対パスに変換
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return JsonFilePath{}, err
	}

	// 出力ディレクトリの存在確認
	info, err := os.Stat(filepath.Dir(absolutePath))
	if err != nil {
		return JsonFilePath{}, err
	}

	// ディレクトリ確認
	if !info.IsDir() {
		return JsonFilePath{}, fmt.Errorf("output dir is not found")
	}

	return JsonFilePath{absolutePath}, nil
}

// WriteJson : 辞書データモデルをJSONファイルへ出力する
// 同名ファイルが存在する場合は上書きする
func WriteJson(dict model.Dictionary, path JsonFilePath) error {
	// nilマップが null として出力されることを防ぐ
	if dict == nil {
		dict = model.Dictionary{}
	}

	// インデントなし、末尾改行付き(キーはencoding/jsonにより昇順)
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(dict); err != nil {
		return fmt.Errorf("failed to encode json: %w", err)
	}

	if err := os.WriteFile(path.value, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
