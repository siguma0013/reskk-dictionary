package dictdef

import (
	"strings"
	"testing"
)

func TestParseLocation(t *testing.T) {
	location, err := ParseLocation("/dictionary/熟語/二字熟語/11-か.yaml")
	if err != nil {
		t.Fatalf("ParseLocation() error = %v", err)
	}
	if location.Category != CategoryWord || location.Subcategory != TwoCharWord || location.FileName != FileKa {
		t.Errorf("ParseLocation() = %+v", location)
	}
}

func TestFileProfileMatchesAllowedNames(t *testing.T) {
	for fileName := range fileProfiles {
		if !IsAllowedFileName(fileName) {
			t.Errorf("IsAllowedFileName(%q) = false", fileName)
		}
	}

	if IsAllowedFileName(FileName("99-unknown.yaml")) {
		t.Error("unknown file name is allowed")
	}
}

func TestProfiles(t *testing.T) {
	indexKeys, err := GetIndexKeys(FileKa)
	if err != nil {
		t.Fatalf("GetIndexKeys() error = %v", err)
	}
	if strings.Join(indexKeys, ",") != "か,が" {
		t.Errorf("GetIndexKeys() = %v", indexKeys)
	}

	length, err := GetKanjiLength(TwoCharWord)
	if err != nil {
		t.Fatalf("GetKanjiLength() error = %v", err)
	}
	if length != 2 {
		t.Errorf("GetKanjiLength() = %d, want 2", length)
	}
}
