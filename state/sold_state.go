package state

import "fmt"

type SoldState struct{}

func (s *SoldState) InsertMoney(vm *VendingMachine, amount int) error {
	vm.LastMessage = "Lỗi: Máy đang trong quá trình xuất hàng, vui lòng đợi!"
	return fmt.Errorf("machine is dispensing")
}

func (s *SoldState) EjectMoney(vm *VendingMachine) (int, error) {
	amountReturned := vm.CurrentBalance
	vm.CurrentBalance = 0
	vm.SelectedProductPrice = 0
	vm.SelectProductID = 0
	vm.LastMessage = fmt.Sprintf("Đã hủy giao dịch và hoàn trả %d VNĐ. Máy quay về trạng thái chờ.", amountReturned)
	vm.SetState(vm.NoMoneyState)
	return amountReturned, nil
}

func (s *SoldState) SelectProduct(vm *VendingMachine, productID uint) error {
	vm.LastMessage = "Lỗi: Đang xử lý sản phẩm trước đó!"
	return fmt.Errorf("machine is busy")
}

func (s *SoldState) Dispense(vm *VendingMachine) error {
	// Giảm số lượng tồn kho in-memory đi 1 chai
	vm.Count--

	// Tính tiền thừa và hoàn trả cho khách
	change := 0
	if vm.SelectedProductPrice > 0 {
		change = vm.CurrentBalance - vm.SelectedProductPrice
	}
	vm.CurrentBalance = 0       // Reset số dư về 0 sau khi mua
	vm.SelectedProductPrice = 0 // Reset giá sản phẩm

	// Kiểm tra kho để chuyển đổi trạng thái tiếp theo
	if vm.Count > 0 {
		if change > 0 {
			vm.LastMessage = fmt.Sprintf(
				"Xuất hàng thành công! Trả lại %d VNĐ tiền thừa. Mời bạn nhận nước.",
				change,
			)
		} else {
			vm.LastMessage = "Xuất hàng thành công! Mời bạn nhận nước. Máy sẵn sàng cho lượt tiếp theo."
		}
		vm.SetState(vm.NoMoneyState)
	} else {
		if change > 0 {
			vm.LastMessage = fmt.Sprintf(
				"Đã xuất chai nước cuối cùng! Trả lại %d VNĐ tiền thừa. Hệ thống chính thức hết hàng.",
				change,
			)
		} else {
			vm.LastMessage = "Đã xuất chai nước cuối cùng! Hệ thống chính thức hết hàng."
		}
		vm.SetState(vm.SoldOutState)
	}
	return nil
}
