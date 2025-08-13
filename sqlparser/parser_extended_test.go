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

// TestParser_ComplexSelectStatements tests complex SELECT statement parsing
func TestParser_ComplexSelectStatements(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	tests := []struct {
		name        string
		sql         string
		wantErr     bool
	}{
		{
			name: "SELECT with DISTINCT",
			sql:  "SELECT DISTINCT id, name FROM users",
			wantErr: false,
		},
		{
			name: "SELECT with WHERE and comparison operators",
			sql:  "SELECT * FROM users WHERE age > 18 AND status = 'active'",
			wantErr: false,
		},
		{
			name: "SELECT with GROUP BY and HAVING",
			sql:  "SELECT department, COUNT(*) FROM employees GROUP BY department HAVING COUNT(*) > 5",
			wantErr: false,
		},
		{
			name: "SELECT with ORDER BY and LIMIT",
			sql:  "SELECT id, name FROM users ORDER BY name ASC LIMIT 10",
			wantErr: false,
		},
		{
			name: "SELECT with aggregate functions",
			sql:  "SELECT COUNT(id), MAX(salary), MIN(age), AVG(score) FROM employees",
			wantErr: false,
		},
		{
			name: "SELECT with CASE expression",
			sql:  "SELECT id, CASE WHEN age > 18 THEN 'adult' ELSE 'minor' END as category FROM users",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			
			assert.NoError(t, err)
			assert.NotNil(t, stmt)
			
			// Verify statement can be converted back to string
			sqlStr := String(stmt)
			assert.NotEmpty(t, sqlStr)
			t.Logf("Original: %s", tt.sql)
			t.Logf("Parsed:   %s", sqlStr)
		})
	}
}

// TestParser_JoinStatements tests JOIN statement parsing
func TestParser_JoinStatements(t *testing.T) {
	enhancedParser, err := NewEnhanced(Options{})
	require.NoError(t, err)

	tests := []struct {
		name        string
		sql         string
		wantErr     bool
	}{
		{
			name: "INNER JOIN",
			sql:  "SELECT u.id, p.title FROM users u INNER JOIN posts p ON u.id = p.user_id",
			wantErr: false,
		},
		{
			name: "LEFT JOIN",
			sql:  "SELECT u.id, p.title FROM users u LEFT JOIN posts p ON u.id = p.user_id",
			wantErr: false,
		},
		{
			name: "RIGHT JOIN",
			sql:  "SELECT u.id, p.title FROM users u RIGHT JOIN posts p ON u.id = p.user_id",
			wantErr: false,
		},
		{
			name: "Multiple JOINs",
			sql:  "SELECT u.id, p.title, c.content FROM users u JOIN posts p ON u.id = p.user_id JOIN comments c ON p.id = c.post_id",
			wantErr: false,
		},
		{
			name: "JOIN with WHERE clause",
			sql:  "SELECT u.name, p.title FROM users u JOIN posts p ON u.id = p.user_id WHERE u.active = 1",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := enhancedParser.ParseWithFullSubquerySupport(tt.sql)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			
			assert.NoError(t, err)
			assert.NotNil(t, stmt)
			
			// Verify statement can be converted back to string
			sqlStr := String(stmt)
			assert.NotEmpty(t, sqlStr)
			t.Logf("Original: %s", tt.sql)
			t.Logf("Parsed:   %s", sqlStr)
		})
	}
}

// TestParser_SubqueryStatements tests subquery parsing
func TestParser_SubqueryStatements(t *testing.T) {
	enhancedParser, err := NewEnhanced(Options{})
	require.NoError(t, err)

	tests := []struct {
		name        string
		sql         string
		wantErr     bool
	}{
		{
			name: "Subquery in WHERE clause",
			sql:  "SELECT * FROM users WHERE id IN (SELECT user_id FROM orders)",
			wantErr: false,
		},
		{
			name: "Subquery in FROM clause",
			sql:  "SELECT u.id FROM (SELECT id FROM users WHERE active = 1) u",
			wantErr: false,
		},
		{
			name: "Nested subqueries",
			sql:  "SELECT * FROM users WHERE id IN (SELECT user_id FROM orders WHERE product_id IN (SELECT id FROM products))",
			wantErr: false,
		},
		{
			name: "Subquery with EXISTS",
			sql:  "SELECT * FROM users u WHERE EXISTS (SELECT 1 FROM orders o WHERE o.user_id = u.id)",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := enhancedParser.ParseWithFullSubquerySupport(tt.sql)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			
			assert.NoError(t, err)
			assert.NotNil(t, stmt)
			
			// Verify statement can be converted back to string
			sqlStr := String(stmt)
			assert.NotEmpty(t, sqlStr)
			t.Logf("Original: %s", tt.sql)
			t.Logf("Parsed:   %s", sqlStr)
		})
	}
}

