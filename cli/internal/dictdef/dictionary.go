// Package dictdef は辞書データの配置構造を定義する
package dictdef

import (
	"fmt"
	"path/filepath"
	"slices"
)

// Category は辞書データの種別を定義する
type Category string

const (
	CategoryCharacter Category = "単漢字"
	CategoryWord      Category = "熟語"
)

// Subcategory は辞書データの区分を定義する
//
// これにより、ファイル内で管理する漢字の文字列長を決定する
type Subcategory string

const (
	JoyoKanji     Subcategory = "常用漢字"
	TwoCharWord   Subcategory = "二字熟語"
	ThreeCharWord Subcategory = "三字熟語"
	FourCharWord  Subcategory = "四字熟語"
)

// FileName は許可される辞書データのファイル名を定義する
type FileName string

const (
	FileA  FileName = "01-あ.yaml"
	FileI  FileName = "02-い.yaml"
	FileU  FileName = "03-う.yaml"
	FileE  FileName = "04-え.yaml"
	FileO  FileName = "05-お.yaml"
	FileKa FileName = "11-か.yaml"
	FileKi FileName = "12-き.yaml"
	FileKu FileName = "13-く.yaml"
	FileKe FileName = "14-け.yaml"
	FileKo FileName = "15-こ.yaml"
	FileSa FileName = "21-さ.yaml"
	FileSi FileName = "22-し.yaml"
	FileSu FileName = "23-す.yaml"
	FileSe FileName = "24-せ.yaml"
	FileSo FileName = "25-そ.yaml"
	FileTa FileName = "31-た.yaml"
	FileTi FileName = "32-ち.yaml"
	FileTu FileName = "33-つ.yaml"
	FileTe FileName = "34-て.yaml"
	FileTo FileName = "35-と.yaml"
	FileNa FileName = "41-な.yaml"
	FileNi FileName = "42-に.yaml"
	FileNu FileName = "43-ぬ.yaml"
	FileNe FileName = "44-ね.yaml"
	FileNo FileName = "45-の.yaml"
	FileHa FileName = "51-は.yaml"
	FileHi FileName = "52-ひ.yaml"
	FileFu FileName = "53-ふ.yaml"
	FileHe FileName = "54-へ.yaml"
	FileHo FileName = "55-ほ.yaml"
	FileMa FileName = "61-ま.yaml"
	FileMi FileName = "62-み.yaml"
	FileMu FileName = "63-む.yaml"
	FileMe FileName = "64-め.yaml"
	FileMo FileName = "65-も.yaml"
	FileYa FileName = "71-や.yaml"
	FileYu FileName = "73-ゆ.yaml"
	FileYo FileName = "75-よ.yaml"
	FileRa FileName = "81-ら.yaml"
	FileRi FileName = "82-り.yaml"
	FileRu FileName = "83-る.yaml"
	FileRe FileName = "84-れ.yaml"
	FileRo FileName = "85-ろ.yaml"
	FileWa FileName = "91-わ.yaml"
)

// CategoryProfile はCategoryに関連づく定義を提供する
//
// - Subcategories は関連づくSubcategoryを定義する
type CategoryProfile struct {
	Subcategories []Subcategory
}

var categoryProfiles = map[Category]CategoryProfile{
	CategoryCharacter: {
		Subcategories: []Subcategory{JoyoKanji},
	},
	CategoryWord: {
		Subcategories: []Subcategory{TwoCharWord, ThreeCharWord, FourCharWord},
	},
}

// SubcategoryProfile はSubcategoryに関連づく定義を提供する
//
// - KanjiLength は管理される漢字の文字列長を定義する
type SubcategoryProfile struct {
	Category    Category
	KanjiLength int
}

var subcategoryProfiles = map[Subcategory]SubcategoryProfile{
	JoyoKanji:     {Category: CategoryCharacter, KanjiLength: 1},
	TwoCharWord:   {Category: CategoryWord, KanjiLength: 2},
	ThreeCharWord: {Category: CategoryWord, KanjiLength: 3},
	FourCharWord:  {Category: CategoryWord, KanjiLength: 4},
}

// FileProfile は管理される索引文字を定義する
type FileProfile struct {
	IndexKeys []string
}

