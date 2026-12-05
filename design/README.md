# MedicalQuest デザインシステム

CLI の見た目(色・記号・寸法)と出力部品を一元管理するための仕組みです。

```
design/tokens/tokens.json   デザイントークン(唯一の定義元)
        │  go generate ./cmd/cli/ui  (cmd/tokengen が変換)
        ▼
cmd/cli/ui/tokens_gen.go    生成された Go 定数(手で編集しない)
        │
        ▼
cmd/cli/ui                  出力部品(Section / KeyValues / Table / StatusMark など)
        │
        ▼
cmd/cli/list.go, get.go     各コマンドは部品を組み合わせるだけ
```

## トークン

`tokens.json` は [Design Tokens Community Group の形式](https://www.designtokens.org/)に
倣っています(`$type` / `$value` / `$description`、`{color.palette.green}` 形式の参照)。
独自の拡張が2点あります。

- 色には `$extensions."medicalquest.ansi"` で ANSI SGR コードを併記します。ターミナルでは
  利用者の配色テーマに従うよう、16進値ではなく ANSI コードを出力するためです。
  `$value` の16進値は将来 Web UI 向けに CSS 変数を生成するときの値です。
- `$type` に `string`(記号)と整数の `number`(表示幅)を使います。

### 階層

| 階層 | 例 | 用途 |
| --- | --- | --- |
| パレット | `color.palette.green` | 色そのもの。部品やコマンドから直接は使わない |
| 意味 | `color.feedback.correct` | 「何を表すか」で名付けた色。パレットを参照する |
| 記号 | `symbol.correct` (`○`) | 意味を伝える文字 |
| 寸法 | `size.tableColumnGap` | 表示幅。単位は半角1文字 |

### 意味トークンの使い分け

| トークン | Go の Style | 使う場面 |
| --- | --- | --- |
| `color.feedback.correct` | `ui.StyleCorrect` | 正解の選択肢 |
| `color.feedback.incorrect` | `ui.StyleIncorrect` | 不正解の選択肢 |
| `color.feedback.error` | `ui.StyleError` | コマンド失敗時のメッセージ |
| `color.text.heading` | `ui.StyleHeading` | セクション見出し、表のヘッダー |
| `color.text.label` | `ui.StyleLabel` | `UID:` などの項目ラベル |
| `color.text.muted` | `ui.StyleMuted` | 罫線、件数などの補足 |
| `color.text.reference` | `ui.StyleReference` | 参照コード(`REF001`) |

### トークンを変更する手順

1. `design/tokens/tokens.json` を編集する
2. `make tokens`(= `go generate ./cmd/cli/ui`)を実行する
3. `go test ./cmd/...` を実行する

再生成を忘れると `cmd/tokengen` の `TestGeneratedFileIsUpToDate` が失敗します。

## 部品

すべて `ui.Printer` のメソッドです。`ui.NewPrinter(os.Stdout)` で作ります。

| 部品 | 役割 |
| --- | --- |
| `Section(title)` | 罫線で挟んだ見出し。2つ目以降は前に空行が入る |
| `KeyValues(items)` | `ラベル: 値` の一覧。値の開始位置を揃える |
| `Table(headers, rows)` | ヘッダー付きの表 |
| `Message(format, ...)` | 通常の1行メッセージ |
| `Note(format, ...)` | 件数などの補足(前に空行、控えめな色) |
| `Error(err)` | エラーメッセージ |
| `ui.StatusMark(isCorrect)` | 正誤を示すセル(`○` / `×`) |
| `ui.Truncate(s, width)` | 表示幅で切り詰めて `...` を付ける |

使用例(`cmd/cli/get.go` より):

```go
p := ui.NewPrinter(os.Stdout)

p.Section("選択肢")
p.Table([]string{"番号", "UID", "内容", "正解"}, [][]ui.Cell{
    {ui.Text("1"), ui.Text("c1"), ui.Text("2枚"), ui.StatusMark(false)},
    {ui.Text("2"), ui.Text("c2"), ui.Text("4枚"), ui.StatusMark(true)},
})
p.Note("選択肢数: %d", 2)
```

```
==============================
選択肢
==============================
番号  UID  内容  正解
----  ---  ----  ----
1     c1   2枚   ×
2     c2   4枚   ○

選択肢数: 2
```

## ルール

- **色だけで意味を伝えない。** 正誤は必ず記号(`○` / `×`)でも区別します。色覚特性や
  色の出ない環境でも読めるようにするためで、`ui.StatusMark` を使えば自動的に満たされます。
- **色は端末に出力するときだけ付ける。** パイプやファイルへの出力、環境変数 `NO_COLOR` が
  設定されているとき、`TERM=dumb` のときは付けません(`ui.NewPrinter` が判定します)。
  例: `medicalquest-cli list | grep REF001` の出力にエスケープシーケンスは混ざりません。
- **コマンドから `fmt.Print*` や `tabwriter` を直接使わない。** 必要な表現が部品にない
  場合は `cmd/cli/ui` に部品を追加します。
- **コマンドからパレットや ANSI コードを直接使わない。** `ui.Style*` だけを使います。
- **幅は表示幅で数える。** 全角文字は2として扱います(`ui.DisplayWidth`)。バイト数や
  文字数で切ったり揃えたりしません。
