package router

import (
	"encoding/json"
	"net/http"
	"strconv"
	"vendingmachinebackend/config"
	"vendingmachinebackend/state"
)

type APIResponse struct {
	Status         string `json:"status"`          // "success" hoặc "error"
	Message        string `json:"message"`         // Thông báo hiển thị lên màn hình LCD
	CurrentState   string `json:"current_state"`   // Tên lớp trạng thái hiện tại
	CurrentBalance int    `json:"current_balance"` // Số dư tài khoản hiện tại
	Count          int    `json:"count"`           // Tổng số lượng sản phẩm còn lại trong kho
}

type productInventoryResponse struct {
	ID        uint `gorm:"primaryKey;column:id" json:"id"`
	ProductID uint `gorm:"column:product_id" json:"product_id"`
	Quantity  int  `gorm:"column:quantity" json:"quantity"`
}

func (productInventoryResponse) TableName() string { return "machine_inventories" }

type productResponse struct {
	ID               uint                     `gorm:"primaryKey;column:id" json:"id"`
	Name             string                   `gorm:"column:name" json:"name"`
	Price            int                      `gorm:"column:price" json:"price"`
	ImageURL         string                   `gorm:"column:image_url" json:"image_url"`
	MachineInventory productInventoryResponse `gorm:"foreignKey:ProductID" json:"inventory"`
}

func (productResponse) TableName() string { return "products" }

// corsMiddleware xử lý cấu hình CORS mở đường kết nối liên cổng giữa React và Go
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// writeJSON là helper để trả về JSON response với status code
func writeJSON(w http.ResponseWriter, httpStatus int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	json.NewEncoder(w).Encode(v)
}

