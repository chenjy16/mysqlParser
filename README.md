# MySQL Parser

高性能 MySQL 语法解析器，专注于 SQL 语句解析、表提取、聚合检测和查询分析。

## 🚀 项目概述

本项目是一个专门为 MySQL 数据库设计的 SQL 解析器，采用手写词法分析器和递归下降解析器架构，提供高性能的 SQL 语句解析和分析能力。项目基于SQL Parser 进行优化和扩展，增加了表提取、聚合检测、查询复杂度分析等实用功能。

### ✨ 核心特性

- 🚀 **高性能解析**: 基于手写词法分析器和递归下降解析器，性能优异
- 🎯 **MySQL 兼容**: 支持 MySQL 5.6/5.7 完整语法，部分 8.x 特性
- 🔧 **完整 AST**: 提供完整的抽象语法树结构
- 📊 **多语句支持**: 支持解析和分割多条 SQL 语句
- 🛠️ **实用工具**: 内置注释清理、SQL 规范化等实用功能
- 💾 **内存优化**: 最小化内存分配，适合高并发场景
- 🧪 **全面测试**: 包含单元测试和性能基准测试
- 📈 **查询分析**: 提供表分析、聚合检测、复杂度评估等功能

## 📋 MySQL 版本支持详情

### MySQL 5.6.x - ✅ 完全支持

| 功能类别 | 支持状态 | 具体功能 |
|---------|---------|----------|
| **DML 语句** | ✅ 完全支持 | SELECT, INSERT, UPDATE, DELETE |
| **基础查询** | ✅ 完全支持 | WHERE, ORDER BY, LIMIT, GROUP BY, HAVING |
| **JOIN 查询** | ✅ 完全支持 | INNER JOIN, LEFT JOIN, RIGHT JOIN, CROSS JOIN |
| **子查询** | ✅ 完全支持 | WHERE 子查询, SELECT 列表子查询, FROM 子查询 |
| **聚合函数** | ✅ 完全支持 | COUNT, SUM, AVG, MIN, MAX, GROUP_CONCAT |
| **表达式** | ✅ 完全支持 | 算术表达式, 比较操作符, 逻辑操作符, CASE WHEN |
| **DDL 语句** | ⚠️ 基础支持 | CREATE TABLE, ALTER TABLE, DROP TABLE |
| **索引操作** | ⚠️ 基础支持 | CREATE INDEX, DROP INDEX |

### MySQL 5.7.x - ✅ 完全支持（推荐版本）

| 功能类别 | 支持状态 | 具体功能 |
|---------|---------|----------|
| **5.6 所有功能** | ✅ 完全支持 | 继承 5.6 所有支持的功能 |
| **JSON 数据类型** | ⚠️ 基础支持 | JSON 列定义, 基础 JSON 函数 |
| **生成列** | ⚠️ 基础支持 | Generated Columns, Virtual Columns |
| **窗口函数** | ❌ 不支持 | ROW_NUMBER, RANK, DENSE_RANK 等 |
| **CTE** | ❌ 不支持 | WITH 子句 |

### MySQL 8.0.x - ⚠️ 部分支持

| 功能类别 | 支持状态 | 具体功能 |
|---------|---------|----------|
| **基础语法** | ✅ 完全支持 | 所有 5.7 支持的基础功能 |
| **窗口函数** | ⚠️ 基础支持 | 语法解析支持，分析功能有限 |
| **CTE** | ⚠️ 基础支持 | WITH 子句基础语法解析 |
| **递归查询** | ❌ 不支持 | 递归 CTE |
| **新增函数** | ❌ 不支持 | 8.0 新增的内置函数 |
| **角色和权限** | ❌ 不支持 | 新的权限管理语法 |

## 🎯 SQL 解析和提取功能列表

### ✅ 完全支持的 SQL 语句类型

#### DML (数据操作语言)
```sql
-- SELECT 查询（包括复杂查询）
SELECT u.id, u.name, COUNT(o.id) as order_count
FROM users u
LEFT JOIN orders o ON u.id = o.user_id
WHERE u.active = 1
GROUP BY u.id, u.name
HAVING COUNT(o.id) > 5
ORDER BY order_count DESC
LIMIT 10;

-- INSERT 语句（包括批量插入）
INSERT INTO users (name, email) VALUES ('John', 'john@example.com');
INSERT INTO users (name, email) SELECT name, email FROM temp_users;

-- UPDATE 语句（包括多表更新）
UPDATE users SET last_login = NOW() WHERE id = 1;
UPDATE users u JOIN orders o ON u.id = o.user_id SET u.total_orders = o.count;

-- DELETE 语句（包括多表删除）
DELETE FROM users WHERE inactive_days > 365;
DELETE u FROM users u JOIN inactive_list i ON u.id = i.user_id;
```

