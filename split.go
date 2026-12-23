package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func sequenceWidth(total int) int {
	width := 1
	for n := total; n >= 10; n /= 10 {
		width++
	}
	return width
}

// 按 span 拆分（每 span 页一个文件）
func splitBySpan(inFile, outDir string, span, angle int) error {
	conf := model.NewDefaultConfiguration()
	tmpDir, err := os.MkdirTemp("", "pdftool_split_*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	// 拆分到临时目录
	if err = api.SplitFile(inFile, tmpDir, span, conf); err != nil {
		return err
	}

	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		return err
	}
	files := make([]os.DirEntry, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".pdf") {
			files = append(files, e)
		}
	}
	width := sequenceWidth(len(files))

	for i, e := range files {
		srcPath := filepath.Join(tmpDir, e.Name())
		dstPath := filepath.Join(outDir, fmt.Sprintf("part_%0*d.pdf", width, i+1))

		if angle != 0 {
			tmpRotated, _ := createTempFilePath("", "rotate_", ".pdf")
			if err = rotateFile(srcPath, tmpRotated, angle); err != nil {
				return err
			}
			srcPath = tmpRotated
		}

		if err = MoveFile(srcPath, dstPath); err != nil {
			return err
		}
	}
	return nil
}

// 按分割点拆分：pages 为类似 "3,6" 的分割点，生成多个区间文件：part_001.pdf ...
func splitByPages(inFile, outDir, pages string, angle int) error {
	// 解析分割点
	parts := parseIntsFromCSV(pages)
	if len(parts) == 0 {
		return fmt.Errorf("pages 参数为空")
	}
	sort.Ints(parts)

	// 获取原始页数（使用 api.PageCountFile）
	conf := model.NewDefaultConfiguration()
	total, err := api.PageCountFile(inFile)
	if err != nil {
		return fmt.Errorf("无法获取页数: %w", err)
	}

	// 生成区间 [1, p1-1], [p1, p2-1], ..., [last, total]
	ranges := make([]string, 0)
	prev := 1
	for _, p := range parts {
		if p < 1 || p > total {
			return fmt.Errorf("分割点 %d 超出页数范围 1-%d", p, total)
		}
		if p-1 >= prev {
			ranges = append(ranges, fmt.Sprintf("%d-%d", prev, p-1))
		}
		prev = p
	}
	if prev <= total {
		ranges = append(ranges, fmt.Sprintf("%d-%d", prev, total))
	}

	// 导出每个区间，序号位数按总文件数计算。
	width := sequenceWidth(len(ranges))
	for i, r := range ranges {
		outFile := filepath.Join(outDir, fmt.Sprintf("part_%0*d.pdf", width, i+1))
		if err := extractPageRange(inFile, outFile, r, conf); err != nil {
			return fmt.Errorf("导出区间 %s 失败: %w", r, err)
		}
		if angle != 0 {
			if err := rotateFile(outFile, "", angle); err != nil {
				return err
			}
		}
	}
	return nil
}

// 导出指定页或连续页，每个范围生成一个文件。
// exportCSV 示例: "1,3,5-7" -> page_1.pdf、page_3.pdf、pages_5-7.pdf。
func extractPageRange(inFile, outFile, selection string, conf *model.Configuration) error {
	tmpDir, err := os.MkdirTemp("", "pdftool_extract_*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	if err := api.ExtractPagesFile(inFile, tmpDir, []string{selection}, conf); err != nil {
		return err
	}
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		return err
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".pdf") {
			files = append(files, filepath.Join(tmpDir, entry.Name()))
		}
	}
	if len(files) == 0 {
		return fmt.Errorf("未生成 PDF 文件")
	}
	if len(files) == 1 {
		return MoveFile(files[0], outFile)
	}

	// ExtractPagesFile 为每一页生成一个 PDF，这里再合并成用户指定的连续页文件。
	sort.Slice(files, func(i, j int) bool {
		return extractedPageNumber(files[i]) < extractedPageNumber(files[j])
	})
	if err := api.MergeCreateFile(files, outFile, false, conf); err != nil {
		return err
	}
	return nil
}

func extractedPageNumber(path string) int {
	name := strings.TrimSuffix(filepath.Base(path), ".pdf")
	idx := strings.LastIndex(name, "_page_")
	if idx < 0 {
		return 0
	}
	n, err := strconv.Atoi(name[idx+len("_page_"):])
	if err != nil {
		return 0
	}
	return n
}

func exportPages(inFile, outDir, exportCSV string, angle int) error {
	ranges, err := parsePageRanges(exportCSV)
	if err != nil {
		return err
	}
	if len(ranges) == 0 {
		return fmt.Errorf("export 参数为空")
	}

	conf := model.NewDefaultConfiguration()
	for _, pageRange := range ranges {
		name := fmt.Sprintf("pages_%d-%d.pdf", pageRange.start, pageRange.end)
		if pageRange.start == pageRange.end {
			name = fmt.Sprintf("page_%d.pdf", pageRange.start)
		}
		outFile := filepath.Join(outDir, name)
		selection := fmt.Sprintf("%d-%d", pageRange.start, pageRange.end)
		if err := extractPageRange(inFile, outFile, selection, conf); err != nil {
			return fmt.Errorf("导出页范围 %s 失败: %w", selection, err)
		}
		if angle != 0 {
			if err := rotateFile(outFile, "", angle); err != nil {
				return err
			}
		}
	}
	return nil
}

type pageRange struct {
	start int
	end   int
}

func parsePageRanges(s string) ([]pageRange, error) {
	var ranges []pageRange
	for _, item := range strings.Split(strings.TrimSpace(s), ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		bounds := strings.Split(item, "-")
		if len(bounds) > 2 {
			return nil, fmt.Errorf("无效页码范围 %q", item)
		}
		start, err := strconv.Atoi(strings.TrimSpace(bounds[0]))
		if err != nil || start < 1 {
			return nil, fmt.Errorf("无效页码 %q", item)
		}
		end := start
		if len(bounds) == 2 {
			end, err = strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err != nil || end < start {
				return nil, fmt.Errorf("无效页码范围 %q", item)
			}
		}
		ranges = append(ranges, pageRange{start: start, end: end})
	}
	return ranges, nil
}

// 解析 CSV 中的整数
func parseIntsFromCSV(s string) []int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var out []int
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.Contains(p, "-") {
			// 支持像 3-6 的范围（这里将其拆成单个点，供上层逻辑使用）
			bounds := strings.SplitN(p, "-", 2)
			a, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
			b, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err1 == nil && err2 == nil {
				for i := a; i <= b; i++ {
					out = append(out, i)
				}
			}
		} else {
			if n, err := strconv.Atoi(p); err == nil {
				out = append(out, n)
			}
		}
	}
	return out
}
