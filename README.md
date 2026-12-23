## 使用说明

1. 初始化并获取依赖：

```bash
go mod init pdftool
go get github.com/pdfcpu/pdfcpu
```

2. 构建：

```bash
go build -o pdftool ./...
```

3. 常用命令：

- 每页拆分： `./pdftool split -in a.pdf -outdir parts`（输出序号位数按文件总数自动计算，如 100 个文件使用 `001`、`002`）
- 每 5 页拆一份： `./pdftool split -in a.pdf -outdir parts -span 5`
- 合并 PDF： `./pdftool merge -dir ./pdfs -out merged.pdf`（合并结果不保留书签）
- 按分割点拆分（例如 `-pages "3,6"` -> [1-2],[3-5],[6-end]）： `./pdftool split -in a.pdf -outdir parts -pages "3,6"`
- 提取单页或连续页（例如 `-export "1,3,5-7"`，每个页码/范围输出一个 PDF）： `./pdftool split -in a.pdf -outdir parts -export "1,3,5-7"`
- Windows PowerShell 中输入文件名含括号时，必须给整个路径加双引号： `pdftool split -in "渝水-2027年出水在线监测仪表比对服务项目(1).pdf"`
- 合并目录： `./pdftool merge -dir ./pdfs -out merged.pdf`
- 合并指定文件： `./pdftool merge -out merged.pdf a.pdf b.pdf c.pdf`
- 旋转（支持 split/merge 的 `-rotate` 参数，值为 0/90/180/270）