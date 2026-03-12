package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"adminer/internal/config"
	"adminer/pkg/database"
)

// Server HTTP 服务器
type Server struct {
	config      *config.Config
	tmpl        *template.Template
	driver      database.Driver
	driverName  string
	dbName      string
	connected   bool
}

// NewServer 创建新的HTTP服务器
func NewServer(cfg *config.Config) *Server {
	return &Server{
		config: cfg,
	}
}

// Start 启动服务器
func (s *Server) Start() error {
	// 注册模板函数
	funcMap := template.FuncMap{
		"formatValue":     formatValue,
		"isBlob":          isBlob,
		"getTypeColor":    getTypeColor,
		"add":             func(a, b int) int { return a + b },
		"subtract":        func(a, b int) int { return a - b },
		"max":             func(a, b int) int { if a > b { return a }; return b },
		"paginationRange": paginationRange,
	}

	// 使用内嵌模板
	tmpl := template.New("adminer").Funcs(funcMap)

	// 解析所有内嵌模板
	var err error
	for name, content := range embeddedTemplates {
		tmpl, err = tmpl.New(name).Parse(content)
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %v", name, err)
		}
	}
	s.tmpl = tmpl

	// 设置路由
	http.HandleFunc("/", s.handleRoot)
	http.HandleFunc("/connect", s.handleConnect)
	http.HandleFunc("/disconnect", s.handleDisconnect)
	http.HandleFunc("/api/databases", s.handleGetDatabases)
	http.HandleFunc("/api/tables", s.handleGetTables)
	http.HandleFunc("/api/table/schema", s.handleGetTableSchema)
	http.HandleFunc("/api/execute", s.handleExecuteSQL)
	http.HandleFunc("/api/table/data", s.handleGetTableData)

	// 启动HTTP服务器
	addr := s.config.Server.Addr
	fmt.Printf("Adminer-Go listening on %s\n", addr)
	fmt.Printf("Open http://localhost%s in your browser\n", addr)
	return http.ListenAndServe(addr, nil)
}

// handleRoot 处理根路径 - 处理所有页面路由
func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if !s.connected {
		s.renderLogin(w, r)
		return
	}

	// 根据 action 参数路由到不同的页面
	action := r.URL.Query().Get("action")
	switch action {
	case "tables":
		s.renderTableList(w, r)
	case "select":
		s.renderTableData(w, r)
	case "structure":
		s.renderTableSchema(w, r)
	case "sql":
		s.renderSQLQuery(w, r)
	case "create":
		s.renderCreateTable(w, r)
	case "export":
		s.renderExport(w, r)
	case "server":
		s.renderServerInfo(w, r)
	case "variables":
		s.renderVariables(w, r)
	case "processlist":
		s.renderProcessList(w, r)
	default:
		s.renderDatabaseList(w, r)
	}
}

