//go:build go1.18
// +build go1.18

package sqlparser

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzParser tests the parser with random inputs to find crashes and panics
func FuzzParser(f *testing.F) {
	// Seed corpus with valid SQL statements
	f.Add("SELECT id FROM users")
	f.Add("INSERT INTO users VALUES (1, 'John')")
	f.Add("UPDATE users SET name = 'Jane' WHERE id = 1")
	f.Add("DELETE FROM users WHERE id = 1")
	f.Add("CREATE TABLE users (id INT, name VARCHAR(50))")
	f.Add("DROP TABLE users")
	f.Add("BEGIN")
	f.Add("COMMIT")
	f.Add("ROLLBACK")
	f.Add("SELECT u.id, p.title FROM users u JOIN posts p ON u.id = p.user_id")
	f.Add("SELECT * FROM users WHERE active = 1 ORDER BY name LIMIT 10")
	f.Add("INSERT INTO users (id, name) VALUES (1, 'John'), (2, 'Jane')")
	f.Add("UPDATE users SET name = 'Updated' WHERE id IN (1, 2, 3)")
	f.Add("SELECT COUNT(*) FROM users GROUP BY status HAVING COUNT(*) > 5")
	
	// Add some edge cases
	f.Add("") // Empty string
	f.Add(" ") // Whitespace only
	f.Add(";") // Semicolon only
	f.Add("SELECT") // Incomplete statement
	f.Add("SELECT FROM") // Invalid syntax
	f.Add("/* comment */") // Comment only
	f.Add("-- comment") // Line comment
	f.Add("SELECT 'string with spaces'")
	f.Add("SELECT \"quoted identifier\"")
	f.Add("SELECT `backtick identifier`")
	f.Add("SELECT 123.456")
	f.Add("SELECT 1e10")
	f.Add("SELECT 0x1A2B")
	f.Add("SELECT NULL")
	f.Add("SELECT TRUE, FALSE")
	
	f.Fuzz(func(t *testing.T, input string) {
		// Skip inputs that are too long to avoid timeouts
		if len(input) > 10000 {
			t.Skip("Input too long")
		}
		
		// Skip inputs with invalid UTF-8
		if !utf8.ValidString(input) {
			t.Skip("Invalid UTF-8")
		}
		
		// Create parser
		parser, err := New(Options{MySQLServerVersion: "5.7.0"})
		if err != nil {
			t.Fatalf("Failed to create parser: %v", err)
		}
		
		// The parser should not panic on any input
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Parser panicked on input %q: %v", input, r)
			}
		}()
		
		// Parse the input - errors are expected and acceptable
		_, _ = parser.Parse(input)
	})
}

// FuzzTokenizer tests the tokenizer with random inputs
func FuzzTokenizer(f *testing.F) {
	// Seed corpus with various token types
	f.Add("SELECT")
	f.Add("123")
	f.Add("3.14")
	f.Add("'string'")
	f.Add("`identifier`")
	f.Add("\"quoted\"")
	f.Add("/* comment */")
	f.Add("-- line comment")
	f.Add("<=")
	f.Add(">=")
	f.Add("!=")
	f.Add("<>")
	f.Add("<<")
	f.Add(">>")
	f.Add("<=>")
	f.Add("()")
	f.Add(",;.")
	f.Add("+-*/")
	f.Add("&|^")
	f.Add("~!?")
	f.Add("user_id")
	f.Add("table123")
	f.Add("_private")
	f.Add("$variable")
	f.Add("1e10")
	f.Add("0x1A2B")
	f.Add("0b1010")
	
	f.Fuzz(func(t *testing.T, input string) {
		// Skip inputs that are too long
		if len(input) > 100 {
			t.Skip("Input too long")
		}
		
		// Skip inputs with invalid UTF-8
		if !utf8.ValidString(input) {
			t.Skip("Invalid UTF-8")
		}
		
		// Create tokenizer
		tokenizer := NewStringTokenizer(input)
		
		// The tokenizer should not panic on any input
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Tokenizer panicked on input %q: %v", input, r)
			}
		}()
		
		// Tokenize the entire input
		tokenCount := 0
		for {
			tok, _ := tokenizer.Scan()
			if tok == 0 {
				break
			}
			tokenCount++
			
			// Prevent infinite loops with reasonable limit
			if tokenCount > 50 {
				return
			}
		}
	})
}

