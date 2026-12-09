package models

import (
	"math"

	"github.com/jinzhu/gorm"
)

type Pagination struct {
	Limit      int         `json:"limit,omitempty;query:limit"`
	Page       int         `json:"page,omitempty;query:page"`
	Sort       string      `json:"sort,omitempty;query:sort"`
	TotalRows  int64       `json:"total_rows"`
	TotalPages int         `json:"total_pages"`
	Rows       interface{} `json:"rows"`
}

func (p *Pagination) GetOffset() int {
	return (p.GetPage() - 1) * p.GetLimit()
}

func (p *Pagination) GetLimit() int {
	if p.Limit == 0 {
		p.Limit = 10
	}
	return p.Limit
}

func (p *Pagination) GetPage() int {
	if p.Page == 0 {
		p.Page = 1
	}
	return p.Page
}

func (p *Pagination) GetSort() string {
	if p.Sort == "" {
		p.Sort = "Id desc"
	}
	return p.Sort
}

func (p *Pagination) find(db *gorm.DB, rows interface{}) error {
	if err := db.Model(rows).Count(&p.TotalRows).Error; err != nil {
		return err
	}
	p.TotalPages = int(math.Ceil(float64(p.TotalRows) / float64(p.GetLimit())))
	return db.Offset(p.GetOffset()).Limit(p.GetLimit()).Order(p.GetSort()).Find(rows).Error
}
