package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func mustMkdirAll(dir string) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "创建目录失败: %v\n", err)
		os.Exit(1)
	}
}

// listPDFs 返回 dir 目录下按文件名排序的所有 .pdf 文件的完整路径（非递归）。
func listPDFs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(strings.ToLower(name), ".pdf") {
			files = append(files, filepath.Join(dir, name))
		}
	}

	sort.Strings(files)
	return files, nil
}

func MoveFile(srcPath, dstPath string) error {
	// 转绝对路径，便于排查问题
	absSrc, err := filepath.Abs(srcPath)
	if err != nil {
		return fmt.Errorf("获取源文件绝对路径失败: %w", err)
	}

	absDst, err := filepath.Abs(dstPath)
	if err != nil {
		return fmt.Errorf("获取目标文件绝对路径失败: %w", err)
	}

	// 检查源文件是否存在
	srcInfo, err := os.Stat(absSrc)
	if err != nil {
		return fmt.Errorf("源文件检查失败: %w", err)
	}
	if srcInfo.IsDir() {
		return fmt.Errorf("源路径是目录，不是文件: %s", absSrc)
	}

	// 创建目标目录
	dstDir := filepath.Dir(absDst)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}

	// 如果目标已存在，先删除
	if _, err := os.Stat(absDst); err == nil {
		if err := os.Remove(absDst); err != nil {
			return fmt.Errorf("删除已存在目标文件失败: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("检查目标文件失败: %w", err)
	}

	// 先尝试 rename（同盘最快）
	if err := os.Rename(absSrc, absDst); err == nil {
		return nil
	}

	// rename 失败，走复制 + 删除
	if err := copyFile(absSrc, absDst, srcInfo.Mode()); err != nil {
		return fmt.Errorf("复制文件失败: %w", err)
	}

	if err := os.Remove(absSrc); err != nil {
		return fmt.Errorf("删除源文件失败: %w", err)
	}

	return nil
}

func copyFile(srcPath, dstPath string, fileMode os.FileMode) error {
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, fileMode)
	if err != nil {
		return err
	}

	_, err = io.Copy(dstFile, srcFile)
	closeErr := dstFile.Close()

	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}

	return nil
}
