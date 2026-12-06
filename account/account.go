package account

import (
	"fmt"
	"sync"
	"time"
)

// Bill 账单
type Bill struct {
	ID       int     `json:"id"`
	Type     string  `json:"type"`     // income收入 / expense支出
	Category string  `json:"category"` // 分类
	Amount   float64 `json:"amount"`
	Remark   string  `json:"remark"`
	CreateAt string  `json:"create_at"`
}

type BillStore struct {
	mu     sync.Mutex
	bills  map[int]Bill
	nextID int
}

func NewBillStore() *BillStore {
	return &BillStore{
		bills:  make(map[int]Bill),
		nextID: 1,
	}
}

// AddBill 新增账单
func (bs *BillStore) AddBill(tp, category string, amount float64, remark string) (int, error) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	if amount <= 0 {
		return 0, fmt.Errorf("金额必须大于0")
	}
	bill := Bill{
		ID:       bs.nextID,
		Type:     tp,
		Category: category,
		Amount:   amount,
		Remark:   remark,
		CreateAt: time.Now().Format("2006-01-02 15:04"),
	}
	bs.bills[bs.nextID] = bill
	bs.nextID++
	return bill.ID, nil
}

// GetAll 获取全部账单
func (bs *BillStore) GetAll() []Bill {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	var list []Bill
	for _, b := range bs.bills {
		list = append(list, b)
	}
	return list
}

// UpdateBill 修改账单
func (bs *BillStore) UpdateBill(id int, tp, category string, amount float64, remark string) error {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	b, ok := bs.bills[id]
	if !ok {
		return fmt.Errorf("账单不存在")
	}
	if amount <= 0 {
		return fmt.Errorf("金额必须大于0")
	}
	b.Type = tp
	b.Category = category
	b.Amount = amount
	b.Remark = remark
	bs.bills[id] = b
	return nil
}

// DeleteBill 删除账单
func (bs *BillStore) DeleteBill(id int) error {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	if _, ok := bs.bills[id]; !ok {
		return fmt.Errorf("账单不存在")
	}
	delete(bs.bills, id)
	return nil
}

// GetStats 统计：总收入、总支出、结余
func (bs *BillStore) GetStats() (income, expense, balance float64) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	for _, b := range bs.bills {
		if b.Type == "income" {
			income += b.Amount
		} else if b.Type == "expense" {
			expense += b.Amount
		}
	}
	balance = income - expense
	return
}
