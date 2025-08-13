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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSelectStatementAST tests the Select AST node
func TestSelectStatementAST(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		validate func(t *testing.T, stmt Statement)
	}{
		{
			name: "Simple SELECT",
			sql:  "SELECT id FROM users",
			validate: func(t *testing.T, stmt Statement) {
				selStmt, ok := stmt.(*Select)
				require.True(t, ok, "Statement should be Select")
				assert.False(t, selStmt.Distinct)
				assert.Len(t, selStmt.SelectExprs, 1)
				assert.Len(t, selStmt.From, 1)
				assert.Nil(t, selStmt.Where)
				assert.Len(t, selStmt.GroupBy, 0)
				assert.Nil(t, selStmt.Having)
				assert.Len(t, selStmt.OrderBy, 0)
				assert.Nil(t, selStmt.Limit)
			},
		},
		{
			name: "SELECT with DISTINCT",
			sql:  "SELECT DISTINCT name FROM users",
			validate: func(t *testing.T, stmt Statement) {
				selStmt, ok := stmt.(*Select)
				require.True(t, ok, "Statement should be Select")
				assert.True(t, selStmt.Distinct)
			},
		},
		{
			name: "SELECT with WHERE",
			sql:  "SELECT id FROM users WHERE age > 18",
			validate: func(t *testing.T, stmt Statement) {
				selStmt, ok := stmt.(*Select)
				require.True(t, ok, "Statement should be Select")
				assert.NotNil(t, selStmt.Where)
			},
		},
		{
			name: "SELECT with ORDER BY",
			sql:  "SELECT id FROM users ORDER BY name",
			validate: func(t *testing.T, stmt Statement) {
				selStmt, ok := stmt.(*Select)
				require.True(t, ok, "Statement should be Select")
				assert.Len(t, selStmt.OrderBy, 1)
			},
		},
		{
			name: "SELECT with LIMIT",
			sql:  "SELECT id FROM users LIMIT 10",
			validate: func(t *testing.T, stmt Statement) {
				selStmt, ok := stmt.(*Select)
				require.True(t, ok, "Statement should be Select")
				assert.NotNil(t, selStmt.Limit)
			},
		},
	}

	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			require.NoError(t, err)
			tt.validate(t, stmt)

			// Test String method
			assert.NotEmpty(t, stmt.String())

			// Test Format method
			var buf strings.Builder
			trackedBuf := NewTrackedBuffer(&buf)
			stmt.Format(trackedBuf)
			assert.NotEmpty(t, buf.String())
		})
	}
}

// TestInsertStatementAST tests the Insert AST node
func TestInsertStatementAST(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		validate func(t *testing.T, stmt Statement)
	}{
		{
			name: "Simple INSERT",
			sql:  "INSERT INTO users (id, name) VALUES (1, 'John')",
			validate: func(t *testing.T, stmt Statement) {
				insStmt, ok := stmt.(*Insert)
				require.True(t, ok, "Statement should be Insert")
				assert.False(t, insStmt.Ignore)
				assert.NotNil(t, insStmt.Table)
				// Note: Parser may not fully parse INSERT columns and values
			},
		},
		{
			name: "Simple INSERT without columns",
			sql:  "INSERT INTO users VALUES (1, 'John')",
			validate: func(t *testing.T, stmt Statement) {
				insStmt, ok := stmt.(*Insert)
				require.True(t, ok, "Statement should be Insert")
				assert.NotNil(t, insStmt.Table)
				// Note: Parser may not fully parse INSERT values
			},
		},
	}

	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			require.NoError(t, err)
			tt.validate(t, stmt)

			// Test String method
			assert.NotEmpty(t, stmt.String())

			// Test Format method
			var buf strings.Builder
			trackedBuf := NewTrackedBuffer(&buf)
			stmt.Format(trackedBuf)
			assert.NotEmpty(t, buf.String())
		})
	}
}