// TestParser_DDLStatements tests DDL statement parsing
func TestParser_DDLStatements(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	tests := []struct {
		name    string
		sql     string
		wantErr bool
		stmtType string
	}{
		{
			name: "CREATE TABLE",
			sql:  "CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(255))",
			wantErr: false,
			stmtType: "*sqlparser.CreateTableStatement",
		},
		{
			name: "CREATE TABLE IF NOT EXISTS",
			sql:  "CREATE TABLE IF NOT EXISTS users (id INT)",
			wantErr: false,
			stmtType: "*sqlparser.CreateTableStatement",
		},
		{
			name: "CREATE TEMPORARY TABLE",
			sql:  "CREATE TEMPORARY TABLE temp_users (id INT)",
			wantErr: false,
			stmtType: "*sqlparser.CreateTableStatement",
		},
		{
			name: "CREATE INDEX",
			sql:  "CREATE INDEX idx_name ON users (name)",
			wantErr: false,
			stmtType: "*sqlparser.CreateIndexStatement",
		},
		{
			name: "CREATE UNIQUE INDEX",
			sql:  "CREATE UNIQUE INDEX idx_email ON users (email)",
			wantErr: false,
			stmtType: "*sqlparser.CreateIndexStatement",
		},
		{
			name: "DROP TABLE",
			sql:  "DROP TABLE users",
			wantErr: false,
			stmtType: "*sqlparser.DropTableStatement",
		},
		{
			name: "DROP TABLE IF EXISTS",
			sql:  "DROP TABLE IF EXISTS users",
			wantErr: false,
			stmtType: "*sqlparser.DropTableStatement",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			
			assert.NoError(t, err)
			assert.NotNil(t, stmt)
			
			// Verify statement type
			stmtTypeStr := fmt.Sprintf("%T", stmt)
			assert.Equal(t, tt.stmtType, stmtTypeStr, "Statement type mismatch")
			
			// Verify statement can be converted back to string
			sqlStr := String(stmt)
			assert.NotEmpty(t, sqlStr)
			t.Logf("Original: %s", tt.sql)
			t.Logf("Parsed:   %s", sqlStr)
		})
	}
}

// TestParser_DMLStatements tests DML statement parsing
func TestParser_DMLStatements(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	tests := []struct {
		name    string
		sql     string
		wantErr bool
		stmtType string
	}{
		{
			name: "INSERT with VALUES",
			sql:  "INSERT INTO users (id, name) VALUES (1, 'John')",
			wantErr: false,
			stmtType: "*sqlparser.Insert",
		},
		{
			name: "INSERT with multiple VALUES",
			sql:  "INSERT INTO users (id, name) VALUES (1, 'John'), (2, 'Jane')",
			wantErr: false,
			stmtType: "*sqlparser.Insert",
		},
		{
			name: "UPDATE with WHERE",
			sql:  "UPDATE users SET name = 'Jane' WHERE id = 1",
			wantErr: false,
			stmtType: "*sqlparser.Update",
		},
		{
			name: "UPDATE multiple columns",
			sql:  "UPDATE users SET name = 'Jane', age = 25 WHERE id = 1",
			wantErr: false,
			stmtType: "*sqlparser.Update",
		},
		{
			name: "DELETE with WHERE",
			sql:  "DELETE FROM users WHERE id = 1",
			wantErr: false,
			stmtType: "*sqlparser.Delete",
		},
		{
			name: "DELETE with complex WHERE",
			sql:  "DELETE FROM users WHERE age > 65 AND status = 'inactive'",
			wantErr: false,
			stmtType: "*sqlparser.Delete",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			
			assert.NoError(t, err)
			assert.NotNil(t, stmt)
			
			// Verify statement type
			stmtTypeStr := fmt.Sprintf("%T", stmt)
			assert.Equal(t, tt.stmtType, stmtTypeStr, "Statement type mismatch")
			
			// Verify statement can be converted back to string
			sqlStr := String(stmt)
			assert.NotEmpty(t, sqlStr)
			t.Logf("Original: %s", tt.sql)
			t.Logf("Parsed:   %s", sqlStr)
		})
	}
}

