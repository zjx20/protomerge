package parserpc

import (
	"bufio"
	"regexp"
	"strings"
)

func Parse(content string) ([]string, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))

	// Matches start of an RPC line: rpc <name> ( ... ) returns ( ... ) [optional {]
	rpcStartRe := regexp.MustCompile(`^\s*rpc\s+\w+\s*\(.*\)\s*returns\s*\(.*\)\s*(\{)?`)

	var rpcs []string
	var capturing bool
	var braceDepth int
	var builder strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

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
			if c == '{' {
				braceDepth++
			} else if c == '}' {
				braceDepth--
			}
		}

		// If rpc declaration has no brace (single line), or braces balanced, stop capturing
		if braceDepth <= 0 {
			capturing = false
			rpcs = append(rpcs, builder.String())
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return rpcs, nil
}
