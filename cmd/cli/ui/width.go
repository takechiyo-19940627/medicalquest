package ui

import (
    "strings"

    "golang.org/x/text/width"
)

// DisplayWidth は端末上の表示幅を半角換算で返す。全角文字は2として数える
func DisplayWidth(s string) int {
    total := 0
    for _, r := range s {
        total += runeWidth(r)
    }
    return total
}

func runeWidth(r rune) int {
    switch width.LookupRune(r).Kind() {
    case width.EastAsianWide, width.EastAsianFullwidth:
        return 2
    default:
        return 1
    }
}

// Truncate は表示幅が maxWidth を超える文字列を切り詰め、末尾に省略記号を付ける
//
// バイト単位ではなく文字単位で切るため、日本語の途中で文字が壊れない。
func Truncate(s string, maxWidth int) string {
    if DisplayWidth(s) <= maxWidth {
        return s
    }

    limit := maxWidth - DisplayWidth(SymbolEllipsis)
    var b strings.Builder
    used := 0
    for _, r := range s {
        w := runeWidth(r)
        if used+w > limit {
            break
        }
        b.WriteRune(r)
        used += w
    }
    return b.String() + SymbolEllipsis
}

// padRight は表示幅が targetWidth になるよう右側を空白で埋める
func padRight(s string, targetWidth int) string {
    gap := targetWidth - DisplayWidth(s)
    if gap <= 0 {
        return s
    }
    return s + strings.Repeat(" ", gap)
}
