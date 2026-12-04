package lexer_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/fpotier/lox/pkg/lexer"
	"github.com/fpotier/lox/pkg/loxerror"
)

func tokenEqual(a, b lexer.Token) bool {
	return a.Type == b.Type &&
		a.Lexeme == b.Lexeme &&
		reflect.DeepEqual(a.Literal, b.Literal) &&
		a.Line == b.Line
}

func TestTokens(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		input          string
		expectedTokens []lexer.Token
		expectedErrors []loxerror.LoxError
	}{
		{
			name:  "Empty input",
			input: "",
			expectedTokens: []lexer.Token{
				{Type: lexer.EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{},
		},
		{
			name:  "Comment",
			input: "// single-line comment",
			expectedTokens: []lexer.Token{
				{Type: lexer.EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{},
		},
		{
			name:  "Punctuation",
			input: "(){};,.-+*!!== ==<<=>>=/",
			expectedTokens: []lexer.Token{
				{Type: lexer.LeftParenthesis, Lexeme: "(", Literal: nil, Line: 1},
				{Type: lexer.RightParenthesis, Lexeme: ")", Literal: nil, Line: 1},
				{Type: lexer.LeftBrace, Lexeme: "{", Literal: nil, Line: 1},
				{Type: lexer.RightBrace, Lexeme: "}", Literal: nil, Line: 1},
				{Type: lexer.Semicolon, Lexeme: ";", Literal: nil, Line: 1},
				{Type: lexer.Comma, Lexeme: ",", Literal: nil, Line: 1},
				{Type: lexer.Dot, Lexeme: ".", Literal: nil, Line: 1},
				{Type: lexer.Dash, Lexeme: "-", Literal: nil, Line: 1},
				{Type: lexer.Plus, Lexeme: "+", Literal: nil, Line: 1},
				{Type: lexer.Star, Lexeme: "*", Literal: nil, Line: 1},
				{Type: lexer.Bang, Lexeme: "!", Literal: nil, Line: 1},
				{Type: lexer.BangEqual, Lexeme: "!=", Literal: nil, Line: 1},
				{Type: lexer.Equal, Lexeme: "=", Literal: nil, Line: 1},
				{Type: lexer.EqualEqual, Lexeme: "==", Literal: nil, Line: 1},
				{Type: lexer.Less, Lexeme: "<", Literal: nil, Line: 1},
				{Type: lexer.LessEqual, Lexeme: "<=", Literal: nil, Line: 1},
				{Type: lexer.Greater, Lexeme: ">", Literal: nil, Line: 1},
				{Type: lexer.GreaterEqual, Lexeme: ">=", Literal: nil, Line: 1},
				{Type: lexer.Slash, Lexeme: "/", Literal: nil, Line: 1},
				{Type: lexer.EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{},
		},
		{
			name:  "Keywords",
			input: "and class else false fun for if nil or print return super this true var while",
			expectedTokens: []lexer.Token{
				{Type: lexer.And, Lexeme: "and", Literal: nil, Line: 1},
				{Type: lexer.Class, Lexeme: "class", Literal: nil, Line: 1},
				{Type: lexer.Else, Lexeme: "else", Literal: nil, Line: 1},
				{Type: lexer.False, Lexeme: "false", Literal: nil, Line: 1},
				{Type: lexer.Fun, Lexeme: "fun", Literal: nil, Line: 1},
				{Type: lexer.For, Lexeme: "for", Literal: nil, Line: 1},
				{Type: lexer.If, Lexeme: "if", Literal: nil, Line: 1},
				{Type: lexer.Nil, Lexeme: "nil", Literal: nil, Line: 1},
				{Type: lexer.Or, Lexeme: "or", Literal: nil, Line: 1},
				{Type: lexer.Print, Lexeme: "print", Literal: nil, Line: 1},
				{Type: lexer.Return, Lexeme: "return", Literal: nil, Line: 1},
				{Type: lexer.Super, Lexeme: "super", Literal: nil, Line: 1},
				{Type: lexer.This, Lexeme: "this", Literal: nil, Line: 1},
				{Type: lexer.True, Lexeme: "true", Literal: nil, Line: 1},
				{Type: lexer.Var, Lexeme: "var", Literal: nil, Line: 1},
				{Type: lexer.While, Lexeme: "while", Literal: nil, Line: 1},
				{Type: lexer.EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{},
		},
		{
			name:  "Literal numbers",
			input: "1 3.14",
			expectedTokens: []lexer.Token{
				{
					Type:    lexer.Number,
					Lexeme:  "1",
					Literal: &lexer.NumberLiteral{float64(1)},
					Line:    1,
				},
				{
					Type:    lexer.Number,
					Lexeme:  "3.14",
					Literal: &lexer.NumberLiteral{float64(3.14)},
					Line:    1,
				},
				{Type: lexer.EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{},
		},
		{
			name:  "Literal strings",
			input: "\"string\"\n\"multi\nline\"",
			expectedTokens: []lexer.Token{
				{
					Type:    lexer.String,
					Lexeme:  `"string"`,
					Literal: &lexer.StringLiteral{"string"},
					Line:    1,
				},
				{
					Type:    lexer.String,
					Lexeme:  "\"multi\nline\"",
					Literal: &lexer.StringLiteral{"multi\nline"},
					Line:    3,
				},
				{Type: lexer.EOF, Lexeme: "", Literal: nil, Line: 3},
			},
			expectedErrors: []loxerror.LoxError{},
		},
		{
			name:  "Identifier",
			input: "myVar _secondVar ThirdVar var_4",
			expectedTokens: []lexer.Token{
				{Type: lexer.Identifier, Lexeme: "myVar", Literal: nil, Line: 1},
				{Type: lexer.Identifier, Lexeme: "_secondVar", Literal: nil, Line: 1},
				{Type: lexer.Identifier, Lexeme: "ThirdVar", Literal: nil, Line: 1},
				{Type: lexer.Identifier, Lexeme: "var_4", Literal: nil, Line: 1},
				{Type: lexer.EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{},
		},
		{
			name:  "Unterminated string",
			input: "\"unterminated string",
			expectedTokens: []lexer.Token{
				{Type: lexer.EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{
				lexer.NewUnterminatedString(1),
			},
		},
		{
			name:  "Invalid number",
			input: strings.Repeat("9", 310),
			expectedTokens: []lexer.Token{
				{Type: lexer.EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{
				lexer.NewInvalidFloat(1, strings.Repeat("9", 310)),
			},
		},
		{
			name:  "Unexpected character",
			input: "@",
			expectedTokens: []lexer.Token{
				{Type: lexer.EOF, Lexeme: "", Literal: nil, Line: 1},
			},
			expectedErrors: []loxerror.LoxError{
				lexer.NewUnexpectedCharacter(1, '@'),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			errReporter := loxerror.NewJSONErrorFormatter()
			lexer := lexer.NewLexer(errReporter, tc.input)
			tokens := lexer.Tokens()
			if !slices.EqualFunc(tokens, tc.expectedTokens, tokenEqual) {
				t.Errorf("Expected '%#v' but got '%#v'", tc.expectedTokens, tokens)
			}
			if !slices.EqualFunc(tc.expectedErrors, errReporter.Errors(),
				func(a, b loxerror.LoxError) bool { return reflect.DeepEqual(a, b) }) {
				t.Errorf("Expected '%#v' but got '%#v'", tc.expectedErrors, errReporter.Errors())
			}
		})
	}
}
