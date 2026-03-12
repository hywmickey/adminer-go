package handlers

// embeddedTemplates 内嵌的HTML模板
var embeddedTemplates = map[string]string{
	"login.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: #f5f5f5;
            color: #333;
        }
        .container {
            max-width: 500px;
            margin: 100px auto;
            background: white;
            padding: 40px;
            border-radius: 8px;
            box-shadow: 0 4px 20px rgba(0,0,0,0.1);
        }
        h1 { margin-bottom: 30px; color: #1a73e8; text-align: center; }
        .form-group { margin-bottom: 20px; }
        label {
            display: block;
            margin-bottom: 8px;
            font-weight: 500;
            color: #5f6368;
        }
        select, input[type="text"], input[type="password"] {
            width: 100%;
            padding: 12px;
            border: 1px solid #dadce0;
            border-radius: 4px;
            font-size: 14px;
            transition: border-color 0.2s;
        }
        select:focus, input:focus {
            outline: none;
            border-color: #1a73e8;
        }
        button {
            width: 100%;
            padding: 12px;
            background: #1a73e8;
            color: white;
            border: none;
            border-radius: 4px;
            font-size: 16px;
            font-weight: 500;
            cursor: pointer;
            transition: background 0.2s;
        }
        button:hover { background: #1557b0; }
        .logo {
            text-align: center;
            margin-bottom: 20px;
            font-size: 32px;
        }
        .error {
            background: #fce8e6;
            color: #c5221f;
            padding: 12px;
            border-radius: 4px;
            margin-bottom: 20px;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="logo">🗄️</div>
        <h1>Database Login</h1>
        {{if .Error}}
        <div class="error">{{.Error}}</div>
        {{end}}
        <form method="POST" action="/connect">
            <div class="form-group">
                <label for="driver">Database System</label>
                <select id="driver" name="driver" required>
                    <option value="mysql"{{if eq .DriverName "mysql"}} selected{{end}}>MySQL / MariaDB</option>
                    <option value="pgsql"{{if eq .DriverName "pgsql"}} selected{{end}}>PostgreSQL</option>
                    <option value="sqlite"{{if eq .DriverName "sqlite"}} selected{{end}}>SQLite</option>
                    <option value="mssql"{{if eq .DriverName "mssql"}} selected{{end}}>MS SQL Server</option>
                </select>
            </div>
            <div class="form-group">
                <label for="server">Server</label>
                <input type="text" id="server" name="server" value="{{.Server}}" placeholder="localhost:3306" required>
            </div>
            <div class="form-group">
                <label for="username">Username</label>
                <input type="text" id="username" name="username" value="{{.Username}}" placeholder="root" required>
            </div>
            <div class="form-group">
                <label for="password">Password</label>
                <input type="password" id="password" name="password">
            </div>
            <button type="submit">Connect</button>
        </form>
    </div>
</body>
</html>`,

	"databases.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header a { color: white; text-decoration: none; }
        .logo { font-weight: bold; font-size: 20px; }
        .container { max-width: 1200px; margin: 30px auto; padding: 0 20px; }
        .actions { margin-bottom: 20px; display: flex; gap: 10px; }
        .actions a {
            padding: 8px 16px;
            background: white;
            color: #1a73e8;
            text-decoration: none;
            border: 1px solid #dadce0;
            border-radius: 4px;
            font-size: 14px;
        }
        .actions a:hover { background: #f1f3f4; }
        table {
            width: 100%;
            background: white;
            border-collapse: collapse;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
        }
        th, td { padding: 12px 16px; text-align: left; border-bottom: 1px solid #e8eaed; }
        th { background: #f1f3f4; font-weight: 500; color: #3c4043; }
        tr:hover { background: #f8f9fa; }
        .driver-badge {
            display: inline-block;
            padding: 4px 10px;
            background: rgba(255,255,255,0.2);
            border-radius: 12px;
            font-size: 13px;
        }
        .empty { text-align: center; padding: 40px; color: #5f6368; }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
        <div>
            <span class="driver-badge">{{.DriverName}}</span>
            <a href="/disconnect" style="margin-left: 15px;">Disconnect</a>
        </div>
    </div>

    <div class="container">
        <div class="actions">
            <h1>Databases</h1>
            <div style="flex: 1;"></div>
            <a href="?action=sql">SQL Query</a>
            <a href="?action=variables">Variables</a>
            <a href="?action=processlist">Process List</a>
        </div>

        {{if .Databases}}
        <table>
            <thead>
                <tr>
                    <th>Name</th>
                    <th>Actions</th>
                </tr>
            </thead>
            <tbody>
                {{range .Databases}}
                <tr>
                    <td><strong>{{.}}</strong></td>
                    <td>
                        <a href="?action=tables&db={{.}}">Tables</a>
                        <a href="?action=sql&db={{.}}">SQL</a>
                        <a href="?action=export&db={{.}}">Export</a>
                    </td>
                </tr>
                {{end}}
            </tbody>
        </table>
        {{else}}
        <div class="empty">No databases found</div>
        {{end}}
    </div>
</body>
</html>`,

	"tables.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header a { color: white; text-decoration: none; }
        .logo { font-weight: bold; font-size: 20px; }
        .breadcrumb { color: #9aa0a6; font-size: 14px; margin: 20px 30px; }
        .breadcrumb a { color: #1a73e8; text-decoration: none; }
        .container { max-width: 1200px; margin: 0 auto; padding: 0 30px 30px 30px; }
        .actions { margin-bottom: 20px; }
        .actions a {
            display: inline-block;
            padding: 8px 16px;
            margin-right: 10px;
            background: white;
            color: #1a73e8;
            text-decoration: none;
            border: 1px solid #dadce0;
            border-radius: 4px;
            font-size: 14px;
        }
        .actions a:hover { background: #f1f3f4; }
        table {
            width: 100%;
            background: white;
            border-collapse: collapse;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
        }
        th, td { padding: 12px 16px; text-align: left; border-bottom: 1px solid #e8eaed; }
        th { background: #f1f3f4; font-weight: 500; color: #3c4043; }
        tr:hover { background: #f8f9fa; }
        .view-badge {
            display: inline-block;
            padding: 2px 8px;
            background: #fce8e6;
            color: #c5221f;
            border-radius: 12px;
            font-size: 11px;
            font-weight: 500;
        }
        .table-comment {
            display: block;
            color: #5f6368;
            font-size: 12px;
            margin-top: 4px;
        }
        .empty { text-align: center; padding: 40px; color: #5f6368; }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
        <div>
            <span style="background: rgba(255,255,255,0.2); color: white; padding: 4px 10px; border-radius: 12px; font-size: 13px;">{{.DriverName}}</span>
            <a href="/disconnect" style="margin-left: 15px;">Disconnect</a>
        </div>
    </div>

    <div class="breadcrumb">
        <a href="/">Databases</a> / {{.Database}}
    </div>

    <div class="container">
        <div class="actions">
            <h1>Tables in {{.Database}}</h1>
        </div>

        {{if .Tables}}
        <table>
            <thead>
                <tr>
                    <th>Table</th>
                    <th>Type</th>
                    <th>Rows</th>
                    <th>Actions</th>
                </tr>
            </thead>
            <tbody>
                {{range .Tables}}
                <tr>
                    <td>
                        <strong>{{.Name}}</strong>
                        {{if .Comment}}<div class="table-comment">{{.Comment}}</div>{{end}}
                    </td>
                    <td>
                        {{if .IsView}}
                        <span class="view-badge">VIEW</span>
                        {{else}}
                        TABLE
                        {{end}}
                    </td>
                    <td>{{.Rows}}</td>
                    <td>
                        <a href="?action=select&db={{$.Database}}&table={{.Name}}">Browse</a>
                        <a href="?action=structure&db={{$.Database}}&table={{.Name}}">Structure</a>
                        <a href="?action=sql&db={{$.Database}}&table={{.Name}}">SQL</a>
                    </td>
                </tr>
                {{end}}
            </tbody>
        </table>
        {{else}}
        <div class="empty">No tables found</div>
        {{end}}
    </div>
</body>
</html>`,

	"table_data.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header a { color: white; text-decoration: none; }
        .logo { font-weight: bold; font-size: 20px; }
        .breadcrumb { color: #9aa0a6; font-size: 14px; margin: 20px 30px; }
        .breadcrumb a { color: #1a73e8; text-decoration: none; }
        .main-container {
            display: flex;
            gap: 20px;
            padding: 0 30px 30px 30px;
            max-width: 1600px;
            margin: 0 auto;
        }
        .sidebar {
            width: 200px;
            flex-shrink: 0;
            background: white;
            border-radius: 4px;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
            padding: 15px;
            max-height: calc(100vh - 150px);
            overflow-y: auto;
        }
        .sidebar-title {
            font-size: 14px;
            font-weight: 500;
            color: #3c4043;
            margin-bottom: 12px;
            padding-bottom: 8px;
            border-bottom: 1px solid #e8eaed;
        }
        .table-list {
            list-style: none;
        }
        .table-list a {
            display: block;
            padding: 6px 10px;
            color: #5f6368;
            text-decoration: none;
            border-radius: 4px;
            font-size: 13px;
            margin-bottom: 2px;
        }
        .table-list a:hover {
            background: #f1f3f4;
        }
        .table-list a.active {
            background: #1a73e8;
            color: white;
        }
        .table-list a.active .sidebar-comment {
            color: rgba(255,255,255,0.8);
        }
        .sidebar-comment {
            font-size: 11px;
            color: #9aa0a6;
            font-weight: normal;
        }
        .content {
            flex: 1;
            min-width: 0;
        }
        .actions { margin-bottom: 20px; display: flex; align-items: center; gap: 10px; }
        .actions a {
            padding: 8px 16px;
            background: white;
            color: #1a73e8;
            text-decoration: none;
            border: 1px solid #dadce0;
            border-radius: 4px;
            font-size: 14px;
        }
        .actions a:hover { background: #f1f3f4; }
        .result-info { color: #5f6368; font-size: 14px; }
        .table-wrapper { overflow-x: auto; background: white; box-shadow: 0 1px 3px rgba(0,0,0,0.1); }
        table { min-width: 100%; border-collapse: collapse; }
        th, td { padding: 10px 14px; text-align: left; border-bottom: 1px solid #e8eaed; white-space: nowrap; max-width: 300px; overflow: hidden; text-overflow: ellipsis; }
        th { background: #f1f3f4; font-weight: 500; color: #3c4043; vertical-align: top; }
        .column-comment { display: block; font-size: 12px; color: #5f6368; font-weight: normal; margin-top: 2px; }
        tr:hover { background: #f8f9fa; }
        .null { color: #9aa0a6; font-style: italic; }
        .blob { background: #e8f0fe; padding: 4px 8px; border-radius: 4px; font-family: monospace; }
        .pagination-wrapper {
            margin-top: 20px;
            display: flex;
            justify-content: space-between;
            align-items: center;
            flex-wrap: wrap;
            gap: 15px;
        }
        .pagination {
            display: flex;
            align-items: center;
            gap: 4px;
        }
        .pagination a, .pagination span {
            display: inline-block;
            padding: 8px 14px;
            background: white;
            border: 1px solid #dadce0;
            border-radius: 4px;
            text-decoration: none;
            color: #1a73e8;
            min-width: 40px;
            text-align: center;
        }
        .pagination a:hover { background: #f1f3f4; }
        .pagination .active {
            background: #1a73e8;
            color: white;
            border-color: #1a73e8;
        }
        .pagination .disabled {
            color: #dadce0;
            cursor: not-allowed;
        }
        .pagination .ellipsis {
            color: #5f6368;
            border: none;
            background: transparent;
        }
        .page-info {
            color: #5f6368;
            font-size: 14px;
        }
        .page-size-selector {
            display: flex;
            align-items: center;
            gap: 8px;
        }
        .page-size-selector select {
            padding: 6px 10px;
            border: 1px solid #dadce0;
            border-radius: 4px;
            font-size: 14px;
        }
        .empty { text-align: center; padding: 60px; color: #5f6368; }
        h1 { margin: 0; }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
        <div>
            <span style="background: rgba(255,255,255,0.2); color: white; padding: 4px 10px; border-radius: 12px; font-size: 13px;">{{.DriverName}}</span>
            <a href="/disconnect" style="margin-left: 15px;">Disconnect</a>
        </div>
    </div>

    <div class="breadcrumb">
        <a href="/">Databases</a> /
        <a href="?action=tables&db={{.Database}}">{{.Database}}</a> /
        {{.TableName}}
    </div>

    <div class="main-container">
        <!-- 左侧边栏：表列表 -->
        <div class="sidebar">
            <div class="sidebar-title">Tables ({{len .Tables}})</div>
            <ul class="table-list">
                {{range .Tables}}
                <li><a href="?action=select&db={{$.Database}}&table={{.Name}}"{{if eq .Name $.TableName}} class="active"{{end}}>{{.Name}}{{if .Comment}} <span class="sidebar-comment">({{.Comment}})</span>{{end}}</a></li>
                {{end}}
            </ul>
        </div>

        <!-- 右侧内容：表数据 -->
        <div class="content">
            <div class="actions">
                <h1>{{.TableName}}</h1>
                <span class="result-info">{{.TotalRows}} total rows</span>
                <div style="flex: 1;"></div>
                <a href="?action=structure&db={{.Database}}&table={{.TableName}}">Structure</a>
                <a href="?action=sql&db={{.Database}}&table={{.TableName}}">SQL</a>
            </div>

            {{if .Result.Rows}}
            <div class="table-wrapper">
                <table>
                    <thead>
                        <tr>
                            {{range .Result.Columns}}
                            <th>
                                {{.Name}}
                                {{if .Comment}}<span class="column-comment">{{.Comment}}</span>{{end}}
                            </th>
                            {{end}}
                        </tr>
                    </thead>
                    <tbody>
                        {{range $row := .Result.Rows}}
                        <tr>
                            {{range $col := $.Result.Columns}}
                            <td>
                                {{with index $row $col.Name}}
                                    {{if .}}
                                        {{if (isBlob $.Result.Columns $col.Name)}}
                                        <span class="blob">[BLOB]</span>
                                        {{else}}
                                        {{formatValue .}}
                                        {{end}}
                                    {{else}}
                                        <span class="null">NULL</span>
                                    {{end}}
                                {{else}}
                                    <span class="null">NULL</span>
                                {{end}}
                            </td>
                            {{end}}
                        </tr>
                        {{end}}
                    </tbody>
                </table>
            </div>

            <div class="pagination-wrapper">
                <div class="page-size-selector">
                    <span>Per page:</span>
                    <select onchange="changePageSize(this.value)">
                        <option value="20" {{if eq .Limit 20}}selected{{end}}>20</option>
                        <option value="50" {{if eq .Limit 50}}selected{{end}}>50</option>
                        <option value="100" {{if eq .Limit 100}}selected{{end}}>100</option>
                        <option value="200" {{if eq .Limit 200}}selected{{end}}>200</option>
                    </select>
                </div>

                <div class="page-info">
                    Page {{.Page}} of {{.TotalPages}} (showing {{.Result.RowCount}} rows)
                </div>

                <div class="pagination">
                    {{if gt .Page 1}}
                    <a href="?action=select&db={{.Database}}&table={{.TableName}}&page=1&limit={{.Limit}}">« First</a>
                    <a href="?action=select&db={{.Database}}&table={{.TableName}}&page={{subtract .Page 1}}&limit={{.Limit}}">‹ Prev</a>
                    {{else}}
                    <span class="disabled">« First</span>
                    <span class="disabled">‹ Prev</span>
                    {{end}}

                    {{$currentPage := .Page}}
                    {{$totalPages := .TotalPages}}
                    {{range $i := paginationRange .Page .TotalPages}}
                        {{if eq $i -1}}
                        <span class="ellipsis">...</span>
                        {{else if eq $i $currentPage}}
                        <span class="active">{{$i}}</span>
                        {{else}}
                        <a href="?action=select&db={{$.Database}}&table={{$.TableName}}&page={{$i}}&limit={{$.Limit}}">{{$i}}</a>
                        {{end}}
                    {{end}}

                    {{if lt .Page .TotalPages}}
                    <a href="?action=select&db={{.Database}}&table={{.TableName}}&page={{add .Page 1}}&limit={{.Limit}}">Next ›</a>
                    <a href="?action=select&db={{.Database}}&table={{.TableName}}&page={{.TotalPages}}&limit={{.Limit}}">Last »</a>
                    {{else}}
                    <span class="disabled">Next ›</span>
                    <span class="disabled">Last »</span>
                    {{end}}
                </div>
            </div>
            {{else}}
            <div class="empty">No data in table</div>
            {{end}}
        </div>
    </div>

    <script>
        function changePageSize(limit) {
            window.location.href = '?action=select&db={{.Database}}&table={{.TableName}}&page=1&limit=' + limit;
        }
        function isBlob(cols, col) {
            for (let c of cols) {
                if (c.Name === col) {
                    return c.Type.toLowerCase().includes('blob') || c.Type.toLowerCase().includes('binary');
                }
            }
            return false;
        }
        function formatValue(v) {
            if (v === null) return 'NULL';
            if (typeof v === 'string' && v.length > 100) return v.substring(0, 100) + '...';
            return v;
        }
    </script>
</body>
</html>`,

	"sql.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header a { color: white; text-decoration: none; }
        .logo { font-weight: bold; font-size: 20px; }
        .breadcrumb { color: #9aa0a6; font-size: 14px; margin: 20px 30px; }
        .breadcrumb a { color: #1a73e8; text-decoration: none; }
        .container { max-width: 1400px; margin: 0 auto; padding: 0 30px 30px 30px; }
        .editor {
            background: white;
            padding: 15px;
            margin-bottom: 20px;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
            border-radius: 4px;
        }
        .editor textarea {
            width: 100%;
            min-height: 150px;
            padding: 12px;
            border: 1px solid #dadce0;
            border-radius: 4px;
            font-family: 'Monaco', 'Menlo', monospace;
            font-size: 13px;
            resize: vertical;
        }
        .editor textarea:focus {
            outline: none;
            border-color: #1a73e8;
        }
        .editor button {
            margin-top: 10px;
            padding: 10px 24px;
            background: #1a73e8;
            color: white;
            border: none;
            border-radius: 4px;
            font-size: 14px;
            cursor: pointer;
        }
        .editor button:hover { background: #1557b0; }
        .error {
            background: #fce8e6;
            color: #c5221f;
            padding: 12px 16px;
            border-radius: 4px;
            margin-bottom: 20px;
        }
        .result-info {
            background: #e6f4ea;
            color: #137333;
            padding: 12px 16px;
            border-radius: 4px;
            margin-bottom: 20px;
        }
        .result-info span { margin-right: 20px; }
        .table-wrapper { overflow-x: auto; background: white; box-shadow: 0 1px 3px rgba(0,0,0,0.1); }
        table { min-width: 100%; border-collapse: collapse; }
        th, td { padding: 10px 14px; text-align: left; border-bottom: 1px solid #e8eaed; }
        th { background: #f1f3f4; font-weight: 500; color: #3c4043; }
        tr:hover { background: #f8f9fa; }
        .null { color: #9aa0a6; font-style: italic; }
        h1 { margin-bottom: 20px; }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
        <div>
            <span style="background: rgba(255,255,255,0.2); color: white; padding: 4px 10px; border-radius: 12px; font-size: 13px;">{{.DriverName}}</span>
            <a href="/disconnect" style="margin-left: 15px;">Disconnect</a>
        </div>
    </div>

    <div class="breadcrumb">
        <a href="/">Databases</a> /
        {{if .Database}}<a href="?action=tables&db={{.Database}}">{{.Database}}</a> /{{end}}
        SQL Query
    </div>

    <div class="container">
        <h1>SQL Query</h1>

        <form method="POST" class="editor">
            <textarea name="sql" placeholder="SELECT * FROM table_name LIMIT 10;">{{.SQL}}</textarea>
            <button type="submit">Execute</button>
        </form>

        {{if .Error}}
        <div class="error">{{.Error}}</div>
        {{end}}

        {{if .Result}}
        <div class="result-info">
            {{if .Result.RowCount}}
            <span>📋 {{.Result.RowCount}} rows</span>
            {{end}}
            {{if .Result.Affected}}
            <span>✏️ {{.Result.Affected}} affected</span>
            {{end}}
            {{if .Result.LastInsert}}
            <span>🆔 Last ID: {{.Result.LastInsert}}</span>
            {{end}}
        </div>

        {{if .Result.Columns}}
        <div class="table-wrapper">
            <table>
                <thead>
                    <tr>
                        {{range .Result.Columns}}
                        <th>{{.Name}}</th>
                        {{end}}
                    </tr>
                </thead>
                <tbody>
                    {{range $row := .Result.Rows}}
                    <tr>
                        {{range $col := $.Result.Columns}}
                        <td>
                            {{with index $row $col.Name}}
                                {{if .}}
                                {{formatValue .}}
                                {{else}}
                                <span class="null">NULL</span>
                                {{end}}
                            {{else}}
                                <span class="null">NULL</span>
                            {{end}}
                        </td>
                        {{end}}
                    </tr>
                    {{end}}
                </tbody>
            </table>
        </div>
        {{end}}
        {{end}}
    </div>
</body>
</html>`,

	"table_schema.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header a { color: white; text-decoration: none; }
        .logo { font-weight: bold; font-size: 20px; }
        .breadcrumb { color: #9aa0a6; font-size: 14px; margin: 20px 30px; }
        .breadcrumb a { color: #1a73e8; text-decoration: none; }
        .container { max-width: 1200px; margin: 0 auto; padding: 0 30px 30px 30px; }
        .actions { margin-bottom: 20px; }
        .actions a {
            display: inline-block;
            padding: 8px 16px;
            margin-right: 10px;
            background: white;
            color: #1a73e8;
            text-decoration: none;
            border: 1px solid #dadce0;
            border-radius: 4px;
            font-size: 14px;
        }
        .actions a:hover { background: #f1f3f4; }
        .section {
            background: white;
            padding: 20px;
            margin-bottom: 20px;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
            border-radius: 4px;
        }
        .section h2 {
            font-size: 16px;
            font-weight: 500;
            margin-bottom: 15px;
            color: #3c4043;
        }
        table {
            width: 100%;
            border-collapse: collapse;
        }
        th, td { padding: 10px 12px; text-align: left; border-bottom: 1px solid #e8eaed; }
        th { background: #f1f3f4; font-weight: 500; color: #3c4043; }
        .type { font-family: monospace; }
        .pk { color: #d93025; font-weight: 600; }
        .nullable { color: #9aa0a6; font-style: italic; }
        .not-null { color: #137333; font-weight: 500; }
        .column-comment { color: #5f6368; font-size: 13px; margin-left: 8px; font-weight: normal; }
        h1 { margin-bottom: 20px; }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
        <div>
            <span style="background: rgba(255,255,255,0.2); color: white; padding: 4px 10px; border-radius: 12px; font-size: 13px;">{{.DriverName}}</span>
            <a href="/disconnect" style="margin-left: 15px;">Disconnect</a>
        </div>
    </div>

    <div class="breadcrumb">
        <a href="/">Databases</a> /
        <a href="?action=tables&db={{.Database}}">{{.Database}}</a> /
        {{.Schema.Name}}
    </div>

    <div class="container">
        <h1>Structure: {{.Schema.Name}}</h1>

        <div class="actions">
            <a href="?action=select&db={{.Database}}&table={{.Schema.Name}}">Browse</a>
            <a href="?action=sql&db={{.Database}}&table={{.Schema.Name}}">SQL</a>
            <a href="?action=export&db={{.Database}}&table={{.Schema.Name}}">Export</a>
        </div>

        <div class="section">
            <h2>Columns ({{len .Schema.Columns}})</h2>
            <table>
                <thead>
                    <tr>
                        <th>Name</th>
                        <th>Type</th>
                        <th>Nullable</th>
                        <th>Default</th>
                        <th>Extra</th>
                    </tr>
                </thead>
                <tbody>
                    {{range $col := .Schema.Columns}}
                    <tr>
                        <td>
                            {{$isPK := false}}
                            {{range $idx := $.Schema.Indexes}}
                                {{if eq $idx.Type "PRIMARY"}}
                                    {{range $idxCol := $idx.Columns}}
                                        {{if eq $idxCol $col.Name}}
                                            {{$isPK = true}}
                                        {{end}}
                                    {{end}}
                                {{end}}
                            {{end}}
                            {{if $isPK}}<span class="pk">🔑</span> {{end}}
                            <strong>{{$col.Name}}</strong>{{if $col.Comment}} <span class="column-comment">({{$col.Comment}})</span>{{end}}
                        </td>
                        <td class="type">{{$col.Type}}{{if $col.Length}}({{$col.Length}}){{end}}</td>
                        <td>{{if $col.Nullable}}<span class="nullable">Yes</span>{{else}}<span class="not-null">No</span>{{end}}</td>
                        <td>{{$col.Default}}</td>
                        <td>
                            {{if $col.AutoIncrement}}Auto Increment{{end}}
                        </td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
        </div>

        {{if .Schema.Indexes}}
        <div class="section">
            <h2>Indexes ({{len .Schema.Indexes}})</h2>
            <table>
                <thead>
                    <tr>
                        <th>Name</th>
                        <th>Type</th>
                        <th>Columns</th>
                    </tr>
                </thead>
                <tbody>
                    {{range .Schema.Indexes}}
                    <tr>
                        <td>{{.Name}}</td>
                        <td>
                            {{if eq .Type "PRIMARY"}}<strong class="pk">PRIMARY</strong>{{end}}
                            {{if eq .Type "UNIQUE"}}<strong>UNIQUE</strong>{{end}}
                            {{if eq .Type "INDEX"}}INDEX{{end}}
                        </td>
                        <td>{{range .Columns}}{{.}}, {{end}}</td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
        </div>
        {{end}}
    </div>
</body>
</html>`,

	"error.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
        }
        .logo { font-weight: bold; font-size: 20px; }
        .container { max-width: 600px; margin: 40px auto; padding: 30px; background: white; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        h1 { margin-bottom: 20px; color: #5f6368; }
        .error {
            background: #fce8e6;
            color: #c5221f;
            padding: 12px 16px;
            border-radius: 4px;
            margin-bottom: 20px;
        }
        .home-link {
            display: inline-block;
            padding: 10px 20px;
            background: #1a73e8;
            color: white;
            text-decoration: none;
            border-radius: 4px;
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
    </div>

    <div class="container">
        <h1>{{.Title}}</h1>
        <div class="error">{{.Message}}</div>
        <a href="/" class="home-link">Go Back</a>
    </div>
</body>
</html>`,

	"export.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header a { color: white; text-decoration: none; }
        .logo { font-weight: bold; font-size: 20px; }
        .breadcrumb { color: #9aa0a6; font-size: 14px; margin: 20px 30px; }
        .breadcrumb a { color: #1a73e8; text-decoration: none; }
        .container { max-width: 800px; margin: 0 auto; padding: 0 30px 30px 30px; }
        .form-section {
            background: white;
            padding: 20px;
            margin-bottom: 20px;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
            border-radius: 4px;
        }
        .form-section h2 {
            font-size: 16px;
            font-weight: 500;
            margin-bottom: 15px;
            color: #3c4043;
        }
        .form-group { margin-bottom: 15px; }
        .form-group label {
            display: block;
            margin-bottom: 5px;
            font-weight: 500;
            color: #5f6368;
        }
        select, input[type="text"] {
            width: 100%;
            padding: 10px;
            border: 1px solid #dadce0;
            border-radius: 4px;
            font-size: 14px;
        }
        .checkbox-group { display: flex; gap: 15px; flex-wrap: wrap; }
        .checkbox-group label { display: flex; align-items: center; gap: 5px; }
        button {
            padding: 12px 24px;
            background: #1a73e8;
            color: white;
            border: none;
            border-radius: 4px;
            font-size: 14px;
            cursor: pointer;
        }
        button:hover { background: #1557b0; }
        h1 { margin-bottom: 20px; }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
        <div>
            <span style="background: rgba(255,255,255,0.2); color: white; padding: 4px 10px; border-radius: 12px; font-size: 13px;">{{.DriverName}}</span>
            <a href="/disconnect" style="margin-left: 15px;">Disconnect</a>
        </div>
    </div>

    <div class="breadcrumb">
        <a href="/">Databases</a> /
        {{if .Database}}<a href="?action=tables&db={{.Database}}">{{.Database}}</a> /{{end}}
        Export
    </div>

    <div class="container">
        <h1>Export</h1>

        <form method="POST">
            <div class="form-section">
                <h2>Output Format</h2>
                <div class="form-group">
                    <label>Format</label>
                    <select name="format">
                        <option value="sql">SQL</option>
                        <option value="csv">CSV</option>
                        <option value="json">JSON</option>
                    </select>
                </div>
                <div class="form-group">
                    <label>Output</label>
                    <select name="output">
                        <option value="text">Show in browser</option>
                        <option value="file">Download as file</option>
                    </select>
                </div>
            </div>

            <div class="form-section">
                <h2>Options</h2>
                <div class="checkbox-group">
                    <label>
                        <input type="checkbox" name="structure" checked> Structure
                    </label>
                    <label>
                        <input type="checkbox" name="data" checked> Data
                    </label>
                </div>
            </div>

            <button type="submit">Export</button>
        </form>
    </div>
</body>
</html>`,

	"server_info.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header a { color: white; text-decoration: none; }
        .logo { font-weight: bold; font-size: 20px; }
        .container { max-width: 1200px; margin: 30px auto; padding: 0 20px; }
        .info-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        .info-card {
            background: white;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
        }
        .info-card h3 {
            color: #5f6368;
            font-size: 12px;
            text-transform: uppercase;
            letter-spacing: 0.5px;
            margin-bottom: 8px;
        }
        .info-card .value {
            font-size: 24px;
            font-weight: 500;
            color: #202124;
        }
        .section {
            background: white;
            padding: 20px;
            margin-bottom: 20px;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
            border-radius: 8px;
        }
        .section h2 { margin-bottom: 15px; color: #202124; }
        .feature-list {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
            gap: 10px;
        }
        .feature-item {
            padding: 8px 12px;
            border-radius: 4px;
            font-size: 14px;
        }
        .feature-item.yes { background: #e6f4ea; color: #137333; }
        .feature-item.no { background: #fce8e6; color: #c5221f; }
        h1 { margin-bottom: 20px; }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
        <div>
            <span style="background: rgba(255,255,255,0.2); color: white; padding: 4px 10px; border-radius: 12px; font-size: 13px;">{{.DriverName}}</span>
            <a href="/disconnect" style="margin-left: 15px;">Disconnect</a>
        </div>
    </div>

    <div class="container">
        <h1>Server Information</h1>

        <div class="info-grid">
            <div class="info-card">
                <h3>Version</h3>
                <div class="value">{{.Info.Version}}</div>
            </div>
            <div class="info-card">
                <h3>Charset</h3>
                <div class="value">{{.Info.Charset}}</div>
            </div>
            <div class="info-card">
                <h3>Collation</h3>
                <div class="value">{{.Info.Collation}}</div>
            </div>
            <div class="info-card">
                <h3>Connections</h3>
                <div class="value">{{.Info.Connections}}</div>
            </div>
            {{if .Info.Uptime}}
            <div class="info-card">
                <h3>Uptime</h3>
                <div class="value">{{.Info.Uptime}}s</div>
            </div>
            {{end}}
        </div>

        <div class="section">
            <h2>Supported Features</h2>
            <div class="feature-list">
                {{if .Features.Transactions}}
                <div class="feature-item yes">✓ Transactions</div>
                {{else}}
                <div class="feature-item no">✗ Transactions</div>
                {{end}}
                {{if .Features.Views}}
                <div class="feature-item yes">✓ Views</div>
                {{else}}
                <div class="feature-item no">✗ Views</div>
                {{end}}
                {{if .Features.Routines}}
                <div class="feature-item yes">✓ Routines</div>
                {{else}}
                <div class="feature-item no">✗ Routines</div>
                {{end}}
                {{if .Features.ForeignKeys}}
                <div class="feature-item yes">✓ Foreign Keys</div>
                {{else}}
                <div class="feature-item no">✗ Foreign Keys</div>
                {{end}}
            </div>
        </div>
    </div>
</body>
</html>`,

	"variables.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header a { color: white; text-decoration: none; }
        .logo { font-weight: bold; font-size: 20px; }
        .breadcrumb { color: #9aa0a6; font-size: 14px; margin: 20px 30px; }
        .breadcrumb a { color: #1a73e8; text-decoration: none; }
        .container { max-width: 1400px; margin: 0 auto; padding: 0 30px 30px 30px; }
        .table-wrapper { overflow-x: auto; background: white; box-shadow: 0 1px 3px rgba(0,0,0,0.1); }
        table { min-width: 100%; border-collapse: collapse; }
        th, td { padding: 10px 14px; text-align: left; border-bottom: 1px solid #e8eaed; }
        th { background: #f1f3f4; font-weight: 500; color: #3c4043; }
        tr:hover { background: #f8f9fa; }
        .var-name { font-family: 'Monaco', 'Menlo', monospace; font-size: 13px; }
        h1 { margin-bottom: 20px; }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
        <div>
            <span style="background: rgba(255,255,255,0.2); color: white; padding: 4px 10px; border-radius: 12px; font-size: 13px;">{{.DriverName}}</span>
            <a href="/disconnect" style="margin-left: 15px;">Disconnect</a>
        </div>
    </div>

    <div class="breadcrumb">
        <a href="/">Databases</a> / Variables
    </div>

    <div class="container">
        <h1>Server Variables</h1>

        <div class="table-wrapper">
            <table>
                <thead>
                    <tr>
                        <th style="width: 40%;">Variable</th>
                        <th style="width: 60%;">Value</th>
                    </tr>
                </thead>
                <tbody>
                    {{range $name, $value := .Variables}}
                    <tr>
                        <td><span class="var-name">{{$name}}</span></td>
                        <td>{{$value}}</td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
        </div>
    </div>
</body>
</html>`,

	"process_list.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header a { color: white; text-decoration: none; }
        .logo { font-weight: bold; font-size: 20px; }
        .breadcrumb { color: #9aa0a6; font-size: 14px; margin: 20px 30px; }
        .breadcrumb a { color: #1a73e8; text-decoration: none; }
        .container { max-width: 1400px; margin: 0 auto; padding: 0 30px 30px 30px; }
        .table-wrapper { overflow-x: auto; background: white; box-shadow: 0 1px 3px rgba(0,0,0,0.1); }
        table { min-width: 100%; border-collapse: collapse; }
        th, td { padding: 10px 14px; text-align: left; border-bottom: 1px solid #e8eaed; }
        th { background: #f1f3f4; font-weight: 500; color: #3c4043; }
        tr:hover { background: #f8f9fa; }
        .empty { text-align: center; padding: 40px; color: #5f6368; }
        .kill-btn {
            padding: 4px 10px;
            background: #c5221f;
            color: white;
            border: none;
            border-radius: 4px;
            cursor: pointer;
            font-size: 12px;
        }
        .kill-btn:hover { background: #9a1613; }
        h1 { margin-bottom: 20px; }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
        <div>
            <span style="background: rgba(255,255,255,0.2); color: white; padding: 4px 10px; border-radius: 12px; font-size: 13px;">{{.DriverName}}</span>
            <a href="/disconnect" style="margin-left: 15px;">Disconnect</a>
        </div>
    </div>

    <div class="breadcrumb">
        <a href="/">Databases</a> / Process List
    </div>

    <div class="container">
        <h1>Process List</h1>

        {{if .Processes}}
        <div class="table-wrapper">
            <table>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>User</th>
                        <th>Host</th>
                        <th>Database</th>
                        <th>Command</th>
                        <th>Time</th>
                        <th>State</th>
                        <th>Info</th>
                    </tr>
                </thead>
                <tbody>
                    {{range .Processes}}
                    <tr>
                        <td>{{.ID}}</td>
                        <td>{{.User}}</td>
                        <td>{{.Host}}</td>
                        <td>{{.DB}}</td>
                        <td>{{.Command}}</td>
                        <td>{{.Time}}</td>
                        <td>{{.State}}</td>
                        <td style="max-width: 400px; overflow: hidden; text-overflow: ellipsis;">{{.Info}}</td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
        </div>
        {{else}}
        <div class="empty">No processes found or not supported by this database</div>
        {{end}}
    </div>
</body>
</html>`,

	"create_table.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f5f5f5; }
        .header {
            background: #1a73e8;
            color: white;
            padding: 15px 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header a { color: white; text-decoration: none; }
        .logo { font-weight: bold; font-size: 20px; }
        .breadcrumb { color: #9aa0a6; font-size: 14px; margin: 20px 30px; }
        .breadcrumb a { color: #1a73e8; text-decoration: none; }
        .container { max-width: 900px; margin: 0 auto; padding: 0 30px 30px 30px; }
        .form-section {
            background: white;
            padding: 25px;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
            border-radius: 8px;
        }
        .form-group { margin-bottom: 20px; }
        .form-group label {
            display: block;
            margin-bottom: 8px;
            font-weight: 500;
            color: #5f6368;
        }
        input[type="text"], select, textarea {
            width: 100%;
            padding: 12px;
            border: 1px solid #dadce0;
            border-radius: 4px;
            font-size: 14px;
        }
        input:focus, select:focus, textarea:focus {
            outline: none;
            border-color: #1a73e8;
        }
        button {
            padding: 12px 24px;
            background: #1a73e8;
            color: white;
            border: none;
            border-radius: 4px;
            font-size: 14px;
            cursor: pointer;
        }
        button:hover { background: #1557b0; }
        .error {
            background: #fce8e6;
            color: #c5221f;
            padding: 12px 16px;
            border-radius: 4px;
            margin-bottom: 20px;
        }
        .note {
            color: #5f6368;
            font-size: 13px;
            margin-top: 5px;
        }
        h1 { margin-bottom: 20px; }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">🗄️ Adminer-Go</div>
        <div>
            <span style="background: rgba(255,255,255,0.2); color: white; padding: 4px 10px; border-radius: 12px; font-size: 13px;">{{.DriverName}}</span>
            <a href="/disconnect" style="margin-left: 15px;">Disconnect</a>
        </div>
    </div>

    <div class="breadcrumb">
        <a href="/">Databases</a> /
        <a href="?action=tables&db={{.Database}}">{{.Database}}</a> /
        Create Table
    </div>

    <div class="container">
        <h1>Create Table</h1>

        {{if .Error}}
        <div class="error">{{.Error}}</div>
        {{end}}

        <div class="form-section">
            <div class="note">Use SQL Query to create tables with custom schema</div>
            <br>
            <a href="?action=sql&db={{.Database}}" style="color: #1a73e8; text-decoration: none; font-size: 14px;">Go to SQL Query &rarr;</a>
        </div>
    </div>
</body>
</html>`,
}
