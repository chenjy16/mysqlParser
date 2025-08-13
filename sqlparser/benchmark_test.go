package sqlparser

import (
	"fmt"
	"strings"
	"testing"
)

// Benchmark tests for the MySQL SQL parser

func BenchmarkParser_ParseSimpleSelect(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := "SELECT id, name FROM users WHERE active = 1"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(sql)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParser_ParseComplexSelect(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := `SELECT u.id, u.name, p.title, c.name as category 
			 FROM users u 
			 INNER JOIN posts p ON u.id = p.user_id 
			 LEFT JOIN categories c ON p.category_id = c.id 
			 WHERE u.active = 1 AND p.published_at > '2023-01-01' 
			 ORDER BY p.created_at DESC 
			 LIMIT 10 OFFSET 20`
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(sql)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParser_ParseInsert(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := "INSERT INTO users (id, name, email, created_at) VALUES (1, 'John', 'john@example.com', NOW())"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(sql)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParser_ParseUpdate(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := "UPDATE users SET name = 'Jane', email = 'jane@example.com' WHERE id = 1"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(sql)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParser_ParseDelete(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := "DELETE FROM users WHERE id = 1 AND active = 0"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(sql)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTokenizer_Scan(b *testing.B) {
	sql := "SELECT id, name, email FROM users WHERE active = 1 ORDER BY created_at DESC LIMIT 100"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tokenizer := NewStringTokenizer(sql)
		for {
			tok, _ := tokenizer.Scan()
			if tok == 0 {
				break
			}
		}
	}
}

func BenchmarkStripComments(b *testing.B) {
	sql := "SELECT id /* user id */, name -- user name\n FROM users /* main table */ WHERE active = 1 -- only active users"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = StripComments(sql)
	}
}

func BenchmarkSplitStatement(b *testing.B) {
	sql := "SELECT * FROM users; INSERT INTO logs VALUES (1, 'test'); UPDATE users SET active = 1; DELETE FROM temp;"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = SplitStatement(sql)
	}
}

func BenchmarkNormalize(b *testing.B) {
	sql := "SELECT id, name FROM users WHERE id = 123 AND name = 'John' AND age > 18"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Normalize(sql)
	}
}

// Memory allocation benchmarks
func BenchmarkParser_ParseSelectAllocs(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := "SELECT id, name FROM users WHERE active = 1"
	
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(sql)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTokenizer_ScanAllocs(b *testing.B) {
	sql := "SELECT id, name FROM users WHERE active = 1"
	
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		tokenizer := NewStringTokenizer(sql)
		for {
			tok, _ := tokenizer.Scan()
			if tok == 0 {
				break
			}
		}
	}
}

// AST Node operation benchmarks
func BenchmarkAST_Walk(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := "SELECT u.id, u.name, p.title FROM users u JOIN posts p ON u.id = p.user_id WHERE u.active = 1"
	stmt, err := parser.Parse(sql)
	if err != nil {
		b.Fatal(err)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Walk(func(node SQLNode) (bool, error) {
			return true, nil
		}, stmt)
	}
}

func BenchmarkAST_Clone(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := "SELECT u.id, u.name, p.title FROM users u JOIN posts p ON u.id = p.user_id WHERE u.active = 1"
	stmt, err := parser.Parse(sql)
	if err != nil {
		b.Fatal(err)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Clone(stmt)
	}
}

func BenchmarkAST_Format(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := "SELECT u.id, u.name, p.title FROM users u JOIN posts p ON u.id = p.user_id WHERE u.active = 1"
	stmt, err := parser.Parse(sql)
	if err != nil {
		b.Fatal(err)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = String(stmt)
	}
}

// Large query benchmarks
func BenchmarkParser_ParseLargeSelect(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	// Generate a large SELECT with many columns and conditions
	var columns []string
	var conditions []string
	for i := 0; i < 50; i++ {
		columns = append(columns, fmt.Sprintf("col%d", i))
		conditions = append(conditions, fmt.Sprintf("col%d > %d", i, i))
	}
	sql := fmt.Sprintf("SELECT %s FROM large_table WHERE %s", 
		strings.Join(columns, ", "), 
		strings.Join(conditions, " AND "))
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(sql)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParser_ParseMultipleJoins(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := `SELECT u.id, u.name, p.title, c.name, t.name, a.content
			FROM users u
			INNER JOIN posts p ON u.id = p.user_id
			LEFT JOIN categories c ON p.category_id = c.id
			INNER JOIN tags t ON p.tag_id = t.id
			LEFT JOIN attachments a ON p.id = a.post_id
			WHERE u.active = 1 AND p.published = 1
			ORDER BY p.created_at DESC, u.name ASC
			LIMIT 100`
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(sql)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Memory allocation benchmarks for complex operations
func BenchmarkParser_ParseComplexAllocs(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := `SELECT u.id, u.name, COUNT(p.id) as post_count, AVG(p.views) as avg_views
			FROM users u
			LEFT JOIN posts p ON u.id = p.user_id
			WHERE u.created_at > '2023-01-01'
			GROUP BY u.id, u.name
			HAVING COUNT(p.id) > 5
			ORDER BY post_count DESC
			LIMIT 20`
	
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(sql)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAST_WalkAllocs(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := "SELECT u.id, u.name, p.title FROM users u JOIN posts p ON u.id = p.user_id WHERE u.active = 1"
	stmt, err := parser.Parse(sql)
	if err != nil {
		b.Fatal(err)
	}
	
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Walk(func(node SQLNode) (bool, error) {
			return true, nil
		}, stmt)
	}
}

// Edge case benchmarks
func BenchmarkParser_ParseEmptyStatement(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := ""
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = parser.Parse(sql) // Ignore error for benchmark
	}
}

func BenchmarkParser_ParseCommentOnly(b *testing.B) {
	parser, _ := New(Options{MySQLServerVersion: "5.7.0"})
	sql := "/* This is a comment */"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = parser.Parse(sql) // Ignore error for benchmark
	}
}