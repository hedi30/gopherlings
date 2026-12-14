package calc

import (
	"fmt"
	"strconv"
)

// Parse parses src into an AST. The whole input must be one expression:
// leftover tokens are an error ("1 2" fails at the 2).
func Parse(src string) (Node, error) {
	toks, err := Tokenize(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	n, err := p.expr()
	if err != nil {
		return nil, err
	}
	if tok := p.peek(); tok.Kind != EOF {
		return nil, p.unexpected(tok)
	}
	return n, nil
}

// parser holds the token stream and the index of the next token.
type parser struct {
	toks []Token
	i    int
}

// peek returns the next token without consuming it.
func (p *parser) peek() Token { return p.toks[p.i] }

// next consumes and returns the next token. It never moves past EOF.
func (p *parser) next() Token {
	tok := p.toks[p.i]
	if tok.Kind != EOF {
		p.i++
	}
	return tok
}

// unexpected builds the error for a token that does not fit the grammar:
// `unexpected end of input` for EOF, otherwise `unexpected "<text>"`.
func (p *parser) unexpected(tok Token) error {
	if tok.Kind == EOF {
		return &Error{Pos: tok.Pos, Msg: "unexpected end of input"}
	}
	return &Error{Pos: tok.Pos, Msg: fmt.Sprintf("unexpected %q", tok.Text)}
}

// expr = term { ("+" | "-") term }        left-associative
func (p *parser) expr() (Node, error) {
	x, err := p.term()
	if err != nil {
		return nil, err
	}
	for k := p.peek().Kind; k == Plus || k == Minus; k = p.peek().Kind {
		op := p.next()
		y, err := p.term()
		if err != nil {
			return nil, err
		}
		x = &Binary{Op: op.Kind, X: x, Y: y, At: op.Pos}
	}
	return x, nil
}

// term = unary { ("*" | "/" | "%") unary }  left-associative
func (p *parser) term() (Node, error) {
	x, err := p.unary()
	if err != nil {
		return nil, err
	}
	for k := p.peek().Kind; k == Star || k == Slash || k == Percent; k = p.peek().Kind {
		op := p.next()
		y, err := p.unary()
		if err != nil {
			return nil, err
		}
		x = &Binary{Op: op.Kind, X: x, Y: y, At: op.Pos}
	}
	return x, nil
}

// unary = ("-" | "+") unary | power
func (p *parser) unary() (Node, error) {
	if k := p.peek().Kind; k == Minus || k == Plus {
		op := p.next()
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &Unary{Op: op.Kind, X: x, At: op.Pos}, nil
	}
	return p.power()
}

// power = primary [ "^" unary ]            right-associative: 2^3^2 = 2^(3^2)
func (p *parser) power() (Node, error) {
	x, err := p.primary()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind != Caret {
		return x, nil
	}
	op := p.next()
	y, err := p.unary()
	if err != nil {
		return nil, err
	}
	return &Binary{Op: Caret, X: x, Y: y, At: op.Pos}, nil
}

// primary = Number | Ident | "(" expr ")"
//
// A missing ")" is reported at the token found instead, with the message
// `expected ")"`.
func (p *parser) primary() (Node, error) {
	tok := p.next()
	switch tok.Kind {
	case Number:
		v, err := strconv.ParseFloat(tok.Text, 64)
		if err != nil {
			return nil, &Error{Pos: tok.Pos, Msg: err.Error()}
		}
		return &Num{Value: v, At: tok.Pos}, nil
	case Ident:
		return &Var{Name: tok.Text, At: tok.Pos}, nil
	case LParen:
		x, err := p.expr()
		if err != nil {
			return nil, err
		}
		if closing := p.next(); closing.Kind != RParen {
			return nil, &Error{Pos: closing.Pos, Msg: `expected ")"`}
		}
		return x, nil
	}
	return nil, p.unexpected(tok)
}
