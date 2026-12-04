package lexer

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/fpotier/lox/pkg/loxerror"
)

func tokenEqual(a, b Token) bool {
	return a.Type == b.Type &&
		a.Lexeme == b.Lexeme &&
		reflect.DeepEqual(a.Literal, b.Literal) &&
		a.Line == b.Line
}

func TestTokens(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		expectedTokens []Token
		expectedErrors []loxerror.LoxError
	}{
		{
			name:  "Empty input",
			input: "",
			expectedTokens: []Token{
				{Type: EOF, Lexeme: "", Literal: nil, Line: 1},
			},
		},
		{
			name:  "Comment",
			input: "// single-line comment",
			expectedTokens: []Token{
				{Type: EOF, Lexeme: "", Literal: nil, Line: 1},
			},
		},
		{
			name:  "Punctuation",
			input: "(){};,.-+*!!== ==<<=>>=/",
			expectedTokens: []Token{
				{Type: LeftParenthesis, Lexeme: "(", Literal: nil, Line: 1},
				{Type: RightParenthesis, Lexeme: ")", Literal: nil, Line: 1},
				{Type: LeftBrace, Lexeme: "{", Literal: nil, Line: 1},
				{Type: RightBrace, Lexeme: "}", Literal: nil, Line: 1},
				{Type: Semicolon, Lexeme: ";", Literal: nil, Line: 1},
				{Type: Comma, Lexeme: ",", Literal: nil, Line: 1},
				{Type: Dot, Lexeme: ".", Literal: nil, Line: 1},
				{Type: Dash, Lexeme: "-", Literal: nil, Line: 1},
				{Type: Plus, Lexeme: "+", Literal: nil, Line: 1},
				{Type: Star, Lexeme: "*", Literal: nil, Line: 1},
				{Type: Bang, Lexeme: "!", Literal: nil, Line: 1},
				{Type: BangEqual, Lexeme: "!=", Literal: nil, Line: 1},
				{Type: Equal, Lexeme: "=", Literal: nil, Line: 1},
				{Type: EqualEqual, Lexeme: "==", Literal: nil, Line: 1},
				{Type: Less, Lexeme: "<", Literal: nil, Line: 1},
				{Type: LessEqual, Lexeme: "<=", Literal: nil, Line: 1},
				{Type: Greater, Lexeme: ">", Literal: nil, Line: 1},
				{Type: GreaterEqual, Lexeme: ">=", Literal: nil, Line: 1},
				{Type: Slash, Lexeme: "/", Literal: nil, Line: 1},
				{Type: EOF, Lexeme: "", Literal: nil, Line: 1},
			},
		},
		{
			name:  "Keywords",
			input: "and class else false fun for if nil or print return super this true var while",
			expectedTokens: []Token{
				{Type: And, Lexeme: "and", Literal: nil, Line: 1},
				{Type: Class, Lexeme: "class", Literal: nil, Line: 1},
				{Type: Else, Lexeme: "else", Literal: nil, Line: 1},
				{Type: False, Lexeme: "false", Literal: nil, Line: 1},
				{Type: Fun, Lexeme: "fun", Literal: nil, Line: 1},
				{Type: For, Lexeme: "for", Literal: nil, Line: 1},
				{Type: If, Lexeme: "if", Literal: nil, Line: 1},
				{Type: Nil, Lexeme: "nil", Literal: nil, Line: 1},
				{Type: Or, Lexeme: "or", Literal: nil, Line: 1},
				{Type: Print, Lexeme: "print", Literal: nil, Line: 1},
				{Type: Return, Lexeme: "return", Literal: nil, Line: 1},
				{Type: Super, Lexeme: "super", Literal: nil, Line: 1},
				{Type: This, Lexeme: "this", Literal: nil, Line: 1},
				{Type: True, Lexeme: "true", Literal: nil, Line: 1},
				{Type: Var, Lexeme: "var", Literal: nil, Line: 1},
				{Type: While, Lexeme: "while", Literal: nil, Line: 1},
				{Type: EOF, Lexeme: "", Literal: nil, Line: 1},
			},
		},
		{
			name:  "Literal numbers",
			input: "1 3.14",
			expectedTokens: []Token{
				{Type: Number, Lexeme: "1", Literal: &NumberLiteral{float64(1)}, Line: 1},
				{Type: Number, Lexeme: "3.14", Literal: &NumberLiteral{float64(3.14)}, Line: 1},
				{Type: EOF, Lexeme: "", Literal: nil, Line: 1},
			},
		},
		{
			name:  "Literal strings",
			input: "\"string\"\n\"multi\nline\"",
			expectedTokens: []Token{
				{Type: String, Lexeme: `"string"`, Literal: &StringLiteral{"string"}, Line: 1},
				{Type: String, Lexeme: "\"multi\nline\"", Literal: &StringLiteral{"multi\nline"}, Line: 3},
				{Type: EOF, Lexeme: "", Literal: nil, Line: 3},
			},
		},
		{
			name:  "Identifier",
			input: "myVar _secondVar ThirdVar var_4",
			expectedTokens: []Token{
				{Type: Identifier, Lexeme: "myVar", Literal: nil, Line: 1},
				{Type: Identifier, Lexeme: "_secondVar", Literal: nil, Line: 1},
				{Type: Identifier, Lexeme: "ThirdVar", Literal: nil, Line: 1},
				{Type: Identifier, Lexeme: "var_4", Literal: nil, Line: 1},
				{Type: EOF, Lexeme: "", Literal: nil, Line: 1},
			},
		},
		{
			name:  "Unterminated string",
			input: "\"unterminated string",
			expectedTokens: []Token{
				{Type: EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{
				NewUnterminatedString(1),
			},
		},
		{
			name:  "Invalid number",
			input: strings.Repeat("9", 310),
			expectedTokens: []Token{
				{Type: EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{
				NewInvalidFloat(1, strings.Repeat("9", 310)),
			},
		},
		{
			name:  "Unexpected character",
			input: "@",
			expectedTokens: []Token{
				{Type: EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{
				NewUnexpectedCharacter(1, '@'),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			errReporter := loxerror.NewJSONErrorFormatter()
			lexer := NewLexer(errReporter, tc.input)
			tokens := lexer.Tokens()
			if !slices.EqualFunc(tokens, tc.expectedTokens, tokenEqual) {
				t.Errorf("Expected '%#v' but got '%#v'", tc.expectedTokens, tokens)
			}
			if !lexer.isAtEnd() {
				t.Error()
			}
			if !slices.EqualFunc(tc.expectedErrors, errReporter.Errors(),
				func(a, b loxerror.LoxError) bool { return reflect.DeepEqual(a, b) }) {
				t.Errorf("Expected '%#v' but got '%#v'", tc.expectedErrors, errReporter.Errors())
			}
		})
	}
}
