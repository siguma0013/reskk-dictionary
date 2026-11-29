package loader

import (
	"fmt"
	"os"
)

// FileExists : パスが存在するファイルパスであることを検証
func FileExists(path string) error {
	info, err := os.Stat(path)

	if err != nil {
		return err
	}

	if info.IsDir() {
		return fmt.Errorf("%q is a directory", path)
	}

	return nil
}