#### 事务控制语句
```sql
-- 开始事务
BEGIN;

-- 提交事务
COMMIT;

-- 回滚事务
ROLLBACK;

-- 事务示例
BEGIN;
INSERT INTO users (name, email) VALUES ('Alice', 'alice@example.com');
UPDATE users SET last_login = NOW() WHERE name = 'Alice';
COMMIT;
```

#### 子查询支持
```sql
-- WHERE 子查询
SELECT * FROM users WHERE id IN (SELECT user_id FROM orders);
SELECT * FROM users WHERE EXISTS (SELECT 1 FROM orders WHERE user_id = users.id);

-- SELECT 列表中的子查询
SELECT id, name, (SELECT COUNT(*) FROM orders WHERE user_id = users.id) as order_count FROM users;

-- FROM 子查询
SELECT * FROM (SELECT user_id, COUNT(*) as cnt FROM orders GROUP BY user_id) t WHERE cnt > 5;

-- 嵌套子查询
SELECT * FROM users WHERE id IN (
    SELECT user_id FROM orders WHERE product_id IN (
        SELECT id FROM products WHERE category = 'electronics'
    )
);
```

#### JOIN 查询支持
```sql
-- INNER JOIN
SELECT u.name, o.total FROM users u INNER JOIN orders o ON u.id = o.user_id;

-- LEFT JOIN
SELECT u.name, COALESCE(o.total, 0) FROM users u LEFT JOIN orders o ON u.id = o.user_id;

-- RIGHT JOIN
SELECT u.name, o.total FROM users u RIGHT JOIN orders o ON u.id = o.user_id;

-- 多表 JOIN
SELECT u.name, o.total, p.name as product_name
FROM users u
JOIN orders o ON u.id = o.user_id
JOIN products p ON o.product_id = p.id;
```

#### 聚合函数支持
```sql
-- 基础聚合函数
SELECT COUNT(*), SUM(amount), AVG(price), MIN(date), MAX(date) FROM orders;

-- GROUP BY 和 HAVING
SELECT category, COUNT(*), AVG(price)
FROM products
GROUP BY category
HAVING COUNT(*) > 10 AND AVG(price) > 100;

-- 复杂聚合查询
SELECT 
    YEAR(order_date) as year,
    MONTH(order_date) as month,
    COUNT(*) as order_count,
    SUM(total_amount) as total_revenue
FROM orders
WHERE order_date >= '2023-01-01'
GROUP BY YEAR(order_date), MONTH(order_date)
ORDER BY year DESC, month DESC;
```

### ⚠️ 部分支持的功能

#### DDL 语句（基础支持）
```sql
-- CREATE TABLE（基础语法）
CREATE TABLE users (
    id INT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ALTER TABLE（基础操作）
ALTER TABLE users ADD COLUMN phone VARCHAR(20);
ALTER TABLE users DROP COLUMN phone;
ALTER TABLE users MODIFY COLUMN name VARCHAR(150);

-- CREATE INDEX
CREATE INDEX idx_user_email ON users(email);
CREATE INDEX idx_user_name_email ON users(name, email);
```

#### 窗口函数（MySQL 8.0，基础语法支持）
```sql
-- 基础窗口函数（语法解析支持）
SELECT 
    id, name, salary,
    ROW_NUMBER() OVER (ORDER BY salary DESC) as rank,
    RANK() OVER (PARTITION BY department ORDER BY salary DESC) as dept_rank
FROM employees;
```

### ❌ 当前不支持的功能

- 存储过程和函数定义
- 触发器语法
- 视图创建和管理
- 外键约束的完整语法
- 分区表的高级语法
- 用户和权限管理语句
- 复制相关语句

## 🔧 查询分析功能

### 表分析功能
```go
// 提取查询中涉及的所有表
tables := sqlparser.ExtractAllTables(stmt)

// 分析表使用情况
analysis := sqlparser.AnalyzeTables(stmt)
fmt.Printf("表数量: %d\n", analysis.TableCount)
fmt.Printf("包含JOIN: %v\n", analysis.HasJoins)
fmt.Printf("包含子查询: %v\n", analysis.HasSubqueries)
```

