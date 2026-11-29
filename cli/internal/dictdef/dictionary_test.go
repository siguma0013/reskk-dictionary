package dictdef

import (
	"slices"
	"testing"
)

func TestExistsCategoryProfile(t *testing.T) {
	tests := []struct {
		category          Category
		wantName          string
		wantSubcategories []Subcategory
	}{
		{CategoryCharacter, "単漢字", []Subcategory{JoyoKanji}},
		{CategoryWord, "熟語", []Subcategory{TwoCharWord, ThreeCharWord, FourCharWord}},
	}

	for _, test := range tests {
		t.Run(test.wantName, func(t *testing.T) {
			if string(test.category) != test.wantName {
				t.Fatalf("カテゴリ名 = %q, 期待値: %q", test.category, test.wantName)
			}

			profile, ok := categoryProfiles[test.category]

			if !ok {
				t.Fatalf("未定義のカテゴリ: %#v", test.category)
			}

			if !slices.Equal(profile.Subcategories, test.wantSubcategories) {
				t.Fatalf("カテゴリ %q にサブカテゴリ %v が未定義: %#v", test.category, test.wantSubcategories, profile)
			}
		})
	}
}

func TestExistsSubcategoryProfile(t *testing.T) {
	tests := []struct {
		subcategory     Subcategory
		wantName        string
		wantKanjiLength int
	}{
		{JoyoKanji, "常用漢字", 1},
		{TwoCharWord, "二字熟語", 2},
		{ThreeCharWord, "三字熟語", 3},
		{FourCharWord, "四字熟語", 4},
	}

	for _, test := range tests {
		t.Run(test.wantName, func(t *testing.T) {
			if string(test.subcategory) != test.wantName {
				t.Fatalf("サブカテゴリ名 = %q, 期待値: %q", test.subcategory, test.wantName)
			}

			profile, ok := subcategoryProfiles[test.subcategory]

			if !ok {
				t.Fatalf("未定義のサブカテゴリ: %q", test.subcategory)
			}

			if profile.KanjiLength != test.wantKanjiLength {
				t.Fatalf("サブカテゴリ %q に文字列長 %d が未定義: %#v", test.subcategory, test.wantKanjiLength, profile)
			}
		})
	}
}

func TestExistsFileProfile(t *testing.T) {
	tests := []struct {
		fileName      FileName
		wantName      string
		wantIndexKeys []string
	}{
		{FileA, "01-あ.yaml", []string{"あ"}},
		{FileI, "02-い.yaml", []string{"い"}},
		{FileU, "03-う.yaml", []string{"う"}},
		{FileE, "04-え.yaml", []string{"え"}},
		{FileO, "05-お.yaml", []string{"お"}},
		{FileKa, "11-か.yaml", []string{"か", "が"}},
		{FileKi, "12-き.yaml", []string{"き", "ぎ"}},
		{FileKu, "13-く.yaml", []string{"く", "ぐ"}},
		{FileKe, "14-け.yaml", []string{"け", "げ"}},
		{FileKo, "15-こ.yaml", []string{"こ", "ご"}},
		{FileSa, "21-さ.yaml", []string{"さ", "ざ"}},
		{FileSi, "22-し.yaml", []string{"し", "じ"}},
		{FileSu, "23-す.yaml", []string{"す", "ず"}},
		{FileSe, "24-せ.yaml", []string{"せ", "ぜ"}},
		{FileSo, "25-そ.yaml", []string{"そ", "ぞ"}},
		{FileTa, "31-た.yaml", []string{"た", "だ"}},
		{FileTi, "32-ち.yaml", []string{"ち", "ぢ"}},
		{FileTu, "33-つ.yaml", []string{"つ", "づ"}},
		{FileTe, "34-て.yaml", []string{"て", "で"}},
		{FileTo, "35-と.yaml", []string{"と", "ど"}},
		{FileNa, "41-な.yaml", []string{"な"}},
		{FileNi, "42-に.yaml", []string{"に"}},
		{FileNu, "43-ぬ.yaml", []string{"ぬ"}},
		{FileNe, "44-ね.yaml", []string{"ね"}},
		{FileNo, "45-の.yaml", []string{"の"}},
		{FileHa, "51-は.yaml", []string{"は", "ば", "ぱ"}},
		{FileHi, "52-ひ.yaml", []string{"ひ", "び", "ぴ"}},
		{FileFu, "53-ふ.yaml", []string{"ふ", "ぶ", "ぷ"}},
		{FileHe, "54-へ.yaml", []string{"へ", "べ", "ぺ"}},
		{FileHo, "55-ほ.yaml", []string{"ほ", "ぼ", "ぽ"}},
		{FileMa, "61-ま.yaml", []string{"ま"}},
		{FileMi, "62-み.yaml", []string{"み"}},
		{FileMu, "63-む.yaml", []string{"む"}},
		{FileMe, "64-め.yaml", []string{"め"}},
		{FileMo, "65-も.yaml", []string{"も"}},
		{FileYa, "71-や.yaml", []string{"や"}},
		{FileYu, "73-ゆ.yaml", []string{"ゆ"}},
		{FileYo, "75-よ.yaml", []string{"よ"}},
		{FileRa, "81-ら.yaml", []string{"ら"}},
		{FileRi, "82-り.yaml", []string{"り"}},
		{FileRu, "83-る.yaml", []string{"る"}},
		{FileRe, "84-れ.yaml", []string{"れ"}},
		{FileRo, "85-ろ.yaml", []string{"ろ"}},
		{FileWa, "91-わ.yaml", []string{"わ"}},
	}

	for _, test := range tests {
		t.Run(test.wantName, func(t *testing.T) {
			if string(test.fileName) != test.wantName {
				t.Fatalf("ファイル名 = %q, 期待値: %q", test.fileName, test.wantName)
			}

			profile, ok := fileProfiles[test.fileName]

			if !ok {
				t.Fatalf("未定義のファイル名: %q", test.fileName)
			}

			if !slices.Equal(profile.IndexKeys, test.wantIndexKeys) {
				t.Errorf("ファイル名 %q の索引文字 %v が未定義: %#v", test.fileName, test.wantIndexKeys, profile)
			}
		})
	}
}
