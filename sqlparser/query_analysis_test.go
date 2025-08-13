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

func TestExtractAllTables(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		expected []string
	}{
		{
			name:     "simple select",
			sql:      "SELECT id FROM users",
			expected: []string{"users"},
		},
		{
			name:     "select with join",
			sql:      "SELECT u.id, p.title FROM users u JOIN posts p ON u.id = p.user_id",
			expected: []string{"users", "posts"},
		},
		{
			name:     "select with subquery",
			sql:      "SELECT * FROM users WHERE id IN (SELECT user_id FROM orders)",
			expected: []string{"users", "orders"},
		},
		{
			name:     "multiple joins",
			sql:      "SELECT * FROM users u JOIN orders o ON u.id = o.user_id JOIN products p ON o.product_id = p.id",
			expected: []string{"users", "orders", "products"},
		},
		{
			name:     "insert statement",
			sql:      "INSERT INTO users (name, email) VALUES ('John', 'john@example.com')",
			expected: []string{"users"},
		},
		{
			name:     "update statement",
			sql:      "UPDATE users SET name = 'Jane' WHERE id = 1",
			expected: []string{"users"},
		},
		{
			name:     "delete statement",
			sql:      "DELETE FROM users WHERE id = 1",
			expected: []string{"users"},
		},
		{
			name:     "duplicate table names",
			sql:      "SELECT * FROM users u1 JOIN users u2 ON u1.manager_id = u2.id",
			expected: []string{"users"},
		},
	}

	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			require.NoError(t, err)

			tables := ExtractAllTables(stmt)
			assert.ElementsMatch(t, tt.expected, tables)
		})
	}
}

func TestContainsAggregation(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		expected bool
	}{
		{
			name:     "simple select without aggregation",
			sql:      "SELECT id, name FROM users",
			expected: false,
		},
		{
			name:     "select with COUNT",
			sql:      "SELECT COUNT(id) FROM users",
			expected: true,
		},
		{
			name:     "select with SUM",
			sql:      "SELECT SUM(amount) FROM orders",
			expected: true,
		},
		{
			name:     "select with AVG",
			sql:      "SELECT AVG(price) FROM products",
			expected: true,
		},
		{
			name:     "select with MAX",
			sql:      "SELECT MAX(created_at) FROM users",
			expected: true,
		},
		{
			name:     "select with MIN",
			sql:      "SELECT MIN(price) FROM products",
			expected: true,
		},
		{
			name:     "select with GROUP BY",
			sql:      "SELECT category, COUNT(*) FROM products GROUP BY category",
			expected: true,
		},
		{
			name:     "select with HAVING",
			sql:      "SELECT category FROM products GROUP BY category HAVING COUNT(*) > 5",
			expected: true,
		},
		{
			name:     "select with multiple aggregations",
			sql:      "SELECT COUNT(*), SUM(amount), AVG(price) FROM orders",
			expected: true,
		},
		{
			name:     "select with non-aggregate function",
			sql:      "SELECT UPPER(name) FROM users",
			expected: false,
		},
	}

	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			require.NoError(t, err)

			result := ContainsAggregation(stmt)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsAggregationFunction(t *testing.T) {
	tests := []struct {
		name     string
		funcName string
		expected bool
	}{
		{"COUNT", "COUNT", true},
		{"SUM", "SUM", true},
		{"AVG", "AVG", true},
		{"MAX", "MAX", true},
		{"MIN", "MIN", true},
		{"GROUP_CONCAT", "GROUP_CONCAT", true},
		{"STDDEV", "STDDEV", true},
		{"VARIANCE", "VARIANCE", true},
		{"lowercase count", "count", true},
		{"mixed case Count", "Count", true},
		{"UPPER function", "UPPER", false},
		{"LOWER function", "LOWER", false},
		{"CONCAT function", "CONCAT", false},
		{"NOW function", "NOW", false},
		{"empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isAggregationFunction(tt.funcName)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsAggregateFunction(t *testing.T) {
	// Test the public alias function
	tests := []struct {
		name     string
		funcName string
		expected bool
	}{
		{"COUNT", "COUNT", true},
		{"SUM", "SUM", true},
		{"UPPER", "UPPER", false},
		{"CONCAT", "CONCAT", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsAggregateFunction(tt.funcName)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAnalyzeTables(t *testing.T) {
	tests := []struct {
		name        string
		sql         string
		expected    *TableAnalysis
	}{
		{
			name: "simple select",
			sql:  "SELECT * FROM users",
			expected: &TableAnalysis{
				Tables:      []string{"users"},
				HasJoins:    false,
				HasSubquery: false,
				TableCount:  1,
			},
		},
		{
			name: "select with join",
			sql:  "SELECT u.id, p.title FROM users u JOIN posts p ON u.id = p.user_id",
			expected: &TableAnalysis{
				Tables:      []string{"users", "posts"},
				HasJoins:    true,
				HasSubquery: false,
				TableCount:  2,
			},
		},
		{
			name: "select with subquery",
			sql:  "SELECT * FROM users WHERE id IN (SELECT user_id FROM orders)",
			expected: &TableAnalysis{
				Tables:      []string{"users", "orders"},
				HasJoins:    false,
				HasSubquery: true,
				TableCount:  2,
			},
		},
	}

	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			require.NoError(t, err)

			result := AnalyzeTables(stmt)
			assert.ElementsMatch(t, tt.expected.Tables, result.Tables)
			assert.Equal(t, tt.expected.HasJoins, result.HasJoins)
			assert.Equal(t, tt.expected.HasSubquery, result.HasSubquery)
			assert.Equal(t, tt.expected.TableCount, result.TableCount)
		})
	}
}

func TestAnalyzeAggregation(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		expected *AggregationAnalysis
	}{
		{
			name: "no aggregation",
			sql:  "SELECT id, name FROM users",
			expected: &AggregationAnalysis{
				HasAggregation: false,
				Functions:      []string{},
				HasGroupBy:     false,
				HasHaving:      false,
			},
		},
		{
			name: "with COUNT",
			sql:  "SELECT COUNT(*) FROM users",
			expected: &AggregationAnalysis{
				HasAggregation: true,
				Functions:      []string{"COUNT"},
				HasGroupBy:     false,
				HasHaving:      false,
			},
		},
		{
			name: "with GROUP BY",
			sql:  "SELECT category, COUNT(*) FROM products GROUP BY category",
			expected: &AggregationAnalysis{
				HasAggregation: true,
				Functions:      []string{"COUNT"},
				HasGroupBy:     true,
				HasHaving:      false,
			},
		},
		{
			name: "with HAVING",
			sql:  "SELECT category FROM products GROUP BY category HAVING COUNT(*) > 5",
			expected: &AggregationAnalysis{
				HasAggregation: true,
				Functions:      []string{"COUNT"},
				HasGroupBy:     true,
				HasHaving:      true,
			},
		},
	}

	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			require.NoError(t, err)

			result := AnalyzeAggregation(stmt)
			assert.Equal(t, tt.expected.HasAggregation, result.HasAggregation)
			assert.ElementsMatch(t, tt.expected.Functions, result.Functions)
			assert.Equal(t, tt.expected.HasGroupBy, result.HasGroupBy)
			assert.Equal(t, tt.expected.HasHaving, result.HasHaving)
		})
	}
}

