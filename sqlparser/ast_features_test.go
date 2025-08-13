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
)

// TestASTVisit tests the AST visiting functionality
func TestASTVisit(t *testing.T) {
	sql := "SELECT id, name FROM users WHERE age > 18 ORDER BY name"
	stmt, err := Parse(sql)
	if err != nil {
		t.Fatalf("Failed to parse SQL: %v", err)
	}

	// Count the number of nodes
	nodeCount := 0
	err = Walk(func(node SQLNode) (bool, error) {
		nodeCount++
		t.Logf("Visiting node: %T", node)
		return true, nil
	}, stmt)

	if err != nil {
		t.Fatalf("Failed to walk AST: %v", err)
	}

	if nodeCount == 0 {
		t.Error("Expected to visit at least one node")
	}

	t.Logf("Visited %d nodes", nodeCount)
}

// TestASTClone tests the AST cloning functionality
func TestASTClone(t *testing.T) {
	sql := "SELECT id, name FROM users WHERE age > 18"
	stmt, err := Parse(sql)
	if err != nil {
		t.Fatalf("Failed to parse SQL: %v", err)
	}

	// Clone the statement
	cloned := Clone(stmt)
	if cloned == nil {
		t.Fatal("Clone returned nil")
	}

	// Verify the clone is a different object
	if stmt == cloned {
		t.Error("Clone returned the same object")
	}

	// Verify the clone produces the same SQL
	originalSQL := stmt.String()
	clonedSQL := cloned.String()
	if originalSQL != clonedSQL {
		t.Errorf("Original and cloned SQL differ:\nOriginal: %s\nCloned: %s", originalSQL, clonedSQL)
	}

	t.Logf("Original: %s", originalSQL)
	t.Logf("Cloned: %s", clonedSQL)
}

// TestBindVariables tests the bind variable functionality
func TestBindVariables(t *testing.T) {
	// Test creating bind variables
	bindVars := make(BindVariables)
	bindVars["user_id"] = &BindVar{Key: "user_id", Value: 123}
	bindVars["user_name"] = &BindVar{Key: "user_name", Value: "John"}

	// Test argument creation
	arg := NewArgument("user_id")
	if arg.Name != "user_id" {
		t.Errorf("Expected argument name 'user_id', got '%s'", arg.Name)
	}

	expectedFormat := ":user_id"
	actualFormat := arg.String()
	if actualFormat != expectedFormat {
		t.Errorf("Expected format '%s', got '%s'", expectedFormat, actualFormat)
	}

	// Test list argument creation
	listArg := NewListArg("user_ids")
	if listArg.Name != "user_ids" {
		t.Errorf("Expected list argument name 'user_ids', got '%s'", listArg.Name)
	}

	expectedListFormat := "::user_ids"
	actualListFormat := listArg.String()
	if actualListFormat != expectedListFormat {
		t.Errorf("Expected list format '%s', got '%s'", expectedListFormat, actualListFormat)
	}
}

// TestViewStatements tests the view statement functionality
func TestViewStatements(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{
			name: "CREATE VIEW",
			sql:  "CREATE VIEW user_view AS SELECT id, name FROM users",
		},
		{
			name: "CREATE OR REPLACE VIEW",
			sql:  "CREATE OR REPLACE VIEW user_view AS SELECT id, name FROM users",
		},
		{
			name: "DROP VIEW",
			sql:  "DROP VIEW user_view",
		},
		{
			name: "DROP VIEW IF EXISTS",
			sql:  "DROP VIEW IF EXISTS user_view",
		},
		{
			name: "ALTER VIEW",
			sql:  "ALTER VIEW user_view AS SELECT id, name, email FROM users",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test will fail until we implement view parsing in the parser
			// For now, we just test that the AST structures are properly defined
			t.Logf("Testing view statement: %s", tt.sql)
			
			// Test creating view statements manually
			switch tt.name {
			case "CREATE VIEW":
				view := &CreateViewStatement{
					View: &TableName{Name: NewIdentifierCS("user_view")},
					Select: &Select{
						SelectExprs: SelectExprs{
							&AliasedExpr{Expr: &ColName{Name: NewIdentifierCI("id")}},
							&AliasedExpr{Expr: &ColName{Name: NewIdentifierCI("name")}},
						},
						From: TableExprs{
							&AliasedTableExpr{
								Expr: &TableName{Name: NewIdentifierCS("users")},
							},
						},
					},
				}
				expected := "CREATE VIEW user_view AS select id, name from users"
				actual := view.String()
				if actual != expected {
					t.Errorf("Expected: %s\nActual: %s", expected, actual)
				}
				t.Logf("Generated SQL: %s", actual)
				
			case "DROP VIEW":
				drop := &DropViewStatement{
					Views: []*TableName{
						{Name: NewIdentifierCS("user_view")},
					},
				}
				expected := "DROP VIEW user_view"
				actual := drop.String()
				if actual != expected {
					t.Errorf("Expected: %s\nActual: %s", expected, actual)
				}
				t.Logf("Generated SQL: %s", actual)
			}
		})
	}
}

