package sqlparser

import (
	"testing"
)

// Table-driven tests for improved test efficiency and maintainability

// TestParserTableDriven uses table-driven approach to test multiple SQL statements
func TestParserTableDriven(t *testing.T) {
	tests := []struct {
		name        string
		sql         string
		wantErr     bool
		expectedType string
	}{
		// SELECT statements
		{
			name:         "simple select",
			sql:          "SELECT id FROM users",
			wantErr:      false,
			expectedType: "*sqlparser.Select",
		},
		{
			name:         "select with where",
			sql:          "SELECT id, name FROM users WHERE active = 1",
			wantErr:      false,
			expectedType: "*sqlparser.Select",
		},
		{
			name:         "select with join",
			sql:          "SELECT u.id, p.title FROM users u JOIN posts p ON u.id = p.user_id",
			wantErr:      false,
			expectedType: "*sqlparser.Select",
		},
		{
			name:         "select with order by",
			sql:          "SELECT id, name FROM users ORDER BY name ASC",
			wantErr:      false,
			expectedType: "*sqlparser.Select",
		},
		{
			name:         "select with limit",
			sql:          "SELECT id, name FROM users LIMIT 10",
			wantErr:      false,
			expectedType: "*sqlparser.Select",
		},
		// INSERT statements
		{
			name:         "simple insert",
			sql:          "INSERT INTO users VALUES (1, 'John')",
			wantErr:      false,
			expectedType: "*sqlparser.Insert",
		},
		{
			name:         "insert with columns",
			sql:          "INSERT INTO users (id, name) VALUES (1, 'John')",
			wantErr:      false,
			expectedType: "*sqlparser.Insert",
		},
		// UPDATE statements
		{
			name:         "simple update",
			sql:          "UPDATE users SET name = 'Jane'",
			wantErr:      false,
			expectedType: "*sqlparser.Update",
		},
		{
			name:         "update with where",
			sql:          "UPDATE users SET name = 'Jane' WHERE id = 1",
			wantErr:      false,
			expectedType: "*sqlparser.Update",
		},
		// DELETE statements
		{
			name:         "simple delete",
			sql:          "DELETE FROM users",
			wantErr:      false,
			expectedType: "*sqlparser.Delete",
		},
		{
			name:         "delete with where",
			sql:          "DELETE FROM users WHERE id = 1",
			wantErr:      false,
			expectedType: "*sqlparser.Delete",
		},
		// DDL statements
		{
			name:         "create table",
			sql:          "CREATE TABLE users (id INT, name VARCHAR(50))",
			wantErr:      false,
			expectedType: "*sqlparser.CreateTableStatement",
		},
		{
			name:         "drop table",
			sql:          "DROP TABLE users",
			wantErr:      false,
			expectedType: "*sqlparser.DropTableStatement",
		},
		// Transaction statements
		{
			name:         "begin transaction",
			sql:          "BEGIN",
			wantErr:      false,
			expectedType: "*sqlparser.BeginStatement",
		},
		{
			name:         "commit transaction",
			sql:          "COMMIT",
			wantErr:      false,
			expectedType: "*sqlparser.CommitStatement",
		},
		{
			name:         "rollback transaction",
			sql:          "ROLLBACK",
			wantErr:      false,
			expectedType: "*sqlparser.RollbackStatement",
		},
		// Error cases
		{
			name:    "invalid syntax",
			sql:     "SELECT FROM",
			wantErr: true,
		},
		{
			name:    "incomplete statement",
			sql:     "SELECT * FROM",
			wantErr: true,
		},
		{
			name:    "invalid token",
			sql:     "INVALID_KEYWORD",
			wantErr: true,
		},
	}

	parser, err := New(Options{MySQLServerVersion: "5.7.0"})
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			
			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error for SQL: %s, but got none", tt.sql)
				}
				return
			}
			
			if err != nil {
				t.Errorf("Unexpected error for SQL: %s, error: %v", tt.sql, err)
				return
			}
			
			if stmt == nil {
				t.Errorf("Expected statement for SQL: %s, but got nil", tt.sql)
				return
			}
			
			// Check statement type if specified
			if tt.expectedType != "" {
				actualType := getTypeName(stmt)
				if actualType != tt.expectedType {
					t.Errorf("Expected type %s for SQL: %s, but got %s", tt.expectedType, tt.sql, actualType)
				}
			}
		})
	}
}

