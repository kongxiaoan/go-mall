package repository

import (
	"errors"
	"fmt"
	"go-mall/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ProductRepository 负责商品数据的存取
// 当前版本用内存 map 模拟数据库
// 后面接 MySQL 后，这一层会改成 GORM 查询 products 表
type ProductRepository struct {
	//mu       sync.RWMutex             // 读写锁，保证并发安全
	//products map[int64]*model.Product // 用商品 ID 存储商品
	db *gorm.DB
}

// NewProductRepository 创建商品仓储对象
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

// initMockData 初始化模拟商品数据
//func (r *ProductRepository) initMockData() {
//	r.products[1] = &model.Product{
//		ID:          1,
//		Name:        "Go 语言实战课程",
//		Description: "适合初学者的 Go 后端项目实战课程",
//		Price:       99.00,
//		Stock:       100,
//	}
//
//	r.products[2] = &model.Product{
//		ID:          2,
//		Name:        "微服务架构入门",
//		Description: "从单体服务到微服务拆分的完整学习资料",
//		Price:       129.00,
//		Stock:       50,
//	}
//
//	r.products[3] = &model.Product{
//		ID:          3,
//		Name:        "Redis 缓存实战",
//		Description: "讲解 Redis 缓存、分布式锁、缓存击穿等场景",
//		Price:       79.00,
//		Stock:       80,
//	}
//}

// FindAll 查询所有商品
func (r *ProductRepository) FindAll() ([]*model.Product, error) {
	var products []*model.Product

	// 按 id 升序查询商品列表
	// 对应 SQL：
	// SELECT * FROM products ORDER BY id ASC;
	if err := r.db.Order("id ASC").Find(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
	//r.mu.RLock()
	//defer r.mu.RUnlock()
	//
	//// 创建商品切片
	////map 不适合直接作为接口列表返回
	////通常会转换成 slice
	//products := make([]*model.Product, 0, len(r.products))
	//
	//// 遍历 map，把商品放入切片
	//for _, product := range r.products {
	//	products = append(products, product)
	//}
	//
	//return products, nil
}

// FindByID 根据商品 ID 查询商品
func (r *ProductRepository) FindByID(id int64) (*model.Product, error) {
	var product model.Product

	// 根据主键查询商品
	err := r.db.First(&product, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 保留 gorm.ErrRecordNotFound 的错误语义，让 service 层可以用 errors.Is 判断并写入空值缓存。
			return nil, fmt.Errorf("%w: 商品不存在", gorm.ErrRecordNotFound)
		}

		return nil, err
	}

	return &product, nil
	//r.mu.RLock()
	//defer r.mu.RUnlock()
	//
	//product, ok := r.products[id]
	//if !ok {
	//	return nil, errors.New("商品不存在")
	//}
	//
	//return product, nil
}

// Count 统计商品数量
// 用于判断是否需要初始化商品数据
func (r *ProductRepository) Count() (int64, error) {
	var count int64

	if err := r.db.Model(&model.Product{}).Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

// CreateBatch 批量创建商品
// 用于项目启动时初始化模拟商品数据
func (r *ProductRepository) CreateBatch(products []*model.Product) error {
	return r.db.Create(&products).Error
}

// FindByIDForUpdate 在事务中查询商品，并加行锁
// 作用：创建订单扣库存时，避免多个事务同时修改同一行库存
func (r *ProductRepository) FindByIDForUpdate(
	tx *gorm.DB, id int64) (*model.Product, error) {
	var product model.Product
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&product, id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: %s", gorm.ErrRecordNotFound, err)
		}
		return nil, err
	}

	return &product, nil
}

// UpdateStockInTx 在事务中更新商品库存
func (r *ProductRepository) UpdateStockInTx(
	tx *gorm.DB, productID int64, newStock int) error {
	result := tx.Model(&model.Product{}).
		Where("id = ?", productID).
		Update("stock", newStock)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("商品不存在")
	}
	return nil
}