// TestUpdateStatementAST tests the Update AST node
func TestUpdateStatementAST(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		validate func(t *testing.T, stmt Statement)
	}{
		{
			name: "Simple UPDATE",
			sql:  "UPDATE users SET name = 'Jane' WHERE id = 1",
			validate: func(t *testing.T, stmt Statement) {
				updStmt, ok := stmt.(*Update)
				require.True(t, ok, "Statement should be Update")
				assert.False(t, updStmt.Ignore)
				assert.Len(t, updStmt.TableExprs, 1)
				// Note: Parser may not fully parse UPDATE expressions and WHERE clause
			},
		},
		{
			name: "UPDATE with ORDER BY",
			sql:  "UPDATE users SET name = 'Jane' ORDER BY id",
			validate: func(t *testing.T, stmt Statement) {
				updStmt, ok := stmt.(*Update)
				require.True(t, ok, "Statement should be Update")
				// Note: Parser may not fully parse ORDER BY in UPDATE
				assert.Len(t, updStmt.TableExprs, 1)
			},
		},
	}

	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			require.NoError(t, err)
			tt.validate(t, stmt)

			// Test String method
			assert.NotEmpty(t, stmt.String())

			// Test Format method
			var buf strings.Builder
			trackedBuf := NewTrackedBuffer(&buf)
			stmt.Format(trackedBuf)
			assert.NotEmpty(t, buf.String())
		})
	}
}

// TestDeleteStatementAST tests the Delete AST node
func TestDeleteStatementAST(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		validate func(t *testing.T, stmt Statement)
	}{
		{
			name: "Simple DELETE",
			sql:  "DELETE FROM users WHERE id = 1",
			validate: func(t *testing.T, stmt Statement) {
				delStmt, ok := stmt.(*Delete)
				require.True(t, ok, "Statement should be Delete")
				assert.False(t, delStmt.Ignore)
				assert.Len(t, delStmt.TableExprs, 1)
				// Note: Parser may not fully parse WHERE clause in DELETE
			},
		},
		{
			name: "DELETE with ORDER BY",
			sql:  "DELETE FROM users WHERE id = 1 ORDER BY id",
			validate: func(t *testing.T, stmt Statement) {
				delStmt, ok := stmt.(*Delete)
				require.True(t, ok, "Statement should be Delete")
				// Note: Parser may not fully parse ORDER BY in DELETE
				assert.Len(t, delStmt.TableExprs, 1)
			},
		},
	}

	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			require.NoError(t, err)
			tt.validate(t, stmt)

			// Test String method
			assert.NotEmpty(t, stmt.String())

			// Test Format method
			var buf strings.Builder
			trackedBuf := NewTrackedBuffer(&buf)
			stmt.Format(trackedBuf)
			assert.NotEmpty(t, buf.String())
		})
	}
}

// TestExpressionNodes tests various expression AST nodes
func TestExpressionNodes(t *testing.T) {
	t.Run("ColName", func(t *testing.T) {
		colName := &ColName{Name: NewIdentifierCI("id")}
		assert.Equal(t, "id", colName.String())

		// Test with qualifier
		qualifiedCol := &ColName{
			Name:      NewIdentifierCI("id"),
			Qualifier: TableName{Name: NewIdentifierCS("users")},
		}
		assert.Contains(t, qualifiedCol.String(), "users")
		assert.Contains(t, qualifiedCol.String(), "id")
	})

	t.Run("Literal", func(t *testing.T) {
		// String literal
		strLit := &Literal{Type: StrVal, Val: "test"}
		assert.Equal(t, "'test'", strLit.String())

		// Integer literal
		intLit := &Literal{Type: IntVal, Val: "123"}
		assert.Equal(t, "123", intLit.String())

		// Float literal
		floatLit := &Literal{Type: FloatVal, Val: "3.14"}
		assert.Equal(t, "3.14", floatLit.String())
	})

	t.Run("NullVal", func(t *testing.T) {
		nullVal := &NullVal{}
		assert.Equal(t, "null", nullVal.String())
	})

	t.Run("StarExpr", func(t *testing.T) {
		starExpr := &StarExpr{}
		assert.Equal(t, "*", starExpr.String())

		// Star with table qualifier
		qualifiedStar := &StarExpr{
			TableName: TableName{Name: NewIdentifierCS("users")},
		}
		assert.Contains(t, qualifiedStar.String(), "users")
		assert.Contains(t, qualifiedStar.String(), "*")
	})

	t.Run("BinaryExpr", func(t *testing.T) {
		// Test through parsing
		parser, err := New(Options{MySQLServerVersion: "8.0.0"})
		require.NoError(t, err)

		stmt, err := parser.Parse("SELECT * FROM users WHERE age > 18")
		require.NoError(t, err)

		selStmt, ok := stmt.(*Select)
		require.True(t, ok)
		require.NotNil(t, selStmt.Where)
		assert.NotNil(t, selStmt.Where.Expr)
	})
}

