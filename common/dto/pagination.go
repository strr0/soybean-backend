package dto

import "gorm.io/gorm"

type Pagination struct {
	Current int `json:"current" form:"current"`
	Size    int `json:"size" form:"size"`
}

func (p *Pagination) Constraint() {
	if p.Current < 1 {
		p.Current = 1
	}
	if p.Size <= 0 {
		p.Size = 20
	}
	if p.Size > 100 {
		p.Size = 100
	}
}

func (p *Pagination) GetPageIndex() int {
	if p.Current < 1 {
		return 1
	}
	return p.Current
}

func (p *Pagination) GetPageSize() int {
	if p.Size <= 0 {
		return 20
	}
	if p.Size > 100 {
		return 100
	}
	return p.Size
}

func (p *Pagination) Paginate() func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		p.Constraint()
		return db.Offset((p.Current - 1) * p.Size).Limit(p.Size)
	}
}
