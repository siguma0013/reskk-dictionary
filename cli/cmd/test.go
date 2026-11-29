/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"path/filepath"
	"siguma0013/reskk-dictionary/internal/dictdef"
	"siguma0013/reskk-dictionary/internal/loader"
	"siguma0013/reskk-dictionary/internal/model"
	"siguma0013/reskk-dictionary/internal/sorter"
	"siguma0013/reskk-dictionary/internal/validator"

	"github.com/spf13/cobra"
)

// testCmd represents the test command
var testCmd = &cobra.Command{
	Use:   "test <file>",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]

		// 存在確認
		if err := loader.FileExists(path); err != nil {
			return err
		}

		// 絶対パスに変換
		absPath, err := filepath.Abs(path)
		if err != nil {
			return err
		}

		// 配置(カテゴリ/サブカテゴリ)を取得
		loc, err := dictdef.ParseLocation(absPath)
		if err != nil {
			return err
		}

		switch loc.Category {
		case dictdef.CategoryCharacter:
			err = processCaracterDictionary(absPath, loc)
		case dictdef.CategoryWord:
			err = processWordDictionary(absPath, loc)
		default:
			return fmt.Errorf("未対応のカテゴリです: %q", loc.Category)
		}

		if err != nil {
			return err
		}

		cmd.Printf("テスト完了: %s\n", path)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(testCmd)
	rootCmd.SilenceUsage = true

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// testCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// testCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func processCaracterDictionary(path string, loc dictdef.Location) error {
	// ファイル読み込み
	data, err := loader.LoadYaml[model.Characters](path)
	if err != nil {
		return err
	}

	if errs := validator.ValidateCharacters(data, loc); len(errs) > 0 {
		errs = append([]error{fmt.Errorf("validation error: %q", path)}, errs...)
		return errors.Join(errs...)
	}

	return nil
}

func processWordDictionary(path string, loc dictdef.Location) error {
	// ファイル読み込み
	data, err := loader.LoadYaml[model.Words](path)
	if err != nil {
		return err
	}

	if errs := validator.ValidateWords(data, loc); len(errs) > 0 {
		errs = append([]error{fmt.Errorf("validation error: %q", path)}, errs...)
		return errors.Join(errs...)
	}

	if errs := sorter.IsSorted(data.Entries); len(errs) > 0 {
		errs = append([]error{fmt.Errorf("sort error: %q", path)}, errs...)
		return errors.Join(errs...)
	}

	return nil
}
