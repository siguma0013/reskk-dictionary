# ファイルパス依存の挙動調査

`cli` はコマンド引数のファイルパス(ディレクトリ名・ファイル名)から挙動を決定している。
本書は現状の依存箇所を整理し、ロジック集約のための材料とする。

## 想定ディレクトリ構成

```
<root>/
├── 単漢字/<サブカテゴリ>/<NN-かな>.yaml   例: 単漢字/常用漢字/01-あ.yaml
└── 熟語/<サブカテゴリ>/<NN-かな>.yaml     例: 熟語/二字熟語/11-か.yaml
```

(`path_test.go` は `単漢字/常用漢字/a.yaml`、`熟語/a.yaml` を正常系としている)

## 依存箇所一覧

| # | 場所 | 使用するパス要素 | 決定する挙動 | 不正時 |
|---|------|------------------|--------------|--------|
| 1 | `internal/loader/path.go` `GetDictionaryType` | 親ディレクトリ名、なければ祖父ディレクトリ名 (`単漢字` / `熟語`) | 辞書種別(単漢字/熟語)→ 読み込むモデル (`Characters` / `Words`) と処理の分岐 | `管理対象外の辞書ディレクトリです` |
| 2 | `internal/validator/rules.go` `getIndexKeys` | ファイル名 (`indexKeysMatrix`) | 許可される索引文字 (例: `11-か.yaml` → か, が) | `管理対象外のファイル名です` |
| 3 | `internal/validator/rules.go` `getKanjiLength` | 親ディレクトリ名 (`kanjiLengthMatrix`) | 漢字の文字数 (常用漢字=1, 二字=2, 三字=3, 四字=4) | `管理対象外のディレクトリ名です` |
| 4 | `cmd/sort.go` `sortCharacterDictionary` | 親ディレクトリ名 `常用漢字` | ソート対象外判定(エラー終了) | `常用漢字はソート対象外です` |
| 5 | `internal/loader/path.go` `FileExists` / `cmd/*.go` | パス全体 | 存在・非ディレクトリ確認、`filepath.Abs` で絶対パス化 | OS エラー等 |
| 6 | `internal/loader/yaml.go` `SaveYaml` | 保存先ディレクトリ・ファイル名 | 一時ファイルを同ディレクトリに作り rename (パス意味とは無関係の技術的利用) | - |

## 処理フロー

`test` / `sort` 共通:

1. `FileExists(path)` → `filepath.Abs` (#5)
2. `GetDictionaryType(absPath)` (#1) で単漢字/熟語を分岐
3. `LoadYaml` → `ValidateCharacters` / `ValidateWords(data, path)`
   - `validateEntries` (`validator/flow.go`) が `getIndexKeys` (#2) と `getKanjiLength` (#3) を呼ぶ。どちらかが失敗したら中身を検証せず配置エラーのみ返す
4. `sort`: 単漢字は #4 を確認後 `SortEntries` → `SaveYaml`。熟語は `SortEntries` → `SaveYaml`
   `test`: 熟語のみ `IsSorted` を確認

## 問題点・留意事項

- **判定の分散**: パス解釈が `loader`・`validator`・`cmd` の3層に散在し、同じ「ディレクトリ名」を別々に読んでいる。
- **文字列リテラルの重複**: `"常用漢字"` が `kanjiLengthMatrix` (#3) と `sort.go` (#4) に、`"単漢字"`/`"熟語"` が `path.go` にのみ定義され、相互に関連が型で表現されていない。
- **階層前提の不整合**: #1 は「親 or 祖父」が `単漢字`/`熟語` であることを要求する一方、#3 は「親」が `常用漢字`/`二字熟語` 等であることを要求する。したがって `熟語/a.yaml` は #1 を通るが #3 で必ず失敗する(実質 `熟語/<サブカテゴリ>/` の2階層が必須)。
- **種別との整合未検証**: 単漢字辞書(`Characters`)が `二字熟語` ディレクトリにある、といった種別とサブカテゴリの組み合わせ矛盾を検出していない。
  validator のテストも `/dictionary/二字熟語/…` のように #1 を経由しないパスを使っている。
- **`五字熟語`** は `getKanjiLength` のテストには出現するが `kanjiLengthMatrix` に未登録(管理対象外扱い)。
- **サブカテゴリ固有ルールのハードコード**: `常用漢字` のソート対象外は `cmd` に直書き。
- **ファイル名はコード内テーブル**: `や行` は `71`/`73`/`75` のみ(`72`/`74` は欠番)。ファイルの追加・改名にはコード変更が必要。
- 正規化・クロスプラットフォーム: `filepath` を使うため OS 依存の区切り文字に従う。Unicode 正規化(NFC/NFD)の考慮はない (macOS で濁点分離される恐れ)。

## 集約案(次ステップの方針)

`loader` 配下(または新パッケージ `layout`)に、パスから以下を一括解決する関数を用意する。

```go
type Location struct {
    Type        DictionaryType // 単漢字 / 熟語
    Category    string         // 常用漢字 / 二字熟語 ...
    IndexKeys   []string       // ファイル名由来
    KanjiLength int            // カテゴリ由来
    Sortable    bool           // 常用漢字は false
}

func ParseLocation(path string) (Location, error)
```

- 種別・サブカテゴリ・文字数・ソート可否を1つのテーブルで定義し、`cmd` と `validator` は `Location` を受け取るだけにする(パス文字列を直接扱わない)。
- 種別とサブカテゴリの組み合わせ検証、`五字熟語` の扱い、階層深さの統一をこの関数内で行う。
- 既存テストの `/dictionary/二字熟語/…` 系は正規のパス (`/dictionary/熟語/二字熟語/…`) に更新する。
