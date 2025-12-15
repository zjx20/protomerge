package main

import (
	"bufio"
	"regexp"
	"strings"
)

// ProtoFile represents a parsed proto file with its metadata
type ProtoFile struct {
	Path       string              // File path
	RelPath    string              // Relative path from input directory (used for import matching)
	Syntax     string              // "proto2" or "proto3"
	Package    string              // Package name
	GoPackage  string              // go_package option
	Options    []string            // Other option statements
	Imports    []ImportInfo        // Import information list
	Messages   []string            // Message definitions (including comments)
	Enums      []string            // Enum definitions (including comments)
	Services   map[string][]string // service -> rpc list
	RawContent string              // Raw file content
}

// ImportInfo represents an import statement
type ImportInfo struct {
	Statement  string // Complete import statement
	ImportPath string // Imported path
	IsPublic   bool   // Whether it's a public import
}

// GroupKey is used for grouping proto files
type GroupKey struct {
	Package string
	Syntax  string
}

// String returns a string representation of GroupKey
func (g GroupKey) String() string {
	pkg := g.Package
	if pkg == "" {
		pkg = "default"
	}
	return strings.ReplaceAll(pkg, ".", "_") + "_" + g.Syntax
}

// ParseSyntax extracts the syntax version from proto content
func ParseSyntax(content string) string {
	re := regexp.MustCompile(`(?m)^\s*syntax\s*=\s*"(proto[23])"\s*;`)
	matches := re.FindStringSubmatch(content)
	if len(matches) > 1 {
		return matches[1]
	}
	return "proto2" // Default to proto2 when no syntax declaration
}

// ParsePackage extracts the package name from proto content
func ParsePackage(content string) string {
	re := regexp.MustCompile(`(?m)^\s*package\s+([a-zA-Z0-9_.]+)\s*;`)
	matches := re.FindStringSubmatch(content)
	if len(matches) > 1 {
		return matches[1]
	}
	return "" // No package declaration
}

// ParseGoPackage extracts the go_package option from proto content
func ParseGoPackage(content string) string {
	re := regexp.MustCompile(`(?m)^\s*option\s+go_package\s*=\s*"([^"]+)"\s*;`)
	matches := re.FindStringSubmatch(content)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// ParseImports extracts all import statements from proto content
func ParseImports(content string) []ImportInfo {
	re := regexp.MustCompile(`(?m)^\s*(import\s+(public\s+)?"([^"]+)"\s*;?)`)
	matches := re.FindAllStringSubmatch(content, -1)
	var imports []ImportInfo
	for _, m := range matches {
		stmt := strings.TrimSpace(m[1])
		if !strings.HasSuffix(stmt, ";") {
			stmt += ";"
		}
		imports = append(imports, ImportInfo{
			Statement:  stmt,
			ImportPath: m[3],
			IsPublic:   m[2] != "",
		})
	}
	return imports
}

// ParseMessagesWithComments extracts message definitions with their preceding comments
func ParseMessagesWithComments(content string) []string {
	lines := strings.Split(content, "\n")
	messageStartRe := regexp.MustCompile(`^\s*message\s+(\w+)\s*\{`)

	var results []string
	var pendingComments []string

	i := 0
	for i < len(lines) {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		// Collect comment lines
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") {
			pendingComments = append(pendingComments, line)
			// Handle multi-line comments
			if strings.HasPrefix(trimmed, "/*") && !strings.Contains(trimmed, "*/") {
				for i++; i < len(lines); i++ {
					pendingComments = append(pendingComments, lines[i])
					if strings.Contains(lines[i], "*/") {
						break
					}
				}
			}
			i++
			continue
		}

		// Detect message start
		if messageStartRe.MatchString(line) {
			var builder strings.Builder

			// Add preceding comments
			for _, comment := range pendingComments {
				builder.WriteString(comment)
				builder.WriteByte('\n')
			}

			// Add message content
			braceDepth := 0
			for ; i < len(lines); i++ {
				builder.WriteString(lines[i])
				builder.WriteByte('\n')

				for _, c := range lines[i] {
					switch c {
					case '{':
						braceDepth++
					case '}':
						braceDepth--
					}
				}

				if braceDepth == 0 {
					i++
					break
				}
			}

			results = append(results, strings.TrimRight(builder.String(), "\n"))
			pendingComments = nil
			continue
		}

		// Non-comment non-message line, clear pending comments
		if trimmed != "" {
			pendingComments = nil
		}
		i++
	}

	return results
}

