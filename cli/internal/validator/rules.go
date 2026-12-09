package validator

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"siguma0013/reskk-dictionary/internal/charset"
	"siguma0013/reskk-dictionary/internal/model"
)

// validateKanji : 漢字のバリデーションロジック
func validateKanji(kanji string, length int, seenKanji map[string]struct{}) error {
	// 文字列長チェック
	if utf8.RuneCountInString(kanji) != length {
		return fmt.Errorf("漢字の文字列長が不正です")
	}

	// 重複チェック
	if _, exists := seenKanji[kanji]; exists {
		return fmt.Errorf("漢字が重複しています")
	}

	seenKanji[kanji] = struct{}{}

	return nil
}

// validateYomi : 読みのバリデーションロジック
func validateYomi(values []string, allowStrings string) error {
	var invalid []string

	for _, value := range values {
		if !charset.IsValid(value, allowStrings) {
			invalid = append(invalid, value)
		}
	}

	if len(invalid) > 0 {
		return fmt.Errorf("文字種が不正です [%s]", strings.Join(invalid, ", "))
	}

	return nil
}

// validateIndex : 代表読み・索引のバリデーションロジック
func validateIndex(entry model.Entry, profile []string) error {
	// 必須チェック
	if entry.GetIndexYomi() == "" {
		return fmt.Errorf("読みは1つ以上必要です")
	}

	// インデックス一致チェック
	if !slices.Contains(profile, entry.GetIndexKey()) {
		return fmt.Errorf("索引が正しくありません")
	}

	return nil
}
