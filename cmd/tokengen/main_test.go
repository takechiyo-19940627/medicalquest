package main

import (
    "os"
    "strings"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

// 生成済みファイルがトークン定義と一致していること(再生成漏れの検出)
func TestGeneratedFileIsUpToDate(t *testing.T) {
    src, err := os.ReadFile("../../design/tokens/tokens.json")
    require.NoError(t, err)

    want, err := generate(src, "ui")
    require.NoError(t, err)

    got, err := os.ReadFile("../cli/ui/tokens_gen.go")
    require.NoError(t, err)

    assert.Equal(t, string(want), string(got),
        "tokens.json を変更したら go generate ./cmd/cli/ui を実行してください")
}

func TestGenerate(t *testing.T) {
    src := `{
        "color": {
            "palette": {
                "green": {
                    "$type": "color",
                    "$value": "#00ff00",
                    "$extensions": { "medicalquest.ansi": "32" }
                }
            },
            "feedback": {
                "correct": { "$type": "color", "$value": "{color.palette.green}" }
            }
        },
        "size": { "gap": { "$type": "number", "$value": 2 } }
    }`

    code, err := generate([]byte(src), "ui")
    require.NoError(t, err)

    // 参照は実体の ANSI コードに解決される
    assert.Contains(t, string(code), `ColorFeedbackCorrect = "32" // #00ff00`)
    assert.Contains(t, string(code), `ColorPaletteGreen = "32" // #00ff00`)
    assert.Contains(t, string(code), `SizeGap = 2`)
}

func TestGenerateErrors(t *testing.T) {
    tests := []struct {
        name    string
        src     string
        wantErr string
    }{
        {
            name:    "参照先が存在しない",
            src:     `{"a": {"$type": "color", "$value": "{b}"}}`,
            wantErr: "参照先のトークンがありません",
        },
        {
            name: "参照が循環している",
            src: `{"a": {"$type": "color", "$value": "{b}"},` +
                `"b": {"$type": "color", "$value": "{a}"}}`,
            wantErr: "参照が循環しています",
        },
        {
            name:    "色にANSIコードがない",
            src:     `{"a": {"$type": "color", "$value": "#ffffff"}}`,
            wantErr: "medicalquest.ansi が指定されていません",
        },
        {
            name:    "未対応の型",
            src:     `{"a": {"$type": "dimension", "$value": "4px"}}`,
            wantErr: "未対応の $type です",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := generate([]byte(tt.src), "ui")
            require.Error(t, err)
            assert.True(t, strings.Contains(err.Error(), tt.wantErr), err.Error())
        })
    }
}
