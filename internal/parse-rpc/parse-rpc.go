package parserpc

import (
	"bufio"
	"regexp"
	"strings"
)

func Parse(content string) (map[string][]string, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))

	// Matches service declaration
	serviceStartRe := regexp.MustCompile(`^\s*service\s+(\w+)`)
	// Matches start of an RPC line
	rpcStartRe := regexp.MustCompile(`^\s*rpc\s+\w+\s*\(.*\)\s*returns\s*\(.*\)\s*(\{)?`)

	result := make(map[string][]string)
	var currentService string
	var capturing bool
	var braceDepth int
	var builder strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		// Detect service name
		if matches := serviceStartRe.FindStringSubmatch(line); matches != nil {
			currentService = matches[1]
			if _, exists := result[currentService]; !exists {
				result[currentService] = []string{}
			}
			continue
		}

		if !capturing {
			if rpcStartRe.MatchString(line) {
				capturing = true
				braceDepth = 0
				builder.Reset()
			} else {
				continue
			}
		}

		builder.WriteString(line)
		builder.WriteByte('\n')

		// Count braces if we are capturing
		for _, c := range line {
			switch c {
			case '{':
				braceDepth++
			case '}':
				braceDepth--
			}
		}

		// Stop capturing when braces balanced or no braces were present
		if braceDepth <= 0 {
			capturing = false
			result[currentService] = append(result[currentService], builder.String())
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
