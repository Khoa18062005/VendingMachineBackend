package main

import (
	"log"
	"net/http"
	"vendingmachinebackend/config"
	"vendingmachinebackend/router"
	"vendingmachinebackend/state"
)

func main() {
	// 1. Kết nối Database (đọc credentials từ file .env)
	config.ConnectDatabase()

	// 2. Lấy tổng số lượng tồn kho thực tế từ Database
	initialCount := 5 // Giá trị mặc định nếu DB không khả dụng
	if config.DB != nil {
		var result struct{ Total int }
		err := config.DB.Raw("SELECT COALESCE(SUM(quantity), 0) AS total FROM machine_inventories").
			Scan(&result).Error
		if err == nil && result.Total > 0 {
			initialCount = result.Total
			log.Printf("Đã tải tổng tồn kho từ DB: %d sản phẩm", initialCount)
		} else {
			log.Println("Không đọc được tổng kho từ DB, dùng giá trị mặc định:", initialCount)
		}
	}

	// 3. Khởi tạo đối tượng Context và các State Pattern liên quan
	machine := state.NewVendingMachine(initialCount)

	// 4. Khởi tạo bộ định tuyến Router
	r := router.NewRouter(machine)

	// 5. Lắng nghe và vận hành cổng Server
	log.Println("=== Server running at http://localhost:8080 ===")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal("Không thể khởi chạy Server: ", err)
	}
}
