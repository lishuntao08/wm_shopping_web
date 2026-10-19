package user

import (
	"database/sql"
	"time"

	"example.com/product-api/internal/model"
	"example.com/product-api/internal/types"
)

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func nullTime(t time.Time) sql.NullTime {
	if t.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t, Valid: true}
}

func toOrderType(o *model.Orders, items []*model.OrderItem) *types.Order {
	resp := &types.Order{
		Id:              o.Id,
		OrderNo:         o.OrderNo,
		Status:          o.Status,
		TotalAmount:     o.TotalAmount,
		Currency:        o.Currency,
		ContactName:     o.ContactName,
		ContactEmail:    o.ContactEmail,
		PaymentProvider: o.PaymentProvider,
	}
	if o.ShippingAddress.Valid {
		resp.ShippingAddress = o.ShippingAddress.String
	}
	if o.PaidAt.Valid {
		resp.CreateTime = o.PaidAt.Time.Format(time.RFC3339)
	} else {
		resp.CreateTime = o.CreateTime.Format(time.RFC3339)
	}
	for _, it := range items {
		resp.Items = append(resp.Items, &types.OrderItem{
			ProductId: it.ProductId,
			Name:      it.Name,
			Price:     it.Price,
			Currency:  it.Currency,
			Quantity:  it.Quantity,
		})
	}
	return resp
}

func toInquiryType(inq *model.Inquiry, items []*model.InquiryItem) *types.Inquiry {
	resp := &types.Inquiry{
		Id:          inq.Id,
		Status:      inq.Status,
		ContactEmail: inq.ContactEmail,
		CreateTime:  inq.CreateTime.Format(time.RFC3339),
	}
	if inq.Note.Valid {
		resp.Note = inq.Note.String
	}
	for _, it := range items {
		resp.Items = append(resp.Items, &types.InquiryItem{
			ProductId: it.ProductId,
			Name:      it.Name,
			Price:     it.Price,
			Currency:  it.Currency,
			Quantity:  it.Quantity,
		})
	}
	return resp
}
