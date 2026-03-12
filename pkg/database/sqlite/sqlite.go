package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"sync"

	_ "github.com/mattn/go-sqlite3"
	"adminer/pkg/database"
)

// Driver SQLite 驱动实现
type Driver struct {
	db       *sql.DB
	connMu   sync.RWMutex
	features database.Features
	lastID   int64
	affected int64
}

// New 创建新的SQLite驱动实例
func New() database.Driver {
	return &Driver{
		features: database.Features{
			Transactions:     true,
			Savepoints:       true,
			Views:            true,
			Triggers:         true,
			ForeignKeys:      true,
			SelectCheckboxes: true,
		},
	}
}

// Connect 连接到SQLite数据库
func (d *Driver) Connect(ctx context.Context, server, username, password string) (*sql.DB, error) {
	// SQLite不需要用户名密码，server参数即为数据库文件路径
	dsn := server

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	d.connMu.Lock()
	d.db = db
	d.connMu.Unlock()

	return db, nil
}

// Close 关闭数据库连接
func (d *Driver) Close() error {
	d.connMu.RLock()
	defer d.connMu.RUnlock()
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// GetDatabases 获取数据库列表
// SQLite每个文件就是一个数据库，返回当前数据库文件名
func (d *Driver) GetDatabases(ctx context.Context) ([]string, error) {
	return []string{"main"}, nil
}

// GetTables 获取表列表
func (d *Driver) GetTables(ctx context.Context, dbName string) ([]database.TableInfo, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	query := `SELECT name, type FROM sqlite_master
			  WHERE type IN ('table', 'view')
			  AND name NOT LIKE 'sqlite_%'
			  ORDER BY name`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []database.TableInfo
	for rows.Next() {
		var t database.TableInfo
		var tableType string

		if err := rows.Scan(&t.Name, &tableType); err != nil {
			return nil, err
		}
		t.IsView = tableType == "view"
		t.Engine = "SQLite"
		tables = append(tables, t)
	}
	return tables, nil
}

// GetTableSchema 获取表结构
func (d *Driver) GetTableSchema(ctx context.Context, dbName, tableName string) (*database.TableSchema, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	schema := &database.TableSchema{
		Name:    tableName,
		Engine:  "SQLite",
		Charset: "UTF-8",
	}

	// 获取CREATE TABLE语句并解析
	var createSQL string
	err := db.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type = 'table' AND name = ?", tableName).Scan(&createSQL)
	if err != nil {
		return nil, err
	}

	// 解析列
	re := regexp.MustCompile(`CREATE TABLE.*?\(([\s\S]+)\)`)
	matches := re.FindStringSubmatch(createSQL)
	if len(matches) > 1 {
		body := matches[1]

		// 分割定义
		lines := strings.Split(body, ",")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(strings.ToUpper(line), "CONSTRAINT") ||
			   strings.HasPrefix(strings.ToUpper(line), "PRIMARY KEY") ||
			   strings.HasPrefix(strings.ToUpper(line), "FOREIGN KEY") ||
			   strings.HasPrefix(strings.ToUpper(line), "UNIQUE") ||
			   strings.HasPrefix(strings.ToUpper(line), "CHECK") {
				continue
			}

			// 解析列定义
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				colName := strings.Trim(parts[0], `"[]`)
				colType := parts[1]

				col := database.ColumnDef{
					Name: colName,
					Type: colType,
				}

				// 检查属性
				lineUpper := strings.ToUpper(line)
				col.Nullable = !strings.Contains(lineUpper, "NOT NULL")
				col.AutoIncrement = strings.Contains(lineUpper, "AUTOINCREMENT") ||
				                   strings.Contains(lineUpper, "AUTO_INCREMENT")

				// 提取DEFAULT值
				defaultRe := regexp.MustCompile(`DEFAULT\s+([^\s,]+)`)
				if defaultMatch := defaultRe.FindStringSubmatch(line); len(defaultMatch) > 1 {
					col.Default = defaultMatch[1]
				}

				schema.Columns = append(schema.Columns, col)
			}
		}
	}

	// 获取索引信息
	idxQuery := `SELECT name, sql FROM sqlite_master
				  WHERE type = 'index' AND tbl_name = ?
				  AND name NOT LIKE 'sqlite_%'`

	idxRows, err := db.QueryContext(ctx, idxQuery, tableName)
	if err != nil {
		return nil, err
	}
	defer idxRows.Close()

	for idxRows.Next() {
		var indexName, indexSQL string
		if err := idxRows.Scan(&indexName, &indexSQL); err != nil {
			continue
		}

		// 解析列名
		re := regexp.MustCompile(`\(([^)]+)\)`)
		matches := re.FindStringSubmatch(indexSQL)
		if len(matches) > 1 {
			colsStr := matches[1]
			cols := strings.Split(colsStr, ",")
			for i := range cols {
				cols[i] = strings.TrimSpace(cols[i])
			}

			idxType := "INDEX"
			if strings.Contains(strings.ToUpper(indexSQL), "UNIQUE") {
				idxType = "UNIQUE"
			}

			schema.Indexes = append(schema.Indexes, database.IndexDef{
				Name:    indexName,
				Type:    idxType,
				Columns: cols,
			})
		}
	}

	return schema, nil
}

