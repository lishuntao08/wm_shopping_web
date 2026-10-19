package user

import (
	"example.com/product-api/internal/apperror"
	"example.com/product-api/internal/types"
)

// GetOrderByNo 按订单号查订单（需登录且订单归属当前用户）。
func (l *GetOrderLogic) GetOrderByNo(orderNo string) (*types.Order, error) {
	userId := uid(l.ctx)
	order, err := l.svcCtx.OrdersModel.FindOneByOrderNo(l.ctx, orderNo)
	if err != nil {
		return nil, apperror.New(404, "order not found")
	}
	if order.UserId != userId {
		return nil, apperror.New(403, "forbidden")
	}
	items, _ := l.svcCtx.OrderItemModel.FindByOrderId(l.ctx, order.Id)
	return toOrderType(order, items), nil
}
