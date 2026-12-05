package ui

import (
    "fmt"
    "strings"
)

// KeyValue はラベルと値の組
type KeyValue struct {
    Label string
    Value Cell
}

// Section はセクション見出しを罫線で挟んで出力する
//
// 2つ目以降のセクションの前には自動で空行を入れる。
func (p *Printer) Section(title string) {
    if p.started {
        _, _ = fmt.Fprintln(p.w)
    }

    rule := p.render(strings.Repeat(SymbolSectionRule, SizeSectionRuleWidth), StyleMuted)
    p.println(rule)
    p.println(p.render(title, StyleHeading))
    p.println(rule)
}

// KeyValues は「ラベル: 値」の一覧を、値の開始位置を揃えて出力する
func (p *Printer) KeyValues(items []KeyValue) {
    labelWidth := 0
    for _, item := range items {
        labelWidth = max(labelWidth, DisplayWidth(item.Label)+1)
    }

    for _, item := range items {
        label := padRight(item.Label+":", labelWidth+SizeTableColumnGap)
        p.println(p.render(label, StyleLabel) + p.render(item.Value.Text, item.Value.Style))
    }
}

// Table はヘッダー付きの表を出力する
//
// 列幅は表示幅(全角=2)で計算するため、日本語や色付きセルを含んでも列がずれない。
func (p *Printer) Table(headers []string, rows [][]Cell) {
    widths := make([]int, len(headers))
    for i, header := range headers {
        widths[i] = DisplayWidth(header)
    }
    for _, row := range rows {
        for i, cell := range row {
            if i < len(widths) {
                widths[i] = max(widths[i], DisplayWidth(cell.Text))
            }
        }
    }

    headerCells := make([]Cell, len(headers))
    ruleCells := make([]Cell, len(headers))
    for i, header := range headers {
        headerCells[i] = Styled(header, StyleHeading)
        ruleCells[i] = Styled(strings.Repeat(SymbolTableRule, widths[i]), StyleMuted)
    }

    p.row(headerCells, widths)
    p.row(ruleCells, widths)
    for _, row := range rows {
        p.row(row, widths)
    }
}

// row は表の1行を出力する。行末に余分な空白を残さないよう最終列は埋めない
func (p *Printer) row(cells []Cell, widths []int) {
    var b strings.Builder
    last := min(len(cells), len(widths)) - 1
    for i := 0; i <= last; i++ {
        b.WriteString(p.render(cells[i].Text, cells[i].Style))
        if i < last {
            gap := widths[i] - DisplayWidth(cells[i].Text) + SizeTableColumnGap
            b.WriteString(strings.Repeat(" ", gap))
        }
    }
    p.println(b.String())
}

// Message は通常の1行メッセージを出力する
func (p *Printer) Message(format string, args ...any) {
    p.println(fmt.Sprintf(format, args...))
}

// Note は件数などの補足情報を、前に空行を入れて控えめな色で出力する
func (p *Printer) Note(format string, args ...any) {
    if p.started {
        _, _ = fmt.Fprintln(p.w)
    }
    p.println(p.render(fmt.Sprintf(format, args...), StyleMuted))
}

// Error はエラーメッセージを出力する
func (p *Printer) Error(err error) {
    p.println(p.render("エラー: "+err.Error(), StyleError))
}

func (p *Printer) println(s string) {
    _, _ = fmt.Fprintln(p.w, s)
    p.started = true
}
