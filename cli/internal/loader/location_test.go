package loader

import "testing"

func TestParseLocation(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    Location
		wantErr bool
	}{
		{"単漢字", "/dictionary/単漢字/常用漢字/01-あ.yaml", Location{CategoryCharacter, JoyoKanji, FileA}, false},
		{"熟語", "/dictionary/熟語/二字熟語/11-か.yaml", Location{CategoryWord, TwoCharWord, FileKa}, false},
		{"サブカテゴリなし", "/dictionary/熟語/01-あ.yaml", Location{}, true},
		{"カテゴリ不一致", "/dictionary/単漢字/二字熟語/01-あ.yaml", Location{}, true},
		{"カテゴリなし", "/dictionary/二字熟語/01-あ.yaml", Location{}, true},
		{"部分一致", "/dictionary/単漢字用/常用漢字/01-あ.yaml", Location{}, true},
		{"管理対象外ファイル名", "/dictionary/熟語/二字熟語/72-や.yaml", Location{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLocation(tt.path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
