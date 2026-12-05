package main

import (
    "fmt"
    "os"

    "github.com/spf13/cobra"

    "github.com/takechiyo-19940627/medicalquest/cmd/cli/ui"
)

// listコマンド - 質問一覧を取得して表示
func listCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "list",
        Short: "質問一覧を表示",
        Long:  `APIサーバーから全ての質問を取得してテーブル形式で表示します。`,
        RunE:  runList,
    }

    return cmd
}

func runList(cmd *cobra.Command, args []string) error {
    client := NewAPIClient(apiURL)

    // 質問一覧を取得
    questions, err := client.GetQuestions()
    if err != nil {
        return fmt.Errorf("質問一覧の取得に失敗しました: %w", err)
    }

    p := ui.NewPrinter(os.Stdout)

    if len(questions) == 0 {
        p.Message("質問が見つかりませんでした。")
        return nil
    }

    rows := make([][]ui.Cell, 0, len(questions))
    for _, q := range questions {
        rows = append(rows, []ui.Cell{
            ui.Text(q.UID),
            ui.Styled(q.ReferenceCode, ui.StyleReference),
            ui.Text(q.Title),
            ui.Text(ui.Truncate(q.Content, ui.SizeContentTruncateWidth)),
        })
    }

    p.Table([]string{"UID", "参照コード", "タイトル", "内容"}, rows)
    p.Note("合計: %d 件の質問", len(questions))

    return nil
}
