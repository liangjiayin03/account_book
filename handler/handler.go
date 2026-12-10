package handler

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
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
	Image    string  `json:"image"`
}

type billHandler struct {
	db *sql.DB
}

func NewBillHandler(db *sql.DB) *billHandler {
	return &billHandler{db: db}
}

// ListBill GET /account 查询全部账单
func (bh *billHandler) ListBill(w http.ResponseWriter, r *http.Request) {
	rows, err := bh.db.Query(`SELECT id, type, category, amount, remark, create_at, images FROM bill ORDER BY id DESC`)
	if err != nil {
		http.Error(w, "查询失败:"+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var list []Bill
	for rows.Next() {
		var b Bill
		err := rows.Scan(&b.ID, &b.Type, &b.Category, &b.Amount, &b.Remark, &b.CreateAt, &b.Image)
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
		Image    string  `json:"image"`
		Date     string  `json:"date"`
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

	createdAt := time.Now().Format("2006-01-02 15:04")
	if req.Date != "" {
		date, err := time.Parse(time.DateOnly, req.Date)
		if err != nil || date.Year() < 1 {
			http.Error(w, "账单日期无效", http.StatusBadRequest)
			return
		}
		createdAt = date.Format(time.DateOnly)
	}
	res, err := bh.db.Exec(
		`INSERT INTO bill(type, category, amount, remark, create_at, images) VALUES (?,?,?,?,?,?)`,
		req.Type, req.Category, req.Amount, req.Remark, createdAt, req.Image,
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
		Image    string  `json:"image"`
		Date     string  `json:"date"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "json解析失败", http.StatusBadRequest)
		return
	}

	if req.Date != "" {
		date, err := time.Parse(time.DateOnly, req.Date)
		if err != nil || date.Year() < 1 {
			http.Error(w, "账单日期无效", http.StatusBadRequest)
			return
		}
		req.Date = date.Format(time.DateOnly)
	}

	rt, err := bh.db.Exec(
		`UPDATE bill SET type=?, category=?, amount=?, remark=?, images=?,
			create_at=CASE
				WHEN ? = '' OR substr(create_at, 1, 10) = ? THEN create_at
				ELSE ?
			END
		 WHERE id=?`,
		req.Type, req.Category, req.Amount, req.Remark, req.Image,
		req.Date, req.Date, req.Date, id,
	)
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
	if req.Type != "income" && req.Type != "expense" {
		http.Error(w, "类型只能是 income 或 expense", http.StatusBadRequest)
		return
	}
	if req.Amount <= 0 {
		http.Error(w, "金额必须大于 0", http.StatusBadRequest)
		return
	}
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
	err := bh.db.QueryRow(` SELECT  IFNULL(SUM(CASE WHEN type='income' THEN amount END),0), IFNULL(SUM(CASE WHEN type='expense' THEN amount END),0)  FROM bill`).Scan(&income, &expense)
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

// Addphoto POST /upload 上传图片，返回图片访问url
func (bh *billHandler) Addphoto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "请求方式错误", http.StatusMethodNotAllowed)
		return
	}
	err := r.ParseMultipartForm(10 << 20) // 10MB
	if err != nil {
		http.Error(w, "文件过大："+err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "获取上传文件失败："+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		http.Error(w, "只支持 jpg、png 图片", http.StatusBadRequest)
		return
	}

	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		http.Error(w, "创建上传目录失败："+err.Error(), http.StatusInternalServerError)
		return
	}
	saveName := strconv.FormatInt(time.Now().UnixNano(), 10) + ext
	savePath := filepath.Join(uploadDir, saveName)

	out, err := os.Create(savePath)
	if err != nil {
		http.Error(w, "保存文件失败："+err.Error(), http.StatusInternalServerError)
		return
	}
	defer out.Close()
	_, err = io.Copy(out, file)
	if err != nil {
		http.Error(w, "写入文件失败："+err.Error(), http.StatusInternalServerError)
		return
	}

	imgUrl := "/uploads/" + saveName
	renderJSON(w, map[string]any{"ok": true, "url": imgUrl})
}
