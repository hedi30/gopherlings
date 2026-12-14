package calc

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		src  string
		want string // tokens as Kind:Text@Pos
	}{
		{"", "EOF:@0"},
		{"42", "Number:42@0 EOF:@2"},
		{"3.14", "Number:3.14@0 EOF:@4"},
		{" x_1 ", "Ident:x_1@1 EOF:@5"},
		{"_tmp", "Ident:_tmp@0 EOF:@4"},
		{"1+2", "Number:1@0 +:+@1 Number:2@2 EOF:@3"},
		{"(a - 10)*b2", "(:(@0 Ident:a@1 -:-@3 Number:10@5 ):)@7 *:*@8 Ident:b2@9 EOF:@11"},
		{"2^-x % 3 / 4", "Number:2@0 ^:^@1 -:-@2 Ident:x@3 %:%@5 Number:3@7 /:/@9 Number:4@11 EOF:@12"},
		{"1\t\n+\r\n2", "Number:1@0 +:+@3 Number:2@6 EOF:@7"},
		{"2x", "Number:2@0 Ident:x@1 EOF:@2"},
	}
	for _, tt := range tests {
		toks, err := Tokenize(tt.src)
		if err != nil {
			t.Errorf("Tokenize(%q) error: %v", tt.src, err)
			continue
		}
		var parts []string
		for _, tok := range toks {
			parts = append(parts, fmt.Sprintf("%v:%s@%d", tok.Kind, tok.Text, tok.Pos))
		}
		if got := strings.Join(parts, " "); got != tt.want {
			t.Errorf("Tokenize(%q)\n got: %s\nwant: %s", tt.src, got, tt.want)
		}
	}
}

// checkErr asserts that err is a *Error at pos whose message contains msg.
func checkErr(t *testing.T, what string, err error, pos int, msg string) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: got no error, want one at %d containing %q", what, pos, msg)
		return
	}
	var e *Error
	if !errors.As(err, &e) {
		t.Errorf("%s: error %v (%T) is not a *calc.Error", what, err, err)
		return
	}
	if e.Pos != pos || !strings.Contains(e.Msg, msg) {
		t.Errorf("%s: error = %q, want position %d and a message containing %q", what, e.Error(), pos, msg)
	}
}

func TestTokenizeErrors(t *testing.T) {
	tests := []struct {
		src string
		pos int
		msg string
	}{
		{"1 + $", 4, "unexpected character '$'"},
		{"a&b", 1, "unexpected character '&'"},
		{"3.", 1, "expected digit after '.'"},
		{"1 + 3.x", 5, "expected digit after '.'"},
	}
	for _, tt := range tests {
		_, err := Tokenize(tt.src)
		checkErr(t, fmt.Sprintf("Tokenize(%q)", tt.src), err, tt.pos, tt.msg)
	}
}

func TestParseShape(t *testing.T) {
	tests := []struct{ src, want string }{
		{"1", "1"},
		{"x", "x"},
		{"1 + 2", "(1 + 2)"},
		{"1 + 2 * 3", "(1 + (2 * 3))"},
		{"(1 + 2) * 3", "((1 + 2) * 3)"},
		{"1 - 2 - 3", "((1 - 2) - 3)"},               // left-assoc
		{"8 / 4 / 2", "((8 / 4) / 2)"},               // left-assoc
		{"2 ^ 3 ^ 2", "(2 ^ (3 ^ 2))"},               // right-assoc
		{"-2 ^ 2", "(-(2 ^ 2))"},                     // ^ binds tighter than unary minus
		{"2 ^ -1", "(2 ^ (-1))"},                     // ...but its exponent may be signed
		{"--x", "(-(-x))"},                           // unary is recursive
		{"+3", "(+3)"},                               // unary plus
		{"a * -b + c % 2", "((a * (-b)) + (c % 2))"}, // the full mix
		{"((((7))))", "7"},                           // parens leave no trace
		{"1.5 * (x - 0.25)", "(1.5 * (x - 0.25))"},
	}
	for _, tt := range tests {
		n, err := Parse(tt.src)
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.src, err)
			continue
		}
		if got := n.String(); got != tt.want {
			t.Errorf("Parse(%q) = %s, want %s", tt.src, got, tt.want)
		}
	}
}

