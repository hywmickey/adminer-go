package main

import (
	"flag"
	"fmt"
	"log"

	_ "adminer/pkg/database/mysql"
	_ "adminer/pkg/database/mssql"
	_ "adminer/pkg/database/pgsql"
	_ "adminer/pkg/database/sqlite"
	"adminer/internal/config"
	"adminer/pkg/handlers"
)

func main() {
	// 解析命令行参数
	addr := flag.String("addr", "", "Server address (e.g. :8080)")
	flag.Parse()

	// 加载配置
	cfg := config.LoadFromEnv()
	if *addr != "" {
		cfg.Server.Addr = *addr
	}

	// 创建并启动服务器
	server := handlers.NewServer(cfg)
	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	fmt.Println("\nServer stopped")
}
