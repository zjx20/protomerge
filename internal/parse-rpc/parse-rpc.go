package parserpc

import (
	"bufio"
	"regexp"
	"strings"
)

func Parse(protoContent string) ([]string, error) {
	scanner := bufio.NewScanner(strings.NewReader(protoContent))
	rpcStartRe := regexp.MustCompile(`^\s*rpc\s+(\w+)\s*\([^)]*\)\s+returns\s*\([^)]*\)\s*(\{)?`)

	var rpcs []string
	var capturing bool
	var braceDepth int
	var builder strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		if !capturing {
			// Look for rpc start line
			if matches := rpcStartRe.FindStringSubmatch(line); matches != nil {
				capturing = true
				builder.Reset()
				builder.WriteString(line)
				builder.WriteByte('\n')

				// If line ends with '{', braceDepth = 1, else 0
				if matches[2] == "{" {
					braceDepth = 1
				} else {
					braceDepth = 0
					// No block, end capture here
					rpcs = append(rpcs, builder.String())
					capturing = false
				}
			}
		} else {
			// We are inside a rpc block, track braces
			builder.WriteString(line)
			builder.WriteByte('\n')

			for _, c := range line {
				if c == '{' {
					braceDepth++
				} else if c == '}' {
					braceDepth--
				}
			}

			if braceDepth == 0 {
				// End of rpc block
				rpcs = append(rpcs, builder.String())
				capturing = false
			}
		}
	}

	return rpcs, nil
}
