package validator

import (
	"fmt"

	"siguma0013/reskk-dictionary/internal/charset"
	"siguma0013/reskk-dictionary/internal/dictdef"
	"siguma0013/reskk-dictionary/internal/model"
)

func ValidateCharacters(characters model.Characters, loc dictdef.Location) []error {
	return validateEntries(characters.Entries, loc, validateCharacterReadings)
}

func validateCharacterReadings(entry model.CharacterEntry) []error {
	var errs []error

	// 音読みのバリデーション
	if err := validateYomi(entry.OnYomi, charset.OnYomi); err != nil {
		errs = append(errs, fmt.Errorf("音読みの%w", err))
	}

	// 訓読みのバリデーション
	if err := validateYomi(entry.KunYomi, charset.Yomi); err != nil {
		errs = append(errs, fmt.Errorf("訓読みの%w", err))
	}

	return errs
}

func ValidateWords(words model.Words, loc dictdef.Location) []error {
	return validateEntries(words.Entries, loc, validateWordReadings)
}

func validateWordReadings(entry model.WordEntry) []error {
	// 読みのバリデーション
	if err := validateYomi(entry.Yomi, charset.Yomi); err != nil {
		return []error{fmt.Errorf("読みの%w", err)}
	}

	return nil
}
