package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

type Bill struct {
	ID       int     `json:"id"`
	Type     string  `json:"type"`
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Remark   string  `json:"remark"`
	CreateAt string  `json:"create_at"`
}

type billHandler struct {
	db *sql.DB // 持有数据库连接，修复原BUG
}

// NewBillHandler 接收数据库连接，保存到handler结构体
func NewBillHandler(db *sql.DB) *billHandler {
	return &billHandler{db: db}
}

// ListBill GET /account 查询全部账单
func (bh *billHandler) ListBill(w http.ResponseWriter, r *http.Request) {
	rows, err := bh.db.Query(`SELECT id, type, category, amount, remark, create_at FROM bill ORDER BY id DESC`)
	if err != nil {
		http.Error(w, "查询失败:"+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var list []Bill
	for rows.Next() {
		var b Bill
		err := rows.Scan(&b.ID, &b.Type, &b.Category, &b.Amount, &b.Remark, &b.CreateAt)
		if err != nil {
			http.Error(w, "读取行失败:"+err.Error(), http.StatusInternalServerError)
			return
		}
		list = append(list, b)
	}
	renderJSON(w, list)
}

// AddBill POST /account 新增账单
func (bh *billHandler) AddBill(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type     string  `json:"type"`
		Category string  `json:"category"`
		Amount   float64 `json:"amount"`
		Remark   string  `json:"remark"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "json解析失败", http.StatusBadRequest)
		return
	}
	if req.Type != "income" && req.Type != "expense" {
		http.Error(w, "类型只能是income或expense", http.StatusBadRequest)
		return
	}

	now := time.Now().Format("2006-01-02 15:04")
	res, err := bh.db.Exec(
		`INSERT INTO bill(type, category, amount, remark, create_at) VALUES (?,?,?,?,?)`,
		req.Type, req.Category, req.Amount, req.Remark, now,
	)
	if err != nil {
		http.Error(w, "插入数据库失败:"+err.Error(), http.StatusInternalServerError)
		return
	}
	newID, _ := res.LastInsertId()
	renderJSON(w, map[string]any{"ok": true, "id": newID})
}

// UpdateBill PUT /account/{id} 修改账单
func (bh *billHandler) UpdateBill(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "id错误", http.StatusBadRequest)
		return
	}

	var req struct {
		Type     string  `json:"type"`
		Category string  `json:"category"`
		Amount   float64 `json:"amount"`
		Remark   string  `json:"remark"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "json解析失败", http.StatusBadRequest)
		return
	}

	rt, err := bh.db.Exec(`UPDATE bill SET type=?,category=?,amount=?,remark=? WHERE id=?`,
		req.Type, req.Category, req.Amount, req.Remark, id)
	if err != nil {
		http.Error(w, "更新失败:"+err.Error(), http.StatusInternalServerError)
		return
	}
	affect, _ := rt.RowsAffected()
	if affect == 0 {
		http.Error(w, "记录不存在", http.StatusNotFound)
		return
	}
	renderJSON(w, map[string]any{"ok": true})
}

// DeleteBill DELETE /account/{id} 删除账单
func (bh *billHandler) DeleteBill(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "id错误", http.StatusBadRequest)
		return
	}
	ret, err := bh.db.Exec(`DELETE FROM bill WHERE id = ?`, id)
	if err != nil {
		http.Error(w, "删除失败:"+err.Error(), http.StatusInternalServerError)
		return
	}
	affect, _ := ret.RowsAffected()
	if affect == 0 {
		http.Error(w, "记录不存在", http.StatusNotFound)
		return
	}
	renderJSON(w, map[string]any{"ok": true})
}

// GetStats GET /stats 获取统计数据
func (bh *billHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	var income, expense float64
	err := bh.db.QueryRow(`
SELECT 
IFNULL(SUM(CASE WHEN type='income' THEN amount END),0),
IFNULL(SUM(CASE WHEN type='expense' THEN amount END),0) 
FROM bill`).Scan(&income, &expense)
	if err != nil {
		http.Error(w, "统计查询失败:"+err.Error(), http.StatusInternalServerError)
		return
	}
	balance := income - expense
	renderJSON(w, map[string]any{
		"income":  income,
		"expense": expense,
		"balance": balance,
	})
}
