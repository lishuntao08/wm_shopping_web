package converter

import (
	"encoding/json"
	"time"

	"example.com/product-api/internal/model"
	"example.com/product-api/internal/types"
)

func ToCategoryType(c *model.Category) *types.Category {
	if c == nil {
		return nil
	}
	return &types.Category{
		Id:    c.Id,
		Name:  c.Name,
		Slug:  c.Slug,
		Image: c.Image,
		Sort:  c.Sort,
	}
}

func ToProductType(p *model.Product) *types.Product {
	if p == nil {
		return nil
	}
	var gallery []string
	if p.Gallery.Valid && p.Gallery.String != "" {
		_ = json.Unmarshal([]byte(p.Gallery.String), &gallery)
	}
	desc := ""
	if p.Description.Valid {
		desc = p.Description.String
	}
	createdAt := ""
	if !p.CreateTime.IsZero() {
		createdAt = p.CreateTime.Format(time.RFC3339)
	}
	return &types.Product{
		Id:          p.Id,
		CategoryId:  p.CategoryId,
		Name:        p.Name,
		Slug:        p.Slug,
		Description: desc,
		Price:       p.Price,
		Currency:    p.Currency,
		Image:       p.Image,
		Gallery:     gallery,
		Stock:       p.Stock,
		Featured:    p.Featured == 1,
		CreatedAt:   createdAt,
	}
}

// GalleryToJSON serializes a gallery slice for storage.
func GalleryToJSON(gallery []string) string {
	if len(gallery) == 0 {
		return ""
	}
	b, err := json.Marshal(gallery)
	if err != nil {
		return ""
	}
	return string(b)
}

// BoolToInt converts a bool to the DB tinyint representation.
func BoolToInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
