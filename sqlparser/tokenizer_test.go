/*
Copyright 2024 MySQL Parser Project

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package sqlparser

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

// TestTokenizer_EdgeCases tests various edge cases and boundary conditions
func TestTokenizer_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []struct {
			token int
			value string
		}
	}{
		{
			name:  "empty string",
			input: "",
			expected: []struct {
				token int
				value string
			}{
				{0, ""},
			},
		},
		{
			name:  "whitespace only",
			input: "   \t\n\r   ",
			expected: []struct {
				token int
				value string
			}{
				{0, ""},
			},
		},
		{
			name:  "single character tokens",
			input: "(),.;+-*/%&|^~?= < > !",
			expected: []struct {
				token int
				value string
			}{
				{int(LPAREN), "("},
				{int(RPAREN), ")"},
				{int(COMMA), ","},
				{int(DOT), "."},
				{int(SEMICOLON), ";"},
				{int(PLUS), "+"},
				{int(MINUS), "-"},
				{int(MULT), "*"},
				{int(DIV), "/"},
				{int(MOD), "%"},
				{int(BIT_AND), "&"},
				{int(BIT_OR), "|"},
				{int(BIT_XOR), "^"},
				{int(TILDE), "~"},
				{int(QUESTION), "?"},
				{int(EQ), "="},
				{int(LT), "<"},
				{int(GT), ">"},
				{int(EXCLAM), "!"},
				{0, ""},
			},
		},
		{
			name:  "multi-character operators",
			input: "<= >= != <=> << >> <>",
			expected: []struct {
				token int
				value string
			}{
				{int(LE), "<="},
				{int(GE), ">="},
				{int(NE), "!="},
				{int(NULL_SAFE_EQUAL), "<=>"},
				{int(SHIFT_LEFT), "<<"},
				{int(SHIFT_RIGHT), ">>"},
				{int(NE), "<>"},
				{0, ""},
			},
		},
		{
			name:  "keywords case insensitive",
			input: "SELECT select SeLeCt",
			expected: []struct {
				token int
				value string
			}{
				{int(SELECT), "SELECT"},
				{int(SELECT), "select"},
				{int(SELECT), "SeLeCt"},
				{0, ""},
			},
		},
		{
			name:  "identifiers with special characters",
			input: "user_id table123 _private",
			expected: []struct {
				token int
				value string
			}{
				{int(ID), "user_id"},
				{int(ID), "table123"},
				{int(ID), "_private"},
				{0, ""},
			},
		},
		{
			name:  "numbers - integers",
			input: "0 123 999999",
			expected: []struct {
				token int
				value string
			}{
				{int(INTEGRAL), "0"},
				{int(INTEGRAL), "123"},
				{int(INTEGRAL), "999999"},
				{0, ""},
			},
		},
		{
			name:  "numbers - floats",
			input: "3.14 0.5 123.456",
			expected: []struct {
				token int
				value string
			}{
				{int(FLOAT), "3.14"},
				{int(FLOAT), "0.5"},
				{int(FLOAT), "123.456"},
				{0, ""},
			},
		},
		{
			name:  "numbers - scientific notation",
			input: "1e5 2E-3",
			expected: []struct {
				token int
				value string
			}{
				{int(FLOAT), "1e5"},
				{int(FLOAT), "2E-3"},
				{0, ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenizer := NewStringTokenizer(tt.input)
			for i, expected := range tt.expected {
				tok, val := tokenizer.Scan()
				assert.Equal(t, expected.token, tok, "Token %d mismatch in test '%s'", i, tt.name)
				assert.Equal(t, expected.value, val, "Value %d mismatch in test '%s'", i, tt.name)
			}
		})
	}
}

// TestTokenizer_StringLiterals tests string literal parsing
func TestTokenizer_StringLiterals(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected struct {
			token int
			value string
		}
	}{
		{
			name:  "single quoted string",
			input: "'hello world'",
			expected: struct {
				token int
				value string
			}{int(STRING), "'hello world'"},
		},
		{
			name:  "double quoted string",
			input: `"hello world"`,
			expected: struct {
				token int
				value string
			}{int(STRING), `"hello world"`},
		},
		{
			name:  "empty string",
			input: "''",
			expected: struct {
				token int
				value string
			}{int(STRING), "''"},
		},
		{
			name:  "string with escaped quotes",
			input: "'don''t'",
			expected: struct {
				token int
				value string
			}{int(STRING), "'don''t'"},
		},
		{
			name:  "string with escape sequences",
			input: "'line1\\nline2'",
			expected: struct {
				token int
				value string
			}{int(STRING), "'line1\\nline2'"},
		},
		{
			name:  "backtick quoted identifier",
			input: "`table name`",
			expected: struct {
				token int
				value string
			}{int(ID), "`table name`"},
		},
		{
			name:  "backtick with escaped backticks",
			input: "`table``name`",
			expected: struct {
				token int
				value string
			}{int(ID), "`table``name`"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenizer := NewStringTokenizer(tt.input)
			tok, val := tokenizer.Scan()
			assert.Equal(t, tt.expected.token, tok, "Token mismatch in test '%s'", tt.name)
			assert.Equal(t, tt.expected.value, val, "Value mismatch in test '%s'", tt.name)
		})
	}
}

