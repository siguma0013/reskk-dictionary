// Package dictdef defines the shared dictionary structure and profiles.
package dictdef

import (
	"fmt"
	"path/filepath"
)

type Category string

const (
	CategoryCharacter Category = "単漢字"
	CategoryWord      Category = "熟語"
)

type Subcategory string

const (
	JoyoKanji     Subcategory = "常用漢字"
	TwoCharWord   Subcategory = "二字熟語"
	ThreeCharWord Subcategory = "三字熟語"
	FourCharWord  Subcategory = "四字熟語"
)

type FileName string

const (
	FileA   FileName = "01-あ.yaml"
	FileI   FileName = "02-い.yaml"
	FileU   FileName = "03-う.yaml"
	FileE   FileName = "04-え.yaml"
	FileO   FileName = "05-お.yaml"
	FileKa  FileName = "11-か.yaml"
	FileKi  FileName = "12-き.yaml"
	FileKu  FileName = "13-く.yaml"
	FileKe  FileName = "14-け.yaml"
	FileKo  FileName = "15-こ.yaml"
	FileSa  FileName = "21-さ.yaml"
	FileShi FileName = "22-し.yaml"
	FileSu  FileName = "23-す.yaml"
	FileSe  FileName = "24-せ.yaml"
	FileSo  FileName = "25-そ.yaml"
	FileTa  FileName = "31-た.yaml"
	FileChi FileName = "32-ち.yaml"
	FileTsu FileName = "33-つ.yaml"
	FileTe  FileName = "34-て.yaml"
	FileTo  FileName = "35-と.yaml"
	FileNa  FileName = "41-な.yaml"
	FileNi  FileName = "42-に.yaml"
	FileNu  FileName = "43-ぬ.yaml"
	FileNe  FileName = "44-ね.yaml"
	FileNo  FileName = "45-の.yaml"
	FileHa  FileName = "51-は.yaml"
	FileHi  FileName = "52-ひ.yaml"
	FileFu  FileName = "53-ふ.yaml"
	FileHe  FileName = "54-へ.yaml"
	FileHo  FileName = "55-ほ.yaml"
	FileMa  FileName = "61-ま.yaml"
	FileMi  FileName = "62-み.yaml"
	FileMu  FileName = "63-む.yaml"
	FileMe  FileName = "64-め.yaml"
	FileMo  FileName = "65-も.yaml"
	FileYa  FileName = "71-や.yaml"
	FileYu  FileName = "73-ゆ.yaml"
	FileYo  FileName = "75-よ.yaml"
	FileRa  FileName = "81-ら.yaml"
	FileRi  FileName = "82-り.yaml"
	FileRu  FileName = "83-る.yaml"
	FileRe  FileName = "84-れ.yaml"
	FileRo  FileName = "85-ろ.yaml"
	FileWa  FileName = "91-わ.yaml"
)

type CategoryProfile struct {
	Subcategories []Subcategory
}

type SubcategoryProfile struct {
	Category    Category
	KanjiLength int
}

type FileProfile struct {
	IndexKeys []string
}

var categoryProfiles = map[Category]CategoryProfile{
	CategoryCharacter: {Subcategories: []Subcategory{JoyoKanji}},
	CategoryWord:      {Subcategories: []Subcategory{TwoCharWord, ThreeCharWord, FourCharWord}},
}

var subcategoryProfiles = map[Subcategory]SubcategoryProfile{
	JoyoKanji:     {Category: CategoryCharacter, KanjiLength: 1},
	TwoCharWord:   {Category: CategoryWord, KanjiLength: 2},
	ThreeCharWord: {Category: CategoryWord, KanjiLength: 3},
	FourCharWord:  {Category: CategoryWord, KanjiLength: 4},
}