// ParseEnumsWithComments extracts enum definitions with their preceding comments
func ParseEnumsWithComments(content string) []string {
	lines := strings.Split(content, "\n")
	enumStartRe := regexp.MustCompile(`^\s*enum\s+(\w+)\s*\{?`)

	var results []string
	var pendingComments []string

	i := 0
	for i < len(lines) {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		// Collect comment lines
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") {
			pendingComments = append(pendingComments, line)
			// Handle multi-line comments
			if strings.HasPrefix(trimmed, "/*") && !strings.Contains(trimmed, "*/") {
				for i++; i < len(lines); i++ {
					pendingComments = append(pendingComments, lines[i])
					if strings.Contains(lines[i], "*/") {
						break
					}
				}
			}
			i++
			continue
		}

		// Detect top-level enum start (not inside a message)
		if enumStartRe.MatchString(line) {
			var builder strings.Builder

			// Add preceding comments
			for _, comment := range pendingComments {
				builder.WriteString(comment)
				builder.WriteByte('\n')
			}

			// Add enum content
			braceDepth := 0
			for ; i < len(lines); i++ {
				builder.WriteString(lines[i])
				builder.WriteByte('\n')

				for _, c := range lines[i] {
					switch c {
					case '{':
						braceDepth++
					case '}':
						braceDepth--
					}
				}

				if braceDepth == 0 {
					i++
					break
				}
			}

			results = append(results, strings.TrimRight(builder.String(), "\n"))
			pendingComments = nil
			continue
		}

		// Non-comment non-enum line, clear pending comments
		if trimmed != "" {
			pendingComments = nil
		}
		i++
	}

	return results
}

// ParseServicesWithComments extracts service definitions with their RPCs and comments
func ParseServicesWithComments(content string) map[string][]string {
	scanner := bufio.NewScanner(strings.NewReader(content))

	serviceStartRe := regexp.MustCompile(`^\s*service\s+(\w+)`)
	rpcStartRe := regexp.MustCompile(`^\s*rpc\s+\w+\s*\(.*\)\s*returns\s*\(.*\)\s*(\{)?`)

	result := make(map[string][]string)
	var currentService string
	var inService bool
	var serviceDepth int
	var capturing bool
	var rpcDepth int
	var builder strings.Builder
	var pendingComments strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Detect service start
		if matches := serviceStartRe.FindStringSubmatch(line); matches != nil {
			currentService = matches[1]
			if _, exists := result[currentService]; !exists {
				result[currentService] = []string{}
			}
			inService = true
			serviceDepth = 0
			for _, c := range line {
				if c == '{' {
					serviceDepth++
				}
			}
			pendingComments.Reset()
			continue
		}

		if !inService {
			continue
		}

		// Collect comments within service
		if !capturing && (strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*")) {
			pendingComments.WriteString(line)
			pendingComments.WriteByte('\n')
			continue
		}

		// Detect rpc start
		if !capturing && rpcStartRe.MatchString(line) {
			capturing = true
			rpcDepth = 0
			builder.Reset()
			// Add preceding comments
			builder.WriteString(pendingComments.String())
			pendingComments.Reset()
		}

		if capturing {
			builder.WriteString(line)
			builder.WriteByte('\n')

			for _, c := range line {
				switch c {
				case '{':
					rpcDepth++
				case '}':
					rpcDepth--
				}
			}

			// RPC ends
			if rpcDepth <= 0 {
				capturing = false
				result[currentService] = append(result[currentService], strings.TrimRight(builder.String(), "\n"))
			}
		}

		// Track service brace depth
		for _, c := range line {
			switch c {
			case '{':
				serviceDepth++
			case '}':
				serviceDepth--
			}
		}

		if serviceDepth <= 0 {
			inService = false
			currentService = ""
		}
	}

	return result
}

// ParseProtoFile parses a proto file and extracts all relevant information
func ParseProtoFile(path, relPath, content string) *ProtoFile {
	return &ProtoFile{
		Path:       path,
		RelPath:    relPath,
		Syntax:     ParseSyntax(content),
		Package:    ParsePackage(content),
		GoPackage:  ParseGoPackage(content),
		Imports:    ParseImports(content),
		Messages:   ParseMessagesWithComments(content),
		Enums:      ParseEnumsWithComments(content),
		Services:   ParseServicesWithComments(content),
		RawContent: content,
	}
}
