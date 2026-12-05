package main

import (
    "os"

    "github.com/spf13/cobra"

    "github.com/takechiyo-19940627/medicalquest/cmd/cli/ui"
)

var (
    apiURL string
)

func main() {
    var rootCmd = &cobra.Command{
        Use:   "medicalquest-cli",
        Short: "MedicalQuest CLI - APIからクイズデータを取得して表示",
        Long:  `MedicalQuest CLIはAPIサーバーからクイズの質問と選択肢を取得して表示するツールです。`,
        // エラーは ui.Printer で1回だけ表示する(cobra 既定の出力と重複させない)
        SilenceErrors: true,
    }

    // グローバルフラグ
    rootCmd.PersistentFlags().StringVar(&apiURL, "api-url", "http://localhost:8080", "APIサーバーのURL")

    // コマンドを追加
    rootCmd.AddCommand(listCmd())
    rootCmd.AddCommand(getCmd())

    if err := rootCmd.Execute(); err != nil {
        ui.NewPrinter(os.Stderr).Error(err)
        os.Exit(1)
    }
}