var fileProfiles = map[FileName]FileProfile{
	FileA:  {IndexKeys: []string{"あ"}},
	FileI:  {IndexKeys: []string{"い"}},
	FileU:  {IndexKeys: []string{"う"}},
	FileE:  {IndexKeys: []string{"え"}},
	FileO:  {IndexKeys: []string{"お"}},
	FileKa: {IndexKeys: []string{"か", "が"}},
	FileKi: {IndexKeys: []string{"き", "ぎ"}},
	FileKu: {IndexKeys: []string{"く", "ぐ"}},
	FileKe: {IndexKeys: []string{"け", "げ"}},
	FileKo: {IndexKeys: []string{"こ", "ご"}},
	FileSa: {IndexKeys: []string{"さ", "ざ"}},
	FileSi: {IndexKeys: []string{"し", "じ"}},
	FileSu: {IndexKeys: []string{"す", "ず"}},
	FileSe: {IndexKeys: []string{"せ", "ぜ"}},
	FileSo: {IndexKeys: []string{"そ", "ぞ"}},
	FileTa: {IndexKeys: []string{"た", "だ"}},
	FileTi: {IndexKeys: []string{"ち", "ぢ"}},
	FileTu: {IndexKeys: []string{"つ", "づ"}},
	FileTe: {IndexKeys: []string{"て", "で"}},
	FileTo: {IndexKeys: []string{"と", "ど"}},
	FileNa: {IndexKeys: []string{"な"}},
	FileNi: {IndexKeys: []string{"に"}},
	FileNu: {IndexKeys: []string{"ぬ"}},
	FileNe: {IndexKeys: []string{"ね"}},
	FileNo: {IndexKeys: []string{"の"}},
	FileHa: {IndexKeys: []string{"は", "ば", "ぱ"}},
	FileHi: {IndexKeys: []string{"ひ", "び", "ぴ"}},
	FileFu: {IndexKeys: []string{"ふ", "ぶ", "ぷ"}},
	FileHe: {IndexKeys: []string{"へ", "べ", "ぺ"}},
	FileHo: {IndexKeys: []string{"ほ", "ぼ", "ぽ"}},
	FileMa: {IndexKeys: []string{"ま"}},
	FileMi: {IndexKeys: []string{"み"}},
	FileMu: {IndexKeys: []string{"む"}},
	FileMe: {IndexKeys: []string{"め"}},
	FileMo: {IndexKeys: []string{"も"}},
	FileYa: {IndexKeys: []string{"や"}},
	FileYu: {IndexKeys: []string{"ゆ"}},
	FileYo: {IndexKeys: []string{"よ"}},
	FileRa: {IndexKeys: []string{"ら"}},
	FileRi: {IndexKeys: []string{"り"}},
	FileRu: {IndexKeys: []string{"る"}},
	FileRe: {IndexKeys: []string{"れ"}},
	FileRo: {IndexKeys: []string{"ろ"}},
	FileWa: {IndexKeys: []string{"わ"}},
}

// Location はファイルパスから構造解析した結果
type Location struct {
	Category    Category
	Subcategory Subcategory
	FileName    FileName
}

func GetSubcategoryProfile(subcategory Subcategory) (SubcategoryProfile, bool) {
	profile, ok := subcategoryProfiles[subcategory]
	return profile, ok
}

func GetFileProfile(fileName FileName) (FileProfile, bool) {
	profile, ok := fileProfiles[fileName]
	profile.IndexKeys = append([]string(nil), profile.IndexKeys...)
	return profile, ok
}

func GetIndexKeys(fileName FileName) ([]string, error) {
	profile, ok := GetFileProfile(fileName)
	if !ok {
		return nil, fmt.Errorf("管理対象外のファイル名です")
	}
	return profile.IndexKeys, nil
}

func GetKanjiLength(subcategory Subcategory) (int, error) {
	profile, ok := GetSubcategoryProfile(subcategory)
	if !ok {
		return 0, fmt.Errorf("管理対象外のディレクトリ名です")
	}
	return profile.KanjiLength, nil
}

// ParseLocation はファイルパスを検証して構造定義Enumを返却する
//
// 文字列Enumに変換し、profileに定義があることを確認することで変換の妥当性を担保する
func ParseLocation(path string) (Location, error) {
	subcategoryDir := filepath.Dir(path)
	categoryDir := filepath.Dir(subcategoryDir)

	category := Category(categoryDir)

	categoryProfile, ok := categoryProfiles[category]

	// カテゴリ検証
	if !ok {
		return Location{}, fmt.Errorf("管理対象外のカテゴリです: %q", path)
	}

	subcategory := Subcategory(subcategoryDir)

	// サブカテゴリ検証
	if _, ok := subcategoryProfiles[subcategory]; !ok {
		return Location{}, fmt.Errorf("管理対象外のサブカテゴリです: %q", path)
	}

	// カテゴリ・サブカテゴリの相関検証
	if !slices.Contains(categoryProfile.Subcategories, subcategory) {
		return Location{}, fmt.Errorf("カテゴリ[%q]に属さないサブカテゴリです: %q", category, path)
	}

	fileName := FileName(filepath.Base(path))

	// ファイル名検証
	if _, ok := fileProfiles[fileName]; !ok {
		return Location{}, fmt.Errorf("管理対象外のファイル名です: %q", path)
	}

	// 検証完了
	return Location{Category: category, Subcategory: subcategory, FileName: fileName}, nil
}
