package handler

import (
	"account_book/account"
	"encoding/json"
	"net/http"
	"strconv"
)

type billHandler struct {
	store *account.BillStore
}

func NewBillHandler() *billHandler {
	return &billHandler{store: account.NewBillStore()}
}

// ListBill GET /account 查询全部账单
func (bh *billHandler) ListBill(w http.ResponseWriter, r *http.Request) {
	list := bh.store.GetAll()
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
	id, err := bh.store.AddBill(req.Type, req.Category, req.Amount, req.Remark)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	renderJSON(w, map[string]any{"ok": true, "id": id})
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
	err = bh.store.UpdateBill(id, req.Type, req.Category, req.Amount, req.Remark)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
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
	err = bh.store.DeleteBill(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	renderJSON(w, map[string]any{"ok": true})
}

// GetStats GET /stats 获取统计数据
func (bh *billHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	income, expense, balance := bh.store.GetStats()
	renderJSON(w, map[string]any{
		"income":  income,
		"expense": expense,
		"balance": balance,
	})
}
func (bh *billHandler) GetBill(w http.ResponseWriter, r *http.Request) {

}