// handleConnect 处理连接请求
func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	driverName := r.FormValue("driver")
	server := r.FormValue("server")
	username := r.FormValue("username")
	password := r.FormValue("password")

	driver, ok := database.Get(driverName)
	if !ok {
		s.renderLoginWithError(w, r, fmt.Sprintf("Unsupported driver: %s", driverName))
		return
	}

	_, err := driver.Connect(context.Background(), server, username, password)
	if err != nil {
		s.renderLoginWithError(w, r, fmt.Sprintf("Connection failed: %v", err))
		return
	}

	s.driver = driver
	s.driverName = driverName
	s.connected = true

	// 保存到cookies
	http.SetCookie(w, &http.Cookie{
		Name:     "adminer_driver",
		Value:    driverName,
		Path:     "/",
		MaxAge:   int(s.config.Security.TokenExpiry.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "adminer_server",
		Value:    server,
		Path:     "/",
		MaxAge:   int(s.config.Security.TokenExpiry.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "adminer_username",
		Value:    username,
		Path:     "/",
		MaxAge:   int(s.config.Security.TokenExpiry.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// handleDisconnect 处理断开连接
func (s *Server) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if s.driver != nil {
		s.driver.Close()
	}
	s.driver = nil
	s.driverName = ""
	s.dbName = ""
	s.connected = false

	// 清除cookies
	http.SetCookie(w, &http.Cookie{
		Name:     "adminer_driver",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "adminer_server",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "adminer_username",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// handleGetDatabases 处理获取数据库列表API
func (s *Server) handleGetDatabases(w http.ResponseWriter, r *http.Request) {
	if !s.connected || s.driver == nil {
		http.Error(w, "Not connected", http.StatusUnauthorized)
		return
	}

	databases, err := s.driver.GetDatabases(context.Background())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"databases": databases,
	})
}

// handleGetTables 处理获取表列表API
func (s *Server) handleGetTables(w http.ResponseWriter, r *http.Request) {
	if !s.connected || s.driver == nil {
		http.Error(w, "Not connected", http.StatusUnauthorized)
		return
	}

	dbName := r.URL.Query().Get("db")
	if dbName == "" {
		http.Error(w, "Database name required", http.StatusBadRequest)
		return
	}

	tables, err := s.driver.GetTables(context.Background(), dbName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"tables": tables,
	})
}

// handleGetTableSchema 处理获取表结构API
func (s *Server) handleGetTableSchema(w http.ResponseWriter, r *http.Request) {
	if !s.connected || s.driver == nil {
		http.Error(w, "Not connected", http.StatusUnauthorized)
		return
	}

	dbName := r.URL.Query().Get("db")
	tableName := r.URL.Query().Get("table")
	if dbName == "" || tableName == "" {
		http.Error(w, "Database and table name required", http.StatusBadRequest)
		return
	}

	schema, err := s.driver.GetTableSchema(context.Background(), dbName, tableName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(schema)
}

// handleGetTableData 处理获取表数据API
func (s *Server) handleGetTableData(w http.ResponseWriter, r *http.Request) {
	if !s.connected || s.driver == nil {
		http.Error(w, "Not connected", http.StatusUnauthorized)
		return
	}

	dbName := r.URL.Query().Get("db")
	tableName := r.URL.Query().Get("table")
	if dbName == "" || tableName == "" {
		http.Error(w, "Database and table name required", http.StatusBadRequest)
		return
	}

	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}

	result, err := s.driver.SelectData(context.Background(), dbName, tableName, offset, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleExecuteSQL 处理执行SQL API
func (s *Server) handleExecuteSQL(w http.ResponseWriter, r *http.Request) {
	if !s.connected || s.driver == nil {
		http.Error(w, "Not connected", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Database string `json:"database"`
		SQL      string `json:"sql"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	start := time.Now()
	result, err := s.driver.ExecuteSQL(context.Background(), req.Database, req.SQL)
	if result != nil {
		result.Duration = time.Since(start).Seconds()
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// renderLogin 渲染登录页面
func (s *Server) renderLogin(w http.ResponseWriter, r *http.Request) {
	s.renderLoginWithError(w, r, "")
}

// renderLoginWithError 渲染带错误的登录页面
func (s *Server) renderLoginWithError(w http.ResponseWriter, r *http.Request, errorMsg string) {
	data := struct {
		Title      string
		DriverName string
		Server     string
		Username   string
		Error      string
	}{
		Title: "Adminer-Go - Database Management",
		Error:  errorMsg,
	}

	if r.Method == http.MethodPost {
		data.DriverName = r.FormValue("driver")
		data.Server = r.FormValue("server")
		data.Username = r.FormValue("username")
	} else {
		if driverCookie, err := r.Cookie("adminer_driver"); err == nil {
			data.DriverName = driverCookie.Value
		}
		if serverCookie, err := r.Cookie("adminer_server"); err == nil {
			data.Server = serverCookie.Value
		}
		if userCookie, err := r.Cookie("adminer_username"); err == nil {
			data.Username = userCookie.Value
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "login.html", data)
}

// renderDatabaseList 渲染数据库列表页面
func (s *Server) renderDatabaseList(w http.ResponseWriter, r *http.Request) {
	databases, err := s.driver.GetDatabases(context.Background())
	if err != nil {
		s.renderError(w, err.Error())
		return
	}

	data := struct {
		Title      string
		DriverName string
		Databases  []string
	}{
		Title:      "Adminer-Go - Databases",
		DriverName: s.driverName,
		Databases:  databases,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "databases.html", data)
}

// renderTableList 渲染表列表页面
func (s *Server) renderTableList(w http.ResponseWriter, r *http.Request) {
	dbName := r.URL.Query().Get("db")
	if dbName == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	tables, err := s.driver.GetTables(context.Background(), dbName)
	if err != nil {
		s.renderError(w, err.Error())
		return
	}

	data := struct {
		Title      string
		DriverName string
		Database   string
		Tables     []database.TableInfo
	}{
		Title:      fmt.Sprintf("Adminer-Go - %s", dbName),
		DriverName: s.driverName,
		Database:   dbName,
		Tables:     tables,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "tables.html", data)
}

// renderTableData 渲染表数据页面
func (s *Server) renderTableData(w http.ResponseWriter, r *http.Request) {
	dbName := r.URL.Query().Get("db")
	tableName := r.URL.Query().Get("table")
	if dbName == "" || tableName == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// 分页参数
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit := 20 // 默认每页20条
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}
	offset := (page - 1) * limit

	result, err := s.driver.SelectData(context.Background(), dbName, tableName, offset, limit)
	if err != nil {
		s.renderError(w, err.Error())
		return
	}

	// 获取表的总行数和表列表
	totalRows := int64(0)
	tables, _ := s.driver.GetTables(context.Background(), dbName)
	for _, t := range tables {
		if t.Name == tableName {
			totalRows = t.Rows
			break
		}
	}
	totalPages := int(totalRows) / limit
	if int(totalRows)%limit > 0 {
		totalPages++
	}
	if totalPages == 0 {
		totalPages = 1
	}

	data := struct {
		Title      string
		DriverName string
		Database   string
		TableName  string
		Tables     []database.TableInfo
		Result     *database.QueryResult
		Page       int
		Limit      int
		TotalRows  int64
		TotalPages int
	}{
		Title:      fmt.Sprintf("Adminer-Go - %s.%s", dbName, tableName),
		DriverName: s.driverName,
		Database:   dbName,
		TableName:  tableName,
		Tables:     tables,
		Result:     result,
		Page:       page,
		Limit:      limit,
		TotalRows:  totalRows,
		TotalPages: totalPages,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "table_data.html", data)
}

// renderSQLQuery 渲染SQL查询页面
func (s *Server) renderSQLQuery(w http.ResponseWriter, r *http.Request) {
	dbName := r.URL.Query().Get("db")

	data := struct {
		Title      string
		DriverName string
		Database   string
		SQL        string
		Result     *database.QueryResult
		Error      string
	}{
		Title:      "Adminer-Go - SQL Query",
		DriverName: s.driverName,
		Database:   dbName,
	}

	if r.Method == http.MethodPost {
		sqlText := r.FormValue("sql")
		data.SQL = sqlText

		if sqlText != "" {
			start := time.Now()
			result, err := s.driver.ExecuteSQL(context.Background(), dbName, sqlText)
			if result != nil {
				result.Duration = time.Since(start).Seconds()
			}
			if err != nil {
				data.Error = err.Error()
			} else {
				data.Result = result
			}
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "sql.html", data)
}

// renderTableSchema 渲染表结构页面
func (s *Server) renderTableSchema(w http.ResponseWriter, r *http.Request) {
	dbName := r.URL.Query().Get("db")
	tableName := r.URL.Query().Get("table")
	if dbName == "" || tableName == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	schema, err := s.driver.GetTableSchema(context.Background(), dbName, tableName)
	if err != nil {
		s.renderError(w, err.Error())
		return
	}

	data := struct {
		Title      string
		DriverName string
		Database   string
		Schema     *database.TableSchema
	}{
		Title:      fmt.Sprintf("Adminer-Go - Structure: %s.%s", dbName, tableName),
		DriverName: s.driverName,
		Database:   dbName,
		Schema:     schema,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "table_schema.html", data)
}

// renderCreateTable 渲染创建表页面
func (s *Server) renderCreateTable(w http.ResponseWriter, r *http.Request) {
	dbName := r.URL.Query().Get("db")
	if dbName == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	data := struct {
		Title      string
		DriverName string
		Database   string
		TableName  string
		Error      string
	}{
		Title:      "Adminer-Go - Create Table",
		DriverName: s.driverName,
		Database:   dbName,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "create_table.html", data)
}

// renderExport 渲染导出页面
func (s *Server) renderExport(w http.ResponseWriter, r *http.Request) {
	dbName := r.URL.Query().Get("db")
	tableName := r.URL.Query().Get("table")

	// 处理导出请求
	if r.Method == http.MethodPost {
		format := r.FormValue("format")
		output := r.FormValue("output")
		includeStructure := r.FormValue("structure") != ""
		includeData := r.FormValue("data") != ""

		if err := s.handleExport(w, dbName, tableName, format, output, includeStructure, includeData); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	data := struct {
		Title      string
		DriverName string
		Database   string
		TableName  string
	}{
		Title:      "Adminer-Go - Export",
		DriverName: s.driverName,
		Database:   dbName,
		TableName:  tableName,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "export.html", data)
}

// handleExport 处理导出请求
func (s *Server) handleExport(w http.ResponseWriter, dbName, tableName, format, output string, includeStructure, includeData bool) error {
	ctx := context.Background()
	var result string
	var filename string

	switch format {
	case "sql":
		filename = fmt.Sprintf("%s%s.sql", dbName, func() string { if tableName != "" { return "_" + tableName }; return "" }())
		result = s.exportSQL(ctx, dbName, tableName, includeStructure, includeData)
	case "csv":
		filename = fmt.Sprintf("%s%s.csv", dbName, func() string { if tableName != "" { return "_" + tableName }; return "" }())
		result = s.exportCSV(ctx, dbName, tableName)
	case "json":
		filename = fmt.Sprintf("%s%s.json", dbName, func() string { if tableName != "" { return "_" + tableName }; return "" }())
		result = s.exportJSON(ctx, dbName, tableName)
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}

	if output == "file" {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	}

	w.Write([]byte(result))
	return nil
}

// exportSQL 导出为SQL格式
func (s *Server) exportSQL(ctx context.Context, dbName, tableName string, includeStructure, includeData bool) string {
	var sql strings.Builder

	// 导出数据库头
	if tableName == "" {
		sql.WriteString(fmt.Sprintf("-- Database: %s\n-- Generated by Adminer-Go\n\n", dbName))
		sql.WriteString(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` USE `%s`;\n\n", dbName, dbName))
	}

	// 获取表列表
	var tables []string
	if tableName != "" {
		tables = []string{tableName}
	} else {
		t, err := s.driver.GetTables(ctx, dbName)
		if err == nil {
			for _, tbl := range t {
				tables = append(tables, tbl.Name)
			}
		}
	}

	// 导出每个表
	for _, tbl := range tables {
		schema, err := s.driver.GetTableSchema(ctx, dbName, tbl)
		if err != nil {
			continue
		}

		// 导出结构
		if includeStructure {
			sql.WriteString(fmt.Sprintf("-- Table: %s\n", tbl))
			sql.WriteString(fmt.Sprintf("DROP TABLE IF EXISTS `%s`;\n", tbl))
			sql.WriteString("CREATE TABLE `")
			sql.WriteString(tbl)
			sql.WriteString("` (\n")

			var columns []string
			var primaryKeys []string
			for _, col := range schema.Columns {
				colDef := fmt.Sprintf("  `%s` %s", col.Name, col.Type)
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
					colDef += fmt.Sprintf(" DEFAULT %s", s.driver.QuoteValue(col.Default))
				}
				if col.Comment != "" {
					colDef += fmt.Sprintf(" COMMENT %s", s.driver.QuoteValue(col.Comment))
				}
				columns = append(columns, colDef)
			}

			// 获取主键
			for _, idx := range schema.Indexes {
				if idx.Type == "PRIMARY" {
					for _, col := range idx.Columns {
						primaryKeys = append(primaryKeys, fmt.Sprintf("`%s`", col))
					}
					break
				}
			}

			sql.WriteString(strings.Join(columns, ",\n"))
			if len(primaryKeys) > 0 {
				sql.WriteString(",\n  PRIMARY KEY (")
				sql.WriteString(strings.Join(primaryKeys, ", "))
				sql.WriteString(")")
			}
			sql.WriteString("\n)")
			if schema.Engine != "" {
				sql.WriteString(fmt.Sprintf(" ENGINE=%s", schema.Engine))
			}
			if schema.Charset != "" {
				sql.WriteString(fmt.Sprintf(" DEFAULT CHARSET=%s", schema.Charset))
			}
			sql.WriteString(";\n\n")
		}

		// 导出数据
		if includeData {
			result, err := s.driver.SelectData(ctx, dbName, tbl, 0, 0) // 0 limit = all
			if err == nil && len(result.Rows) > 0 {
				for _, row := range result.Rows {
					var values []string
					for _, col := range result.Columns {
						val := row[col.Name]
						values = append(values, s.driver.QuoteValue(val))
					}
					sql.WriteString(fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s);\n",
						tbl,
						strings.Join(func() []string {
							var names []string
							for _, c := range result.Columns {
								names = append(names, fmt.Sprintf("`%s`", c.Name))
							}
							return names
						}(), ", "),
						strings.Join(values, ", ")))
				}
				sql.WriteString("\n")
			}
		}
	}

	return sql.String()
}

// exportCSV 导出为CSV格式
func (s *Server) exportCSV(ctx context.Context, dbName, tableName string) string {
	var csv strings.Builder

	if tableName != "" {
		// 单表导出
		result, err := s.driver.SelectData(ctx, dbName, tableName, 0, 0)
		if err != nil {
			return ""
		}

		// 写入表头
		var headers []string
		for _, col := range result.Columns {
			headers = append(headers, col.Name)
		}
		csv.WriteString(strings.Join(headers, ",") + "\n")

		// 写入数据
		for _, row := range result.Rows {
			var values []string
			for _, col := range result.Columns {
				val := row[col.Name]
				if val == nil {
					values = append(values, "")
				} else {
					values = append(values, fmt.Sprintf("\"%s\"", strings.ReplaceAll(fmt.Sprintf("%v", val), "\"", "\"\"")))
				}
			}
			csv.WriteString(strings.Join(values, ",") + "\n")
		}
	} else {
		// 数据库导出 - 导出所有表
		tables, err := s.driver.GetTables(ctx, dbName)
		if err == nil {
			for _, tbl := range tables {
				result, err := s.driver.SelectData(ctx, dbName, tbl.Name, 0, 0)
				if err != nil {
					continue
				}

				// 表名作为注释
				csv.WriteString(fmt.Sprintf("# Table: %s\n", tbl.Name))

				// 写入表头
				var headers []string
				for _, col := range result.Columns {
					headers = append(headers, col.Name)
				}
				csv.WriteString(strings.Join(headers, ",") + "\n")

				// 写入数据
				for _, row := range result.Rows {
					var values []string
					for _, col := range result.Columns {
						val := row[col.Name]
						if val == nil {
							values = append(values, "")
						} else {
							values = append(values, fmt.Sprintf("\"%s\"", strings.ReplaceAll(fmt.Sprintf("%v", val), "\"", "\"\"")))
						}
					}
					csv.WriteString(strings.Join(values, ",") + "\n")
				}
				csv.WriteString("\n")
			}
		}
	}

	return csv.String()
}

// exportJSON 导出为JSON格式
func (s *Server) exportJSON(ctx context.Context, dbName, tableName string) string {
	type TableExport struct {
		Name    string                 `json:"name"`
		Columns []string               `json:"columns"`
		Rows    []map[string]any       `json:"rows"`
	}

	var tables []TableExport

	if tableName != "" {
		// 单表导出
		result, err := s.driver.SelectData(ctx, dbName, tableName, 0, 0)
		if err == nil {
			export := TableExport{
				Name: tableName,
			}
			for _, col := range result.Columns {
				export.Columns = append(export.Columns, col.Name)
			}
			for _, row := range result.Rows {
				export.Rows = append(export.Rows, row)
			}
			tables = append(tables, export)
		}
	} else {
		// 数据库导出
		tbls, err := s.driver.GetTables(ctx, dbName)
		if err == nil {
			for _, tbl := range tbls {
				result, err := s.driver.SelectData(ctx, dbName, tbl.Name, 0, 0)
				if err != nil {
					continue
				}
				export := TableExport{
					Name: tbl.Name,
				}
				for _, col := range result.Columns {
					export.Columns = append(export.Columns, col.Name)
				}
				for _, row := range result.Rows {
					export.Rows = append(export.Rows, row)
				}
				tables = append(tables, export)
			}
		}
	}

	jsonStr, _ := json.MarshalIndent(tables, "", "  ")
	return string(jsonStr)
}

// renderServerInfo 渲染服务器信息页面
func (s *Server) renderServerInfo(w http.ResponseWriter, r *http.Request) {
	info, err := s.driver.GetServerInfo(context.Background())
	if err != nil {
		s.renderError(w, err.Error())
		return
	}

	features := s.driver.SupportFeatures()

	data := struct {
		Title      string
		DriverName string
		Info       *database.ServerInfo
		Features   database.Features
	}{
		Title:      "Adminer-Go - Server Info",
		DriverName: s.driverName,
		Info:       info,
		Features:   features,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "server_info.html", data)
}

// renderVariables 渲染变量页面
func (s *Server) renderVariables(w http.ResponseWriter, r *http.Request) {
	variables, err := s.driver.GetVariables(context.Background())
	if err != nil {
		s.renderError(w, err.Error())
		return
	}

	data := struct {
		Title      string
		DriverName string
		Variables  map[string]string
	}{
		Title:      "Adminer-Go - Variables",
		DriverName: s.driverName,
		Variables:  variables,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "variables.html", data)
}

// renderProcessList 渲染进程列表页面
func (s *Server) renderProcessList(w http.ResponseWriter, r *http.Request) {
	processes, err := s.driver.GetProcessList(context.Background())
	if err != nil {
		s.renderError(w, err.Error())
		return
	}

	data := struct {
		Title      string
		DriverName string
		Processes  []database.ProcessInfo
	}{
		Title:      "Adminer-Go - Process List",
		DriverName: s.driverName,
		Processes:  processes,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.ExecuteTemplate(w, "process_list.html", data)
}

// renderError 渲染错误页面
func (s *Server) renderError(w http.ResponseWriter, message string) {
	data := struct {
		Title   string
		Message string
	}{
		Title:   "Error",
		Message: message,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	s.tmpl.ExecuteTemplate(w, "error.html", data)
}

// Helper functions for templates

func formatValue(v interface{}) string {
	if v == nil {
		return "NULL"
	}
	switch val := v.(type) {
	case []byte:
		return string(val)
	case string:
		if len(val) > 200 {
			return val[:200] + "..."
		}
		return val
	default:
		return fmt.Sprintf("%v", val)
	}
}

func isBlob(cols []database.ColumnInfo, colName string) bool {
	for _, col := range cols {
		if col.Name == colName {
			colType := strings.ToLower(col.Type)
			return strings.Contains(colType, "blob") ||
				strings.Contains(colType, "binary") ||
				strings.Contains(colType, "longblob") ||
				strings.Contains(colType, "mediumblob") ||
				strings.Contains(colType, "tinyblob") ||
				strings.Contains(colType, "varbinary")
		}
	}
	return false
}

func getTypeColor(colType string) string {
	colType = strings.ToLower(colType)
	if contains(colType, "int") || contains(colType, "decimal") || contains(colType, "numeric") {
		return "color: #0066cc;"
	}
	if contains(colType, "text") || contains(colType, "char") || contains(colType, "varchar") {
		return "color: #006600;"
	}
	if contains(colType, "date") || contains(colType, "time") || contains(colType, "timestamp") {
		return "color: #cc6600;"
	}
	if contains(colType, "blob") || contains(colType, "binary") {
		return "color: #990099;"
	}
	return "color: #666666;"
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// paginationRange 返回分页显示的页码范围
// 例如: 当前页=5, 总页数=10 -> [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
//      当前页=5, 总页数=20 -> [1, 2, 3, 4, 5, 6, 7, "...", 19, 20]
func paginationRange(current, total int) []int {
	if total <= 7 {
		result := make([]int, total)
		for i := 0; i < total; i++ {
			result[i] = i + 1
		}
		return result
	}

	var result []int

	// 始终显示第一页
	result = append(result, 1)

	if current <= 4 {
		// 当前页靠前: 1, 2, 3, 4, 5, 6, ..., total
		for i := 2; i <= 6; i++ {
			result = append(result, i)
		}
		result = append(result, -1) // 省略号
		result = append(result, total)
	} else if current >= total-3 {
		// 当前页靠后: 1, ..., total-5, total-4, total-3, total-2, total-1, total
		result = append(result, -1) // 省略号
		for i := total - 5; i <= total; i++ {
			result = append(result, i)
		}
	} else {
		// 当前页在中间: 1, ..., current-1, current, current+1, ..., total
		result = append(result, -1) // 省略号
		for i := current - 1; i <= current+1; i++ {
			result = append(result, i)
		}
		result = append(result, -1) // 省略号
		result = append(result, total)
	}

	return result
}
