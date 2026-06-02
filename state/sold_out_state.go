package state

import "fmt"

type SoldOutState struct{}

func (s *SoldOutState) InsertMoney(vm *VendingMachine, amount int) error {
	vm.LastMessage = fmt.Sprintf(
		"Máy đã hết hàng! Không thể nhận %d VNĐ. Vui lòng thử máy bán hàng khác.",
		amount,
	)
	return fmt.Errorf("machine is sold out")
}

func (s *SoldOutState) EjectMoney(vm *VendingMachine) (int, error) {
	vm.LastMessage = "Máy hết hàng và không có số dư để hoàn trả."
	return 0, nil
}

func (s *SoldOutState) SelectProduct(vm *VendingMachine, productID uint) error {
	vm.LastMessage = "Lỗi không thể chọn: Máy đã hết sạch hàng!"
	return fmt.Errorf("sold out")
}

func (s *SoldOutState) Dispense(vm *VendingMachine) error {
	vm.LastMessage = "Hệ thống kho trống, không thể thực thi xuất hàng!"
	return fmt.Errorf("inventory empty")
}
