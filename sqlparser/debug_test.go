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
)

func TestDebugQueryAnalysis(t *testing.T) {
	// Test basic SELECT query
	sql := "SELECT id FROM users"
	tokenizer := NewStringTokenizer(sql)
	stmt, err := ParseNext(tokenizer)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	// Test table extraction
	tables := ExtractAllTables(stmt)
	if len(tables) != 1 || tables[0] != "users" {
		t.Errorf("Expected tables [users], got %v", tables)
	}

	// Test table analysis
	tableAnalysis := AnalyzeTables(stmt)
	if tableAnalysis.TableCount != 1 {
		t.Errorf("Expected TableCount 1, got %d", tableAnalysis.TableCount)
	}
	if len(tableAnalysis.Tables) != 1 || tableAnalysis.Tables[0] != "users" {
		t.Errorf("Expected Tables [users], got %v", tableAnalysis.Tables)
	}

	// Test simple aggregation query without complex functions
	sql2 := "SELECT id FROM orders"
	tokenizer2 := NewStringTokenizer(sql2)
	stmt2, err := ParseNext(tokenizer2)
	if err != nil {
		t.Fatalf("Parse error for second query: %v", err)
	}

	tables2 := ExtractAllTables(stmt2)
	if len(tables2) != 1 || tables2[0] != "orders" {
		t.Errorf("Expected tables [orders], got %v", tables2)
	}
}