// TestTokenizerTableDriven uses table-driven approach to test tokenizer
func TestTokenizerTableDriven(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []int
	}{
		{
			name:     "simple select tokens",
			input:    "SELECT id FROM users",
			expected: []int{int(SELECT), int(ID), int(FROM), int(ID)},
		},
		{
			name:     "numeric literal",
			input:    "SELECT 123",
			expected: []int{int(SELECT), int(INTEGRAL)},
		},
		{
			name:     "string literal",
			input:    "SELECT 'hello'",
			expected: []int{int(SELECT), int(STRING)},
		},
		{
			name:     "operators",
			input:    "WHERE id = 1 AND name != 'test'",
			expected: []int{int(WHERE), int(ID), int(EQ), int(INTEGRAL), int(AND), int(ID), int(NE), int(STRING)},
		},
		{
			name:     "punctuation",
			input:    "SELECT (id, name)",
			expected: []int{int(SELECT), int(LPAREN), int(ID), int(COMMA), int(ID), int(RPAREN)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenizer := NewStringTokenizer(tt.input)
			var tokens []int
			
			for {
				tok, _ := tokenizer.Scan()
				if tok == 0 {
					break
				}
				tokens = append(tokens, tok)
			}
			
			if len(tokens) != len(tt.expected) {
				t.Errorf("Expected %d tokens, got %d for input: %s", len(tt.expected), len(tokens), tt.input)
				return
			}
			
			for i, expected := range tt.expected {
				if tokens[i] != expected {
					t.Errorf("Token %d: expected %v, got %v for input: %s", i, expected, tokens[i], tt.input)
				}
			}
		})
	}
}

// TestASTOperationsTableDriven tests AST operations with table-driven approach
func TestASTOperationsTableDriven(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{"simple select", "SELECT id FROM users"},
		{"select with where", "SELECT id FROM users WHERE active = 1"},
		{"select with join", "SELECT u.id, p.title FROM users u JOIN posts p ON u.id = p.user_id"},
		{"insert statement", "INSERT INTO users VALUES (1, 'John')"},
		{"update statement", "UPDATE users SET name = 'Jane' WHERE id = 1"},
		{"delete statement", "DELETE FROM users WHERE id = 1"},
	}

	parser, err := New(Options{MySQLServerVersion: "5.7.0"})
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			if err != nil {
				t.Fatalf("Failed to parse SQL: %v", err)
			}

			// Test String() method
			originalSQL := String(stmt)
			if originalSQL == "" {
				t.Error("String() returned empty string")
			}

			// Test Clone() method
			clonedStmt := Clone(stmt)
			if clonedStmt == nil {
				t.Error("Clone() returned nil")
			}

			// Test that cloned statement produces same string
			clonedSQL := String(clonedStmt)
			if originalSQL != clonedSQL {
				t.Errorf("Cloned statement differs: original=%s, cloned=%s", originalSQL, clonedSQL)
			}

			// Test Walk() method
			nodeCount := 0
			err = Walk(func(node SQLNode) (bool, error) {
				nodeCount++
				return true, nil
			}, stmt)
			if err != nil {
				t.Errorf("Walk() failed: %v", err)
			}
			if nodeCount == 0 {
				t.Error("Walk() visited no nodes")
			}
		})
	}
}

// Helper function to get type name
func getTypeName(stmt Statement) string {
	switch stmt.(type) {
	case *Select:
		return "*sqlparser.Select"
	case *Insert:
		return "*sqlparser.Insert"
	case *Update:
		return "*sqlparser.Update"
	case *Delete:
		return "*sqlparser.Delete"
	case *CreateTableStatement:
		return "*sqlparser.CreateTableStatement"
	case *DropTableStatement:
		return "*sqlparser.DropTableStatement"
	case *BeginStatement:
		return "*sqlparser.BeginStatement"
	case *CommitStatement:
		return "*sqlparser.CommitStatement"
	case *RollbackStatement:
		return "*sqlparser.RollbackStatement"
	default:
		return "unknown"
	}
}