// NewRouter khởi tạo bộ định tuyến ServeMux và đăng ký toàn bộ các Endpoint
func NewRouter(machine *state.VendingMachine) *http.ServeMux {
	mux := http.NewServeMux()

	// ─────────────────────────────────────────────────────────────────────────
	// Endpoint 1: Lấy trạng thái hiện tại của máy
	// ─────────────────────────────────────────────────────────────────────────
	mux.HandleFunc("/api/machine/status", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Phương thức không được hỗ trợ", http.StatusMethodNotAllowed)
			return
		}

		writeJSON(w, http.StatusOK, APIResponse{
			Status:         "success",
			Message:        "Tải dữ liệu hệ thống thành công.",
			CurrentState:   machine.GetCurrentStateName(),
			CurrentBalance: machine.CurrentBalance,
			Count:          machine.GetCount(),
		})
	}))

	// ─────────────────────────────────────────────────────────────────────────
	// Endpoint 2: Nạp tiền vào máy
	// ─────────────────────────────────────────────────────────────────────────
	mux.HandleFunc("/api/machine/insert", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Phương thức không được hỗ trợ", http.StatusMethodNotAllowed)
			return
		}

		amountParam := r.URL.Query().Get("amount")
		amount := 10000
		if amountParam != "" {
			if val, err := strconv.Atoi(amountParam); err == nil {
				amount = val
			}
		}

		// Kiểm tra số tiền nạp phải là số dương hợp lệ
		if amount <= 0 {
			writeJSON(w, http.StatusBadRequest, APIResponse{
				Status:         "error",
				Message:        "Số tiền nạp không hợp lệ! Vui lòng nhập số dương.",
				CurrentState:   machine.GetCurrentStateName(),
				CurrentBalance: machine.CurrentBalance,
				Count:          machine.GetCount(),
			})
			return
		}

		err := machine.InsertMoney(amount)

		httpStatus := http.StatusOK
		status := "success"
		if err != nil {
			httpStatus = http.StatusBadRequest
			status = "error"
		}

		writeJSON(w, httpStatus, APIResponse{
			Status:         status,
			Message:        machine.GetLastMessage(),
			CurrentState:   machine.GetCurrentStateName(),
			CurrentBalance: machine.CurrentBalance,
			Count:          machine.GetCount(),
		})
	}))

	// ─────────────────────────────────────────────────────────────────────────
	// Endpoint 3: Chọn sản phẩm để mua
	// ─────────────────────────────────────────────────────────────────────────
	mux.HandleFunc("/api/machine/select", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Phương thức không được hỗ trợ", http.StatusMethodNotAllowed)
			return
		}

		idParam := r.URL.Query().Get("id")
		var productID uint = 1
		if idParam != "" {
			if val, err := strconv.Atoi(idParam); err == nil && val > 0 {
				productID = uint(val)
			}
		}

		if config.DB != nil {
			var price int
			config.DB.Raw(
				"SELECT price FROM products WHERE id = ? AND deleted_at IS NULL",
				productID,
			).Scan(&price)
			machine.SelectedProductPrice = price
		}

		err := machine.SelectProduct(productID)

		httpStatus := http.StatusOK
		status := "success"
		if err != nil {
			httpStatus = http.StatusBadRequest
			status = "error"
		}

		writeJSON(w, httpStatus, APIResponse{
			Status:         status,
			Message:        machine.GetLastMessage(),
			CurrentState:   machine.GetCurrentStateName(),
			CurrentBalance: machine.CurrentBalance,
			Count:          machine.GetCount(),
		})
	}))

	// ─────────────────────────────────────────────────────────────────────────
	// Endpoint 4: Xuất hàng (Dispense) — bước riêng sau khi chọn sản phẩm
	// ─────────────────────────────────────────────────────────────────────────
	mux.HandleFunc("/api/machine/dispense", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Phương thức không được hỗ trợ", http.StatusMethodNotAllowed)
			return
		}

		// Lưu productID trước khi Dispense reset nó
		productID := machine.SelectProductID

		err := machine.Dispense()

		// Nếu xuất hàng thành công, đồng bộ giảm tồn kho trong Database
		if err == nil && config.DB != nil {
			config.DB.Exec(
				"UPDATE machine_inventories SET quantity = quantity - 1 WHERE product_id = ? AND quantity > 0",
				productID,
			)
		}

		httpStatus := http.StatusOK
		status := "success"
		if err != nil {
			httpStatus = http.StatusBadRequest
			status = "error"
		}

		writeJSON(w, httpStatus, APIResponse{
			Status:         status,
			Message:        machine.GetLastMessage(),
			CurrentState:   machine.GetCurrentStateName(),
			CurrentBalance: machine.CurrentBalance,
			Count:          machine.GetCount(),
		})
	}))

	// ─────────────────────────────────────────────────────────────────────────
	// Endpoint 4: Hủy giao dịch và hoàn trả tiền
	// ─────────────────────────────────────────────────────────────────────────
	mux.HandleFunc("/api/machine/eject", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Phương thức không được hỗ trợ", http.StatusMethodNotAllowed)
			return
		}

		// [BUG-07 FIX] Xử lý lỗi từ EjectMoney thay vì bỏ qua bằng _
		_, err := machine.EjectMoney()

		httpStatus := http.StatusOK
		status := "success"
		if err != nil {
			httpStatus = http.StatusBadRequest
			status = "error"
		}

		writeJSON(w, httpStatus, APIResponse{
			Status:         status,
			Message:        machine.GetLastMessage(),
			CurrentState:   machine.GetCurrentStateName(),
			CurrentBalance: machine.CurrentBalance,
			Count:          machine.GetCount(),
		})
	}))

	// ─────────────────────────────────────────────────────────────────────────
	// Endpoint 5: Lấy danh sách sản phẩm từ Database
	// ─────────────────────────────────────────────────────────────────────────
	mux.HandleFunc("/api/products", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Phương thức không được hỗ trợ", http.StatusMethodNotAllowed)
			return
		}

		// Kiểm tra an toàn: Tránh nil pointer dereference
		if config.DB == nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"status":  "error",
				"message": "Hệ thống lỗi: Biến config.DB đang bị nil. Vui lòng kiểm tra file .env!",
			})
			return
		}

		// [BUG-09] Sử dụng package-level struct productResponse thay vì inline
		var products []productResponse
		if err := config.DB.Preload("MachineInventory").Find(&products).Error; err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"status":  "error",
				"message": "Lỗi kết nối cơ sở dữ liệu: " + err.Error(),
			})
			return
		}

		writeJSON(w, http.StatusOK, products)
	}))

	return mux
}