func TestParsePositions(t *testing.T) {
	n, err := Parse("a + b*-c")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	plus, ok := n.(*Binary)
	if !ok || plus.Op != Plus || plus.At != 2 {
		t.Fatalf("root = %#v, want *Binary{Op: Plus, At: 2}", n)
	}
	star, ok := plus.Y.(*Binary)
	if !ok || star.At != 5 {
		t.Fatalf("right side = %#v, want *Binary at 5", plus.Y)
	}
	neg, ok := star.Y.(*Unary)
	if !ok || neg.Op != Minus || neg.At != 6 {
		t.Fatalf("innermost = %#v, want *Unary{Op: Minus, At: 6}", star.Y)
	}
	if v, ok := neg.X.(*Var); !ok || v.Name != "c" || v.At != 7 {
		t.Fatalf("operand = %#v, want *Var{Name: \"c\", At: 7}", neg.X)
	}
	n, err = Parse(" 2.5")
	if num, ok := n.(*Num); err != nil || !ok || num.Value != 2.5 || num.At != 1 {
		t.Fatalf(`Parse(" 2.5") = %#v, %v; want *Num{Value: 2.5, At: 1}`, n, err)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		src string
		pos int
		msg string
	}{
		{"", 0, "unexpected end of input"},
		{"1 +", 3, "unexpected end of input"},
		{"1 + * 2", 4, `unexpected "*"`},
		{")", 0, `unexpected ")"`},
		{"(1 + 2", 6, `expected ")"`},
		{"(1 + 2 3)", 7, `expected ")"`},
		{"1 2", 2, `unexpected "2"`},
		{"(1) (2)", 4, `unexpected "("`},
		{"2 ^", 3, "unexpected end of input"},
		{"a @ b", 2, "unexpected character '@'"}, // lexer errors come through Parse too
	}
	for _, tt := range tests {
		n, err := Parse(tt.src)
		if err == nil {
			t.Errorf("Parse(%q) = %v, want an error", tt.src, n)
			continue
		}
		checkErr(t, fmt.Sprintf("Parse(%q)", tt.src), err, tt.pos, tt.msg)
	}
}

func TestCalc(t *testing.T) {
	env := map[string]float64{"x": 3, "y": -2, "pi": math.Pi}
	tests := []struct {
		src  string
		want float64
	}{
		{"1 + 2 * 3", 7},
		{"(1 + 2) * 3", 9},
		{"10 - 4 - 3", 3},
		{"2 ^ 3 ^ 2", 512},
		{"-2 ^ 2", -4},
		{"2 ^ -1", 0.5},
		{"7 % 3", 1},
		{"-7 % 3", -1},
		{"x * x + y", 7},
		{"--x", 3},
		{"+y", -2},
		{"1 / 4", 0.25},
		{"2 * pi", 2 * math.Pi},
	}
	for _, tt := range tests {
		got, err := Calc(tt.src, env)
		if err != nil {
			t.Errorf("Calc(%q) error: %v", tt.src, err)
			continue
		}
		if got != tt.want {
			t.Errorf("Calc(%q) = %v, want %v", tt.src, got, tt.want)
		}
	}
}

func TestEvalErrors(t *testing.T) {
	env := map[string]float64{"zero": 0}
	tests := []struct {
		src string
		pos int
		msg string
	}{
		{"1 + nope", 4, `unknown variable "nope"`},
		{"10 / (5 - 5)", 3, "division by zero"},
		{"1 + 4 % zero", 6, "division by zero"},
		{"zero / zero", 5, "division by zero"},
	}
	for _, tt := range tests {
		got, err := Calc(tt.src, env)
		if err == nil {
			t.Errorf("Calc(%q) = %v, want an error", tt.src, got)
			continue
		}
		checkErr(t, fmt.Sprintf("Calc(%q)", tt.src), err, tt.pos, tt.msg)
	}
	if _, err := Calc("x", nil); err == nil {
		t.Errorf("Calc(\"x\", nil env) = no error, want unknown variable")
	}
}