var fileProfiles = map[FileName]FileProfile{
	FileA: {IndexKeys: []string{"あ"}}, FileI: {IndexKeys: []string{"い"}}, FileU: {IndexKeys: []string{"う"}}, FileE: {IndexKeys: []string{"え"}}, FileO: {IndexKeys: []string{"お"}},
	FileKa: {IndexKeys: []string{"か", "が"}}, FileKi: {IndexKeys: []string{"き", "ぎ"}}, FileKu: {IndexKeys: []string{"く", "ぐ"}}, FileKe: {IndexKeys: []string{"け", "げ"}}, FileKo: {IndexKeys: []string{"こ", "ご"}},
	FileSa: {IndexKeys: []string{"さ", "ざ"}}, FileShi: {IndexKeys: []string{"し", "じ"}}, FileSu: {IndexKeys: []string{"す", "ず"}}, FileSe: {IndexKeys: []string{"せ", "ぜ"}}, FileSo: {IndexKeys: []string{"そ", "ぞ"}},
	FileTa: {IndexKeys: []string{"た", "だ"}}, FileChi: {IndexKeys: []string{"ち", "ぢ"}}, FileTsu: {IndexKeys: []string{"つ", "づ"}}, FileTe: {IndexKeys: []string{"て", "で"}}, FileTo: {IndexKeys: []string{"と", "ど"}},
	FileNa: {IndexKeys: []string{"な"}}, FileNi: {IndexKeys: []string{"に"}}, FileNu: {IndexKeys: []string{"ぬ"}}, FileNe: {IndexKeys: []string{"ね"}}, FileNo: {IndexKeys: []string{"の"}},
	FileHa: {IndexKeys: []string{"は", "ば", "ぱ"}}, FileHi: {IndexKeys: []string{"ひ", "び", "ぴ"}}, FileFu: {IndexKeys: []string{"ふ", "ぶ", "ぷ"}}, FileHe: {IndexKeys: []string{"へ", "べ", "ぺ"}}, FileHo: {IndexKeys: []string{"ほ", "ぼ", "ぽ"}},
	FileMa: {IndexKeys: []string{"ま"}}, FileMi: {IndexKeys: []string{"み"}}, FileMu: {IndexKeys: []string{"む"}}, FileMe: {IndexKeys: []string{"め"}}, FileMo: {IndexKeys: []string{"も"}},
	FileYa: {IndexKeys: []string{"や"}}, FileYu: {IndexKeys: []string{"ゆ"}}, FileYo: {IndexKeys: []string{"よ"}},
	FileRa: {IndexKeys: []string{"ら"}}, FileRi: {IndexKeys: []string{"り"}}, FileRu: {IndexKeys: []string{"る"}}, FileRe: {IndexKeys: []string{"れ"}}, FileRo: {IndexKeys: []string{"ろ"}},
	FileWa: {IndexKeys: []string{"わ"}},
}

type Location struct {
	Category    Category
	Subcategory Subcategory
	FileName    FileName
}

func GetCategoryProfile(category Category) (CategoryProfile, bool) {
	profile, ok := categoryProfiles[category]
	profile.Subcategories = append([]Subcategory(nil), profile.Subcategories...)
	return profile, ok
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

func IsAllowedFileName(fileName FileName) bool {
	_, ok := fileProfiles[fileName]
	return ok
}

func ParseLocation(path string) (Location, error) {
	fileName := FileName(filepath.Base(filepath.Clean(path)))
	if !IsAllowedFileName(fileName) {
		return Location{}, fmt.Errorf("管理対象外のファイル名です: %q", path)
	}

	subcategoryDir := filepath.Dir(filepath.Clean(path))
	subcategory := Subcategory(filepath.Base(subcategoryDir))
	category := Category(filepath.Base(filepath.Dir(subcategoryDir)))

	categoryProfile, ok := GetCategoryProfile(category)
	if !ok {
		return Location{}, fmt.Errorf("管理対象外のカテゴリです: %q", path)
	}

	for _, allowedSubcategory := range categoryProfile.Subcategories {
		if allowedSubcategory == subcategory {
			return Location{Category: category, Subcategory: subcategory, FileName: fileName}, nil
		}
	}

	return Location{}, fmt.Errorf("カテゴリ %q に属さないサブカテゴリです: %q", category, path)
}