func TestAnalyzeQueryComplexity(t *testing.T) {
	tests := []struct {
		name                string
		sql                 string
		expectedLevel       string
		expectedMinScore    int
	}{
		{
			name:                "simple select",
			sql:                 "SELECT id FROM users",
			expectedLevel:       "Simple",
			expectedMinScore:    2, // 1 table * 2 = 2
		},
		{
			name:                "select with aggregation",
			sql:                 "SELECT COUNT(id) FROM users",
			expectedLevel:       "Moderate",
			expectedMinScore:    6, // 1 table * 2 + aggregation 4 = 6
		},
	}

	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			require.NoError(t, err)

			result := AnalyzeQueryComplexity(stmt)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expectedLevel, result.ComplexityLevel)
			assert.GreaterOrEqual(t, result.ComplexityScore, tt.expectedMinScore)
			assert.NotNil(t, result.TableAnalysis)
			assert.NotNil(t, result.AggregationAnalysis)
		})
	}
}

// Benchmark tests for performance
func BenchmarkExtractAllTables(b *testing.B) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	if err != nil {
		b.Fatal(err)
	}

	sql := "SELECT u.id, p.title, c.name FROM users u JOIN posts p ON u.id = p.user_id JOIN categories c ON p.category_id = c.id WHERE u.active = 1"
	stmt, err := parser.Parse(sql)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ExtractAllTables(stmt)
	}
}

func BenchmarkContainsAggregation(b *testing.B) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	if err != nil {
		b.Fatal(err)
	}

	sql := "SELECT category, COUNT(*), SUM(price), AVG(rating) FROM products GROUP BY category HAVING COUNT(*) > 5"
	stmt, err := parser.Parse(sql)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ContainsAggregation(stmt)
	}
}

func BenchmarkAnalyzeQueryComplexity(b *testing.B) {
	parser, err := New(Options{MySQLServerVersion: "8.0.0"})
	if err != nil {
		b.Fatal(err)
	}

	sql := "SELECT u.name, COUNT(p.id), AVG(p.rating) FROM users u LEFT JOIN posts p ON u.id = p.user_id WHERE u.created_at > '2023-01-01' GROUP BY u.id, u.name HAVING COUNT(p.id) > 5 ORDER BY AVG(p.rating) DESC"
	stmt, err := parser.Parse(sql)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = AnalyzeQueryComplexity(stmt)
	}
}