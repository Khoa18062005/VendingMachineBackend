package repository

import (
	"errors"
	"vendingmachinebackend/model"

	"gorm.io/gorm"
)

type ProductRepository struct {
	DB *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{DB: db}
}

// Lấy tất cả sản phẩm theo số lượng hàng trong kho
func (r *ProductRepository) GetAllProducts() ([]model.MachineInventory, error) {
	var inventories []model.MachineInventory
	err := r.DB.Preload("Product").Find(&inventories).Error
	return inventories, err
}

// Lấy thông tin kho của một sản phẩm cụ thể kèm theo cấu trúc Sản phẩm
func (r *ProductRepository) GetProductInventory(productID uint) (*model.MachineInventory, error) {
	var inventory model.MachineInventory
	err := r.DB.Preload("Product").Where("product_id = ?", productID).First(&inventory).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("sản phẩm không tồn tại trong máy")
	}
	return &inventory, err
}

// Giảm số lượng tồn kho đi 1 đơn vị khi mua hàng thành công
func (r *ProductRepository) DecreaseStock(productID uint) error {
	var inventory model.MachineInventory
	err := r.DB.Where("product_id = ?", productID).First(&inventory).Error
	if err != nil {
		return err
	}

	if inventory.Quantity <= 0 {
		return errors.New("sản phẩm đã hết hàng trong kho")
	}

	// Giảm số lượng và lưu lại vào DB
	inventory.Quantity -= 1
	return r.DB.Save(&inventory).Error
}
