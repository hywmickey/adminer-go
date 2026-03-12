package database

import (
	"context"
	"database/sql"
)

// Driver 定义数据库驱动接口
type Driver interface {
	// Connect 连接到数据库服务器
	Connect(ctx context.Context, server, username, password string) (*sql.DB, error)

	// Close 关闭数据库连接
	Close() error

	// GetDatabases 获取数据库列表
	GetDatabases(ctx context.Context) ([]string, error)

	// GetTables 获取指定数据库的表列表
	GetTables(ctx context.Context, dbName string) ([]TableInfo, error)

	// GetTableSchema 获取表结构信息
	GetTableSchema(ctx context.Context, dbName, tableName string) (*TableSchema, error)

	// SelectData 查询表数据
	SelectData(ctx context.Context, dbName, tableName string, offset, limit int) (*QueryResult, error)

	// ExecuteSQL 执行SQL语句
	ExecuteSQL(ctx context.Context, dbName, sqlText string) (*QueryResult, error)

	// CreateDatabase 创建数据库
	CreateDatabase(ctx context.Context, dbName string) error

	// DropDatabase 删除数据库
	DropDatabase(ctx context.Context, dbName string) error

	// CreateTable 创建表
	CreateTable(ctx context.Context, dbName string, schema *TableSchema) error

	// DropTable 删除表
	DropTable(ctx context.Context, dbName, tableName string) error

	// TruncateTable 清空表数据
	TruncateTable(ctx context.Context, dbName, tableName string) error

	// Insert 插入数据
	Insert(ctx context.Context, dbName, tableName string, data map[string]interface{}) (int64, error)

	// Update 更新数据
	Update(ctx context.Context, dbName, tableName string, where map[string]interface{}, data map[string]interface{}) (int64, error)

	// Delete 删除数据
	Delete(ctx context.Context, dbName, tableName string, where map[string]interface{}) (int64, error)

	// GetLastInsertID 获取最后插入的ID
	GetLastInsertID(ctx context.Context) (int64, error)

	// GetAffectedRows 获取影响的行数
	GetAffectedRows() int64

	// Quote 引用标识符（表名、列名等）
	Quote(name string) string

	// QuoteValue 引用值
	QuoteValue(value interface{}) string

	// GetServerInfo 获取服务器信息
	GetServerInfo(ctx context.Context) (*ServerInfo, error)

	// GetProcessList 获取进程列表
	GetProcessList(ctx context.Context) ([]ProcessInfo, error)

	// KillProcess 终止进程
	KillProcess(ctx context.Context, processID int64) error

	// GetVariables 获取系统变量
	GetVariables(ctx context.Context) (map[string]string, error)

	// SupportFeatures 返回支持的功能
	SupportFeatures() Features
}

// TableInfo 表基本信息
type TableInfo struct {
	Name    string `json:"name"`
	Engine  string `json:"engine,omitempty"`
	Rows    int64  `json:"rows,omitempty"`
	DataLen int64  `json:"data_len,omitempty"`
	Comment string `json:"comment,omitempty"`
	IsView  bool   `json:"is_view"`
}

// TableSchema 表结构定义
type TableSchema struct {
	Name       string         `json:"name"`
	Comment    string         `json:"comment,omitempty"`
	Columns    []ColumnDef    `json:"columns"`
	Indexes    []IndexDef     `json:"indexes,omitempty"`
	ForeignKeys []ForeignKeyDef `json:"foreign_keys,omitempty"`
	Engine     string         `json:"engine,omitempty"`
	Charset    string         `json:"charset,omitempty"`
	Collation  string         `json:"collation,omitempty"`
}

// ColumnDef 列定义
type ColumnDef struct {
	Name          string      `json:"name"`
	Type          string      `json:"type"`
	Length        *int        `json:"length,omitempty"`
	Nullable      bool        `json:"nullable"`
	Default       interface{} `json:"default,omitempty"`
	AutoIncrement bool        `json:"auto_increment"`
	Comment       string      `json:"comment,omitempty"`
	Collation     string      `json:"collation,omitempty"`
}

// IndexDef 索引定义
type IndexDef struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"` // PRIMARY, UNIQUE, INDEX, FULLTEXT
	Columns []string `json:"columns"`
}

// ForeignKeyDef 外键定义
type ForeignKeyDef struct {
	Name         string   `json:"name"`
	Columns      []string `json:"columns"`
	RefTable     string   `json:"ref_table"`
	RefColumns   []string `json:"ref_columns"`
	OnDelete     string   `json:"on_delete,omitempty"`
	OnUpdate     string   `json:"on_update,omitempty"`
}

// QueryResult 查询结果
type QueryResult struct {
	Columns    []ColumnInfo `json:"columns"`
	Rows       []Row        `json:"rows"`
	RowCount   int          `json:"row_count"`
	Affected   int64        `json:"affected"`
	LastInsert int64        `json:"last_insert,omitempty"`
	Duration   float64      `json:"duration"` // 查询耗时（秒）
}

// ColumnInfo 列信息
type ColumnInfo struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
	Key      string `json:"key,omitempty"` // PRI, UNI, MUL
	Comment  string `json:"comment,omitempty"`
}

// Row 一行数据
type Row map[string]interface{}

// ServerInfo 服务器信息
type ServerInfo struct {
	Version     string `json:"version"`
	Protocol    string `json:"protocol"`
	Charset     string `json:"charset"`
	Collation   string `json:"collation"`
	Connections int    `json:"connections"`
	Uptime      int    `json:"uptime"`
}

// ProcessInfo 进程信息
type ProcessInfo struct {
	ID       int64  `json:"id"`
	User     string `json:"user"`
	Host     string `json:"host"`
	DB       string `json:"db"`
	Command  string `json:"command"`
	Time     int64  `json:"time"`
	State    string `json:"state"`
	Info     string `json:"info"`
}

// Features 支持的功能
type Features struct {
	Transactions   bool `json:"transactions"`
	Savepoints     bool `json:"savepoints"`
	Views          bool `json:"views"`
	Routines       bool `json:"routines"`
	Triggers       bool `json:"triggers"`
	Events         bool `json:"events"`
	ForeignKeys    bool `json:"foreign_keys"`
	TableOptions   bool `json:"table_options"`
	SelectCheckboxes bool `json:"select_checkboxes"`
	KillProcess    bool `json:"kill_process"`
}

// Registry 驱动注册表
var Registry = make(map[string]DriverFactory)

// DriverFactory 驱动工厂函数
type DriverFactory func() Driver

// Register 注册驱动
func Register(name string, factory DriverFactory) {
	Registry[name] = factory
}

// Get 获取驱动实例
func Get(name string) (Driver, bool) {
	factory, ok := Registry[name]
	if !ok {
		return nil, false
	}
	return factory(), true
}

// List 返回所有已注册的驱动名称
func List() []string {
	names := make([]string, 0, len(Registry))
	for name := range Registry {
		names = append(names, name)
	}
	return names
}
