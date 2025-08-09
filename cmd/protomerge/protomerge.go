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

	parseenum "gitlab.com/judica-app/protomerge/internal/parse-enum"
	parsemessage "gitlab.com/judica-app/protomerge/internal/parse-message"
	parserpc "gitlab.com/judica-app/protomerge/internal/parse-rpc"
)

func MinifyProto(input string) string {
	// Remove single-line comments
	reSingleLine := regexp.MustCompile(`//.*`)
	noComments := reSingleLine.ReplaceAllString(input, "")

	// Remove multi-line comments (optional)
	reMultiLine := regexp.MustCompile(`/\*.*?\*/`)
	noComments = reMultiLine.ReplaceAllString(noComments, "")

	// Replace newlines and tabs with space
	noNewlines := strings.ReplaceAll(noComments, "\n", " ")
	noNewlines = strings.ReplaceAll(noNewlines, "\t", " ")

	// Collapse multiple spaces into one
	reSpaces := regexp.MustCompile(`\s+`)
	minified := reSpaces.ReplaceAllString(noNewlines, " ")

	// Remove spaces before and after these tokens: (){}=;
	for _, token := range []string{"(", ")", "{", "}", "=", ";", ","} {
		minified = strings.ReplaceAll(minified, " "+token, token)
		minified = strings.ReplaceAll(minified, token+" ", token)
	}

	// Trim leading/trailing space
	minified = strings.TrimSpace(minified)

	return minified
}

func main() {
	input := flag.String("input", "", "Input Path")
	output := flag.String("output", "output.proto", "Output file name")
	packageName := flag.String("package", "main", "Package name for the generated proto file")
	goPackage := flag.String("go_package", "", "Go package name for the generated proto file")
	serviceName := flag.String("service", "MyService", "Name of the service to generate")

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

	rpcSlice := []string{}

	importSlice := []string{}

	messageSlice := []string{}

	enumSlice := []string{}

	err = filepath.WalkDir(inputPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("error accessing path '%s': %v", path, err)
		}

		if !d.IsDir() && strings.HasSuffix(d.Name(), ".fragment.proto") {
			content, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("error reading file '%s': %v", path, err)
			}

			contentStr := string(content)

			rpcs, err := parserpc.Parse(contentStr)
			if err != nil {
				return fmt.Errorf("error parsing RPCs in file '%s': %v", path, err)
			}
			rpcSlice = append(rpcSlice, rpcs...)

			importre := regexp.MustCompile(`(?m)^\s*import\s+(?:public\s+)?\"([^\"]+)\"\s*;?`)

			importMatches := importre.FindAllString(contentStr, -1)
			importSlice = append(importSlice, importMatches...)

			for i, imp := range importSlice {
				importSlice[i] = strings.TrimSpace(imp)
				if !strings.HasSuffix(importSlice[i], ";") {
					importSlice[i] += ";"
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

	finalBuilder.WriteString("// -----------------------------------------------------------------------------\n")
	finalBuilder.WriteString("// WARNING: This file is auto-generated by ProtoMerge.\n")
	finalBuilder.WriteString("// Do NOT edit this file manually.\n")
	finalBuilder.WriteString("//\n")
	finalBuilder.WriteString("// Any manual changes will be overwritten the next time ProtoMerge runs.\n")
	finalBuilder.WriteString("// To modify the contents, please update the source definitions used by ProtoMerge.\n")
	finalBuilder.WriteString("//\n")
	finalBuilder.WriteString(fmt.Sprintf("// Generated on: %s\n", timestamp))
	finalBuilder.WriteString("//\n")
	finalBuilder.WriteString("// ProtoMerge (c) 2025 Judica. All rights reserved.\n")
	finalBuilder.WriteString("// This copyright applies to the ProtoMerge tool only, not the generated code or protobuf definitions.\n")
	finalBuilder.WriteString("// -----------------------------------------------------------------------------\n\n")

	builder.WriteString("syntax = \"proto3\";\n\n")

	builder.WriteString(fmt.Sprintf("package %s;\n\n", *packageName))

	if *goPackage != "" {
		builder.WriteString(fmt.Sprintf("option go_package = \"%s\";\n\n", *goPackage))
	}

	for _, imp := range importSlice {
		builder.WriteString(imp + "\n")
	}
	builder.WriteString("\n")

	builder.WriteString(fmt.Sprintf("service %s {\n", *serviceName))
	for _, rpc := range rpcSlice {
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

	for _, message := range messageSlice {
		builder.WriteString(message + "\n\n")
	}
	for _, enum := range enumSlice {
		builder.WriteString(enum + "\n\n")
	}

	outputFile, err := os.Create(outputPath)
	if err != nil {
		fmt.Printf("Error creating output file '%s': %v\n", *output, err)
		os.Exit(1)
	}
	defer outputFile.Close()

	finalBuilder.WriteString(MinifyProto(builder.String()))

	_, err = outputFile.WriteString(finalBuilder.String())
	if err != nil {
		fmt.Printf("Error writing to output file '%s': %v\n", *output, err)
		os.Exit(1)
	}

	fmt.Printf("Proto file generated successfully at '%s'\n", outputPath)
}
