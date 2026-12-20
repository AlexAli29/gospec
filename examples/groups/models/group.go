package models

type Store struct {
	StoreID string `json:"storeId" gorm:"index"`
}

type ProductGroup struct {
	Store    `gorm:"embedded"`
	ID       string         `json:"id" gorm:"primaryKey" binding:"required"`
	ParentID *string        `json:"parentId"`
	Note     *string        `json:"note,omitempty"`
	Children []ProductGroup `json:"children" gorm:"foreignKey:ParentID"`
	Enabled  bool           `json:"enabled,omitempty"`
}