// SelectData 查询表数据
func (d *Driver) SelectData(ctx context.Context, dbName, tableName string, offset, limit int) (*database.QueryResult, error) {
	query := fmt.Sprintf("SELECT * FROM %s", d.Quote(tableName))
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
		if offset > 0 {
			query += fmt.Sprintf(" OFFSET %d", offset)
		}
	}

	return d.executeQuery(ctx, query)
}

// ExecuteSQL 执行SQL
func (d *Driver) ExecuteSQL(ctx context.Context, dbName, sqlText string) (*database.QueryResult, error) {
	return d.executeQuery(ctx, sqlText)
}

// executeQuery 执行查询
func (d *Driver) executeQuery(ctx context.Context, query string) (*database.QueryResult, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	result := &database.QueryResult{}

	upperQuery := strings.ToUpper(strings.TrimSpace(query))
	isSelect := strings.HasPrefix(upperQuery, "SELECT") ||
		strings.HasPrefix(upperQuery, "PRAGMA") ||
		strings.HasPrefix(upperQuery, "EXPLAIN")

	if isSelect {
		rows, err := db.QueryContext(ctx, query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		cols, err := rows.Columns()
		if err != nil {
			return nil, err
		}

		for _, col := range cols {
			result.Columns = append(result.Columns, database.ColumnInfo{
				Name: col,
				Type: "text",
			})
		}

		for rows.Next() {
			values := make([]interface{}, len(cols))
			valuePtrs := make([]interface{}, len(cols))
			for i := range values {
				valuePtrs[i] = &values[i]
			}

			if err := rows.Scan(valuePtrs...); err != nil {
				return nil, err
			}

			row := make(database.Row)
			for i, col := range cols {
				val := values[i]
				if b, ok := val.([]byte); ok {
					row[col] = string(b)
				} else {
					row[col] = val
				}
			}
			result.Rows = append(result.Rows, row)
		}
		result.RowCount = len(result.Rows)
	} else {
		r, err := db.ExecContext(ctx, query)
		if err != nil {
			return nil, err
		}

		result.Affected, _ = r.RowsAffected()
		d.affected = result.Affected

		lastID, _ := r.LastInsertId()
		result.LastInsert = lastID
		d.lastID = lastID
	}

	return result, nil
}

// CreateDatabase 创建数据库
// SQLite中创建数据库就是创建文件
func (d *Driver) CreateDatabase(ctx context.Context, dbName string) error {
	// SQLite通过创建新文件实现
	_, err := sql.Open("sqlite3", dbName+".db")
	return err
}

// DropDatabase 删除数据库
func (d *Driver) DropDatabase(ctx context.Context, dbName string) error {
	// SQLite需要删除文件，这里需要文件系统操作
	// 简化处理，实际实现需要os.Remove
	return fmt.Errorf("drop database not directly supported in SQLite")
}

// CreateTable 创建表
func (d *Driver) CreateTable(ctx context.Context, dbName string, schema *database.TableSchema) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	var columns []string
	var pks []string

	for _, col := range schema.Columns {
		colDef := d.Quote(col.Name) + " " + col.Type
		if col.Length != nil {
			colDef += fmt.Sprintf("(%d)", *col.Length)
		}
		if !col.Nullable {
			colDef += " NOT NULL"
		}
		if col.AutoIncrement {
			colDef += " AUTOINCREMENT"
		}
		if col.Default != nil && !col.AutoIncrement {
			if col.Default == "NULL" {
				colDef += " DEFAULT NULL"
			} else {
				colDef += " DEFAULT " + d.QuoteValue(col.Default)
			}
		}
		columns = append(columns, colDef)
	}

	for _, idx := range schema.Indexes {
		if idx.Type == "PRIMARY" {
			for _, col := range idx.Columns {
				pks = append(pks, d.Quote(col))
			}
			break
		}
	}

	query := fmt.Sprintf("CREATE TABLE %s (\n", d.Quote(schema.Name))
	query += strings.Join(columns, ",\n")
	if len(pks) > 0 {
		query += ",\nPRIMARY KEY (" + strings.Join(pks, ", ") + ")"
	}
	query += "\n)"

	_, err := db.ExecContext(ctx, query)
	return err
}

