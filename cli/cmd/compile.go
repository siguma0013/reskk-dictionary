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

			dict := model.Dictionary{}
			for _, path := range args {
				// 入力ファイルパスの正規化
				yamlFilePath, err := loader.NewYamlFilePath(path)
				if err != nil {
					return err
				}
				inputInfo, err := os.Stat(yamlFilePath.String())
				if err != nil {
					return fmt.Errorf("入力 %q: %w", path, err)
				}
				if outputInfo != nil && os.SameFile(inputInfo, outputInfo) {
					return fmt.Errorf("出力先 %q は入力ファイルと同じです", output)
				}

				if err := compileFile(dict, yamlFilePath); err != nil {
					return fmt.Errorf("入力 %q: %w", path, err)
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
