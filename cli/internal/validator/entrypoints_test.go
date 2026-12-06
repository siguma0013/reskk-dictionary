package validator

import (
	"strings"
	"testing"

	"siguma0013/reskk-dictionary/internal/dictdef"
	"siguma0013/reskk-dictionary/internal/model"
)

func characterTestLocation() dictdef.Location {
	return dictdef.Location{
		Category:    dictdef.CategoryCharacter,
		Subcategory: dictdef.JoyoKanji,
		FileName:    dictdef.FileA,
	}
}

func wordTestLocation() dictdef.Location {
	return dictdef.Location{
		Category:    dictdef.CategoryWord,
		Subcategory: dictdef.TwoCharWord,
		FileName:    dictdef.FileKa,
	}
}

func unmanagedTestLocation() dictdef.Location {
	return dictdef.Location{
		Category:    "管理外",
		Subcategory: "管理外",
		FileName:    "99-unknown.yaml",
	}
}

func TestValidateCharacters(t *testing.T) {
	t.Run("エントリがない単漢字辞書は確認を通る", func(t *testing.T) {
		errs := ValidateCharacters(model.Characters{}, characterTestLocation())
		if len(errs) != 0 {
			t.Errorf("ValidateCharacters() errors = %v, want no errors", errs)
		}
	})
}

func TestValidateWords(t *testing.T) {
	t.Run("エントリがない熟語辞書は確認を通る", func(t *testing.T) {
		errs := ValidateWords(model.Words{}, wordTestLocation())
		if len(errs) != 0 {
			t.Errorf("ValidateWords() errors = %v, want no errors", errs)
		}
	})
}

func TestValidatedEntriesProduceNonNilDictionaryCandidates(t *testing.T) {
	t.Run("単漢字", func(t *testing.T) {
		entries := model.Characters{Entries: []model.CharacterEntry{
			{Kanji: "愛", OnYomi: []string{"あい"}},
		}}
		if errs := ValidateCharacters(entries, characterTestLocation()); len(errs) > 0 {
			t.Fatalf("ValidateCharacters() errors = %v", errs)
		}

		dict := model.Dictionary{}
		for _, entry := range entries.Entries {
			dict.AddEntry(entry)
		}
		for yomi, candidates := range dict {
			if candidates == nil {
				t.Errorf("nil candidates for reading %q", yomi)
			}
		}
		if got := dict["あい"]; len(got) != 1 || got[0] != "愛" {
			t.Errorf("dictionary candidates for あい = %v, want [愛]", got)
		}
	})

	t.Run("熟語", func(t *testing.T) {
		entries := model.Words{Entries: []model.WordEntry{
			{Kanji: "会話", Yomi: []string{"かいわ"}},
		}}
		if errs := ValidateWords(entries, wordTestLocation()); len(errs) > 0 {
			t.Fatalf("ValidateWords() errors = %v", errs)
		}

		dict := model.Dictionary{}
		for _, entry := range entries.Entries {
			dict.AddEntry(entry)
		}
		for yomi, candidates := range dict {
			if candidates == nil {
				t.Errorf("nil candidates for reading %q", yomi)
			}
		}
		if got := dict["かいわ"]; len(got) != 1 || got[0] != "会話" {
			t.Errorf("dictionary candidates for かいわ = %v, want [会話]", got)
		}
	})
}

func TestValidateEmptyReadingsAreRejected(t *testing.T) {
	cases := []struct {
		name string
		errs func() []error
		want string
	}{
		{"単漢字: 読みなし", func() []error {
			return ValidateCharacters(model.Characters{Entries: []model.CharacterEntry{{Kanji: "愛"}}}, characterTestLocation())
		}, "読みは1つ以上必要です"},
		{"単漢字: 空文字の読み", func() []error {
			return ValidateCharacters(model.Characters{Entries: []model.CharacterEntry{{Kanji: "愛", OnYomi: []string{""}}}}, characterTestLocation())
		}, "文字種が不正です"},
		{"熟語: 読みなし", func() []error {
			return ValidateWords(model.Words{Entries: []model.WordEntry{{Kanji: "会話"}}}, wordTestLocation())
		}, "読みは1つ以上必要です"},
		{"熟語: 空文字の読み", func() []error {
			return ValidateWords(model.Words{Entries: []model.WordEntry{{Kanji: "会話", Yomi: []string{""}}}}, wordTestLocation())
		}, "文字種が不正です"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := tc.errs()
			if len(errs) != 1 || !strings.Contains(errs[0].Error(), tc.want) {
				t.Errorf("errors = %v, want one error containing %q", errs, tc.want)
			}
		})
	}
}
