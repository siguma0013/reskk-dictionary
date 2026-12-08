// Package charset は辞書で許可する文字列とソート順序(辞書順)を定義する
package charset

import "strings"

// OnYomi : 単漢字の音読みに許可された文字列(並び順がそのまま辞書順)
const OnYomi = "" +
	"あいうえお" +
	"かがきぎくぐけげこご" +
	"さざしじすずせぜそぞ" +
	"ただちぢつっづてでとど" +
	"なにぬねの" +
	"はばぱひびぴふぶぷへべぺほぼぽ" +
	"まみむめも" +
	"やゃゆゅよょ" +
	"らりるれろ" +
	"わ" +
	"ん"

// Yomi : 単漢字の訓読みと熟語の読みに許可された文字列(並び順がそのまま辞書順)
const Yomi = OnYomi +
	"iueo" + // 母音
	"kg" + // か行
	"sz" + // さ行
	"td" + // た行
	"n" + // な行
	"b" + // は行(濁音のみ)
	"m" + // ま行
	"y" + // や行
	"r" + // ら行
	"w" // わ行

var ranks = func() map[rune]int {
	m := make(map[rune]int)
	for i, r := range []rune(Yomi) {
		m[r] = i
	}
	return m
}()

// Rank : 文字の辞書順の順位を返す。許可文字列に無い文字は ok=false
func Rank(r rune) (rank int, ok bool) {
	rank, ok = ranks[r]
	return
}

// IsValid : 文字列が空でなく、allow に含まれる文字のみで構成されているか判定する
func IsValid(value, allow string) bool {
	if value == "" {
		return false
	}

	for _, r := range value {
		if !strings.ContainsRune(allow, r) {
			return false
		}
	}

	return true
}

// Compare : 辞書順で文字列を比較する(left<right なら -1、等しければ 0、left>right なら 1)
// 定義外の文字は定義済みの文字より後ろに置き、その中ではコードポイント順とする
func Compare(left, right string) int {
	l, r := []rune(left), []rune(right)

	for i := 0; i < len(l) && i < len(r); i++ {
		if l[i] == r[i] {
			continue
		}

		lr, lok := ranks[l[i]]
		rr, rok := ranks[r[i]]

		switch {
		case lok && rok:
			return sign(lr - rr)
		case lok:
			return -1
		case rok:
			return 1
		default:
			return sign(int(l[i]) - int(r[i]))
		}
	}

	return sign(len(l) - len(r))
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}