// DropTable 删除表
func (d *Driver) DropTable(ctx context.Context, dbName, tableName string) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	_, err := db.ExecContext(ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s", d.Quote(tableName)))
	return err
}

// TruncateTable 清空表数据
func (d *Driver) TruncateTable(ctx context.Context, dbName, tableName string) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	// SQLite使用DELETE + VACUUM
	_, err := db.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s", d.Quote(tableName)))
	return err
}

// Insert 插入数据
func (d *Driver) Insert(ctx context.Context, dbName, tableName string, data map[string]interface{}) (int64, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	var cols, placeholders []string
	var values []interface{}
	for col, val := range data {
		cols = append(cols, d.Quote(col))
		placeholders = append(placeholders, "?")
		values = append(values, val)
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		d.Quote(tableName),
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "))

	r, err := db.ExecContext(ctx, query, values...)
	if err != nil {
		return 0, err
	}

	d.affected, _ = r.RowsAffected()
	d.lastID, _ = r.LastInsertId()
	return d.lastID, nil
}

// Update 更新数据
func (d *Driver) Update(ctx context.Context, dbName, tableName string, where map[string]interface{}, data map[string]interface{}) (int64, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	var sets []string
	var values []interface{}
	for col, val := range data {
		sets = append(sets, d.Quote(col)+" = ?")
		values = append(values, val)
	}

	var whereClause []string
	for col, val := range where {
		whereClause = append(whereClause, d.Quote(col)+" = ?")
		values = append(values, val)
	}

	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s",
		d.Quote(tableName),
		strings.Join(sets, ", "),
		strings.Join(whereClause, " AND "))

	r, err := db.ExecContext(ctx, query, values...)
	if err != nil {
		return 0, err
	}

	d.affected, _ = r.RowsAffected()
	return d.affected, nil
}

// Delete 删除数据
func (d *Driver) Delete(ctx context.Context, dbName, tableName string, where map[string]interface{}) (int64, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	var whereClause []string
	var values []interface{}
	for col, val := range where {
		whereClause = append(whereClause, d.Quote(col)+" = ?")
		values = append(values, val)
	}

	query := fmt.Sprintf("DELETE FROM %s WHERE %s",
		d.Quote(tableName),
		strings.Join(whereClause, " AND "))

	r, err := db.ExecContext(ctx, query, values...)
	if err != nil {
		return 0, err
	}

	d.affected, _ = r.RowsAffected()
	return d.affected, nil
}

// GetLastInsertID 获取最后插入的ID
func (d *Driver) GetLastInsertID(ctx context.Context) (int64, error) {
	return d.lastID, nil
}

// GetAffectedRows 获取影响的行数
func (d *Driver) GetAffectedRows() int64 {
	return d.affected
}

// Quote 引用标识符
func (d *Driver) Quote(name string) string {
	// SQLite支持双引号、方括号、反引号
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// QuoteValue 引用值
func (d *Driver) QuoteValue(value interface{}) string {
	if value == nil {
		return "NULL"
	}
	switch v := value.(type) {
	case string:
		// 转义单引号
		escaped := strings.ReplaceAll(v, "'", "''")
		return "'" + escaped + "'"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return fmt.Sprintf("%v", v)
	case bool:
		if v {
			return "1"
		}
		return "0"
	default:
		return "'" + strings.ReplaceAll(fmt.Sprintf("%v", v), "'", "''") + "'"
	}
}

// GetServerInfo 获取服务器信息
func (d *Driver) GetServerInfo(ctx context.Context) (*database.ServerInfo, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	info := &database.ServerInfo{}

	var version string
	if err := db.QueryRowContext(ctx, "SELECT sqlite_version()").Scan(&version); err == nil {
		info.Version = "SQLite " + version
	}
	info.Charset = "UTF-8"

	return info, nil
}

// GetProcessList 获取进程列表
// SQLite不支持进程列表
func (d *Driver) GetProcessList(ctx context.Context) ([]database.ProcessInfo, error) {
	return nil, nil
}

// KillProcess 终止进程
// SQLite不支持
func (d *Driver) KillProcess(ctx context.Context, processID int64) error {
	return fmt.Errorf("kill process not supported in SQLite")
}

// GetVariables 获取系统变量
func (d *Driver) GetVariables(ctx context.Context) (map[string]string, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	variables := make(map[string]string)

	// 获取编译选项
	query := "PRAGMA compile_options"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var opt string
		if err := rows.Scan(&opt); err == nil {
			variables[opt] = "true"
		}
	}

	return variables, nil
}

// SupportFeatures 返回支持的功能
func (d *Driver) SupportFeatures() database.Features {
	return d.features
}

func init() {
	database.Register("sqlite", New)
	database.Register("sqlite3", New)
}
