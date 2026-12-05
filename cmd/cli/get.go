package main

import (
    "fmt"
    "os"
    "strconv"

    "github.com/spf13/cobra"

    "github.com/takechiyo-19940627/medicalquest/cmd/cli/ui"
)

// getコマンド - 特定の質問と選択肢を表示
func getCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "get [質問ID]",
        Short: "特定の質問とその選択肢を表示",
        Long:  `指定されたIDの質問と、その質問に関連する全ての選択肢を表示します。`,
        Args:  cobra.ExactArgs(1),
        RunE:  runGet,
    }

    return cmd
}

func runGet(cmd *cobra.Command, args []string) error {
    questionID := args[0]
    client := NewAPIClient(apiURL)

    // 質問を取得
    question, err := client.GetQuestion(questionID)
    if err != nil {
        return fmt.Errorf("質問の取得に失敗しました: %w", err)
    }

    p := ui.NewPrinter(os.Stdout)

    p.Section("質問情報")
    p.KeyValues([]ui.KeyValue{
        {Label: "UID", Value: ui.Text(question.UID)},
        {Label: "参照コード", Value: ui.Styled(question.ReferenceCode, ui.StyleReference)},
        {Label: "タイトル", Value: ui.Text(question.Title)},
        {Label: "内容", Value: ui.Text(question.Content)},
    })

    if len(question.Choices) == 0 {
        p.Note("この質問には選択肢がありません。")
        return nil
    }

    rows := make([][]ui.Cell, 0, len(question.Choices))
    for i, choice := range question.Choices {
        rows = append(rows, []ui.Cell{
            ui.Text(strconv.Itoa(i + 1)),
            ui.Text(choice.UID),
            ui.Text(choice.Content),
            ui.StatusMark(choice.IsCorrect),
        })
    }

    p.Section("選択肢")
    p.Table([]string{"番号", "UID", "内容", "正解"}, rows)
    p.Note("選択肢数: %d", len(question.Choices))

    return nil
}
