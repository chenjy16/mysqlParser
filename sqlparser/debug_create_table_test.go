package sqlparser

import (
	"fmt"
	"testing"
)

func TestDebugCreateTable(t *testing.T) {
	sql := "CREATE TABLE users (id INT)"
	parser, _ := New(Options{})
	stmt, err := parser.Parse(sql)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	
	if createStmt, ok := stmt.(*CreateTableStatement); ok {
		fmt.Printf("Parsed successfully\n")
		fmt.Printf("Table field: %+v\n", createStmt.Table)
		if createStmt.Table != nil {
			fmt.Printf("Table Name field: %+v\n", createStmt.Table.Name)
			fmt.Printf("Table Name String: %s\n", createStmt.Table.Name.String())
			fmt.Printf("Table Name IsEmpty: %v\n", createStmt.Table.Name.IsEmpty())
		}
		fmt.Printf("Statement String: %s\n", createStmt.String())
	} else {
		t.Fatalf("Not a CreateTableStatement: %T", stmt)
	}
}