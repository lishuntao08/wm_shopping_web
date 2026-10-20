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
	var params []types.ParamItem
	if p.Params.Valid && p.Params.String != "" {
		_ = json.Unmarshal([]byte(p.Params.String), &params)
	}
	var specs []types.SpecGroup
	if p.Specs.Valid && p.Specs.String != "" {
		_ = json.Unmarshal([]byte(p.Specs.String), &specs)
	}
	var detailImages []string
	if p.DetailImages.Valid && p.DetailImages.String != "" {
		_ = json.Unmarshal([]byte(p.DetailImages.String), &detailImages)
	}
	desc := ""
	if p.Description.Valid {
		desc = p.Description.String
	}
	detailText := ""
	if p.DetailText.Valid {
		detailText = p.DetailText.String
	}
	createdAt := ""
	if !p.CreateTime.IsZero() {
		createdAt = p.CreateTime.Format(time.RFC3339)
	}
	return &types.Product{
		Id:           p.Id,
		CategoryId:   p.CategoryId,
		Name:         p.Name,
		Slug:         p.Slug,
		Description:  desc,
		Price:        p.Price,
		Currency:     p.Currency,
		Image:        p.Image,
		Gallery:      gallery,
		Video:        p.Video,
		Params:       params,
		Specs:        specs,
		DetailImages: detailImages,
		DetailText:   detailText,
		Stock:        p.Stock,
		Featured:     p.Featured == 1,
		CreatedAt:    createdAt,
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

// ParamsToJSON serializes product params for storage.
func ParamsToJSON(params []types.ParamItem) string {
	if len(params) == 0 {
		return ""
	}
	b, err := json.Marshal(params)
	if err != nil {
		return ""
	}
	return string(b)
}

// SpecsToJSON serializes product specs for storage.
func SpecsToJSON(specs []types.SpecGroup) string {
	if len(specs) == 0 {
		return ""
	}
	b, err := json.Marshal(specs)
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
