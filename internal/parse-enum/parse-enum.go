package parseenum

import (
	"strings"
)

func Parse(proto string) ([]string, error) {
	var enums []string

	lines := strings.Split(proto, "\n")
	braceDepth := 0
	inEnum := false
	enumStartIndex := 0

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Check if this line starts a top-level enum:
		// We want to start *after* the '{' is counted, so check if line starts with "enum "
		// and braceDepth is zero BEFORE counting this line's braces (means top-level)
		if !inEnum && braceDepth == 0 && strings.HasPrefix(trimmed, "enum ") {
			inEnum = true
			enumStartIndex = i
		}

		// Count braces in this line
		for _, ch := range line {
			if ch == '{' {
				braceDepth++
			} else if ch == '}' {
				braceDepth--
			}
		}

		// If we are inside an enum and braceDepth returns to zero, enum ends here
		if inEnum && braceDepth == 0 {
			enumBlock := strings.Join(lines[enumStartIndex:i+1], "\n")
			enums = append(enums, enumBlock)
			inEnum = false
		}
	}

	return enums, nil
}
