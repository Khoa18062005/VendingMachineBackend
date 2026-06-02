package state

type VendingMachine struct {
	CurrentState         VendingMachineState
	CurrentBalance       int
	SelectProductID      int
	SelectedProductPrice int // Giá sản phẩm đang chọn (được set từ router trước khi gọi SelectProduct)
	LastMessage          string
	Count                int
	// State patterns
	NoMoneyState  VendingMachineState
	HasMoneyState VendingMachineState
	SoldState     VendingMachineState
	SoldOutState  VendingMachineState
}

func NewVendingMachine(initialCount int) *VendingMachine {
	vm := &VendingMachine{
		CurrentBalance: 0,
		Count:          initialCount,
	}
	vm.NoMoneyState = &NoMoneyState{}
	vm.HasMoneyState = &HasMoneyState{}
	vm.SoldState = &SoldState{}
	vm.SoldOutState = &SoldOutState{}

	// Kiểm tra nếu số lượng nước ban đầu lớn hơn 0 thì ở trạng thái chờ tiền, ngược lại là hết hàng
	if initialCount > 0 {
		vm.CurrentState = vm.NoMoneyState
	} else {
		vm.CurrentState = vm.SoldOutState
	}

	return vm
}

func (vm *VendingMachine) SetState(state VendingMachineState) {
	vm.CurrentState = state
}

func (vm *VendingMachine) InsertMoney(amount int) error {
	return vm.CurrentState.InsertMoney(vm, amount)
}

func (vm *VendingMachine) EjectMoney() (int, error) {
	return vm.CurrentState.EjectMoney(vm)
}

func (vm *VendingMachine) SelectProduct(productID uint) error {
	return vm.CurrentState.SelectProduct(vm, productID)
}

func (vm *VendingMachine) Dispense() error {
	return vm.CurrentState.Dispense(vm)
}

func (m *VendingMachine) GetCurrentStateName() string {
	if m.CurrentState == m.NoMoneyState {
		return "NoMoneyState"
	} else if m.CurrentState == m.HasMoneyState {
		return "HasMoneyState"
	} else if m.CurrentState == m.SoldState {
		return "SoldState"
	} else if m.CurrentState == m.SoldOutState {
		return "SoldOutState"
	}
	return "UnknownState"
}
func (m *VendingMachine) GetCount() int {
	return m.Count
}
func (m *VendingMachine) GetLastMessage() string {
	return m.LastMessage
}
