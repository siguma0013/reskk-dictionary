package loader

import (
	"siguma0013/reskk-dictionary/internal/dictdef"
)

// Category : 辞書のカテゴリ(種別)
type Category = dictdef.Category

const (
	CategoryCharacter = dictdef.CategoryCharacter
	CategoryWord      = dictdef.CategoryWord
)

// Subcategory : カテゴリ配下のサブカテゴリ
type Subcategory = dictdef.Subcategory

const (
	JoyoKanji     = dictdef.JoyoKanji
	TwoCharWord   = dictdef.TwoCharWord
	ThreeCharWord = dictdef.ThreeCharWord
	FourCharWord  = dictdef.FourCharWord
)

// Location : ファイルパスから解決した辞書上の配置
type Location = dictdef.Location

// ParseLocation : <カテゴリ>/<サブカテゴリ>/<ファイル名> の形式でパスを検証し、配置を返す
var ParseLocation = dictdef.ParseLocation
