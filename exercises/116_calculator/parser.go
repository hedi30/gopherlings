package calc

import "fmt"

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
	// TODO
	panic("TODO")
}

// term = unary { ("*" | "/" | "%") unary }  left-associative
func (p *parser) term() (Node, error) {
	// TODO
	panic("TODO")
}

// unary = ("-" | "+") unary | power
func (p *parser) unary() (Node, error) {
	// TODO
	panic("TODO")
}

// power = primary [ "^" unary ]            right-associative: 2^3^2 = 2^(3^2)
func (p *parser) power() (Node, error) {
	// TODO
	panic("TODO")
}

// primary = Number | Ident | "(" expr ")"
//
// A missing ")" is reported at the token found instead, with the message
// `expected ")"`.
func (p *parser) primary() (Node, error) {
	// TODO: consume a token and switch on its kind.
	panic("TODO")
}
