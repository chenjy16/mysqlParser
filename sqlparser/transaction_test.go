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
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTransactionControlStatements tests parsing of transaction control statements
func TestTransactionControlStatements(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	tests := []struct {
		name     string
		sql      string
		stmtType string
	}{
		{
			name:     "BEGIN statement",
			sql:      "BEGIN",
			stmtType: "*sqlparser.BeginStatement",
		},
		{
			name:     "COMMIT statement",
			sql:      "COMMIT",
			stmtType: "*sqlparser.CommitStatement",
		},
		{
			name:     "ROLLBACK statement",
			sql:      "ROLLBACK",
			stmtType: "*sqlparser.RollbackStatement",
		},
		{
			name:     "BEGIN with semicolon",
			sql:      "BEGIN;",
			stmtType: "*sqlparser.BeginStatement",
		},
		{
			name:     "COMMIT with semicolon",
			sql:      "COMMIT;",
			stmtType: "*sqlparser.CommitStatement",
		},
		{
			name:     "ROLLBACK with semicolon",
			sql:      "ROLLBACK;",
			stmtType: "*sqlparser.RollbackStatement",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			require.NoError(t, err, "Failed to parse transaction statement: %s", tt.sql)
			require.NotNil(t, stmt, "Statement should not be nil")

			// Check statement type
			stmtTypeStr := fmt.Sprintf("%T", stmt)
			assert.Equal(t, tt.stmtType, stmtTypeStr, "Statement type mismatch")

			// Test String() method
			sqlStr := stmt.String()
			assert.NotEmpty(t, sqlStr, "Generated SQL should not be empty")

			t.Logf("Original: %s", tt.sql)
			t.Logf("Parsed:   %s", sqlStr)
			t.Logf("Type:     %s", stmtTypeStr)
		})
	}
}

// TestTransactionControlStatementTypes tests the IsTransactionControl function
func TestTransactionControlStatementTypes(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		expected bool
	}{
		{
			name:     "BEGIN is transaction control",
			sql:      "BEGIN",
			expected: true,
		},
		{
			name:     "COMMIT is transaction control",
			sql:      "COMMIT",
			expected: true,
		},
		{
			name:     "ROLLBACK is transaction control",
			sql:      "ROLLBACK",
			expected: true,
		},
		{
			name:     "SELECT is not transaction control",
			sql:      "SELECT * FROM users",
			expected: false,
		},
		{
			name:     "INSERT is not transaction control",
			sql:      "INSERT INTO users VALUES (1, 'test')",
			expected: false,
		},
		{
			name:     "CREATE is not transaction control",
			sql:      "CREATE TABLE test (id INT)",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsTransactionControl(tt.sql)
			assert.Equal(t, tt.expected, result, "IsTransactionControl result mismatch for: %s", tt.sql)
		})
	}
}

// TestGetStatementTypeForTransactionControl tests GetStatementType function with transaction control statements
func TestGetStatementTypeForTransactionControl(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		expected string
	}{
		{
			name:     "BEGIN statement type",
			sql:      "BEGIN",
			expected: "BEGIN",
		},
		{
			name:     "COMMIT statement type",
			sql:      "COMMIT",
			expected: "COMMIT",
		},
		{
			name:     "ROLLBACK statement type",
			sql:      "ROLLBACK",
			expected: "ROLLBACK",
		},
		{
			name:     "BEGIN with whitespace",
			sql:      "  BEGIN  ",
			expected: "BEGIN",
		},
		{
			name:     "COMMIT with whitespace",
			sql:      "  COMMIT  ",
			expected: "COMMIT",
		},
		{
			name:     "ROLLBACK with whitespace",
			sql:      "  ROLLBACK  ",
			expected: "ROLLBACK",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetStatementType(tt.sql)
			assert.Equal(t, tt.expected, result, "GetStatementType result mismatch for: %s", tt.sql)
		})
	}
}

// TestTransactionControlASTNodes tests the AST node structure for transaction control statements
func TestTransactionControlASTNodes(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	// Test BeginStatement
	t.Run("BeginStatement AST", func(t *testing.T) {
		stmt, err := parser.Parse("BEGIN")
		require.NoError(t, err)

		beginStmt, ok := stmt.(*BeginStatement)
		require.True(t, ok, "Statement should be BeginStatement")
		assert.NotNil(t, beginStmt)

		// Test String method
		assert.Equal(t, "BEGIN", beginStmt.String())
	})

	// Test CommitStatement
	t.Run("CommitStatement AST", func(t *testing.T) {
		stmt, err := parser.Parse("COMMIT")
		require.NoError(t, err)

		commitStmt, ok := stmt.(*CommitStatement)
		require.True(t, ok, "Statement should be CommitStatement")
		assert.NotNil(t, commitStmt)

		// Test String method
		assert.Equal(t, "COMMIT", commitStmt.String())
	})

	// Test RollbackStatement
	t.Run("RollbackStatement AST", func(t *testing.T) {
		stmt, err := parser.Parse("ROLLBACK")
		require.NoError(t, err)

		rollbackStmt, ok := stmt.(*RollbackStatement)
		require.True(t, ok, "Statement should be RollbackStatement")
		assert.NotNil(t, rollbackStmt)

		// Test String method
		assert.Equal(t, "ROLLBACK", rollbackStmt.String())
	})
}

// BenchmarkTransactionControlParsing benchmarks the parsing performance of transaction control statements
func BenchmarkTransactionControlParsing(b *testing.B) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	if err != nil {
		b.Fatal(err)
	}

	tests := []struct {
		name string
		sql  string
	}{
		{"BEGIN", "BEGIN"},
		{"COMMIT", "COMMIT"},
		{"ROLLBACK", "ROLLBACK"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, err := parser.Parse(tt.sql)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}