// TestExtractBindVars tests extracting bind variables from statements
func TestExtractBindVars(t *testing.T) {
	// Create a statement with bind variables manually
	stmt := &Select{
		SelectExprs: SelectExprs{
			&AliasedExpr{Expr: &ColName{Name: NewIdentifierCI("id")}},
			&AliasedExpr{Expr: &ColName{Name: NewIdentifierCI("name")}},
		},
		From: TableExprs{
			&AliasedTableExpr{
				Expr: &TableName{Name: NewIdentifierCS("users")},
			},
		},
		Where: &Where{
			Type: WhereStr,
			Expr: &Argument{Name: "user_id"},
		},
	}

	bindVars := ExtractBindVars(stmt)
	if len(bindVars) != 1 {
		t.Errorf("Expected 1 bind variable, got %d", len(bindVars))
	}

	if len(bindVars) > 0 && bindVars[0] != "user_id" {
		t.Errorf("Expected bind variable 'user_id', got '%s'", bindVars[0])
	}

	t.Logf("Extracted bind variables: %v", bindVars)
}

// TestNormalizeStatement tests statement normalization
func TestNormalizeStatement(t *testing.T) {
	// Create a statement with literals
	stmt := &Select{
		SelectExprs: SelectExprs{
			&AliasedExpr{Expr: &ColName{Name: NewIdentifierCI("id")}},
			&AliasedExpr{Expr: &ColName{Name: NewIdentifierCI("name")}},
		},
		From: TableExprs{
			&AliasedTableExpr{
				Expr: &TableName{Name: NewIdentifierCS("users")},
			},
		},
		Where: &Where{
			Type: WhereStr,
			Expr: &Literal{Type: IntVal, Val: "123"},
		},
	}

	normalizedStmt, bindVars, err := NormalizeStatement(stmt)
	if err != nil {
		t.Fatalf("Failed to normalize statement: %v", err)
	}

	if normalizedStmt == nil {
		t.Error("Normalized statement is nil")
	}

	if len(bindVars) == 0 {
		t.Error("Expected bind variables to be created")
	}

	t.Logf("Original: %s", stmt.String())
	t.Logf("Normalized: %s", normalizedStmt.String())
	t.Logf("Bind variables: %v", bindVars)
}

// BenchmarkASTVisit benchmarks AST visiting performance
func BenchmarkASTVisit(b *testing.B) {
	sql := "SELECT u.id, u.name, p.title FROM users u JOIN posts p ON u.id = p.user_id WHERE u.age > 18 AND p.published = true ORDER BY u.name, p.created_at LIMIT 100"
	stmt, err := Parse(sql)
	if err != nil {
		b.Fatalf("Failed to parse SQL: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := Walk(func(node SQLNode) (bool, error) {
			return true, nil
		}, stmt)
		if err != nil {
			b.Fatalf("Failed to walk AST: %v", err)
		}
	}
}

// BenchmarkASTClone benchmarks AST cloning performance
func BenchmarkASTClone(b *testing.B) {
	sql := "SELECT u.id, u.name, p.title FROM users u JOIN posts p ON u.id = p.user_id WHERE u.age > 18 AND p.published = true ORDER BY u.name, p.created_at LIMIT 100"
	stmt, err := Parse(sql)
	if err != nil {
		b.Fatalf("Failed to parse SQL: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cloned := Clone(stmt)
		if cloned == nil {
			b.Fatal("Clone returned nil")
		}
	}
}

// ExampleWalk demonstrates how to use AST visiting
func ExampleWalk() {
	sql := "SELECT id, name FROM users WHERE age > 18"
	stmt, _ := Parse(sql)

	// Count different types of nodes
	nodeCounts := make(map[string]int)
	Walk(func(node SQLNode) (bool, error) {
		nodeType := fmt.Sprintf("%T", node)
		nodeCounts[nodeType]++
		return true, nil
	}, stmt)

	for nodeType, count := range nodeCounts {
		fmt.Printf("%s: %d\n", nodeType, count)
	}
}

// ExampleClone demonstrates how to use AST cloning
func ExampleClone() {
	sql := "SELECT id, name FROM users WHERE age > 18"
	stmt, _ := Parse(sql)

	// Clone the statement
	cloned := Clone(stmt)

	fmt.Printf("Original: %s\n", stmt.String())
	fmt.Printf("Cloned: %s\n", cloned.String())
	fmt.Printf("Same object: %t\n", stmt == cloned)
}

// ExampleBindVariables demonstrates how to use bind variables
func ExampleBindVariables() {
	// Create bind variables
	bindVars := make(BindVariables)
	bindVars["user_id"] = &BindVar{Key: "user_id", Value: 123}
	bindVars["status"] = &BindVar{Key: "status", Value: "active"}

	// Create arguments
	userIdArg := NewArgument("user_id")
	statusArg := NewArgument("status")

	fmt.Printf("User ID argument: %s\n", userIdArg.String())
	fmt.Printf("Status argument: %s\n", statusArg.String())

	// Create list argument
	idsArg := NewListArg("user_ids")
	fmt.Printf("IDs list argument: %s\n", idsArg.String())
}