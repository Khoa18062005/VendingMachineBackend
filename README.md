# 🥤 Hệ Thống Vending Machine – Backend (Go)

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![GORM](https://img.shields.io/badge/GORM-ORM-e34f26?style=for-the-badge)](https://gorm.io/)
[![MySQL](https://img.shields.io/badge/MySQL-Aiven-4479A1?style=for-the-badge&logo=mysql&logoColor=white)](https://www.mysql.com/)

Đây là phần Server (Backend) của dự án **Hệ Thống Máy Bán Hàng Tự Động (Vending Machine)**, được xây dựng như một bài tập thực hành môn học **Mẫu Thiết Kế Phần Mềm (Software Design Patterns)**.

Điểm nhấn kiến trúc của dự án là việc áp dụng triệt để **State Pattern** (nhóm Behavioral) để quản lý luồng trạng thái phức tạp của một máy bán nước tự động trong thực tế.

---

## ✨ Tính Năng Nổi Bật

- **Quản lý Trạng Thái Toàn Diện (State Pattern)**: 
  - `NoMoneyState`: Trạng thái chờ chờ khách hàng nạp tiền.
  - `HasMoneyState`: Trạng thái đã nhận tiền, cho phép chọn mua hoặc hủy.
  - `SoldState`: Trạng thái đang xuất hàng hóa.
  - `SoldOutState`: Trạng thái hết hàng, từ chối mọi giao dịch.
- **RESTful API**: Cung cấp giao tiếp chuẩn xác, nhanh chóng cho Frontend.
- **Bảo mật Thông tin (Environment Variables)**: Toàn bộ thông tin cấu hình và thông tin truy cập Database được cô lập an toàn trong file `.env`.
- **Đồng bộ Dữ liệu Thời gian thực**: Cập nhật trực tiếp số lượng tồn kho lên Cơ sở dữ liệu (Database) thông qua GORM mỗi khi giao dịch thành công.

---

## 🛠️ Công Nghệ Sử Dụng

- **Ngôn ngữ cốt lõi**: `Golang`
- **Bộ định tuyến (Router)**: `net/http` (Standard Library)
- **Truy xuất Dữ liệu (ORM)**: `gorm.io/gorm` và `gorm.io/driver/mysql`
- **Cơ sở dữ liệu**: `MySQL` (triển khai trên nền tảng Cloud Aiven)

---

## 📂 Cấu Trúc Thư Mục

```text
VendingMachineBackend/
├── config/
│   └── config.go             # Cấu hình kết nối DB và load biến môi trường
├── model/
│   ├── inventory.go          # Entity Quản lý Tồn kho
│   └── product.go            # Entity Thông tin Sản phẩm
├── repository/
│   └── product_repository.go # Tầng thao tác trực tiếp với Database
├── router/
│   └── router.go             # Khai báo và xử lý các API endpoints
├── state/
│   ├── context.go            # Lớp Context của State Pattern (VendingMachine)
│   ├── state_interface.go    # Interface quy định hành vi của các State
│   ├── no_money_state.go     # Xử lý Logic khi máy chưa có tiền
│   ├── has_money_state.go    # Xử lý Logic khi máy đã nhận tiền
│   ├── sold_state.go         # Xử lý Logic lúc xuất hàng & tính tiền thừa
│   └── sold_out_state.go     # Xử lý Logic khi máy trống không
├── .env                      # [Cần tự tạo] Lưu trữ thông tin nhạy cảm
├── main.go                   # Entry point khởi chạy Server
└── go.mod / go.sum           # Quản lý dependencies
```

---

## 🚀 Hướng Dẫn Cài Đặt & Khởi Chạy

### 1. Yêu cầu hệ thống
- Đã cài đặt [Go](https://go.dev/dl/) (phiên bản 1.21 trở lên).
- Có quyền truy cập vào CSDL MySQL của nhóm (đã deploy trên Aiven).

### 2. Thiết lập cấu hình (Biến môi trường)
Bắt buộc phải tạo một file `.env` nằm ở thư mục gốc của Backend (`VendingMachineBackend/.env`) với nội dung tương tự như sau:

```env
DB_USER=tên_đăng_nhập
DB_PASSWORD=mật_khẩu
DB_HOST=địa_chỉ_host_mysql
DB_PORT=cổng_kết_nối
DB_NAME=tên_database
```
*(Lưu ý: File `.env` này đã được liệt kê trong `.gitignore` để tránh rò rỉ thông tin).*

### 3. Khởi chạy Server
Mở terminal tại thư mục `VendingMachineBackend`, chạy lệnh:

```bash
# Tải các thư viện cần thiết
go mod tidy

# Chạy server
go run main.go
```

Server sẽ khởi động và lắng nghe ở cổng `http://localhost:8080`.

---

## 🌐 Danh Sách API Endpoints

| Method | Endpoint | Mô tả |
|---|---|---|
| `GET`  | `/api/machine/status` | Lấy trạng thái hiện tại (số dư, trạng thái, tồn kho). |
| `GET`  | `/api/products` | Lấy danh sách sản phẩm và tồn kho từ Database. |
| `POST` | `/api/machine/insert?amount={x}`| Nạp một số tiền `{x}` VNĐ vào máy. |
| `POST` | `/api/machine/select?id={y}` | Chọn mua sản phẩm có ID là `{y}`. |
| `POST` | `/api/machine/eject` | Hủy giao dịch, nhận lại tiền thừa. |

---

## 🧑‍💻 Thông Tin Nhóm
- **Môn học**: Mẫu Thiết Kế Phần Mềm
- **GVHD**: ThS. Nguyễn Trần Thi Văn
- **Nhóm thực hiện**: 
+ Nguyễn Quốc Khoa - 23110116 (Khoa Công nghệ Thông tin)
+ Nguyễn Ngọc Thiện - 23110154 (Khoa Công nghệ Thông tin)
+ Nghiêm Phú Đăng Quân - 23110144 (Khoa Công nghệ Thông tin)

