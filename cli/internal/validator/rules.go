package validator

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"siguma0013/reskk-dictionary/internal/dictdef"
	"siguma0013/reskk-dictionary/internal/model"
)

// getIndexKeys : ファイル名から索引文字を取得
func getIndexKeys(fileName dictdef.FileName) ([]string, error) {
	return dictdef.GetIndexKeys(fileName)
}

// getKanjiLength : サブカテゴリから漢字の文字列長を取得
func getKanjiLength(subcategory dictdef.Subcategory) (int, error) {
	return dictdef.GetKanjiLength(subcategory)
}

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

// 単漢字の音読みに許可された文字列
const allowOnYomiString = "" +
	"あいうえお" +
	"かきくけこ" +
	"さしすせそ" +
	"なにぬねの" +
	"たちつてと" +
	"はひふへほ" +
	"まみむめも" +
	"やゆよ" +
	"らりるれろ" +
	"わ" +
	"ん" +
	"がぎぐげご" +
	"ざじずぜぞ" +
	"だぢづでど" +
	"ばびぶべぼ" +
	"ぱぴぷぺぽ" +
	"っ" +
	"ゃゅょ"

// 単漢字の訓読みと熟語の読みに許可された文字列
const allowYomiString = allowOnYomiString +
	"iue" + // 母音
	"kstnmry" + // 子音(清音)
	"gzb" // 子音(濁音)

// isValidString : 文字列が許可された文字列で構成されているか判定する
func isValidString(value string, allowStrings string) bool {
	// 空文字を許可しない
	if value == "" {
		return false
	}

	for _, rune := range value {
		if !strings.ContainsRune(allowStrings, rune) {
			return false
		}
	}

	return true
}

// validateYomi : 読みのバリデーションロジック
func validateYomi(values []string, allowStrings string) error {
	var invalid []string

	for _, value := range values {
		if !isValidString(value, allowStrings) {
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