### 聚合分析功能
```go
// 分析聚合函数使用
aggAnalysis := sqlparser.AnalyzeAggregation(stmt)
fmt.Printf("包含聚合函数: %v\n", aggAnalysis.HasAggregation)
fmt.Printf("聚合函数列表: %v\n", aggAnalysis.AggregateFunctions)
fmt.Printf("包含GROUP BY: %v\n", aggAnalysis.HasGroupBy)
fmt.Printf("包含HAVING: %v\n", aggAnalysis.HasHaving)
```

### 查询复杂度分析
```go
// 分析查询复杂度
complexity := sqlparser.AnalyzeComplexity(stmt)
fmt.Printf("复杂度等级: %s\n", complexity.Level)
fmt.Printf("复杂度分数: %d\n", complexity.Score)
fmt.Printf("复杂度因子: %v\n", complexity.Factors)
```

## 🚀 快速开始

### 安装

```bash
go mod init your-project
go get mysql-parser/sqlparser
```

### 基本使用

```go
package main

import (
    "fmt"
    "log"
    "mysql-parser/sqlparser"
)

func main() {
    // 创建解析器
    parser, err := sqlparser.New(sqlparser.Options{
        MySQLServerVersion: "5.7.0",
        TruncateUILen:      512,
        TruncateErrLen:     1024,
    })
    if err != nil {
        log.Fatal(err)
    }

    // 解析 SQL 语句
    sql := `SELECT u.id, u.name, COUNT(o.id) as order_count
             FROM users u
             LEFT JOIN orders o ON u.id = o.user_id
             WHERE u.active = 1
             GROUP BY u.id, u.name
             HAVING COUNT(o.id) > 5
             ORDER BY order_count DESC
             LIMIT 10`
    
    stmt, err := parser.Parse(sql)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("解析成功: %T\n", stmt)
    
    // 提取表名
    tables := sqlparser.ExtractAllTables(stmt)
    fmt.Printf("涉及的表: %v\n", tables)
    
    // 分析查询
    tableAnalysis := sqlparser.AnalyzeTables(stmt)
    aggAnalysis := sqlparser.AnalyzeAggregation(stmt)
    complexity := sqlparser.AnalyzeComplexity(stmt)
    
    fmt.Printf("表分析: %+v\n", tableAnalysis)
    fmt.Printf("聚合分析: %+v\n", aggAnalysis)
    fmt.Printf("复杂度分析: %+v\n", complexity)
}
```

### 高级用法

```go
// 解析带绑定变量的 SQL
stmt, bindVars, err := parser.Parse2(sql)

// 解析表达式
expr, err := parser.ParseExpr("id + 1")

// 实用工具函数
cleanSQL := sqlparser.StripComments(sqlWithComments)
statements, err := sqlparser.SplitStatement(multiSQL)
normalizedSQL := sqlparser.Normalize(sql)

// 检查语句类型
if sqlparser.IsDML(sql) {
    fmt.Println("这是一个 DML 语句")
}

stmtType := sqlparser.GetStatementType(sql)
fmt.Printf("语句类型: %s\n", stmtType)
```

## 🏗️ 架构设计

### 核心组件

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Tokenizer     │───▶│     Parser      │───▶│   AST Nodes     │
│  (词法分析器)    │    │   (语法分析器)   │    │  (抽象语法树)    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
        │                       │                       │
        ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│     Tokens      │    │   Statements    │    │  Query Analysis │
│   (词法单元)     │    │    (语句)       │    │   (查询分析)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 主要文件结构

```
sqlparser/
├── ast.go                  # AST 基础接口和结构
├── ast_nodes.go            # 具体的 AST 节点定义
├── ast_clone.go            # AST 节点克隆功能
├── ast_visit.go            # AST 遍历功能
├── tokenizer.go            # 词法分析器实现
├── parser.go               # 基础语法分析器
├── enhanced_parser.go      # 增强语法分析器
├── parse.go                # 解析入口和工具函数
├── query_analysis.go       # 查询分析功能
├── bind_vars.go            # 绑定变量处理
├── parser_test.go          # 单元测试
├── benchmark_test.go       # 性能基准测试
└── query_analysis_test.go  # 查询分析测试
```

## 📊 性能基准

在 Apple M4 处理器上的性能测试结果：

```
BenchmarkParser_ParseSimpleSelect-10     5,043,453    226.0 ns/op    432 B/op    11 allocs/op
BenchmarkParser_ParseComplexSelect-10    9,457,158    119.5 ns/op
BenchmarkParser_ParseInsert-10          11,733,908    100.2 ns/op
BenchmarkParser_ParseUpdate-10          11,684,692    104.7 ns/op
BenchmarkParser_ParseDelete-10           7,014,723    166.3 ns/op
BenchmarkTokenizer_Scan-10               3,200,284    372.1 ns/op     40 B/op     5 allocs/op
```

