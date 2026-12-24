package tools

import (
	"fmt"
	"strconv"
	"strings"
)

type Line struct {
	Indent  int
	Content string
	LineNum int
}

type Parser struct {
	lines []Line
	pos   int
}

type YAMLParser struct {
}

func preprocess(input string) ([]Line, error) {
	rawLines := strings.Split(input, "\n")
	var lines []Line

	for i, raw := range rawLines {

		// Strip inline comments (naive: doesn't ignore '#' inside quotes)
		if idx := strings.Index(raw, "#"); idx != -1 {
			raw = raw[:idx]
		}

		// Trim trailing whitespace
		trimmedRight := strings.TrimRight(raw, " \t\r")
		if len(trimmedRight) == 0 {
			continue
		}

		// Disallow tabs for indentation per YAML spec
		if strings.HasPrefix(trimmedRight, "\t") {
			return nil, fmt.Errorf("line %d: tabs are not allowed for indentation", i+1)
		}

		content := strings.TrimLeft(trimmedRight, " ")
		indent := len(trimmedRight) - len(content)

		lines = append(lines, Line{
			Indent:  indent,
			Content: content,
			LineNum: i + 1,
		})
	}

	return lines, nil
}

func (YP *YAMLParser) ParseYaml(input string) (any, error) {
	lines, err := preprocess(input)

	if err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, nil
	}

	p := &Parser{lines: lines, pos: 0}

	return p.parseBlock(lines[0].Indent)
}

func (p *Parser) parseBlock(expectedIndent int) (any, error) {
	if p.pos >= len(p.lines) {
		return nil, nil
	}

	if strings.HasPrefix(p.lines[p.pos].Content, "- ") || p.lines[p.pos].Content == "-" {
		return p.parseList(expectedIndent)
	}

	// process map
	return p.parseMap(expectedIndent)
}

func (p *Parser) parseMap(indent int) (map[string]any, error) {
	result := make(map[string]any)

	for p.pos < len(p.lines) {
		line := p.lines[p.pos]

		// Dedent means this map block has ended
		if line.Indent < indent {
			break
		}

		if line.Indent > indent {
			return nil, fmt.Errorf("line %d: unexpected indentation", line.LineNum)
		}

		// A list item at the same indent ends the map
		if strings.HasPrefix(line.Content, "- ") || line.Content == "-" {
			break
		}

		colonIdx := strings.Index(line.Content, ":")

		if colonIdx == -1 {
			return nil, fmt.Errorf("line %d: expected ':' in mapping", line.LineNum)
		}

		key := strings.TrimSpace(line.Content[:colonIdx])
		valStr := strings.TrimSpace(line.Content[colonIdx+1:])

		p.pos++ // move parser to next line

		if valStr == "" {
			if p.pos < len(p.lines) && p.lines[p.pos].Indent > indent {
				nested, err := p.parseBlock(p.lines[p.pos].Indent)

				if err != nil {
					return nil, err
				}

				result[key] = nested
			} else {
				result[key] = nil
			}
		} else {
			result[key] = p.parseScaler(valStr)
		}

	}

	return result, nil
}

// parseList parses sequence items starting with '-' at the given indentation level.
func (p *Parser) parseList(indent int) ([]any, error) {
	var result []any

	for p.pos < len(p.lines) {
		line := p.lines[p.pos]

		if line.Indent < indent {
			break
		}
		if line.Indent > indent {
			return nil, fmt.Errorf("line %d: unexpected indentation in list", line.LineNum)
		}
		if !strings.HasPrefix(line.Content, "- ") && line.Content != "-" {
			break
		}

		valStr := strings.TrimSpace(strings.TrimPrefix(line.Content, "-"))
		p.pos++

		if valStr == "" {
			// Nested block under a bare '-'
			if p.pos < len(p.lines) && p.lines[p.pos].Indent > indent {
				nested, err := p.parseBlock(p.lines[p.pos].Indent)
				if err != nil {
					return nil, err
				}
				result = append(result, nested)
			} else {
				result = append(result, nil)
			}
		} else {
			result = append(result, p.parseScaler(valStr))
		}
	}

	return result, nil
}

func (p *Parser) parseScaler(val string) any {

	if (strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"")) ||
		(strings.HasPrefix(val, "'") && strings.HasSuffix(val, "'")) {
		if len(val) >= 2 {
			return val[1 : len(val)-1]
		}
	}

	if val == "true" {
		return true
	}
	if val == "false" {
		return false
	}
	if val == "null" || val == "~" {
		return nil
	}
	if i, err := strconv.Atoi(val); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(val, 64); err == nil {
		return f
	}

	return val
}
