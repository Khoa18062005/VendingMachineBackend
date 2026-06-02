package state

type VendingMachineState interface {
	InsertMoney(vendingMachine *VendingMachine, amount int) error
	EjectMoney(vendingMachine *VendingMachine) (int, error)
	SelectProduct(vendingMachine *VendingMachine, productID uint) error
	Dispense(vendingMachine *VendingMachine) error
}
