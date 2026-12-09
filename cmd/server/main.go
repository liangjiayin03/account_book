package main

import (
	"account_book/handler"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Bill struct {
	ID       int
	Type     string  // 收入income / 支出expense
	Category string  // 分类：餐饮、其他等
	Amount   float64 //金额
	Remark   string  //备注
	CreateAt string  //创建时间
	Image    string
}

// openDB 打开 sqlite 数据库
func openDB() (*sql.DB, error) {
	dbPath := "account.db"
	absPath, _ := filepath.Abs(dbPath)
	fmt.Printf("数据库文件绝对路径: %s\n", absPath)

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	// 校验数据库真实连通
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping数据库失败: %w", err)
	}
	// sqlite文件模式最大连接设置1
	db.SetMaxOpenConns(1)
	return db, nil
}

// createTable 创建账单表
func createTable(db *sql.DB) error {
	sqlStr := `
CREATE TABLE IF NOT EXISTS bill (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	type TEXT NOT NULL,
	category TEXT NOT NULL,
	amount REAL NOT NULL,
	remark TEXT,
	create_at TEXT NOT NULL,
	images TEXT
);`
	_, err := db.Exec(sqlStr)
	return err
}

func main() {
	db, err := openDB()
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()

	// 初始化数据表
	if err := createTable(db); err != nil {
		log.Fatal("建表失败：", err)
	}
	fmt.Println("✅ 表初始化完成")

	// 把真实db传给handler    修复原BUG
	hd := handler.NewBillHandler(db)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /account", hd.ListBill)
	mux.HandleFunc("POST /account", hd.AddBill)
	mux.HandleFunc("PUT /account/{id}", hd.UpdateBill)
	mux.HandleFunc("DELETE /account/{id}", hd.DeleteBill)
	mux.HandleFunc("GET /stats", hd.GetStats)
	mux.HandleFunc("POST /upload", hd.Addphoto)

	// 静态网页托管
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("GET /", fs)
	uploadFs := http.FileServer(http.Dir("./uploads"))
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", uploadFs))

	fmt.Println("记账服务启动：http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
