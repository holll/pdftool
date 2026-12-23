package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

var (
	// 版本信息，通过 build.bat 注入
	Version   = "dev"
	Commit    = ""
	BuildTime = ""
)

func printHelp() {
	fmt.Print(`PDFTool - PDF Split/Merge Utility

用法:
  pdftool <command> [参数]

命令:
  split      拆分 PDF 文件
  merge      合并 PDF 文件
  version    显示程序版本

示例:
  pdftool split -in input.pdf -outdir out -span 1 -rotate 90
  pdftool split -in input.pdf -outdir out -export "2-4"
  pdftool merge -dir pdfs -out merged.pdf -rotate 180

查看帮助:
  pdftool split -h
  pdftool merge -h
`)
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	cmd := os.Args[1]

	// -------------------------
	// 版本号显示
	// -------------------------
	if cmd == "version" || cmd == "-version" || cmd == "--version" {
		fmt.Printf("PDFTool %s (commit %s, built %s)\n", Version, Commit, BuildTime)
		return
	}

	switch cmd {

	// -------------------------
	// 拆分
	// -------------------------
	case "split":
		fs := flag.NewFlagSet("split", flag.ExitOnError)

		inFile := fs.String("in", "", "输入 PDF 文件路径")
		outDir := fs.String("outdir", "", "输出目录（默认输入文件所在目录）")
		span := fs.Int("span", 0, "每多少页拆分一次（默认为1）")
		pages := fs.String("pages", "", "按分割点拆分（如: 3,6，生成 [1-2]、[3-5]、[6-end]）")
		export := fs.String("export", "", "提取指定页或连续页（如: 3 或 3-5；多个范围用逗号分隔）")
		rotate := fs.Int("rotate", 0, "旋转角度（0/90/180/270）")

		fs.Parse(os.Args[2:])

		if *inFile == "" {
			fmt.Println("错误：必须指定 -in 输入文件")
			return
		}
		if _, err := os.Stat(*inFile); err != nil {
			fmt.Println("错误：输入文件不可用：", err)
			if os.IsNotExist(err) {
				fmt.Println("提示：Windows PowerShell 中路径含括号时，请将整个路径放在双引号中")
			}
			return
		}

		if *outDir == "" {
			*outDir = filepath.Dir(*inFile)
			fmt.Println("未指定输出目录，使用输入文件所在目录：", *outDir)
		}
		mustMkdirAll(*outDir)

		// 默认按每页拆分。
		if *span == 0 && *pages == "" && *export == "" {
			*span = 1
		}

		// 三种模式互斥。
		modeCount := 0
		if *span != 0 {
			modeCount++
		}
		if *pages != "" {
			modeCount++
		}
		if *export != "" {
			modeCount++
		}
		if modeCount > 1 {
			fmt.Println("错误：-span、-pages、-export 只能指定一个")
			return
		}

		var err error
		switch {
		case *export != "":
			err = exportPages(*inFile, *outDir, *export, *rotate)
		case *pages != "":
			err = splitByPages(*inFile, *outDir, *pages, *rotate)
		default:
			err = splitBySpan(*inFile, *outDir, *span, *rotate)
		}

		if err != nil {
			fmt.Println("拆分失败：", err)
		} else {
			fmt.Println("拆分成功")
		}
		return

	// -------------------------
	// 合并
	// -------------------------
	case "merge":
		fs := flag.NewFlagSet("merge", flag.ExitOnError)

		dir := fs.String("dir", "", "合并目录内所有 PDF 文件")
		outFile := fs.String("out", "merged.pdf", "输出 PDF 文件")
		rotate := fs.Int("rotate", 0, "旋转角度（0/90/180/270）")

		fs.Parse(os.Args[2:])

		var inputFiles []string
		var err error

		if *dir != "" {
			inputFiles, err = listPDFs(*dir)
			if err != nil {
				fmt.Println("读取目录失败：", err)
				return
			}
			if len(inputFiles) == 0 {
				fmt.Println("目录中没有 PDF 文件")
				return
			}
		} else {
			// 从命令行获取 PDF 文件列表
			args := fs.Args()
			if len(args) == 0 {
				fmt.Println("错误：必须指定 -dir 或 PDF 文件列表")
				return
			}
			inputFiles = args
		}

		err = mergeFiles(*outFile, inputFiles, *rotate)
		if err != nil {
			fmt.Println("合并失败：", err)
		} else {
			fmt.Println("合并成功")
		}
		return

	default:
		printHelp()
		return
	}
}