// TestTokenizer_Comments tests comment parsing
func TestTokenizer_Comments(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected struct {
			token int
			value string
		}
	}{
		{
			name:  "single line comment with --",
			input: "-- this is a comment\n",
			expected: struct {
				token int
				value string
			}{int(COMMENT), "-- this is a comment\n"},
		},
		{
			name:  "single line comment with #",
			input: "# this is a comment\n",
			expected: struct {
				token int
				value string
			}{int(COMMENT), "# this is a comment\n"},
		},
		{
			name:  "multi-line comment",
			input: "/* this is a\nmulti-line comment */",
			expected: struct {
				token int
				value string
			}{int(COMMENT), "/* this is a\nmulti-line comment */"},
		},
		{
			name:  "empty comment",
			input: "/**/",
			expected: struct {
				token int
				value string
			}{int(COMMENT), "/**/"},
		},
		{
			name:  "comment at end of line without newline",
			input: "-- comment",
			expected: struct {
				token int
				value string
			}{int(COMMENT), "-- comment"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenizer := NewStringTokenizer(tt.input)
			tok, val := tokenizer.Scan()
			assert.Equal(t, tt.expected.token, tok, "Token mismatch in test '%s'", tt.name)
			assert.Equal(t, tt.expected.value, val, "Value mismatch in test '%s'", tt.name)
		})
	}
}

// TestTokenizer_ErrorCases tests error handling
func TestTokenizer_ErrorCases(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedToken int
		expectedValue string
	}{
		{
			name:          "unterminated string single quote",
			input:         "'unterminated",
			expectedToken: int(ERROR),
			expectedValue: "'unterminated",
		},
		{
			name:          "unterminated string double quote",
			input:         `"unterminated`,
			expectedToken: int(ERROR),
			expectedValue: `"unterminated`,
		},
		{
			name:          "unterminated backtick identifier",
			input:         "`unterminated",
			expectedToken: int(ERROR),
			expectedValue: "`unterminated",
		},
		{
			name:          "unterminated multi-line comment",
			input:         "/* unterminated comment",
			expectedToken: int(ERROR),
			expectedValue: "/* unterminated comment",
		},
		{
			name:          "illegal character",
			input:         "@",
			expectedToken: int(ERROR),
			expectedValue: "@",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenizer := NewStringTokenizer(tt.input)
			tok, val := tokenizer.Scan()
			assert.Equal(t, tt.expectedToken, tok, "Expected ERROR token in test '%s'", tt.name)
			assert.Equal(t, tt.expectedValue, val, "Expected value '%s' in test '%s'", tt.expectedValue, tt.name)
		})
	}
}

// TestTokenizer_PushBack tests token pushback functionality
func TestTokenizer_PushBack(t *testing.T) {
	tokenizer := NewStringTokenizer("SELECT id FROM users")
	
	// Scan first token
	tok1, val1 := tokenizer.Scan()
	assert.Equal(t, int(SELECT), tok1)
	assert.Equal(t, "SELECT", val1)
	
	// Push back the token
	tokenizer.PushBack()
	
	// Scan again should return the same token
	tok2, val2 := tokenizer.Scan()
	assert.Equal(t, int(SELECT), tok2)
	assert.Equal(t, "SELECT", val2)
	
	// Next scan should return the next token
	tok3, val3 := tokenizer.Scan()
	assert.Equal(t, int(ID), tok3)
	assert.Equal(t, "id", val3)
}

// TestTokenizer_Position tests position tracking
func TestTokenizer_Position(t *testing.T) {
	tokenizer := NewStringTokenizer("SELECT id")
	
	initialPos := tokenizer.Position()
	assert.Equal(t, 0, initialPos)
	
	// Scan first token
	tokenizer.Scan()
	pos1 := tokenizer.Position()
	assert.Greater(t, pos1, initialPos)
	
	// Scan second token
	tokenizer.Scan()
	pos2 := tokenizer.Position()
	assert.Greater(t, pos2, pos1)
}

// TestTokenizer_Reset tests tokenizer reset functionality
func TestTokenizer_Reset(t *testing.T) {
	tokenizer := NewStringTokenizer("SELECT id")
	
	// Scan some tokens
	tokenizer.Scan()
	tokenizer.Scan()
	
	// Reset tokenizer
	tokenizer.Reset()
	
	// Position should be back to 0
	assert.Equal(t, 0, tokenizer.Position())
	
	// Should be able to scan from beginning again
	tok, val := tokenizer.Scan()
	assert.Equal(t, int(SELECT), tok)
	assert.Equal(t, "SELECT", val)
}

// TestTokenizer_ErrorPersistence tests that errors persist
func TestTokenizer_ErrorPersistence(t *testing.T) {
	tokenizer := NewStringTokenizer("'unterminated")
	
	// First scan should return error
	tok1, val1 := tokenizer.Scan()
	assert.Equal(t, int(ERROR), tok1)
	assert.Equal(t, "'unterminated", val1)
	
	// Subsequent scans should also return error (but as error message)
	tok2, val2 := tokenizer.Scan()
	assert.Equal(t, int(ERROR), tok2)
	assert.Equal(t, "unterminated string", val2)
}

// TestTokenizer_ComplexSQL tests tokenizing complex SQL statements
func TestTokenizer_ComplexSQL(t *testing.T) {
	sql := `SELECT u.id, u.name, COUNT(*) as post_count 
			FROM users u 
			LEFT JOIN posts p ON u.id = p.user_id 
			WHERE u.active = 1 AND u.created_at >= '2023-01-01' 
			GROUP BY u.id, u.name 
			HAVING COUNT(*) > 5 
			ORDER BY post_count DESC 
			LIMIT 10`
	
	tokenizer := NewStringTokenizer(sql)
	tokenCount := 0
	
	for {
		tok, _ := tokenizer.Scan()
		if tok == 0 {
			break
		}
		if tok == int(ERROR) {
			t.Fatalf("Unexpected error while tokenizing complex SQL")
		}
		tokenCount++
	}
	
	// Should have tokenized many tokens without errors
	assert.Greater(t, tokenCount, 30, "Should have tokenized many tokens")
}