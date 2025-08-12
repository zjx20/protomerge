package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"gitlab.com/judica-app/dirhash"
	parseenum "gitlab.com/judica-app/protomerge/internal/parse-enum"
	parsemessage "gitlab.com/judica-app/protomerge/internal/parse-message"
	parserpc "gitlab.com/judica-app/protomerge/internal/parse-rpc"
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
	input := flag.String("input", "", "Input Path")
	output := flag.String("output", "output.proto", "Output file name")
	packageName := flag.String("package", "main", "Package name for the generated proto file")
	goPackage := flag.String("go_package", "", "Go package name for the generated proto file")
	minify := flag.Bool("minify", false, "Minify the generated proto file")
	unify := flag.Bool("unify", false, "Unify the service definitions into a single service, regardless of the input fragments. Service name will be the first service found in the input fragments, this is not always consistent so it is recommended to provide a consistent service name via the --service flag")
	service := flag.String("service", "", "Service name to use when unifying services. If not provided, the first service found in the input fragments will be used.")
	legacyFragment := flag.Bool("legacy-fragment", false, "Enable legacy mode to load .fragment.proto files instead of .partial.proto.")

	flag.Parse()

	// Validate input path
	if *input == "" {
		fmt.Println("Error: Input path is required.")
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

	// Validate output file name
	if *output == "" {
		fmt.Println("Error: Output file name cannot be empty.")
		os.Exit(1)
	}

	if !strings.HasSuffix(*output, ".proto") {
		fmt.Println("Error: Output file name must end with '.proto'.")
		os.Exit(1)
	}

	outputPath, err := filepath.Abs(*output)
	if err != nil {
		fmt.Printf("Error: Invalid output path.")
		os.Exit(1)
	}

	if *legacyFragment {
		yellow := "\033[33m"
		reset := "\033[0m"
		fmt.Printf("%sNOTICE:%s .fragment.proto is legacy and no longer maintained.\n", yellow, reset)
		fmt.Printf("%sFor new files, use .partial.proto to ensure compatibility with future improvements.%s\n", yellow, reset)
	}

	dir := filepath.Dir(outputPath)

	dirInfo, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			// Directory does not exist, create it
			err = os.MkdirAll(dir, os.ModePerm)
			if err != nil {
				fmt.Printf("Error creating output directory '%s': %v\n", dir, err)
				os.Exit(1)
			}
		} else {
			// Some other error checking the directory
			fmt.Printf("Error checking output directory '%s': %v\n", dir, err)
			os.Exit(1)
		}
	} else {
		// Directory path exists, but check if it's really a directory
		if !dirInfo.IsDir() {
			fmt.Printf("Error: output directory path '%s' exists but is not a directory\n", dir)
			os.Exit(1)
		}
	}

	rpcMap := make(map[string][]string)

	importSlice := []string{}

	messageSlice := []string{}

	enumSlice := []string{}

	err = filepath.WalkDir(inputPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("error accessing path '%s': %v", path, err)
		}

		globSuffix := ""

		if *legacyFragment {
			globSuffix = ".fragment.proto"
		} else {
			globSuffix = ".partial.proto"
		}

		if !d.IsDir() && strings.HasSuffix(d.Name(), globSuffix) {
			content, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("error reading file '%s': %v", path, err)
			}

			contentStr := string(content)

			rpcs, err := parserpc.Parse(contentStr)
			if err != nil {
				return fmt.Errorf("error parsing RPCs in file '%s': %v", path, err)
			}
			for service, rpcList := range rpcs {
				if _, exists := rpcMap[service]; !exists {
					rpcMap[service] = []string{}
				}
				rpcMap[service] = append(rpcMap[service], rpcList...)
			}

			importre := regexp.MustCompile(`(?m)^\s*import\s+(?:public\s+)?\"([^\"]+)\"\s*;?`)

			importMatches := importre.FindAllString(contentStr, -1)
			importSlice = append(importSlice, importMatches...)

			for i, imp := range importSlice {
				importSlice[i] = strings.TrimSpace(imp)
				if !strings.HasSuffix(importSlice[i], ";") {
					importSlice[i] += ";"
				}
			}

			messages, err := parsemessage.Parse(contentStr)
			if err != nil {
				return fmt.Errorf("error parsing messages in file '%s': %v", path, err)
			}

			messageSlice = append(messageSlice, messages...)

			enums, err := parseenum.Parse(contentStr)
			if err != nil {
				return fmt.Errorf("error parsing enums in file '%s': %v", path, err)
			}
			enumSlice = append(enumSlice, enums...)

		}

		return nil

	})

	if err != nil {
		fmt.Printf("Error walking through input directory.")
		os.Exit(1)
	}

	// Remove duplicates and sort imports
	slices.Sort(importSlice)
	importSlice = slices.Compact(importSlice)

	var builder strings.Builder
	var finalBuilder strings.Builder
	timestamp := time.Now().Format(time.RFC1123)
	hash, err := dirhash.Sum(inputPath)
	if err != nil {
		fmt.Printf("Error generating directory hash: %v\n", err)
		os.Exit(1)
	}

	// Write header comments
	finalBuilder.WriteString("// -----------------------------------------------------------------------------\n")
	finalBuilder.WriteString("// WARNING: This file is auto-generated by ProtoMerge.\n")
	finalBuilder.WriteString("// Do NOT edit this file manually.\n")
	finalBuilder.WriteString("//\n")
	finalBuilder.WriteString("// Any manual changes will be overwritten the next time ProtoMerge runs.\n")
	finalBuilder.WriteString("// To modify the contents, please update the source definitions used by ProtoMerge.\n")
	finalBuilder.WriteString("//\n")
	finalBuilder.WriteString(fmt.Sprintf("// Generated on: %s\n", timestamp))
	finalBuilder.WriteString(fmt.Sprintf("// Hash: %s\n", hash))
	finalBuilder.WriteString("//\n")
	finalBuilder.WriteString("// ProtoMerge (c) 2025 Judica. All rights reserved.\n")
	finalBuilder.WriteString("// This copyright applies to the ProtoMerge tool only, not the generated code or protobuf definitions.\n")
	finalBuilder.WriteString("// -----------------------------------------------------------------------------\n\n")

	// Write syntax and package declaration
	builder.WriteString("syntax = \"proto3\";\n\n")

	builder.WriteString(fmt.Sprintf("package %s;\n\n", *packageName))

	if *goPackage != "" {
		builder.WriteString(fmt.Sprintf("option go_package = \"%s\";\n\n", *goPackage))
	}

	for _, imp := range importSlice {
		builder.WriteString(imp + "\n")
	}
	builder.WriteString("\n")

	switch *unify {
	case true:
		if len(rpcMap) > 0 {
			var serviceName string
			for service := range rpcMap {
				serviceName = service
				break
			}
			if *service != "" {
				serviceName = *service
			}
			builder.WriteString(fmt.Sprintf("service %s {\n", serviceName))
			for _, rpcs := range rpcMap {
				slices.Sort(rpcs)
				for _, rpc := range rpcs {
					lines := strings.Split(rpc, "\n")
					for _, line := range lines {
						if strings.TrimSpace(line) == "" {
							builder.WriteByte('\n')
						} else {
							builder.WriteString("  " + line + "\n")
						}
					}
				}
			}
			builder.WriteString("}\n\n")
		}
	case false:
		for service, rpcs := range rpcMap {
			builder.WriteString(fmt.Sprintf("service %s {\n", service))
			slices.Sort(rpcs)
			for _, rpc := range rpcs {
				lines := strings.Split(rpc, "\n")
				for _, line := range lines {
					if strings.TrimSpace(line) == "" {
						builder.WriteByte('\n')
					} else {
						builder.WriteString("  " + line + "\n")
					}
				}
			}
			builder.WriteString("}\n\n")
		}
	}
	slices.Sort(messageSlice)
	for _, message := range messageSlice {
		builder.WriteString(message + "\n\n")
	}
	slices.Sort(enumSlice)
	for _, enum := range enumSlice {
		builder.WriteString(enum + "\n\n")
	}

	outputFile, err := os.Create(outputPath)
	if err != nil {
		fmt.Printf("Error creating output file '%s': %v\n", *output, err)
		os.Exit(1)
	}
	defer outputFile.Close()

	finalOutput := builder.String()
	if *minify {
		finalOutput = minifyProto(finalOutput)
	}

	finalBuilder.WriteString(finalOutput)

	_, err = outputFile.WriteString(finalBuilder.String())
	if err != nil {
		fmt.Printf("Error writing to output file '%s': %v\n", *output, err)
		os.Exit(1)
	}

	fmt.Printf("Proto file generated successfully at '%s'\n", outputPath)
}