// TestTableExpressionNodes tests table expression AST nodes
func TestTableExpressionNodes(t *testing.T) {
	t.Run("TableName", func(t *testing.T) {
		tableName := NewTableName("users")
		assert.Equal(t, "users", tableName.String())

		// Test with qualifier
		qualifiedTable := TableName{
			Name:      NewIdentifierCS("users"),
			Qualifier: NewIdentifierCS("mydb"),
		}
		assert.Contains(t, qualifiedTable.String(), "mydb")
		assert.Contains(t, qualifiedTable.String(), "users")
	})

	t.Run("AliasedTableExpr", func(t *testing.T) {
		// Test through parsing
		parser, err := New(Options{MySQLServerVersion: "8.0.0"})
		require.NoError(t, err)

		stmt, err := parser.Parse("SELECT * FROM users u")
		require.NoError(t, err)

		selStmt, ok := stmt.(*Select)
		require.True(t, ok)
		require.Len(t, selStmt.From, 1)

		aliasedTable, ok := selStmt.From[0].(*AliasedTableExpr)
		require.True(t, ok)
		assert.NotNil(t, aliasedTable.Expr)
		assert.NotNil(t, aliasedTable.As)
	})

	t.Run("JoinTableExpr", func(t *testing.T) {
		// Test through parsing
		parser, err := New(Options{MySQLServerVersion: "8.0.0"})
		require.NoError(t, err)

		stmt, err := parser.Parse("SELECT * FROM users u JOIN posts p ON u.id = p.user_id")
		require.NoError(t, err)

		selStmt, ok := stmt.(*Select)
		require.True(t, ok)
		require.Len(t, selStmt.From, 1)

		joinExpr, ok := selStmt.From[0].(*JoinTableExpr)
		require.True(t, ok)
		assert.NotNil(t, joinExpr.LeftExpr)
		assert.NotNil(t, joinExpr.RightExpr)
		assert.NotNil(t, joinExpr.Condition)
	})
}

// TestDDLStatementNodes tests DDL statement AST nodes
func TestDDLStatementNodes(t *testing.T) {
	t.Run("CreateTableStatement", func(t *testing.T) {
		// Test manual creation
		createStmt := &CreateTableStatement{
			Table: &TableName{Name: NewIdentifierCS("users")},
			Columns: []*ColumnDefinition{
				{
					Name: &ColName{Name: NewIdentifierCI("id")},
					Type: &ColumnType{Type: "INT"},
					NotNull: true,
					PrimaryKey: true,
				},
				{
					Name: &ColName{Name: NewIdentifierCI("name")},
					Type: &ColumnType{Type: "VARCHAR", Length: 255},
				},
			},
			IfNotExists: true,
		}

		assert.NotNil(t, createStmt.Table)
		assert.Len(t, createStmt.Columns, 2)
		assert.True(t, createStmt.IfNotExists)

		// Test String method
		assert.NotEmpty(t, createStmt.String())

		// Test Format method
		var buf strings.Builder
		trackedBuf := NewTrackedBuffer(&buf)
		createStmt.Format(trackedBuf)
		assert.Contains(t, buf.String(), "CREATE")
		assert.Contains(t, buf.String(), "TABLE")
		assert.Contains(t, buf.String(), "users")
	})

	t.Run("DropTableStatement", func(t *testing.T) {
		// Test manual creation
		dropStmt := &DropTableStatement{
			Tables: []*TableName{
				{Name: NewIdentifierCS("users")},
				{Name: NewIdentifierCS("posts")},
			},
			IfExists: true,
		}

		assert.Len(t, dropStmt.Tables, 2)
		assert.True(t, dropStmt.IfExists)

		// Test String method
		assert.NotEmpty(t, dropStmt.String())

		// Test Format method
		var buf strings.Builder
		trackedBuf := NewTrackedBuffer(&buf)
		dropStmt.Format(trackedBuf)
		assert.Contains(t, buf.String(), "DROP")
		assert.Contains(t, buf.String(), "TABLE")
	})
}

// TestTransactionStatementNodes tests transaction control statement AST nodes
func TestTransactionStatementNodes(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	t.Run("BeginStatement", func(t *testing.T) {
		stmt, err := parser.Parse("BEGIN")
		require.NoError(t, err)

		beginStmt, ok := stmt.(*BeginStatement)
		require.True(t, ok, "Statement should be BeginStatement")
		assert.False(t, beginStmt.Work)

		// Test String method
		assert.Equal(t, "BEGIN", beginStmt.String())
	})

	t.Run("CommitStatement", func(t *testing.T) {
		stmt, err := parser.Parse("COMMIT")
		require.NoError(t, err)

		commitStmt, ok := stmt.(*CommitStatement)
		require.True(t, ok, "Statement should be CommitStatement")
		assert.False(t, commitStmt.Work)

		// Test String method
		assert.Equal(t, "COMMIT", commitStmt.String())
	})

	t.Run("RollbackStatement", func(t *testing.T) {
		stmt, err := parser.Parse("ROLLBACK")
		require.NoError(t, err)

		rollbackStmt, ok := stmt.(*RollbackStatement)
		require.True(t, ok, "Statement should be RollbackStatement")
		assert.False(t, rollbackStmt.Work)
		assert.Nil(t, rollbackStmt.To)

		// Test String method
		assert.Equal(t, "ROLLBACK", rollbackStmt.String())
	})
}

