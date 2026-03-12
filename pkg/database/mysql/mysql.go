package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	_ "github.com/go-sql-driver/mysql"
	"adminer/pkg/database"
)

// Driver MySQL 驱动实现
type Driver struct {
	db       *sql.DB
	dsn      string
	connMu   sync.RWMutex
	features database.Features
	lastID   int64
	affected int64
}

// New 创建新的MySQL驱动实例
func New() database.Driver {
	return &Driver{
		features: database.Features{
			Transactions:     true,
			Savepoints:       true,
			Views:            true,
			Routines:         true,
			Triggers:         true,
			Events:           true,
			ForeignKeys:      true,
			TableOptions:     true,
			SelectCheckboxes: true,
			KillProcess:      true,
		},
	}
}

// Connect 连接到MySQL服务器
func (d *Driver) Connect(ctx context.Context, server, username, password string) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/", username, password, server)
	d.dsn = dsn

	db, err := sql.Open("mysql", dsn+"?parseTime=true&multiStatements=true")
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

	query := "SHOW DATABASES"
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
		if name != "information_schema" && name != "mysql" && name != "performance_schema" && name != "sys" {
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

	query := `SELECT TABLE_NAME, ENGINE, TABLE_ROWS, DATA_LENGTH, TABLE_COMMENT, TABLE_TYPE
			  FROM information_schema.TABLES
			  WHERE TABLE_SCHEMA = ?
			  ORDER BY TABLE_NAME`

	rows, err := db.QueryContext(ctx, query, dbName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []database.TableInfo
	for rows.Next() {
		var t database.TableInfo
		var dataLen sql.NullInt64
		var rowsCount sql.NullInt64

		err := rows.Scan(&t.Name, &t.Engine, &rowsCount, &dataLen, &t.Comment, new(string))
		if err != nil {
			return nil, err
		}
		if rowsCount.Valid {
			t.Rows = rowsCount.Int64
		}
		if dataLen.Valid {
			t.DataLen = dataLen.Int64
		}
		t.IsView = t.Engine == "" // 视图没有Engine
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
	colsQuery := `SELECT COLUMN_NAME, COLUMN_TYPE, IS_NULLABLE, COLUMN_DEFAULT,
				  EXTRA, COLUMN_COMMENT, CHARACTER_SET_NAME, COLLATION_NAME
				  FROM information_schema.COLUMNS
				  WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
				  ORDER BY ORDINAL_POSITION`

	colsRows, err := db.QueryContext(ctx, colsQuery, dbName, tableName)
	if err != nil {
		return nil, err
	}
	defer colsRows.Close()

	for colsRows.Next() {
		var col database.ColumnDef
		var colType, nullable, extra, charset, collation sql.NullString
		var defaultVal interface{}

		err := colsRows.Scan(&col.Name, &colType, &nullable, &defaultVal,
			&extra, &col.Comment, &charset, &collation)
		if err != nil {
			return nil, err
		}

		col.Type, col.Length = parseColumnType(colType.String)
		col.Nullable = nullable.String == "YES"
		col.AutoIncrement = strings.Contains(extra.String, "auto_increment")
		col.Collation = collation.String
		schema.Columns = append(schema.Columns, col)
	}

	if err := colsRows.Err(); err != nil {
		return nil, err
	}

	// 获取索引信息
	idxQuery := `SELECT INDEX_NAME, NON_UNIQUE, COLUMN_NAME, SEQ_IN_INDEX
				  FROM information_schema.STATISTICS
				  WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
				  ORDER BY INDEX_NAME, SEQ_IN_INDEX`

	idxRows, err := db.QueryContext(ctx, idxQuery, dbName, tableName)
	if err != nil {
		return nil, err
	}
	defer idxRows.Close()

	indexMap := make(map[string]*database.IndexDef)
	for idxRows.Next() {
		var indexName, colName string
		var nonUnique int
		var seq int

		if err := idxRows.Scan(&indexName, &nonUnique, &colName, &seq); err != nil {
			return nil, err
		}

		if _, ok := indexMap[indexName]; !ok {
			idxType := "INDEX"
			if indexName == "PRIMARY" {
				idxType = "PRIMARY"
			} else if nonUnique == 0 {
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

	if err := idxRows.Err(); err != nil {
		return nil, err
	}

	for _, idx := range indexMap {
		schema.Indexes = append(schema.Indexes, *idx)
	}

	// 获取表信息
	tableQuery := `SELECT ENGINE, TABLE_COLLATION, TABLE_COMMENT
				   FROM information_schema.TABLES
				   WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?`

	var collation, engine, comment sql.NullString
	if err := db.QueryRowContext(ctx, tableQuery, dbName, tableName).Scan(&engine, &collation, &comment); err == nil {
		schema.Engine = engine.String
		if collation.Valid {
			parts := strings.Split(collation.String, "_")
			if len(parts) > 0 {
				schema.Charset = parts[0]
				schema.Collation = collation.String
			}
		}
		schema.Comment = comment.String
	}

	return schema, nil
}

// SelectData 查询表数据
func (d *Driver) SelectData(ctx context.Context, dbName, tableName string, offset, limit int) (*database.QueryResult, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	if err := d.useDatabase(ctx, db, dbName); err != nil {
		return nil, err
	}

	// 构建查询
	query := fmt.Sprintf("SELECT * FROM %s", d.Quote(tableName))
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
		if offset > 0 {
			query += fmt.Sprintf(" OFFSET %d", offset)
		}
	}

	result, err := d.executeQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	// 获取表结构以填充列注释
	schema, err := d.GetTableSchema(ctx, dbName, tableName)
	if err == nil {
		// 创建列名到注释的映射
		colComments := make(map[string]string)
		for _, col := range schema.Columns {
			colComments[col.Name] = col.Comment
		}
		// 填充列注释
		for i := range result.Columns {
			if comment, ok := colComments[result.Columns[i].Name]; ok {
				result.Columns[i].Comment = comment
			}
		}
	}

	return result, nil
}

// ExecuteSQL 执行SQL
func (d *Driver) ExecuteSQL(ctx context.Context, dbName, sqlText string) (*database.QueryResult, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	if dbName != "" {
		if err := d.useDatabase(ctx, db, dbName); err != nil {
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

	// 判断是否是SELECT查询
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
				Type: "text", // 需要从rows.ColumnTypes()获取更精确的类型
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
func (d *Driver) CreateDatabase(ctx context.Context, dbName string) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	_, err := db.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbName))
	return err
}

// DropDatabase 删除数据库
func (d *Driver) DropDatabase(ctx context.Context, dbName string) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	_, err := db.ExecContext(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS `%s`", dbName))
	return err
}

// CreateTable 创建表
func (d *Driver) CreateTable(ctx context.Context, dbName string, schema *database.TableSchema) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	if err := d.useDatabase(ctx, db, dbName); err != nil {
		return err
	}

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
			colDef += " AUTO_INCREMENT"
		}
		if col.Default != nil {
			if col.Default == "NULL" {
				colDef += " DEFAULT NULL"
			} else {
				colDef += " DEFAULT " + d.QuoteValue(col.Default)
			}
		}
		if col.Comment != "" {
			colDef += " COMMENT " + d.QuoteValue(col.Comment)
		}
		columns = append(columns, colDef)
	}

	// 主键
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
	if schema.Engine != "" {
		query += fmt.Sprintf("\n) ENGINE=%s DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci", schema.Engine)
	} else {
		query += "\n)"
	}
	if schema.Comment != "" {
		query += " COMMENT " + d.QuoteValue(schema.Comment)
	}

	_, err := db.ExecContext(ctx, query)
	return err
}

// DropTable 删除表
func (d *Driver) DropTable(ctx context.Context, dbName, tableName string) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	if err := d.useDatabase(ctx, db, dbName); err != nil {
		return err
	}

	_, err := db.ExecContext(ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s", d.Quote(tableName)))
	return err
}

// TruncateTable 清空表数据
func (d *Driver) TruncateTable(ctx context.Context, dbName, tableName string) error {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	if err := d.useDatabase(ctx, db, dbName); err != nil {
		return err
	}

	_, err := db.ExecContext(ctx, fmt.Sprintf("TRUNCATE TABLE %s", d.Quote(tableName)))
	return err
}

// Insert 插入数据
func (d *Driver) Insert(ctx context.Context, dbName, tableName string, data map[string]interface{}) (int64, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	if err := d.useDatabase(ctx, db, dbName); err != nil {
		return 0, err
	}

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

	if err := d.useDatabase(ctx, db, dbName); err != nil {
		return 0, err
	}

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

	if err := d.useDatabase(ctx, db, dbName); err != nil {
		return 0, err
	}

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
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// QuoteValue 引用值
func (d *Driver) QuoteValue(value interface{}) string {
	if value == nil {
		return "NULL"
	}
	switch v := value.(type) {
	case string:
		return "'" + strings.ReplaceAll(strings.ReplaceAll(v, "\\", "\\\\"), "'", "''") + "'"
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

	// 版本信息
	var version string
	if err := db.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err == nil {
		info.Version = version
	}

	// 字符集
	var charset, collation sql.NullString
	if err := db.QueryRowContext(ctx, "SHOW VARIABLES LIKE 'character_set_server'").Scan(new(string), &charset); err == nil {
		info.Charset = charset.String
	}
	if err := db.QueryRowContext(ctx, "SHOW VARIABLES LIKE 'collation_server'").Scan(new(string), &collation); err == nil {
		info.Collation = collation.String
	}

	// 连接数
	var connections int
	if err := db.QueryRowContext(ctx, "SHOW STATUS LIKE 'Threads_connected'").Scan(new(string), &connections); err == nil {
		info.Connections = connections
	}

	// 运行时间
	var uptime int
	if err := db.QueryRowContext(ctx, "SHOW STATUS LIKE 'Uptime'").Scan(new(string), &uptime); err == nil {
		info.Uptime = uptime
	}

	return info, nil
}

// GetProcessList 获取进程列表
func (d *Driver) GetProcessList(ctx context.Context) ([]database.ProcessInfo, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	query := "SELECT ID, USER, HOST, DB, COMMAND, TIME, STATE, INFO FROM information_schema.PROCESSLIST"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var processes []database.ProcessInfo
	for rows.Next() {
		var p database.ProcessInfo
		var db, state, info sql.NullString
		var command sql.NullString

		if err := rows.Scan(&p.ID, &p.User, &p.Host, &db, &command, &p.Time, &state, &info); err != nil {
			return nil, err
		}
		p.DB = db.String
		p.Command = command.String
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

	_, err := db.ExecContext(ctx, fmt.Sprintf("KILL %d", processID))
	return err
}

// GetVariables 获取系统变量
func (d *Driver) GetVariables(ctx context.Context) (map[string]string, error) {
	d.connMu.RLock()
	db := d.db
	d.connMu.RUnlock()

	query := "SHOW VARIABLES"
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

// useDatabase 切换数据库
func (d *Driver) useDatabase(ctx context.Context, db *sql.DB, dbName string) error {
	_, err := db.ExecContext(ctx, "USE "+d.Quote(dbName))
	return err
}

// parseColumnType 解析列类型
func parseColumnType(colType string) (typeName string, length *int) {
	// 匹配类型和长度，如: varchar(255), int(11), decimal(10,2)
	re := regexp.MustCompile(`^(\w+)(?:\((\d+)(?:,(\d+))?\))?`)
	matches := re.FindStringSubmatch(colType)
	if len(matches) > 1 {
		typeName = matches[1]
		if len(matches) > 2 && matches[2] != "" {
			l, _ := strconv.Atoi(matches[2])
			length = &l
		}
	}
	return
}

func init() {
	database.Register("mysql", New)
	database.Register("mariadb", New)
}
