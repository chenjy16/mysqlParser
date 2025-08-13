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
	"github.com/stretchr/testify/require"
)

func TestParser_Parse(t *testing.T) {
	parser, err := New(Options{
		MySQLServerVersion: "5.7.0",
	})
	require.NoError(t, err)

	tests := []struct {
		name string
		sql  string
		wantErr bool
	}{
		{
			name: "simple select",
			sql:  "SELECT id FROM users",
			wantErr: false,
		},
		{
			name: "select with where",
			sql:  "SELECT id, name FROM users WHERE id = 1",
			wantErr: false,
		},
		{
			name: "insert statement",
			sql:  "INSERT INTO users (id, name) VALUES (1, 'John')",
			wantErr: false,
		},
		{
			name: "update statement",
			sql:  "UPDATE users SET name = 'Jane' WHERE id = 1",
			wantErr: false,
		},
		{
			name: "delete statement",
			sql:  "DELETE FROM users WHERE id = 1",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, stmt)
				
				// Test that we can convert back to string
				sqlStr := String(stmt)
				assert.NotEmpty(t, sqlStr)
				t.Logf("Original: %s", tt.sql)
				t.Logf("Parsed:   %s", sqlStr)
			}
		})
	}
}

func TestTokenizer_Scan(t *testing.T) {
	tokenizer := NewStringTokenizer("SELECT id FROM users")
	
	tokens := []struct {
		expectedToken int
		expectedValue string
	}{
		{int(SELECT), "SELECT"},
		{int(ID), "id"},
		{int(FROM), "FROM"},
		{int(ID), "users"},
		{0, ""},
	}
	
	for i, expected := range tokens {
		tok, val := tokenizer.Scan()
		assert.Equal(t, expected.expectedToken, tok, "Token %d mismatch", i)
		assert.Equal(t, expected.expectedValue, val, "Value %d mismatch", i)
	}
}

func TestConvertMySQLVersionToCommentVersion(t *testing.T) {
	tests := []struct {
		name     string
		version  string
		expected string
		wantErr  bool
	}{
		{
			name:     "MySQL 5.7.0",
			version:  "5.7.0",
			expected: "50700",
			wantErr:  false,
		},
		{
			name:     "MySQL 8.0.25",
			version:  "8.0.25",
			expected: "80025",
			wantErr:  false,
		},
		{
			name:     "MySQL 5.6",
			version:  "5.6",
			expected: "50600",
			wantErr:  false,
		},
		{
			name:    "Invalid version",
			version: "invalid",
			wantErr: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ConvertMySQLVersionToCommentVersion(tt.version)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestASTNodes(t *testing.T) {
	// Test basic AST node creation and formatting
	tableName := NewTableName("users")
	assert.Equal(t, "users", tableName.String())
	
	colName := &ColName{Name: NewIdentifierCI("id")}
	assert.Equal(t, "id", colName.String())
	
	literal := &Literal{Type: StrVal, Val: "test"}
	assert.Equal(t, "'test'", literal.String())
	
	nullVal := &NullVal{}
	assert.Equal(t, "null", nullVal.String())
}

func TestSelectStatement(t *testing.T) {
	// Test creating a SELECT statement manually
	sel := &Select{
		SelectExprs: SelectExprs{
			&AliasedExpr{
				Expr: &ColName{Name: NewIdentifierCI("id")},
			},
			&AliasedExpr{
				Expr: &ColName{Name: NewIdentifierCI("name")},
			},
		},
		From: TableExprs{
			&AliasedTableExpr{
				Expr: NewTableName("users"),
			},
		},
		Where: &Where{
			Type: WhereStr,
			Expr: &ColName{Name: NewIdentifierCI("active")},
		},
	}
	
	sqlStr := sel.String()
	assert.Contains(t, sqlStr, "select")
	assert.Contains(t, sqlStr, "id")
	assert.Contains(t, sqlStr, "name")
	assert.Contains(t, sqlStr, "from")
	assert.Contains(t, sqlStr, "users")
	assert.Contains(t, sqlStr, "where")
	assert.Contains(t, sqlStr, "active")
	
	t.Logf("Generated SQL: %s", sqlStr)
}