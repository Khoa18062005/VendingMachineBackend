package state

import "fmt"

type HasMoneyState struct{}

func (s *HasMoneyState) InsertMoney(vm *VendingMachine, amount int) error {
	vm.LastMessage = "Lỗi: Máy đã có tiền! Vui lòng chọn sản phẩm hoặc rút tiền cũ ra."
	return fmt.Errorf("already has money")
}

func (s *HasMoneyState) EjectMoney(vm *VendingMachine) (int, error) {
	amountReturned := vm.CurrentBalance
	vm.CurrentBalance = 0
	vm.SelectedProductPrice = 0 // Reset giá khi hủy giao dịch
	vm.LastMessage = fmt.Sprintf("Đã hoàn trả lại %d VNĐ cho khách hàng.", amountReturned)
	vm.SetState(vm.NoMoneyState)
	return amountReturned, nil
}

func (s *HasMoneyState) SelectProduct(vm *VendingMachine, productID uint) error {
	// Kiểm tra kho hàng trước khi xử lý đơn
	if vm.Count <= 0 {
		vm.LastMessage = "Lỗi: Hệ thống đã hết hàng!"
		vm.SetState(vm.SoldOutState)
		return fmt.Errorf("sold out")
	}

	if vm.SelectedProductPrice > 0 && vm.CurrentBalance < vm.SelectedProductPrice {
		shortage := vm.SelectedProductPrice - vm.CurrentBalance
		vm.LastMessage = fmt.Sprintf(
			"Số dư không đủ! Bạn có %d VNĐ, cần nạp thêm %d VNĐ nữa.",
			vm.CurrentBalance, shortage,
		)
		return fmt.Errorf("insufficient balance: have %d, need %d", vm.CurrentBalance, vm.SelectedProductPrice)
	}

	vm.SelectProductID = int(productID)
	vm.LastMessage = "Xác nhận sản phẩm hợp lệ. Đang tiến hành xuất hàng..."
	vm.SetState(vm.SoldState)
	return vm.Dispense()
}

func (s *HasMoneyState) Dispense(vm *VendingMachine) error {
	vm.LastMessage = "Không thể xuất hàng trực tiếp, bạn cần chọn sản phẩm trước!"
	return fmt.Errorf("select product first")
}