// FuzzASTOperations tests AST operations with random valid SQL
func FuzzASTOperations(f *testing.F) {
	// Seed with valid SQL statements that should parse successfully
	f.Add("SELECT id FROM users")
	f.Add("SELECT u.id, p.title FROM users u JOIN posts p ON u.id = p.user_id")
	f.Add("INSERT INTO users VALUES (1, 'John')")
	f.Add("UPDATE users SET name = 'Jane' WHERE id = 1")
	f.Add("DELETE FROM users WHERE id = 1")
	f.Add("SELECT * FROM users WHERE active = 1 ORDER BY name LIMIT 10")
	f.Add("SELECT COUNT(*) FROM users GROUP BY status")
	f.Add("CREATE TABLE test (id INT, name VARCHAR(50))")
	f.Add("DROP TABLE test")
	f.Add("BEGIN")
	f.Add("COMMIT")
	f.Add("ROLLBACK")
	
	f.Fuzz(func(t *testing.T, input string) {
		// Skip inputs that are too long
		if len(input) > 5000 {
			t.Skip("Input too long")
		}
		
		// Skip inputs with invalid UTF-8
		if !utf8.ValidString(input) {
			t.Skip("Invalid UTF-8")
		}
		
		// Create parser
		parser, err := New(Options{MySQLServerVersion: "5.7.0"})
		if err != nil {
			t.Fatalf("Failed to create parser: %v", err)
		}
		
		// Parse the input
		stmt, err := parser.Parse(input)
		if err != nil {
			// Parsing errors are acceptable, just skip
			return
		}
		
		if stmt == nil {
			// Nil statement is acceptable for some inputs
			return
		}
		
		// Test AST operations should not panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("AST operation panicked on input %q: %v", input, r)
			}
		}()
		
		// Test String() method
		originalSQL := String(stmt)
		if originalSQL == "" {
			// Empty string is acceptable for some statements
		}
		
		// Test Clone() method
		clonedStmt := Clone(stmt)
		if clonedStmt != nil {
			// Test that cloned statement can be converted to string
			clonedSQL := String(clonedStmt)
			_ = clonedSQL // Use the result to avoid unused variable
		}
		
		// Test Walk() method
		nodeCount := 0
		err = Walk(func(node SQLNode) (bool, error) {
			nodeCount++
			// Prevent infinite loops
			if nodeCount > 10000 {
				return false, nil
			}
			return true, nil
		}, stmt)
		
		if err != nil {
			// Walk errors are acceptable
		}
	})
}

// FuzzSQLNormalization tests SQL normalization with random inputs
func FuzzSQLNormalization(f *testing.F) {
	// Seed with various SQL patterns
	f.Add("SELECT id FROM users WHERE name = 'test'")
	f.Add("SELECT * FROM table1 WHERE col1 = 123")
	f.Add("INSERT INTO users VALUES (1, 'John', 'john@example.com')")
	f.Add("UPDATE users SET name = 'Updated' WHERE id = 1")
	f.Add("DELETE FROM users WHERE active = 0")
	f.Add("SELECT /* comment */ id FROM users")
	f.Add("SELECT id -- line comment\nFROM users")
	f.Add("SELECT id FROM users; SELECT name FROM posts;")
	
	f.Fuzz(func(t *testing.T, input string) {
		// Skip inputs that are too long
		if len(input) > 2000 {
			t.Skip("Input too long")
		}
		
		// Skip inputs with invalid UTF-8
		if !utf8.ValidString(input) {
			t.Skip("Invalid UTF-8")
		}
		
		// Test normalization functions should not panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Normalization panicked on input %q: %v", input, r)
			}
		}()
		
		// Test StripComments
		stripped := StripComments(input)
		_ = stripped // Use the result
		
		// Test SplitStatement
		statements, _ := SplitStatement(input)
		_ = statements // Use the result
		
		// Test Normalize
		normalized := Normalize(input)
		_ = normalized // Use the result
	})
}

// FuzzComplexQueries tests complex query patterns
func FuzzComplexQueries(f *testing.F) {
	// Seed with complex but valid SQL patterns
	f.Add("SELECT u.id, u.name, COUNT(p.id) as post_count FROM users u LEFT JOIN posts p ON u.id = p.user_id GROUP BY u.id, u.name HAVING COUNT(p.id) > 5 ORDER BY post_count DESC LIMIT 10")
	f.Add("SELECT id FROM users WHERE id IN (SELECT user_id FROM posts WHERE published = 1)")
	f.Add("SELECT * FROM users WHERE EXISTS (SELECT 1 FROM posts WHERE posts.user_id = users.id)")
	f.Add("SELECT CASE WHEN age < 18 THEN 'minor' WHEN age < 65 THEN 'adult' ELSE 'senior' END as category FROM users")
	f.Add("SELECT id, name, ROW_NUMBER() OVER (ORDER BY created_at) as row_num FROM users")
	f.Add("WITH user_stats AS (SELECT user_id, COUNT(*) as post_count FROM posts GROUP BY user_id) SELECT u.name, us.post_count FROM users u JOIN user_stats us ON u.id = us.user_id")
	
	f.Fuzz(func(t *testing.T, input string) {
		// Skip very long inputs
		if len(input) > 8000 {
			t.Skip("Input too long")
		}
		
		// Skip inputs with invalid UTF-8
		if !utf8.ValidString(input) {
			t.Skip("Invalid UTF-8")
		}
		
		// Skip inputs with too many nested levels (prevent stack overflow)
		if strings.Count(input, "(") > 50 || strings.Count(input, "SELECT") > 20 {
			t.Skip("Input too complex")
		}
		
		// Create parser
		parser, err := New(Options{MySQLServerVersion: "5.7.0"})
		if err != nil {
			t.Fatalf("Failed to create parser: %v", err)
		}
		
		// The parser should not panic on complex queries
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Parser panicked on complex query %q: %v", input, r)
			}
		}()
		
		// Parse the input - errors are expected for invalid syntax
		stmt, err := parser.Parse(input)
		if err != nil {
			return // Parsing errors are acceptable
		}
		
		if stmt != nil {
			// If parsing succeeded, test that we can convert back to string
			sqlStr := String(stmt)
			_ = sqlStr // Use the result
			
			// Test statement splitting for multi-statement inputs
			statements, _ := SplitStatement(input)
			_ = statements // Use the result
			
			// Test normalization
			_ = Normalize(input)
		}
	})
}