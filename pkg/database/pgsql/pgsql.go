package pgsql

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	_ "github.com/lib/pq"
	"adminer/pkg/database"
)

// Driver PostgreSQL 驱动实现
type Driver struct {
	db       *sql.DB
	dsn      string
	connMu   sync.RWMutex
	features database.Features
	lastID   int64
	affected int64
}

// New 创建新的PostgreSQL驱动实例
func New() database.Driver {
	return &Driver{
		features: database.Features{
			Transactions:     true,
			Savepoints:       true,
			Views:            true,
			Routines:         true,
			Triggers:         true,
			ForeignKeys:      true,
			TableOptions:     true,
			SelectCheckboxes: true,
			KillProcess:      true,
		},
	}
}

// Connect 连接到PostgreSQL服务器
func (d *Driver) Connect(ctx context.Context, server, username, password string) (*sql.DB, error) {
	// server格式可能是 host:port 或 host
	dsn := fmt.Sprintf("host=%s user=%s password=%s sslmode=disable", server, username, password)
	d.dsn = dsn

	db, err := sql.Open("postgres", dsn)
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
func (d *Driver) GetDatabases(ctx context.Context) ([]string, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	query := "SELECT datname FROM pg_database WHERE datistemplate = false ORDER BY datname"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var databases []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		// 跳过系统数据库
		if name != "postgres" && name != "template0" && name != "template1" {
			databases = append(databases, name)
		}
	}
	return databases, nil
}

// GetTables 获取表列表
func (d *Driver) GetTables(ctx context.Context, dbName string) ([]database.TableInfo, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	query := `SELECT table_name, table_type
			  FROM information_schema.tables
			  WHERE table_schema NOT IN ('information_schema', 'pg_catalog', 'pg_toast')
			  AND table_catalog = $1
			  ORDER BY table_name`

	rows, err := db.QueryContext(ctx, query, dbName)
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
		t.IsView = tableType == "VIEW"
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
		Name: tableName,
	}

	// 获取列信息
	colsQuery := `SELECT column_name, data_type, character_maximum_length,
				  is_nullable, column_default, udt_name, collation_name
				  FROM information_schema.columns
				  WHERE table_catalog = $1 AND table_name = $2
				  ORDER BY ordinal_position`

	colsRows, err := db.QueryContext(ctx, colsQuery, dbName, tableName)
	if err != nil {
		return nil, err
	}
	defer colsRows.Close()

	for colsRows.Next() {
		var col database.ColumnDef
		var dataType sql.NullString
		var maxLength sql.NullInt64
		var nullable, defaultVal, udtName, collation sql.NullString

		err := colsRows.Scan(&col.Name, &dataType, &maxLength, &nullable, &defaultVal, &udtName, &collation)
		if err != nil {
			return nil, err
		}

		col.Type = dataType.String
		if maxLength.Valid {
			l := int(maxLength.Int64)
			col.Length = &l
		}
		col.Nullable = nullable.String == "YES"

		// PostgreSQL的SERIAL类型表示自增
		if strings.HasPrefix(udtName.String, "int") && strings.Contains(defaultVal.String, "nextval") {
			col.AutoIncrement = true
			defaultVal.String = "" // 清除默认值中的nextval
		}

		if defaultVal.Valid {
			col.Default = defaultVal.String
		}
		col.Collation = collation.String
		schema.Columns = append(schema.Columns, col)
	}

	// 获取索引信息
	idxQuery := `SELECT indexname, indexdef
				  FROM pg_indexes
				  WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
				  AND tablename = $1`

	idxRows, err := db.QueryContext(ctx, idxQuery, tableName)
	if err != nil {
		return nil, err
	}
	defer idxRows.Close()

	for idxRows.Next() {
		var indexName, indexDef string

		if err := idxRows.Scan(&indexName, &indexDef); err != nil {
			return nil, err
		}

		// 解析列名
		re := regexp.MustCompile(`\(([^)]+)\)`)
		matches := re.FindStringSubmatch(indexDef)
		if len(matches) > 1 {
			colsStr := matches[1]
			cols := strings.Split(colsStr, ",")
			for i := range cols {
				cols[i] = strings.TrimSpace(cols[i])
			}

			idxType := "INDEX"
			if indexName == tableName + "_pkey" {
				idxType = "PRIMARY"
			} else if strings.Contains(indexDef, "UNIQUE") {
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
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	// PostgreSQL需要通过搜索路径来指定数据库
	_, err := db.ExecContext(ctx, "SET search_path TO public")
	if err != nil {
		return nil, err
	}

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
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	if dbName != "" {
		_, err := db.ExecContext(ctx, "SET search_path TO public")
		if err != nil {
			return nil, err
		}
	}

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
		strings.HasPrefix(upperQuery, "SHOW") ||
		strings.HasPrefix(upperQuery, "DESCRIBE") ||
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
	}

	return result, nil
}

// CreateDatabase 创建数据库
func (d *Driver) CreateDatabase(ctx context.Context, dbName string) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	_, err := db.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s ENCODING 'UTF8'", d.Quote(dbName)))
	return err
}

