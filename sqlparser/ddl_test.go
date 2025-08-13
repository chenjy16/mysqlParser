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

func TestDDLStatements(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	assert.NoError(t, err)

	tests := []struct {
		name     string
		sql      string
		expected string
		stmtType interface{}
	}{
		{
			name:     "CREATE TABLE",
			sql:      "CREATE TABLE users (id INT)",
			expected: "CREATE TABLE users",
			stmtType: &CreateTableStatement{},
		},
		{
			name:     "CREATE TEMPORARY TABLE",
			sql:      "CREATE TEMPORARY TABLE temp_users (id INT)",
			expected: "CREATE TEMPORARY TABLE temp_users",
			stmtType: &CreateTableStatement{},
		},
		{
			name:     "CREATE TABLE IF NOT EXISTS",
			sql:      "CREATE TABLE IF NOT EXISTS users (id INT)",
			expected: "CREATE TABLE IF NOT EXISTS users",
			stmtType: &CreateTableStatement{},
		},
		{
			name:     "ALTER TABLE",
			sql:      "ALTER TABLE users ADD COLUMN email VARCHAR(255)",
			expected: "ALTER TABLE users",
			stmtType: &AlterTableStatement{},
		},
		{
			name:     "DROP TABLE",
			sql:      "DROP TABLE users",
			expected: "DROP TABLE users",
			stmtType: &DropTableStatement{},
		},
		{
			name:     "DROP TABLE IF EXISTS",
			sql:      "DROP TABLE IF EXISTS users",
			expected: "DROP TABLE IF EXISTS users",
			stmtType: &DropTableStatement{},
		},
		{
			name:     "DROP TEMPORARY TABLE",
			sql:      "DROP TEMPORARY TABLE temp_users",
			expected: "DROP TEMPORARY TABLE temp_users",
			stmtType: &DropTableStatement{},
		},
		{
			name:     "CREATE INDEX",
			sql:      "CREATE INDEX idx_name ON users (name)",
			expected: "CREATE INDEX idx_name ON users",
			stmtType: &CreateIndexStatement{},
		},
		{
			name:     "CREATE UNIQUE INDEX",
			sql:      "CREATE UNIQUE INDEX idx_email ON users (email)",
			expected: "CREATE UNIQUE INDEX idx_email ON users",
			stmtType: &CreateIndexStatement{},
		},
		{
			name:     "DROP INDEX",
			sql:      "DROP INDEX idx_name ON users",
			expected: "DROP INDEX idx_name ON users",
			stmtType: &DropIndexStatement{},
		},
		{
			name:     "TRUNCATE TABLE",
			sql:      "TRUNCATE TABLE users",
			expected: "TRUNCATE TABLE users",
			stmtType: &TruncateStatement{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			assert.NoError(t, err, "Failed to parse: %s", tt.sql)
			assert.IsType(t, tt.stmtType, stmt, "Unexpected statement type for: %s", tt.sql)

			// Test string representation
			sqlStr := stmt.String()
			assert.Contains(t, sqlStr, tt.expected, "Generated SQL should contain expected text")

			t.Logf("Original: %s", tt.sql)
			t.Logf("Parsed:   %s", sqlStr)
			t.Logf("Type:     %T", stmt)
		})
	}
}

func TestDDLStatementTypes(t *testing.T) {
	tests := []struct {
		sql      string
		expected string
	}{
		{"CREATE TABLE users (id INT)", "CREATE"},
		{"ALTER TABLE users ADD COLUMN email VARCHAR(255)", "ALTER"},
		{"DROP TABLE users", "DROP"},
		{"TRUNCATE TABLE users", "TRUNCATE"},
		{"CREATE INDEX idx_name ON users (name)", "CREATE"},
		{"DROP INDEX idx_name ON users", "DROP"},
	}

	for _, tt := range tests {
		t.Run(tt.sql, func(t *testing.T) {
			stmtType := GetStatementType(tt.sql)
			assert.Equal(t, tt.expected, stmtType)
			
			// Test DDL detection
			assert.True(t, IsDDL(tt.sql), "Should be detected as DDL")
			assert.False(t, IsDML(tt.sql), "Should not be detected as DML")
		})
	}
}

func TestComplexDDLStatements(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	assert.NoError(t, err)

	// Test more complex DDL statements that should parse successfully
	complexDDL := []string{
		"CREATE TEMPORARY TABLE IF NOT EXISTS temp_data (id INT)",
		"DROP TEMPORARY TABLE IF EXISTS temp_data",
		"CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_email ON users (email)",
	}

	for _, sql := range complexDDL {
		t.Run(sql, func(t *testing.T) {
			stmt, err := parser.Parse(sql)
			assert.NoError(t, err, "Failed to parse complex DDL: %s", sql)
			assert.NotNil(t, stmt, "Statement should not be nil")

			// Verify it can be converted back to string
			sqlStr := stmt.String()
			assert.NotEmpty(t, sqlStr, "Generated SQL should not be empty")

			t.Logf("Original: %s", sql)
			t.Logf("Parsed:   %s", sqlStr)
		})
	}
}