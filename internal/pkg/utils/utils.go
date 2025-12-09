package utils

import (
	"os"
	"strings"
)

func GetRootDir() string {
	workingDir, _ := os.Getwd()

	// loại bỏ phần "/cmd/api" nếu tồn tại
	rootDir := strings.TrimSuffix(workingDir, "/cmd/dev")

	return rootDir
}
