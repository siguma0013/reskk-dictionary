package validator

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"siguma0013/reskk-dictionary/internal/loader"
	"siguma0013/reskk-dictionary/internal/model"
)

// ファイル名と索引文字の関係を表すハッシュマップ
var indexKeysMatrix = map[loader.FileName][]string{
	// あ
	loader.FileA: {"あ"},
	loader.FileI: {"い"},
	loader.FileU: {"う"},
	loader.FileE: {"え"},
	loader.FileO: {"お"},

	// か
	loader.FileKa: {"か", "が"},
	loader.FileKi: {"き", "ぎ"},
	loader.FileKu: {"く", "ぐ"},
	loader.FileKe: {"け", "げ"},
	loader.FileKo: {"こ", "ご"},

	// さ
	loader.FileSa:  {"さ", "ざ"},
	loader.FileShi: {"し", "じ"},
	loader.FileSu:  {"す", "ず"},
	loader.FileSe:  {"せ", "ぜ"},
	loader.FileSo:  {"そ", "ぞ"},

	// た
	loader.FileTa:  {"た", "だ"},
	loader.FileChi: {"ち", "ぢ"},
	loader.FileTsu: {"つ", "づ"},
	loader.FileTe:  {"て", "で"},
	loader.FileTo:  {"と", "ど"},

	// な
	loader.FileNa: {"な"},
	loader.FileNi: {"に"},
	loader.FileNu: {"ぬ"},
	loader.FileNe: {"ね"},
	loader.FileNo: {"の"},

	// は
	loader.FileHa: {"は", "ば", "ぱ"},
	loader.FileHi: {"ひ", "び", "ぴ"},
	loader.FileFu: {"ふ", "ぶ", "ぷ"},
	loader.FileHe: {"へ", "べ", "ぺ"},
	loader.FileHo: {"ほ", "ぼ", "ぽ"},

	// ま
	loader.FileMa: {"ま"},
	loader.FileMi: {"み"},
	loader.FileMu: {"む"},
	loader.FileMe: {"め"},
	loader.FileMo: {"も"},

	// や
	loader.FileYa: {"や"},
	loader.FileYu: {"ゆ"},
	loader.FileYo: {"よ"},

	// ら
	loader.FileRa: {"ら"},
	loader.FileRi: {"り"},
	loader.FileRu: {"る"},
	loader.FileRe: {"れ"},
	loader.FileRo: {"ろ"},

	// わ
	loader.FileWa: {"わ"},
}

// getIndexKeys : ファイル名から索引文字を取得
func getIndexKeys(fileName loader.FileName) ([]string, error) {
	// ファイル名から代表読みを取得
	indexKeys, exists := indexKeysMatrix[fileName]

	// ファイル名チェック
	if !exists {
		return nil, fmt.Errorf("管理対象外のファイル名です")
	}

	return indexKeys, nil
}

// サブカテゴリと漢字の文字列長の関係を表すハッシュマップ
var kanjiLengthMatrix = map[loader.Subcategory]int{
	loader.JoyoKanji:     1,
	loader.TwoCharWord:   2,
	loader.ThreeCharWord: 3,
	loader.FourCharWord:  4,
}

// getKanjiLength : サブカテゴリから漢字の文字列長を取得
func getKanjiLength(subcategory loader.Subcategory) (int, error) {
	// サブカテゴリから漢字の文字列長を取得
	length, exists := kanjiLengthMatrix[subcategory]

	// ディレクトリ名チェック
	if !exists {
		return 0, fmt.Errorf("管理対象外のディレクトリ名です")
	}

	return length, nil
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