// DropDatabase 删除数据库
func (d *Driver) DropDatabase(ctx context.Context, dbName string) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	_, err := db.ExecContext(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s", d.Quote(dbName)))
	return err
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
			if strings.Contains(col.Type, "int") || strings.Contains(col.Type, "serial") {
				colDef = d.Quote(col.Name) + " " + strings.Replace(col.Type, "int", "serial", 1)
			}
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

	_, err := db.ExecContext(ctx, fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY", d.Quote(tableName)))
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
		placeholders = append(placeholders, "$"+strconv.Itoa(len(values)+1))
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
	// PostgreSQL需要通过RETURNING子句获取自增ID
	return d.affected, nil
}

// Update 更新数据
func (d *Driver) Update(ctx context.Context, dbName, tableName string, where map[string]interface{}, data map[string]interface{}) (int64, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	var sets []string
	var values []interface{}
	for col, val := range data {
		sets = append(sets, d.Quote(col)+" = $"+strconv.Itoa(len(values)+1))
		values = append(values, val)
	}

	var whereClause []string
	for col, val := range where {
		whereClause = append(whereClause, d.Quote(col)+" = $"+strconv.Itoa(len(values)+1))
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
		whereClause = append(whereClause, d.Quote(col)+" = $"+strconv.Itoa(len(values)+1))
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
			return "true"
		}
		return "false"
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
	if err := db.QueryRowContext(ctx, "SELECT version()").Scan(&version); err == nil {
		// 提取版本号
		re := regexp.MustCompile(`PostgreSQL (\d+\.\d+)`)
		matches := re.FindStringSubmatch(version)
		if len(matches) > 1 {
			info.Version = "PostgreSQL " + matches[1]
		} else {
			info.Version = version
		}
	}

	var encoding string
	if err := db.QueryRowContext(ctx, "SHOW server_encoding").Scan(&encoding); err == nil {
		info.Charset = encoding
	}

	return info, nil
}

// GetProcessList 获取进程列表
func (d *Driver) GetProcessList(ctx context.Context) ([]database.ProcessInfo, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	query := `SELECT pid, usename, client_addr, datname, state, state_changed, query
			  FROM pg_stat_activity
			  WHERE pid != pg_backend_pid()
			  ORDER BY pid`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var processes []database.ProcessInfo
	for rows.Next() {
		var p database.ProcessInfo
		var db, state, info sql.NullString
		var host sql.NullString
		var stateChanged sql.NullTime

		if err := rows.Scan(&p.ID, &p.User, &host, &db, &state, &stateChanged, &info); err != nil {
			return nil, err
		}
		p.Host = host.String
		p.DB = db.String
		p.State = state.String
		p.Info = info.String
		processes = append(processes, p)
	}
	return processes, nil
}

// KillProcess 终止进程
func (d *Driver) KillProcess(ctx context.Context, processID int64) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	_, err := db.ExecContext(ctx, fmt.Sprintf("SELECT pg_terminate_backend(%d)", processID))
	return err
}

// GetVariables 获取系统变量
func (d *Driver) GetVariables(ctx context.Context) (map[string]string, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	query := "SELECT name, setting FROM pg_settings"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	variables := make(map[string]string)
	for rows.Next() {
		var name, value string
		if err := rows.Scan(&name, &value); err != nil {
			return nil, err
		}
		variables[name] = value
	}
	return variables, nil
}

// SupportFeatures 返回支持的功能
func (d *Driver) SupportFeatures() database.Features {
	return d.features
}

func init() {
	database.Register("pgsql", New)
	database.Register("postgresql", New)
	database.Register("postgres", New)
}