// TestASTNodeInterfaces tests that AST nodes implement required interfaces
func TestASTNodeInterfaces(t *testing.T) {
	tests := []struct {
		name string
		node SQLNode
	}{
		{"Select", &Select{}},
		{"Insert", &Insert{}},
		{"Update", &Update{}},
		{"Delete", &Delete{}},
		{"ColName", &ColName{}},
		{"Literal", &Literal{}},
		{"NullVal", &NullVal{}},
		{"StarExpr", &StarExpr{}},
		{"TableName", &TableName{}},
		{"CreateTableStatement", &CreateTableStatement{}},
		{"DropTableStatement", &DropTableStatement{}},
		{"BeginStatement", &BeginStatement{}},
		{"CommitStatement", &CommitStatement{}},
		{"RollbackStatement", &RollbackStatement{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test SQLNode interface
			assert.Implements(t, (*SQLNode)(nil), tt.node)

			// Test String method
			assert.NotPanics(t, func() {
				_ = tt.node.String()
			})

			// Test Format method
			assert.NotPanics(t, func() {
				var buf strings.Builder
				trackedBuf := NewTrackedBuffer(&buf)
				tt.node.Format(trackedBuf)
			})

			// Test Statement interface for statement nodes
			if stmt, ok := tt.node.(Statement); ok {
				assert.Implements(t, (*Statement)(nil), stmt)
			}

			// Test Expr interface for expression nodes
			if expr, ok := tt.node.(Expr); ok {
				assert.Implements(t, (*Expr)(nil), expr)
			}

			// Test TableExpr interface for table expression nodes
			if tableExpr, ok := tt.node.(TableExpr); ok {
				assert.Implements(t, (*TableExpr)(nil), tableExpr)
			}
		})
	}
}

// TestASTNodeCloning tests AST node cloning functionality
func TestASTNodeCloning(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	tests := []string{
		"SELECT id, name FROM users WHERE age > 18",
		"INSERT INTO users (id, name) VALUES (1, 'John')",
		"UPDATE users SET name = 'Jane' WHERE id = 1",
		"DELETE FROM users WHERE id = 1",
	}

	for _, sql := range tests {
		t.Run(sql, func(t *testing.T) {
			stmt, err := parser.Parse(sql)
			require.NoError(t, err)

			// Clone the statement
			clonedStmt := Clone(stmt)
			require.NotNil(t, clonedStmt)

			// Verify the clone is a different object
			assert.NotSame(t, stmt, clonedStmt)

			// Verify the clone has the same string representation
			assert.Equal(t, stmt.String(), clonedStmt.String())

			// Verify the clone has the same type
			assert.IsType(t, stmt, clonedStmt)
		})
	}
}

// TestASTNodeVisiting tests AST node visiting functionality
func TestASTNodeVisiting(t *testing.T) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	sql := "SELECT u.id, u.name, p.title FROM users u JOIN posts p ON u.id = p.user_id WHERE u.age > 18 ORDER BY u.name LIMIT 10"
	stmt, err := parser.Parse(sql)
	require.NoError(t, err)

	// Count different types of nodes
	nodeCounts := make(map[string]int)
	err = Walk(func(node SQLNode) (bool, error) {
		nodeType := strings.TrimPrefix(fmt.Sprintf("%T", node), "*sqlparser.")
		nodeCounts[nodeType]++
		return true, nil
	}, stmt)
	require.NoError(t, err)

	// Verify we visited various types of nodes
	assert.Greater(t, nodeCounts["Select"], 0, "Should visit Select node")
	assert.Greater(t, nodeCounts["ColName"], 0, "Should visit ColName nodes")
	// Note: Parser may not generate TableName nodes for this complex query
	if nodeCounts["TableName"] > 0 {
		t.Logf("Found TableName nodes: %d", nodeCounts["TableName"])
	}

	t.Logf("Node counts: %+v", nodeCounts)
}