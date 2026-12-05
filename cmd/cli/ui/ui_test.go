package ui

import (
    "bytes"
    "errors"
    "testing"

    "github.com/stretchr/testify/assert"
)

func TestDisplayWidth(t *testing.T) {
    assert.Equal(t, 6, DisplayWidth("REF001"))
    assert.Equal(t, 8, DisplayWidth("タイトル"))
    assert.Equal(t, 8, DisplayWidth("UID内容?"))
}

func TestTruncate(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        maxWidth int
        want     string
    }{
        {name: "幅以内はそのまま", input: "心臓の弁", maxWidth: 8, want: "心臓の弁"},
        {name: "全角を文字単位で切る", input: "心臓の弁は全部で何枚", maxWidth: 11, want: "心臓の弁..."},
        {name: "全角が半端に収まらない場合は手前で切る", input: "心臓の弁は", maxWidth: 8, want: "心臓..."},
        {name: "半角", input: "abcdefghij", maxWidth: 6, want: "abc..."},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Truncate(tt.input, tt.maxWidth)
            assert.Equal(t, tt.want, got)
            assert.LessOrEqual(t, DisplayWidth(got), tt.maxWidth)
        })
    }
}

func TestSection(t *testing.T) {
    var buf bytes.Buffer
    p := NewPrinterWithColor(&buf, false)

    p.Section("質問情報")
    p.Section("選択肢")

    want := "==============================\n" +
        "質問情報\n" +
        "==============================\n" +
        "\n" +
        "==============================\n" +
        "選択肢\n" +
        "==============================\n"
    assert.Equal(t, want, buf.String())
}

func TestKeyValues(t *testing.T) {
    var buf bytes.Buffer
    p := NewPrinterWithColor(&buf, false)

    p.KeyValues([]KeyValue{
        {Label: "UID", Value: Text("abcd")},
        {Label: "参照コード", Value: Text("REF001")},
    })

    // 全角ラベルでも値の開始位置(13桁目)が揃う
    want := "UID:         abcd\n" +
        "参照コード:  REF001\n"
    assert.Equal(t, want, buf.String())
}

func TestTable(t *testing.T) {
    var buf bytes.Buffer
    p := NewPrinterWithColor(&buf, false)

    p.Table([]string{"番号", "内容", "正解"}, [][]Cell{
        {Text("1"), Text("4枚"), StatusMark(true)},
        {Text("2"), Text("僧帽弁のみ"), StatusMark(false)},
    })

    want := "番号  内容        正解\n" +
        "----  ----------  ----\n" +
        "1     4枚         ○\n" +
        "2     僧帽弁のみ  ×\n"
    assert.Equal(t, want, buf.String())
}

func TestTableWithColor(t *testing.T) {
    var plain, colored bytes.Buffer
    rows := [][]Cell{{Text("1"), StatusMark(true)}, {Text("2"), StatusMark(false)}}

    NewPrinterWithColor(&plain, false).Table([]string{"番号", "正解"}, rows)
    NewPrinterWithColor(&colored, true).Table([]string{"番号", "正解"}, rows)

    assert.Contains(t, colored.String(), "\x1b[32m○\x1b[0m")
    assert.Contains(t, colored.String(), "\x1b[31m×\x1b[0m")
    // エスケープを除けば色なしの出力と一致する(色が列揃えに影響しない)
    assert.Equal(t, plain.String(), stripANSI(colored.String()))
}

func TestNoteAndError(t *testing.T) {
    var buf bytes.Buffer
    p := NewPrinterWithColor(&buf, false)

    p.Message("質問が見つかりませんでした。")
    p.Note("合計: %d 件の質問", 2)
    p.Error(errors.New("接続できません"))

    want := "質問が見つかりませんでした。\n" +
        "\n" +
        "合計: 2 件の質問\n" +
        "エラー: 接続できません\n"
    assert.Equal(t, want, buf.String())
}

func TestNewPrinterDisablesColorForNonTerminal(t *testing.T) {
    var buf bytes.Buffer
    p := NewPrinter(&buf)

    p.Table([]string{"正解"}, [][]Cell{{StatusMark(true)}})

    assert.NotContains(t, buf.String(), "\x1b[")
}

// stripANSI は SGR エスケープシーケンスを取り除く
func stripANSI(s string) string {
    var out []rune
    inEscape := false
    for _, r := range s {
        switch {
        case r == '\x1b':
            inEscape = true
        case inEscape:
            inEscape = r != 'm'
        default:
            out = append(out, r)
        }
    }
    return string(out)
}
