package main

import (
	"fmt"
	"strings"
)

// parse reads the part of YAML that workflows are usually written in: maps,
// lists, [a, b], quoted and plain text, and blocks with | or >. Anything else
// is an error with its line, and never a guess. A map is a map[string]any, a
// list is a []any, all other values are strings.
func parse(text string) (value any, err error) {
	p := &parser{lines: strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")}
	defer func() {
		if e, ok := recover().(unread); ok {
			err = fmt.Errorf("line %d: %s", p.at+1, string(e))
		}
	}()
	p.skip()
	if p.at < len(p.lines) && strings.TrimSpace(p.lines[p.at]) == "---" {
		p.at++
	}
	value = p.block(0)
	if p.skip(); p.at < len(p.lines) {
		p.stop()
	}
	return value, nil
}

type unread string

type parser struct {
	lines []string
	at    int
}

func (p *parser) stop() { panic(unread(strings.TrimSpace(p.lines[min(p.at, len(p.lines)-1)]))) }

// skip goes to the next line with something in it.
func (p *parser) skip() {
	for p.at < len(p.lines) && uncomment(p.lines[p.at]) == "" {
		p.at++
	}
	if p.at < len(p.lines) && strings.HasPrefix(strings.TrimLeft(p.lines[p.at], " "), "\t") {
		p.stop()
	}
}

func indent(line string) int { return len(line) - len(strings.TrimLeft(line, " ")) }

// block reads the map, list or text that begins at the next line, if it stands
// at least min to the right.
func (p *parser) block(min int) any {
	p.skip()
	if p.at >= len(p.lines) || indent(p.lines[p.at]) < min {
		return ""
	}
	depth, line := indent(p.lines[p.at]), uncomment(p.lines[p.at])
	if line == "-" || strings.HasPrefix(line, "- ") {
		return p.list(depth)
	}
	if _, _, ok := split(line); ok {
		return p.dict(depth)
	}
	p.at++
	return p.scalar(line, depth)
}

func (p *parser) list(depth int) any {
	var all []any
	for p.skip(); p.at < len(p.lines) && indent(p.lines[p.at]) == depth; p.skip() {
		line := uncomment(p.lines[p.at])
		if line != "-" && !strings.HasPrefix(line, "- ") {
			break
		}
		rest := strings.TrimSpace(line[1:])
		if _, _, ok := split(rest); ok && !strings.HasPrefix(rest, "[") && !strings.HasPrefix(rest, "{") {
			// "- a: b" is a map whose first line begins after the dash.
			p.lines[p.at] = strings.Replace(p.lines[p.at], "-", " ", 1)
			all = append(all, p.dict(indent(p.lines[p.at])))
			continue
		}
		p.at++
		if rest == "" {
			all = append(all, p.block(depth+1))
		} else {
			all = append(all, p.scalar(rest, depth))
		}
	}
	return all
}

func (p *parser) dict(depth int) any {
	all := map[string]any{}
	for p.skip(); p.at < len(p.lines) && indent(p.lines[p.at]) == depth; p.skip() {
		key, rest, ok := split(uncomment(p.lines[p.at]))
		if _, twice := all[key]; !ok || twice || key == "<<" {
			p.stop()
		}
		p.at++
		if rest != "" {
			all[key] = p.scalar(rest, depth)
			continue
		}
		p.skip()
		if p.at < len(p.lines) && indent(p.lines[p.at]) == depth && strings.HasPrefix(uncomment(p.lines[p.at]), "- ") {
			all[key] = p.list(depth) // a list may stand under its key without more space
		} else {
			all[key] = p.block(depth + 1)
		}
	}
	if p.at < len(p.lines) && indent(p.lines[p.at]) > depth {
		p.stop()
	}
	return all
}

// scalar reads the value that begins with rest. depth is the one of its key.
func (p *parser) scalar(rest string, depth int) any {
	switch rest[0] {
	case '|', '>':
		return p.text(rest, depth)
	case '[', '{':
		return p.flow(rest)
	case '&', '*', '!', '%', '@', '`':
		p.at--
		p.stop()
	case '"', '\'':
		return p.unquote(rest)
	}
	for p.at < len(p.lines) && uncomment(p.lines[p.at]) != "" && indent(p.lines[p.at]) > depth {
		if _, _, ok := split(uncomment(p.lines[p.at])); ok {
			p.stop()
		}
		rest += " " + uncomment(p.lines[p.at])
		p.at++
	}
	return rest
}

func (p *parser) unquote(text string) string {
	quote := text[:1]
	if len(text) < 2 || !strings.HasSuffix(text, quote) || strings.Contains(text[1:len(text)-1], `\`) && quote == `"` {
		p.at--
		p.stop()
	}
	return strings.ReplaceAll(text[1:len(text)-1], "''", "'")
}

// flow reads [a, b] and {a: 1, b: 2}, without another one inside.
func (p *parser) flow(text string) any {
	end := map[byte]string{'[': "]", '{': "}"}[text[0]]
	inside, ok := strings.CutSuffix(text[1:], end)
	if !ok || strings.ContainsAny(inside, "[]{}") {
		p.at--
		p.stop()
	}
	list, dict := []any{}, map[string]any{}
	for item := range strings.SplitSeq(inside, ",") {
		if item = strings.TrimSpace(item); item == "" {
			continue
		}
		key := ""
		if text[0] == '{' {
			if key, item, ok = split(item); !ok {
				p.at--
				p.stop()
			}
		}
		if item != "" && (item[0] == '"' || item[0] == '\'') {
			item = p.unquote(item)
		}
		list = append(list, item)
		dict[key] = item
	}
	if text[0] == '{' {
		return dict
	}
	return list
}

// text reads a block after | or >.
func (p *parser) text(sign string, depth int) string {
	var all []string
	left := -1
	for ; p.at < len(p.lines); p.at++ {
		line := p.lines[p.at]
		if strings.TrimSpace(line) == "" {
			all = append(all, "")
			continue
		}
		if left < 0 {
			left = indent(line)
		}
		if indent(line) <= depth || indent(line) < left {
			break
		}
		all = append(all, line[left:])
	}
	glue := "\n"
	if sign[0] == '>' {
		glue = " "
	}
	return strings.TrimRight(strings.Join(all, glue), "\n ") + "\n"
}

// split cuts "key: value".
func split(line string) (key, rest string, ok bool) {
	if line != "" && (line[0] == '"' || line[0] == '\'') {
		end := strings.IndexByte(line[1:], line[0])
		if end < 0 || !strings.HasPrefix(line[end+2:], ":") {
			return "", "", false
		}
		return line[1 : end+1], strings.TrimSpace(line[end+3:]), true
	}
	if key, found := strings.CutSuffix(line, ":"); found && !strings.Contains(key, ": ") {
		return key, "", true
	}
	key, rest, ok = strings.Cut(line, ": ")
	return key, strings.TrimSpace(rest), ok
}

// uncomment returns a line without its comment and the space around it.
func uncomment(line string) string {
	quote := byte(0)
	for i := range len(line) {
		switch c := line[i]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case (c == '"' || c == '\'') && (i == 0 || strings.IndexByte(" [,", line[i-1]) >= 0):
			quote = c
		case c == '#' && (i == 0 || line[i-1] == ' '):
			return strings.TrimSpace(line[:i])
		}
	}
	return strings.TrimSpace(line)
}
