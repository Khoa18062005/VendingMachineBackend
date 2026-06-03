package state

import "fmt"

type HasMoneyState struct{}

func (s *HasMoneyState) InsertMoney(vm *VendingMachine, amount int) error {
	vm.LastMessage = "Lỗi: Máy đã có tiền! Vui lòng chọn sản phẩm hoặc ấn hủy giao dịch để nhận lại tiền."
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
			"Số dư không đủ! Bạn có %d VNĐ, cần nạp thêm %d VNĐ, bạn vui lòng ấn 'Hủy giao dịch' để nhận lại tiền và nạp nhiều hơn số tiền đủ để mua sản phẩm.",
			vm.CurrentBalance, shortage,
		)
		return fmt.Errorf("insufficient balance: have %d, need %d", vm.CurrentBalance, vm.SelectedProductPrice)
	}

	vm.SelectProductID = int(productID)
	vm.LastMessage = "Đơn hàng đã được xử lý. Vui lòng bấm 'Nhận hàng' để nhận sản phẩm hoặc ấn 'Hủy giao dịch' để nhận lại tiền."
	vm.SetState(vm.SoldState)
	return nil
}

func (s *HasMoneyState) Dispense(vm *VendingMachine) error {
	vm.LastMessage = "Không thể xuất hàng trực tiếp, bạn cần chọn sản phẩm trước!"
	return fmt.Errorf("select product first")
}
