package cmd

import (
	"errors"
	"fmt"

	"siguma0013/reskk-dictionary/internal/dictdef"
	"siguma0013/reskk-dictionary/internal/loader"
	"siguma0013/reskk-dictionary/internal/model"
	"siguma0013/reskk-dictionary/internal/sorter"
	"siguma0013/reskk-dictionary/internal/validator"

	"github.com/spf13/cobra"
)

// sortCmd represents the sort command
var sortCmd = &cobra.Command{
	Use:   "sort <file>",
	Short: "辞書ファイルを代表読み順にソートして上書き保存する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]

		// 入力ファイルパスの正規化
		yamlFilePath, err := loader.NewYamlFilePath(path)
		if err != nil {
			return err
		}

		// 配置(カテゴリ/サブカテゴリ)を取得
		loc, err := dictdef.ParseLocation(yamlFilePath)
		if err != nil {
			return err
		}

		switch loc.Category {
		case dictdef.CategoryCharacter:
			err = sortCharacterDictionary(yamlFilePath, loc)
		case dictdef.CategoryWord:
			err = sortWordDictionary(yamlFilePath, loc)
		default:
			return fmt.Errorf("未対応のカテゴリです: %q", loc.Category)
		}

		if err != nil {
			return err
		}

		cmd.Printf("ソート完了: %s\n", path)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(sortCmd)
}

func sortCharacterDictionary(path loader.YamlFilePath, loc dictdef.Location) error {
	// ファイル読み込み
	data, err := loader.LoadYaml[model.Characters](path)
	if err != nil {
		return err
	}

	if errs := validator.ValidateCharacters(data, loc); len(errs) > 0 {
		errs = append([]error{fmt.Errorf("validation error: %q", path)}, errs...)
		return errors.Join(errs...)
	}

	if loc.Subcategory == dictdef.JoyoKanji {
		return fmt.Errorf("%sはソート対象外です", loc.Subcategory)
	}

	data.Entries = sorter.SortEntries(data.Entries)

	return loader.SaveYaml(path, data)
}

func sortWordDictionary(path loader.YamlFilePath, loc dictdef.Location) error {
	// ファイル読み込み
	data, err := loader.LoadYaml[model.Words](path)
	if err != nil {
		return err
	}

	if errs := validator.ValidateWords(data, loc); len(errs) > 0 {
		errs = append([]error{fmt.Errorf("validation error: %q", path)}, errs...)
		return errors.Join(errs...)
	}

	data.Entries = sorter.SortEntries(data.Entries)

	return loader.SaveYaml(path, data)
}
