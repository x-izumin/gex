package gomod

import (
	"slices"
	"strings"
)

type parser struct {
	src        string
	pos        int
	flushedPos int
	literals   []string
	tools      []string
}

func ParseGoMod(src string) (*GoMod, error) {
	return newParser(src).parse()
}

func newParser(src string) *parser {
	return &parser{
		src: src,
	}
}

func (p *parser) parse() (*GoMod, error) {
	for p.pos < len(p.src) {
		lastPos := p.pos
		line := p.nextLine()
		lineBody := lineBodyOf(line)
		if strings.HasPrefix(lineBody, "tool ") {
			p.flushLiteral(lastPos)
			if strings.HasPrefix(lineBody, "tool (") {
				p.parseToolDirectives()
			} else {
				p.parseToolDirective(lineBody)
			}
			p.flushedPos = p.pos
		}
	}

	p.flushLiteral(p.pos)
	if len(p.literals) == 0 {
		p.literals = append(p.literals, "")
	}
	return &GoMod{
		origSrc:   p.src,
		origTools: slices.Clone(p.tools),

		// Consider the first occurrence as the insertion point
		prefix: p.literals[0],
		suffix: strings.Join(p.literals[1:], ""),
		tools:  p.tools,
	}, nil
}

func (p *parser) parseToolDirectives() {
	// assumes "tool (" was consumed
	for p.pos < len(p.src) {
		line := p.nextLine()
		lineBody := lineBodyOf(line)
		if strings.HasPrefix(lineBody, ")") {
			break
		}
		if lineBody != "" {
			p.tools = append(p.tools, lineBody)
		}
	}
}

func (p *parser) parseToolDirective(lineBody string) {
	// assumes "tool " was consumed
	pkg := strings.TrimSpace(strings.TrimPrefix(lineBody, "tool "))
	p.tools = append(p.tools, pkg)
}

func (p *parser) nextLine() string {
	relPos := strings.IndexByte(p.src[p.pos:], '\n')
	if relPos == -1 {
		line := p.src[p.pos:]
		p.pos = len(p.src)
		return line
	}
	line := p.src[p.pos : p.pos+relPos+1]
	p.pos += relPos + 1
	return line
}

func (p *parser) flushLiteral(pos int) {
	literal := p.src[p.flushedPos:pos]
	p.flushedPos = pos
	if literal != "" {
		p.literals = append(p.literals, literal)
	}
}

func lineBodyOf(line string) string {
	commentPos := strings.Index(line, "//")
	if commentPos != -1 {
		line = line[:commentPos]
	}
	return strings.TrimSpace(line)
}
