package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func minifyProto(input string) string {
	var out strings.Builder
	out.Grow(len(input)) // avoid reallocations

	inString := false
	inSingleLineComment := false
	inMultiLineComment := false
	escapeNext := false

	for i := 0; i < len(input); i++ {
		c := input[i]
		next := byte(0)
		if i+1 < len(input) {
			next = input[i+1]
		}

		// Handle escaping inside strings
		if inString {
			out.WriteByte(c)
			if escapeNext {
				escapeNext = false
				continue
			}
			if c == '\\' {
				escapeNext = true
			} else if c == '"' {
				inString = false
			}
			continue
		}

		// Handle single-line comment
		if inSingleLineComment {
			if c == '\n' {
				inSingleLineComment = false
				out.WriteByte(' ')
			}
			continue
		}

		// Handle multi-line comment
		if inMultiLineComment {
			if c == '*' && next == '/' {
				inMultiLineComment = false
				i++ // skip '/'
				out.WriteByte(' ')
			}
			continue
		}

		// Detect comment starts
		if c == '/' && next == '/' {
			inSingleLineComment = true
			i++ // skip second '/'
			continue
		}
		if c == '/' && next == '*' {
			inMultiLineComment = true
			i++ // skip '*'
			continue
		}

		// Detect string start
		if c == '"' {
			inString = true
			out.WriteByte(c)
			continue
		}

		// Normal char
		out.WriteByte(c)
	}

	// Now whitespace normalization
	str := out.String()
	str = strings.ReplaceAll(str, "\n", " ")
	str = strings.ReplaceAll(str, "\t", " ")
	reSpaces := regexp.MustCompile(`\s+`)
	str = reSpaces.ReplaceAllString(str, " ")

	// Remove spaces around tokens
	for _, token := range []string{"(", ")", "{", "}", "=", ";", ","} {
		str = strings.ReplaceAll(str, " "+token, token)
		str = strings.ReplaceAll(str, token+" ", token)
	}

	return strings.TrimSpace(str)
}

func main() {
	input := flag.String("input", "", "Input directory path containing .proto files")
	output := flag.String("output", "output", "Output directory for merged proto files")
	minify := flag.Bool("minify", false, "Minify the generated proto files")
	unify := flag.Bool("unify", false, "Unify the service definitions into a single service")
	service := flag.String("service", "", "Service name to use when unifying services")
	filterPackage := flag.String("filter-package", "", "Only process files with this package name (optional)")
	filterSyntax := flag.String("filter-syntax", "", "Only process files with this syntax version, e.g. proto3 (optional)")

	flag.Parse()

	// Validate input path
	if *input == "" {
		fmt.Println("Error: Input path is required.")
		flag.Usage()
		os.Exit(1)
	}

	inputInfo, err := os.Stat(*input)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("Error: Input path '%s' does not exist.\n", *input)
			os.Exit(1)
		} else {
			fmt.Printf("Error checking input directory: %v\n", err)
			os.Exit(1)
		}
	}

	if !inputInfo.IsDir() {
		fmt.Printf("Error: Input path '%s' is not a directory.\n", *input)
		os.Exit(1)
	}

	inputPath, err := filepath.Abs(*input)
	if err != nil {
		fmt.Printf("Error: Invalid input path '%s'.\n", *input)
		os.Exit(1)
	}

	outputPath, err := filepath.Abs(*output)
	if err != nil {
		fmt.Printf("Error: Invalid output path '%s'.\n", *output)
		os.Exit(1)
	}

	// 确保输出目录存在
	if err := os.MkdirAll(outputPath, os.ModePerm); err != nil {
		fmt.Printf("Error creating output directory '%s': %v\n", outputPath, err)
		os.Exit(1)
	}

	// 扫描所有 .proto 文件
	var protoFiles []*ProtoFile
	processedPaths := make(map[string]bool) // 防止重复处理

	err = filepath.WalkDir(inputPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("error accessing path '%s': %v", path, err)
		}

		// 只处理 .proto 文件
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".proto") {
			// 计算相对路径
			relPath, err := filepath.Rel(inputPath, path)
			if err != nil {
				relPath = d.Name()
			}

			// 防止重复处理
			if processedPaths[relPath] {
				return nil
			}
			processedPaths[relPath] = true

			// 读取文件内容
			content, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("error reading file '%s': %v", path, err)
			}

			// 解析文件
			protoFile := ParseProtoFile(path, relPath, string(content))

			// 应用过滤器
			if *filterPackage != "" && protoFile.Package != *filterPackage {
				return nil
			}
			if *filterSyntax != "" && protoFile.Syntax != *filterSyntax {
				return nil
			}

			protoFiles = append(protoFiles, protoFile)
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Error walking through input directory: %v\n", err)
		os.Exit(1)
	}

	if len(protoFiles) == 0 {
		fmt.Println("No .proto files found in the input directory.")
		os.Exit(0)
	}

	fmt.Printf("Found %d .proto files\n", len(protoFiles))

	// 按 package + syntax 分组
	groups := GroupProtoFiles(protoFiles)

	fmt.Printf("Grouped into %d package+syntax combinations\n", len(groups))

	// 创建合并配置
	config := &MergeConfig{
		InputPath:   inputPath,
		OutputDir:   outputPath,
		Minify:      *minify,
		Unify:       *unify,
		ServiceName: *service,
	}

	// 合并并写入各个分组
	if err := MergeAllGroups(groups, config); err != nil {
		fmt.Printf("Error merging proto files: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\nProto merge completed successfully!")
}
