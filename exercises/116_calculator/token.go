// Time to build a real little language: an expression calculator.
//
//	calc.Calc("2 * (x + 1) ^ 2", map[string]float64{"x": 2})  // 18, nil
//	calc.Calc("1 + * 2", nil)  // error: 4: unexpected "*"
//
// Every interpreter and compiler you have ever used is built from the same
// three stages, and so is this one:
//
//	source --Tokenize--> []Token --Parse--> AST (Node) --Eval--> float64
//	"1+2*3"   [1 + 2 * 3 EOF]      (1 + (2 * 3))           7
//
// 1. token.go:  the lexer turns characters into tokens and records where each
//    one starts (Pos, a byte offset), so errors can point at the problem.
// 2. parser.go: a recursive-descent parser - one method per grammar rule,
//    each calling the next-tighter rule. Precedence falls out of the call
//    structure, no tables needed. (Go's own go/parser works this way!)
// 3. eval.go:   walk the tree with a type switch.
//
// All errors are *Error values carrying a position (errors.go). The AST
// node types live in ast.go and are already complete; so are Kind, Token
// and Error. Read README.md for the grammar, then fill in the TODOs.

package calc

import "fmt"

// Kind is the kind of a token.
type Kind int

const (
	EOF Kind = iota
	Number
	Ident
	Plus    // +
	Minus   // -
	Star    // *
	Slash   // /
	Percent // %
	Caret   // ^
	LParen  // (
	RParen  // )
)

var kindNames = [...]string{"EOF", "Number", "Ident", "+", "-", "*", "/", "%", "^", "(", ")"}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return fmt.Sprintf("Kind(%d)", int(k))
	}
	return kindNames[k]
}

// Token is one lexical token.
type Token struct {
	Kind Kind
	Text string // the exact source text; "" for EOF
	Pos  int    // byte offset of the first character in the source
}

// singles maps one-character operators to their kinds.
var singles = map[byte]Kind{
	'+': Plus, '-': Minus, '*': Star, '/': Slash, '%': Percent,
	'^': Caret, '(': LParen, ')': RParen,
}

func isDigit(c byte) bool  { return '0' <= c && c <= '9' }
func isLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '_' }

// Tokenize splits src into tokens. The result always ends with an EOF token
// whose Pos is len(src).
//
//   - Spaces, tabs and newlines separate tokens and are otherwise ignored.
//   - A Number is one or more digits, optionally followed by '.' and one or
//     more digits: 7, 3.14. "3." is an error at the position of the '.'.
//   - An Ident starts with a letter or '_' and continues with letters,
//     digits and '_'.
//   - Any other character is an error at its position:
//     `unexpected character '$'`.
func Tokenize(src string) ([]Token, error) {
	// TODO: walk src byte by byte with an index i; remember where each token
	// starts. The helpers isDigit, isLetter and the singles map are ready.
	panic("TODO")
}
