package charset

import (
	"strings"
	"testing"
)

func TestYomiHasNoDuplicates(t *testing.T) {
	for _, r := range Yomi {
		if strings.Count(Yomi, string(r)) != 1 {
			t.Errorf("Yomi に %q が重複しています", r)
		}
	}
}

func TestKanaOrder(t *testing.T) {
	if want := "あいうえおかがきぎ"; !strings.HasPrefix(OnYomi, want) {
		t.Errorf("OnYomi の先頭が %q ではありません: %q", want, OnYomi)
	}
	if !strings.Contains(OnYomi, "はばぱひびぴ") {
		t.Errorf("半濁音が清音・濁音の直後に並んでいません: %q", OnYomi)
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		left, right string
		want        int
	}{
		{"あ", "い", -1},
		{"か", "が", -1},
		{"が", "き", -1},
		{"ひ", "び", -1},
		{"ぴ", "ふ", -1},
		{"k", "g", -1},
		{"g", "s", -1},
		{"z", "t", -1},
		{"d", "n", -1},
		{"つ", "っ", -1},
		{"っ", "づ", -1},
		{"や", "ゃ", -1},
		{"ゃ", "ゆ", -1},
		{"よ", "ょ", -1},
		{"ょ", "ら", -1},
		{"いち", "いちば", -1},
		{"しじょう", "しじょう", 0},
		{"ん", "あ", 1},
		{"あ", "?", -1},
	}

	for _, tt := range tests {
		if got := Compare(tt.left, tt.right); got != tt.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", tt.left, tt.right, got, tt.want)
		}
	}
}

func TestIsValid(t *testing.T) {
	if !IsValid("いちば", Yomi) {
		t.Error("許可文字列のみの値が不正と判定されました")
	}
	if IsValid("", Yomi) || IsValid("市場", Yomi) || IsValid("kyou", OnYomi) {
		t.Error("不正な値が許可されました")
	}
}
