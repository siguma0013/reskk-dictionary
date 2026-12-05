package cmd

import (
	"errors"
	"fmt"
	"os"

	"siguma0013/reskk-dictionary/internal/dictdef"
	"siguma0013/reskk-dictionary/internal/loader"
	"siguma0013/reskk-dictionary/internal/model"
	"siguma0013/reskk-dictionary/internal/validator"
	"siguma0013/reskk-dictionary/internal/writer"

	"github.com/spf13/cobra"
)

func newCompileCommand() *cobra.Command {
	var output string
	command := &cobra.Command{
		Use:   "compile -o <json> <yaml> [yaml...]",
		Short: "辞書YAMLを結合してJSONを生成する",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {

			// 出力ファイルパスの正規化
			jsonFilePath, err := writer.NewJsonFilePath(output)
			if err != nil {
				return err
			}

			outputInfo, outputStatErr := os.Stat(jsonFilePath.String())
			if outputStatErr != nil && !errors.Is(outputStatErr, os.ErrNotExist) {
				// 出力ファイルが存在しない以外のエラーなら中断する
				return outputStatErr
			}

			inputs := make([]loader.YamlFilePath, len(args))

			// 重複チェックを一度に行う
			for i, path := range args {
				yamlFilePath, err := loader.NewYamlFilePath(path)
				if err != nil {
					return err
				}

				iuputInfo, err := os.Stat(yamlFilePath.String())
				if err != nil {
					return err
				}

				if outputInfo != nil && os.SameFile(iuputInfo, outputInfo) {
					return errors.Join(
						fmt.Errorf("入力ファイルと出力ファイルが重複しています"),
						fmt.Errorf("input : %q", yamlFilePath),
						fmt.Errorf("output : %q", jsonFilePath),
					)
				}

				inputs[i] = yamlFilePath
			}

			dict := model.Dictionary{}
			for _, input := range inputs {
				if err := compileFile(dict, input); err != nil {
					return fmt.Errorf("入力 %q: %w", input, err)
				}
			}

			return writer.WriteJson(dict, jsonFilePath)
		},
	}
	command.Flags().StringVarP(&output, "output", "o", "", "出力するJSONファイル")
	_ = command.MarkFlagRequired("output")
	return command
}

func init() {
	rootCmd.AddCommand(newCompileCommand())
}

func compileFile(dict model.Dictionary, path loader.YamlFilePath) error {
	loc, err := dictdef.ParseLocation(path)
	if err != nil {
		return err
	}

	switch loc.Category {
	case dictdef.CategoryCharacter:
		data, err := loader.LoadYaml[model.Characters](path)
		if err != nil {
			return err
		}
		if errs := validator.ValidateCharacters(data, loc); len(errs) > 0 {
			return errors.Join(errs...)
		}
		for _, entry := range data.Entries {
			dict.AddEntry(entry)
		}
	case dictdef.CategoryWord:
		data, err := loader.LoadYaml[model.Words](path)
		if err != nil {
			return err
		}
		if errs := validator.ValidateWords(data, loc); len(errs) > 0 {
			return errors.Join(errs...)
		}
		for _, entry := range data.Entries {
			dict.AddEntry(entry)
		}
	default:
		return fmt.Errorf("未対応のカテゴリです: %q", loc.Category)
	}
	return nil
}
