package sorter

import (
	"reflect"
	"testing"

	"siguma0013/reskk-dictionary/internal/model"
)

// testEntry : 未実装のメソッドは埋め込みのEntry(nil)に委譲されるため、テストで使うメソッドだけ実装する
type testEntry struct {
	model.Entry
	kanji     string
	indexYomi string
	indexKey  string
}

func (e testEntry) GetKanji() string {
	return e.kanji
}

func (e testEntry) GetIndexYomi() string {
	return e.indexYomi
}

func (e testEntry) GetIndexKey() string {
	return e.indexKey
}

func TestSortEntries(t *testing.T) {
	t.Run("代表読み順にソートしたスライスを返す", func(t *testing.T) {
		entries := []testEntry{
			{kanji: "三", indexYomi: "さん"},
			{kanji: "愛", indexYomi: "あい"},
			{kanji: "二", indexYomi: "に"},
		}

		got := SortEntries(entries)
		want := []testEntry{
			{kanji: "愛", indexYomi: "あい"},
			{kanji: "三", indexYomi: "さん"},
			{kanji: "二", indexYomi: "に"},
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("SortEntries() = %v, want %v", got, want)
		}
	})

	t.Run("元のスライスを変更しない", func(t *testing.T) {
		entries := []testEntry{
			{kanji: "三", indexYomi: "さん"},
			{kanji: "愛", indexYomi: "あい"},
		}
		original := append([]testEntry(nil), entries...)

		SortEntries(entries)

		if !reflect.DeepEqual(entries, original) {
			t.Errorf("SortEntries() changed entries = %v, want %v", entries, original)
		}
	})

	t.Run("同じ代表読みのエントリは元の順序を維持する", func(t *testing.T) {
		entries := []testEntry{
			{kanji: "市場", indexYomi: "いちば"},
			{kanji: "位置", indexYomi: "いちば"},
			{kanji: "一番", indexYomi: "いちば"},
		}

		got := SortEntries(entries)
		for i, entry := range entries {
			if got[i] != entry {
				t.Errorf("SortEntries() stable order changed at index %d: got %v, want %v", i, got[i], entry)
			}
		}
	})

	t.Run("空のスライスをソートできる", func(t *testing.T) {
		got := SortEntries([]testEntry{})
		if got == nil || len(got) != 0 {
			t.Errorf("SortEntries() = %v, want non-nil empty slice", got)
		}
	})
}

func yomiEntries(yomis ...string) []testEntry {
	entries := make([]testEntry, len(yomis))
	for i, yomi := range yomis {
		entries[i] = testEntry{kanji: yomi, indexYomi: yomi}
	}
	return entries
}

func TestSortEntriesOrder(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"五十音順(あ行からわ行・ん)", []string{"ん", "わ", "ら", "や", "ま", "は", "な", "た", "さ", "か", "あ"}, []string{"あ", "か", "さ", "た", "な", "は", "ま", "や", "ら", "わ", "ん"}},
		{"清音の次に濁音が来る", []string{"がい", "かい", "かく"}, []string{"かい", "かく", "がい"}},
		{"は行は清音・濁音・半濁音の順", []string{"ぱ", "ば", "は"}, []string{"は", "ば", "ぱ"}},
		{"つの次に促音が来る", []string{"って", "つ", "づ", "て"}, []string{"つ", "っ" + "て", "づ", "て"}},
		{"や行の小書き文字はやゆよの後ろに並ぶ", []string{"よ", "ゃ", "や", "ゆ", "ゅ", "ょ"}, []string{"や", "ゃ", "ゆ", "ゅ", "よ", "ょ"}},
		{"接頭辞が同じ場合は短い方が先", []string{"あいう", "あい", "あ"}, []string{"あ", "あい", "あいう"}},
		{"先頭文字が同じなら次の文字で比較する", []string{"あう", "あえ", "あい"}, []string{"あい", "あう", "あえ"}},
		{"ひらがなの次にアルファベットが来る", []string{"i", "ん", "あ"}, []string{"あ", "ん", "i"}},
		{"アルファベットの母音から子音の順", []string{"w", "r", "y", "m", "b", "n", "d", "t", "z", "s", "g", "k", "o", "e", "u", "i"}, []string{"i", "u", "e", "o", "k", "g", "s", "z", "t", "d", "n", "b", "m", "y", "r", "w"}},
		{"ひらがなとアルファベットの混在", []string{"あk", "あい", "あ"}, []string{"あ", "あい", "あk"}},
		{"同一の読みは重複しても並ぶ", []string{"い", "あ", "い", "あ"}, []string{"あ", "あ", "い", "い"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SortEntries(yomiEntries(tt.in...))
			if want := yomiEntries(tt.want...); !reflect.DeepEqual(got, want) {
				t.Errorf("SortEntries() = %v, want %v", got, want)
			}
		})
	}
}

func TestIsSorted(t *testing.T) {
	t.Run("代表読み順ならソート済みと判定する", func(t *testing.T) {
		entries := []testEntry{
			{kanji: "愛", indexYomi: "あい"},
			{kanji: "二", indexYomi: "に"},
		}

		if errs := IsSorted(entries); len(errs) != 0 {
			t.Errorf("IsSorted() errors = %v, want none", errs)
		}
	})

	t.Run("清音の後に濁音が並んでいればソート済みと判定する", func(t *testing.T) {
		if errs := IsSorted(yomiEntries("か", "かい", "が", "さ")); len(errs) != 0 {
			t.Errorf("IsSorted() errors = %v, want none", errs)
		}
	})

	t.Run("濁音が清音より前にある場合はソート済みと判定しない", func(t *testing.T) {
		if errs := IsSorted(yomiEntries("が", "か")); len(errs) != 2 {
			t.Errorf("IsSorted() errors length = %d, want 2", len(errs))
		}
	})

	t.Run("代表読み順でない場合はソート済みと判定しない", func(t *testing.T) {
		entries := []testEntry{
			{kanji: "二", indexYomi: "に"},
			{kanji: "愛", indexYomi: "あい"},
		}

		got := IsSorted(entries)
		if len(got) != 2 {
			t.Fatalf("IsSorted() errors length = %d, want 2", len(got))
		}
		if got[0].Error() != "  - [0] 二（に） -> 愛（あい）" {
			t.Errorf("IsSorted()[0] = %q, want unsorted difference", got[0])
		}
		if got[1].Error() != "  - [1] 愛（あい） -> 二（に）" {
			t.Errorf("IsSorted()[1] = %q, want unsorted difference", got[1])
		}
	})
}
