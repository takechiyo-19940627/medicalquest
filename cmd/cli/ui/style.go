// Package ui は CLI の出力部品を提供する
//
// 色・記号・寸法は design/tokens/tokens.json から生成した定数(tokens_gen.go)だけを使う。
// コマンド側は fmt で直接整形せず、このパッケージの部品を組み合わせて出力する。
package ui

import (
    "io"
    "os"
)

// Style は文字の装飾を表す。値は ANSI SGR コードで、空文字は装飾なし
type Style string

// コマンドから指定できる装飾。意味(セマンティック)トークンのみを公開する
const (
    StyleNone      Style = ""
    StyleCorrect   Style = ColorFeedbackCorrect
    StyleIncorrect Style = ColorFeedbackIncorrect
    StyleError     Style = ColorFeedbackError
    StyleHeading   Style = ColorTextHeading
    StyleLabel     Style = ColorTextLabel
    StyleMuted     Style = ColorTextMuted
    StyleReference Style = ColorTextReference
)

// Cell は装飾付きの文字列。テーブルのセルや項目の値として使う
type Cell struct {
    Text  string
    Style Style
}

// Text は装飾なしの Cell を作る
func Text(s string) Cell {
    return Cell{Text: s}
}

// Styled は装飾付きの Cell を作る
func Styled(s string, style Style) Cell {
    return Cell{Text: s, Style: style}
}

// StatusMark は正誤を示す Cell を作る。色に加えて記号でも正誤を区別する
func StatusMark(isCorrect bool) Cell {
    if isCorrect {
        return Styled(SymbolCorrect, StyleCorrect)
    }
    return Styled(SymbolIncorrect, StyleIncorrect)
}

// Printer は出力先と色の有無を保持し、各部品を描画する
type Printer struct {
    w       io.Writer
    color   bool
    started bool
}

// NewPrinter は出力先に応じて色の有無を自動判定した Printer を作る
//
// 色を付けるのは出力先が端末のときだけ。パイプやファイルへの出力、
// 環境変数 NO_COLOR が設定されている場合、TERM=dumb の場合は付けない。
func NewPrinter(w io.Writer) *Printer {
    return NewPrinterWithColor(w, supportsColor(w))
}

// NewPrinterWithColor は色の有無を明示して Printer を作る
func NewPrinterWithColor(w io.Writer, color bool) *Printer {
    return &Printer{w: w, color: color}
}

func supportsColor(w io.Writer) bool {
    if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
        return false
    }

    f, ok := w.(*os.File)
    if !ok {
        return false
    }

    info, err := f.Stat()
    if err != nil {
        return false
    }
    return info.Mode()&os.ModeCharDevice != 0
}

// render は色が有効なときだけ ANSI エスケープで文字列を装飾する
func (p *Printer) render(s string, style Style) string {
    if !p.color || style == StyleNone || s == "" {
        return s
    }
    return "\x1b[" + string(style) + "m" + s + "\x1b[0m"
}
