package parsemessage

import (
	"bufio"
	"regexp"
	"strings"
)

func Parse(content string) ([]string, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))

	messageStartRe := regexp.MustCompile(`^\s*message\s+(\w+)\s*\{`)
	var results []string

	var capturing bool
	var braceDepth int
	var builder strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		if !capturing {
			// Look for top-level message start
			if messageStartRe.MatchString(line) {
				capturing = true
				braceDepth = 0
				builder.Reset()
			}
		}

		if capturing {
			builder.WriteString(line)
			builder.WriteByte('\n')

			// Count braces to track block scope
			for _, c := range line {
				switch c {
				case '{':
					braceDepth++
				case '}':
					braceDepth--
				}
			}

			// If braceDepth back to zero, block ended
			if braceDepth == 0 {
				capturing = false
				results = append(results, builder.String())
			}
		}
	}

	return results, nil
}
