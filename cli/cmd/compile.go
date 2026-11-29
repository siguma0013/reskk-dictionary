package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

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
			if output == "" {
				return fmt.Errorf("出力先を指定してください")
			}

			outputInfo, err := os.Stat(output)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("出力先 %q: %w", output, err)
			}

			dict := model.Dictionary{}
			for _, path := range args {
				absPath, err := filepath.Abs(path)
				if err != nil {
					return fmt.Errorf("入力 %q: %w", path, err)
				}

				info, err := os.Stat(absPath)
				if err != nil {
					return fmt.Errorf("入力 %q: %w", path, err)
				}
				if !info.Mode().IsRegular() {
					return fmt.Errorf("入力 %q は通常のファイルではありません", path)
				}
				if outputInfo != nil && os.SameFile(info, outputInfo) {
					return fmt.Errorf("出力先 %q は入力ファイルと同じです", output)
				}
				if err := compileFile(dict, absPath); err != nil {
					return fmt.Errorf("入力 %q: %w", path, err)
				}
			}
			return writer.WriteJSON(dict, output)
		},
	}
	command.Flags().StringVarP(&output, "output", "o", "", "出力するJSONファイル")
	_ = command.MarkFlagRequired("output")
	return command
}

func init() {
	rootCmd.AddCommand(newCompileCommand())
}

func compileFile(dict model.Dictionary, path string) error {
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
		if errs := validator.ValidateCharacters(data, path); len(errs) > 0 {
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
		if errs := validator.ValidateWords(data, path); len(errs) > 0 {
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
