package extension

import "gorm.io/gorm"

type Repository interface {
	Create(ext *Extension) error
	FindByKey(key string) (*Extension, error)
	Update(ext *Extension) error
	DeleteByKey(key string) error
	List() ([]Extension, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ext *Extension) error {
	return r.db.Create(ext).Error
}

func (r *repository) FindByKey(key string) (*Extension, error) {
	var ext Extension
	if err := r.db.Where("key = ?", key).First(&ext).Error; err != nil {
		return nil, err
	}
	return &ext, nil
}

func (r *repository) Update(ext *Extension) error {
	return r.db.Save(ext).Error
}

func (r *repository) DeleteByKey(key string) error {
	return r.db.Where("key = ?", key).Delete(&Extension{}).Error
}

func (r *repository) List() ([]Extension, error) {
	var exts []Extension
	if err := r.db.Order("key asc").Find(&exts).Error; err != nil {
		return nil, err
	}
	return exts, nil
}