// TestParser_ErrorHandling tests parser error handling
func TestParser_ErrorHandling(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	tests := []struct {
		name        string
		sql         string
		expectedErr string
	}{
		{
			name: "Invalid SQL syntax",
			sql:  "SELECT * FROM WHERE",
			expectedErr: "expected table name",
		},
		{
			name: "Missing table name in FROM",
			sql:  "SELECT id FROM",
			expectedErr: "expected table name",
		},
		{
			name: "Unclosed parenthesis",
			sql:  "SELECT id FROM users WHERE id IN (1, 2, 3",
			expectedErr: "unexpected token in expression",
		},
		{
			name: "Invalid CREATE statement",
			sql:  "CREATE INVALID users",
			expectedErr: "unsupported CREATE statement",
		},
		{
			name: "Missing INTO in INSERT",
			sql:  "INSERT users VALUES (1)",
			expectedErr: "expected INTO after INSERT",
		},
		{
			name: "Missing FROM in DELETE",
			sql:  "DELETE users WHERE id = 1",
			expectedErr: "expected FROM after DELETE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			assert.Error(t, err)
			assert.Nil(t, stmt)
			assert.Contains(t, err.Error(), tt.expectedErr, "Error message should contain expected text")
			t.Logf("SQL: %s", tt.sql)
			t.Logf("Error: %s", err.Error())
		})
	}
}

// TestParser_ExpressionParsing tests expression parsing
func TestParser_ExpressionParsing(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	tests := []struct {
		name string
		expr string
		wantErr bool
	}{
		{
			name: "Simple column reference",
			expr: "id",
			wantErr: false,
		},
		{
			name: "String literal",
			expr: "'hello world'",
			wantErr: false,
		},
		{
			name: "Integer literal",
			expr: "42",
			wantErr: false,
		},
		{
			name: "Float literal",
			expr: "3.14",
			wantErr: false,
		},
		{
			name: "Boolean literal true",
			expr: "true",
			wantErr: false,
		},
		{
			name: "Boolean literal false",
			expr: "false",
			wantErr: false,
		},
		{
			name: "NULL literal",
			expr: "null",
			wantErr: false,
		},
		{
			name: "Binary expression",
			expr: "age > 18",
			wantErr: false,
		},
		{
			name: "Function call",
			expr: "COUNT(*)",
			wantErr: false,
		},
		{
			name: "Function with arguments",
			expr: "UPPER(name)",
			wantErr: false,
		},
		{
			name: "Parenthesized expression",
			expr: "(age + 1)",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr, err := parser.ParseExpr(tt.expr)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			
			assert.NoError(t, err)
			assert.NotNil(t, expr)
			
			// Verify expression can be converted back to string
			exprStr := String(expr)
			assert.NotEmpty(t, exprStr)
			t.Logf("Original: %s", tt.expr)
			t.Logf("Parsed:   %s", exprStr)
		})
	}
}

// TestParser_FunctionCalls tests function call parsing
func TestParser_FunctionCalls(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	tests := []struct {
		name     string
		sql      string
		wantErr  bool
		funcName string
	}{
		{
			name: "COUNT function",
			sql:  "SELECT COUNT(*) FROM users",
			wantErr: false,
			funcName: "COUNT",
		},
		{
			name: "COUNT DISTINCT",
			sql:  "SELECT COUNT(DISTINCT id) FROM users",
			wantErr: false,
			funcName: "COUNT",
		},
		{
			name: "MAX function",
			sql:  "SELECT MAX(age) FROM users",
			wantErr: false,
			funcName: "MAX",
		},
		{
			name: "MIN function",
			sql:  "SELECT MIN(age) FROM users",
			wantErr: false,
			funcName: "MIN",
		},
		{
			name: "AVG function",
			sql:  "SELECT AVG(salary) FROM employees",
			wantErr: false,
			funcName: "AVG",
		},
		{
			name: "SUM function",
			sql:  "SELECT SUM(amount) FROM orders",
			wantErr: false,
			funcName: "SUM",
		},
		{
			name: "LENGTH function",
			sql:  "SELECT LENGTH(name) FROM users",
			wantErr: false,
			funcName: "LENGTH",
		},
		{
			name: "UPPER function",
			sql:  "SELECT UPPER(name) FROM users",
			wantErr: false,
			funcName: "UPPER",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			
			assert.NoError(t, err)
			assert.NotNil(t, stmt)
			
			// Verify aggregation analysis can detect the function
			aggAnalysis := AnalyzeAggregation(stmt)
			if tt.funcName == "COUNT" || tt.funcName == "MAX" || tt.funcName == "MIN" || tt.funcName == "AVG" || tt.funcName == "SUM" {
				assert.True(t, aggAnalysis.HasAggregation, "Should detect aggregation function")
				assert.Contains(t, aggAnalysis.Functions, tt.funcName, "Should contain the function name")
			}
			
			// Verify statement can be converted back to string
			sqlStr := String(stmt)
			assert.NotEmpty(t, sqlStr)
			t.Logf("Original: %s", tt.sql)
			t.Logf("Parsed:   %s", sqlStr)
		})
	}
}