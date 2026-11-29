package loader

// FileName : 辞書ファイル名(ホワイトリスト)
type FileName string

const (
	FileA   FileName = "01-あ.yaml"
	FileI   FileName = "02-い.yaml"
	FileU   FileName = "03-う.yaml"
	FileE   FileName = "04-え.yaml"
	FileO   FileName = "05-お.yaml"
	FileKa  FileName = "11-か.yaml"
	FileKi  FileName = "12-き.yaml"
	FileKu  FileName = "13-く.yaml"
	FileKe  FileName = "14-け.yaml"
	FileKo  FileName = "15-こ.yaml"
	FileSa  FileName = "21-さ.yaml"
	FileShi FileName = "22-し.yaml"
	FileSu  FileName = "23-す.yaml"
	FileSe  FileName = "24-せ.yaml"
	FileSo  FileName = "25-そ.yaml"
	FileTa  FileName = "31-た.yaml"
	FileChi FileName = "32-ち.yaml"
	FileTsu FileName = "33-つ.yaml"
	FileTe  FileName = "34-て.yaml"
	FileTo  FileName = "35-と.yaml"
	FileNa  FileName = "41-な.yaml"
	FileNi  FileName = "42-に.yaml"
	FileNu  FileName = "43-ぬ.yaml"
	FileNe  FileName = "44-ね.yaml"
	FileNo  FileName = "45-の.yaml"
	FileHa  FileName = "51-は.yaml"
	FileHi  FileName = "52-ひ.yaml"
	FileFu  FileName = "53-ふ.yaml"
	FileHe  FileName = "54-へ.yaml"
	FileHo  FileName = "55-ほ.yaml"
	FileMa  FileName = "61-ま.yaml"
	FileMi  FileName = "62-み.yaml"
	FileMu  FileName = "63-む.yaml"
	FileMe  FileName = "64-め.yaml"
	FileMo  FileName = "65-も.yaml"
	FileYa  FileName = "71-や.yaml"
	FileYu  FileName = "73-ゆ.yaml"
	FileYo  FileName = "75-よ.yaml"
	FileRa  FileName = "81-ら.yaml"
	FileRi  FileName = "82-り.yaml"
	FileRu  FileName = "83-る.yaml"
	FileRe  FileName = "84-れ.yaml"
	FileRo  FileName = "85-ろ.yaml"
	FileWa  FileName = "91-わ.yaml"
)

// allowedFileNames : 許可するファイル名の集合
var allowedFileNames = map[FileName]struct{}{
	FileA: {}, FileI: {}, FileU: {}, FileE: {}, FileO: {},
	FileKa: {}, FileKi: {}, FileKu: {}, FileKe: {}, FileKo: {},
	FileSa: {}, FileShi: {}, FileSu: {}, FileSe: {}, FileSo: {},
	FileTa: {}, FileChi: {}, FileTsu: {}, FileTe: {}, FileTo: {},
	FileNa: {}, FileNi: {}, FileNu: {}, FileNe: {}, FileNo: {},
	FileHa: {}, FileHi: {}, FileFu: {}, FileHe: {}, FileHo: {},
	FileMa: {}, FileMi: {}, FileMu: {}, FileMe: {}, FileMo: {},
	FileYa: {}, FileYu: {}, FileYo: {},
	FileRa: {}, FileRi: {}, FileRu: {}, FileRe: {}, FileRo: {},
	FileWa: {},
}