### 性能特点

- ⚡ **极快解析速度**: 简单 SELECT 语句 ~226ns
- 💾 **低内存占用**: 每次解析仅 432B 内存分配
- 🔄 **高并发友好**: 最少 11 次内存分配
- 📈 **线性扩展**: 复杂查询性能依然优异

## 🧪 测试和示例

### 运行单元测试

```bash
go test ./sqlparser -v
```

### 运行性能基准测试

```bash
go test -bench=. ./sqlparser
```

### 运行示例程序

```bash
# 运行所有示例
go run examples/run_all_examples.go

# 运行特定示例
go run examples/basic_queries/simple_select.go
go run examples/aggregation/aggregate_functions.go
go run examples/joins/join_queries.go
go run examples/subqueries/subquery_examples.go
go run examples/complex_queries/advanced_examples.go
go run examples/ddl_statements/ddl_examples.go
go run examples/performance/optimization_examples.go
```

## 🎯 AST 节点类型

### 语句节点
- `Select` - SELECT 语句
- `Insert` - INSERT 语句
- `Update` - UPDATE 语句
- `Delete` - DELETE 语句
- `CreateTable` - CREATE TABLE 语句
- `AlterTable` - ALTER TABLE 语句
- `DropTable` - DROP TABLE 语句

### 表达式节点
- `ColName` - 列名
- `Literal` - 字面量
- `NullVal` - NULL 值
- `BinaryExpr` - 二元表达式
- `UnaryExpr` - 一元表达式
- `FuncExpr` - 函数调用
- `Subquery` - 子查询
- `CaseExpr` - CASE 表达式
- `StarExpr` - 星号表达式 (*)

### 表节点
- `AliasedTableExpr` - 带别名的表
- `TableName` - 表名
- `JoinTableExpr` - JOIN 表达式
- `ParenTableExpr` - 括号表表达式

### 子句节点
- `Where` - WHERE 子句
- `OrderBy` - ORDER BY 子句
- `GroupBy` - GROUP BY 子句
- `Having` - HAVING 子句
- `Limit` - LIMIT 子句






### 选择建议

| 需求场景 | 推荐选择 | 理由 |
|---------|---------|------|
| **SQL 分析工具开发** | 本项目 | 轻量、快速、易集成 |
| **代码质量检查** | 本项目 | 专注解析，性能优异 |
| **教学和学习** | 本项目 | 代码清晰，易于理解 |
| **企业级数据库** | TiDB | 完整解决方案 |
| **MySQL 替换** | TiDB | 高兼容性，平滑迁移 |
| **分布式场景** | TiDB | 原生分布式架构 |

## 🤝 贡献指南

我们欢迎社区贡献！请遵循以下步骤：

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 开启 Pull Request

### 开发指南

- 遵循 Go 代码规范
- 添加适当的测试用例
- 更新相关文档
- 确保所有测试通过
- 添加性能基准测试（如适用）

### 代码风格

- 使用 `gofmt` 格式化代码
- 遵循 Go 命名约定
- 添加适当的注释
- 保持函数简洁，单一职责

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🙏 致谢

- [Vitess](https://vitess.io/) - 提供了优秀的 SQL 解析器架构参考
- [MySQL](https://www.mysql.com/) - 官方 SQL 语法规范


## 📞 联系方式

如有问题或建议，请通过以下方式联系：

- 提交 Issue: [GitHub Issues](https://github.com/your-repo/mysql-parser/issues)
- 发起 Discussion: [GitHub Discussions](https://github.com/your-repo/mysql-parser/discussions)



## 🔮 未来规划

### 短期目标（1-3个月）
- 完善 MySQL 8.0 窗口函数支持
- 增强 CTE（公用表表达式）解析
- 优化复杂查询的解析性能
- 添加更多查询优化分析功能

### 中期目标（3-6个月）
- 支持存储过程和函数的基础解析
- 增加 SQL 格式化和美化功能
- 实现查询重写和优化建议
- 支持更多 MySQL 8.0 新特性

### 长期目标（6个月以上）
- 支持其他数据库方言（PostgreSQL, SQLite）
- 实现 SQL 执行计划分析
- 添加 Web 界面和 API 服务
- 集成到更多开发工具和 IDE

---

**注意**: 本项目仍在积极开发中，API 可能会有变化。建议在生产环境使用前进行充分测试。

**版本**: v1.0.0  
**最后更新**: 2024年12月  
**维护状态**: 积极维护中