package state

import "fmt"

type NoMoneyState struct{}

func (s *NoMoneyState) InsertMoney(vm *VendingMachine, amount int) error {
	vm.CurrentBalance += amount
	vm.LastMessage = fmt.Sprintf("Nạp thành công %d VNĐ. Quý khách vui lòng chọn sản phẩm hoặc ấn hủy giao dịch để nhận lại tiền.", amount)
	vm.SetState(vm.HasMoneyState)
	return nil
}

func (s *NoMoneyState) EjectMoney(vm *VendingMachine) (int, error) {
	vm.LastMessage = "Lỗi: Máy chưa nhận được tiền, không thể hoàn tác!"
	return 0, fmt.Errorf("no money to eject")
}

func (s *NoMoneyState) SelectProduct(vm *VendingMachine, productID uint) error {
	vm.LastMessage = "Lỗi: Vui lòng nạp tiền trước khi chọn sản phẩm!"
	return fmt.Errorf("money required")
}

func (s *NoMoneyState) Dispense(vm *VendingMachine) error {
	vm.LastMessage = "Không thể xuất hàng ở trạng thái này!"
	return fmt.Errorf("cannot dispense")
}
