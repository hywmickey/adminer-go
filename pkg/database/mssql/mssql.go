package mssql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"

	_ "github.com/microsoft/go-mssqldb"
	"adminer/pkg/database"
)

// Driver MSSQL 驱动实现
type Driver struct {
	db       *sql.DB
	dsn      string
	connMu   sync.RWMutex
	features database.Features
	lastID   int64
	affected int64
}

// New 创建新的MSSQL驱动实例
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

// Connect 连接到MSSQL服务器
func (d *Driver) Connect(ctx context.Context, server, username, password string) (*sql.DB, error) {
	// server格式可能是 host:port 或 host,port
	dsn := fmt.Sprintf("sqlserver://%s:%s@%s?database=master", username, password, server)
	d.dsn = dsn

	db, err := sql.Open("mssql", dsn)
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

	query := "SELECT name FROM sys.databases WHERE database_id > 4 ORDER BY name"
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
		databases = append(databases, name)
	}
	return databases, nil
}

// GetTables 获取表列表
func (d *Driver) GetTables(ctx context.Context, dbName string) ([]database.TableInfo, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	query := `SELECT TABLE_NAME, TABLE_TYPE
			  FROM INFORMATION_SCHEMA.TABLES
			  WHERE TABLE_CATALOG = ?
			  ORDER BY TABLE_NAME`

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
	colsQuery := `SELECT COLUMN_NAME, DATA_TYPE, CHARACTER_MAXIMUM_LENGTH,
				  IS_NULLABLE, COLUMN_DEFAULT, COLLATION_NAME
				  FROM INFORMATION_SCHEMA.COLUMNS
				  WHERE TABLE_CATALOG = ? AND TABLE_NAME = ?
				  ORDER BY ORDINAL_POSITION`

	colsRows, err := db.QueryContext(ctx, colsQuery, dbName, tableName)
	if err != nil {
		return nil, err
	}
	defer colsRows.Close()

	for colsRows.Next() {
		var col database.ColumnDef
		var dataType sql.NullString
		var maxLength sql.NullInt64
		var nullable, defaultVal, collation sql.NullString

		err := colsRows.Scan(&col.Name, &dataType, &maxLength, &nullable, &defaultVal, &collation)
		if err != nil {
			return nil, err
		}

		col.Type = dataType.String
		if maxLength.Valid {
			l := int(maxLength.Int64)
			col.Length = &l
		}
		col.Nullable = nullable.String == "YES"

		if defaultVal.Valid {
			col.Default = defaultVal.String
		}
		col.Collation = collation.String
		schema.Columns = append(schema.Columns, col)
	}

	// 获取索引信息
	idxQuery := `SELECT i.name, i.type_desc, c.name
				  FROM sys.indexes i
				  INNER JOIN sys.tables t ON i.object_id = t.object_id
				  INNER JOIN sys.index_columns ic ON i.object_id = ic.object_id AND i.index_id = ic.index_id
				  INNER JOIN sys.columns c ON ic.object_id = c.object_id AND ic.column_id = c.column_id
				  WHERE t.name = ?
				  ORDER BY i.name, ic.key_ordinal`

	idxRows, err := db.QueryContext(ctx, idxQuery, tableName)
	if err != nil {
		return nil, err
	}
	defer idxRows.Close()

	indexMap := make(map[string]*database.IndexDef)
	for idxRows.Next() {
		var indexName, indexType, colName string

		if err := idxRows.Scan(&indexName, &indexType, &colName); err != nil {
			return nil, err
		}

		if _, ok := indexMap[indexName]; !ok {
			idxType := "INDEX"
			if indexType == "PRIMARY_KEY_CONSTRAINT" {
				idxType = "PRIMARY"
			} else if indexType == "UNIQUE_CONSTRAINT" {
				idxType = "UNIQUE"
			}
			indexMap[indexName] = &database.IndexDef{
				Name:    indexName,
				Type:    idxType,
				Columns: []string{},
			}
		}
		indexMap[indexName].Columns = append(indexMap[indexName].Columns, colName)
	}

	for _, idx := range indexMap {
		schema.Indexes = append(schema.Indexes, *idx)
	}

	return schema, nil
}

// SelectData 查询表数据
func (d *Driver) SelectData(ctx context.Context, dbName, tableName string, offset, limit int) (*database.QueryResult, error) {
	query := fmt.Sprintf("SELECT * FROM %s", d.Quote(tableName))
	if limit > 0 {
		query += fmt.Sprintf(" ORDER BY (SELECT NULL) OFFSET %d ROWS FETCH NEXT %d ROWS ONLY", offset, limit)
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
		strings.HasPrefix(upperQuery, "EXEC") ||
		strings.HasPrefix(upperQuery, "EXECUTE") ||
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

	_, err := db.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s", d.Quote(dbName)))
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
			colDef += " IDENTITY(1,1)"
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

	_, err := db.ExecContext(ctx, fmt.Sprintf("TRUNCATE TABLE %s", d.Quote(tableName)))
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
	// MSSQL需要使用SELECT @@IDENTITY获取最后插入的ID
	var lastID int64
	db.QueryRowContext(ctx, "SELECT @@IDENTITY").Scan(&lastID)
	d.lastID = lastID
	return lastID, nil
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
	return "[" + strings.ReplaceAll(name, "]", "]]") + "]"
}

// QuoteValue 引用值
func (d *Driver) QuoteValue(value interface{}) string {
	if value == nil {
		return "NULL"
	}
	switch v := value.(type) {
	case string:
		// MSSQL使用单引号转义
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
	if err := db.QueryRowContext(ctx, "SELECT @@VERSION").Scan(&version); err == nil {
		info.Version = version
	}

	var collation string
	if err := db.QueryRowContext(ctx, "SELECT SERVERPROPERTY('Collation')").Scan(&collation); err == nil {
		info.Collation = collation
	}

	return info, nil
}

// GetProcessList 获取进程列表
func (d *Driver) GetProcessList(ctx context.Context) ([]database.ProcessInfo, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	query := `SELECT spid, loginame, hostname, db_name(dbid) AS dbname, cmd, cpu, status, sql_handle
			  FROM sysprocesses
			  WHERE spid > 50
			  ORDER BY spid`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var processes []database.ProcessInfo
	for rows.Next() {
		var p database.ProcessInfo
		var db, cmd, state, host, user sql.NullString
		var cpu int

		if err := rows.Scan(&p.ID, &user, &host, &db, &cmd, &cpu, &state, new([]byte)); err != nil {
			return nil, err
		}
		p.Host = host.String
		p.DB = db.String
		p.Command = cmd.String
		p.State = state.String
		p.Time = int64(cpu)
		processes = append(processes, p)
	}
	return processes, nil
}

// KillProcess 终止进程
func (d *Driver) KillProcess(ctx context.Context, processID int64) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	_, err := db.ExecContext(ctx, fmt.Sprintf("KILL %d", processID))
	return err
}

// GetVariables 获取系统变量
func (d *Driver) GetVariables(ctx context.Context) (map[string]string, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	variables := make(map[string]string)

	// 获取配置选项
	query := `SELECT name, value FROM sys.configurations ORDER BY name`
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var name, value string
		if err := rows.Scan(&name, &value); err == nil {
			variables[name] = value
		}
	}

	return variables, nil
}

// SupportFeatures 返回支持的功能
func (d *Driver) SupportFeatures() database.Features {
	return d.features
}

func init() {
	database.Register("mssql", New)
}
