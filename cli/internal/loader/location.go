package loader

import (
	"fmt"
	"path/filepath"
)

// Category : 辞書のカテゴリ(種別)。DictionaryType の置き換えまでは独立して定義する
type Category string

const (
	CategoryCharacter Category = "単漢字"
	CategoryWord      Category = "熟語"
)

// Subcategory : カテゴリ配下のサブカテゴリ
type Subcategory string

const (
	JoyoKanji     Subcategory = "常用漢字"
	TwoCharWord   Subcategory = "二字熟語"
	ThreeCharWord Subcategory = "三字熟語"
	FourCharWord  Subcategory = "四字熟語"
)

// categorySubcategories : カテゴリと、配置を許可するサブカテゴリの対応
var categorySubcategories = map[Category][]Subcategory{
	CategoryCharacter: {JoyoKanji},
	CategoryWord:      {TwoCharWord, ThreeCharWord, FourCharWord},
}

// Location : ファイルパスから解決した辞書上の配置
type Location struct {
	Category    Category
	Subcategory Subcategory
	FileName    FileName
}

// ParseLocation : <カテゴリ>/<サブカテゴリ>/<ファイル名> の形式でパスを検証し、配置を返す
func ParseLocation(path string) (Location, error) {
	fileName := FileName(filepath.Base(filepath.Clean(path)))
	if _, ok := allowedFileNames[fileName]; !ok {
		return Location{}, fmt.Errorf("管理対象外のファイル名です: %q", path)
	}

	subcategoryDir := filepath.Dir(filepath.Clean(path))
	subcategory := Subcategory(filepath.Base(subcategoryDir))
	category := Category(filepath.Base(filepath.Dir(subcategoryDir)))

	subcategories, ok := categorySubcategories[category]
	if !ok {
		return Location{}, fmt.Errorf("管理対象外のカテゴリです: %q", path)
	}

	for _, s := range subcategories {
		if s == subcategory {
			return Location{Category: category, Subcategory: subcategory, FileName: fileName}, nil
		}
	}

	return Location{}, fmt.Errorf("カテゴリ %q に属さないサブカテゴリです: %q", category, path)
}
