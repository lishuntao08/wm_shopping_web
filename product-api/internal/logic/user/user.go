package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/product-api/internal/apperror"
	"example.com/product-api/internal/converter"
	"example.com/product-api/internal/model"
	"example.com/product-api/internal/pay"
	"example.com/product-api/internal/svc"
	"example.com/product-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	ListCartLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	AddToCartLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	UpdateCartLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	RemoveCartItemLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	ClearCartLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	ListOrdersLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	GetOrderLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	CreateOrderLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	MockPayLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	ListInquiriesLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	GetInquiryLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
	CreateInquiryLogic struct {
		logx.Logger
		ctx    context.Context
		svcCtx *svc.ServiceContext
	}
)

func uid(ctx context.Context) int64 {
	if v, ok := ctx.Value("userId").(int64); ok {
		return v
	}
	return 0
}

func NewListCartLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCartLogic {
	return &ListCartLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewAddToCartLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddToCartLogic {
	return &AddToCartLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewUpdateCartLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCartLogic {
	return &UpdateCartLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewRemoveCartItemLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveCartItemLogic {
	return &RemoveCartItemLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewClearCartLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClearCartLogic {
	return &ClearCartLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewListOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListOrdersLogic {
	return &ListOrdersLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewGetOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOrderLogic {
	return &GetOrderLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewCreateOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateOrderLogic {
	return &CreateOrderLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewMockPayLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MockPayLogic {
	return &MockPayLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewListInquiriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListInquiriesLogic {
	return &ListInquiriesLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewGetInquiryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInquiryLogic {
	return &GetInquiryLogic{logx.WithContext(ctx), ctx, svcCtx}
}
func NewCreateInquiryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateInquiryLogic {
	return &CreateInquiryLogic{logx.WithContext(ctx), ctx, svcCtx}
}

func (l *ListCartLogic) ListCart() (*types.CartListResponse, error) {
	userId := uid(l.ctx)
	items, err := l.svcCtx.CartItemModel.FindByUser(l.ctx, userId)
	if err != nil {
		return nil, err
	}
	resp := &types.CartListResponse{Items: []*types.CartItem{}}
	var total float64
	for _, it := range items {
		p, err := l.svcCtx.ProductModel.FindOne(l.ctx, it.ProductId)
		if err != nil {
			continue
		}
		resp.Items = append(resp.Items, &types.CartItem{
			Id:        it.Id,
			ProductId: it.ProductId,
			Quantity:  it.Quantity,
			Product:   converter.ToProductType(p),
		})
		total += p.Price * float64(it.Quantity)
	}
	resp.TotalCount = int64(len(resp.Items))
	resp.TotalAmount = total
	return resp, nil
}

func (l *AddToCartLogic) AddToCart(req *types.AddToCartRequest) (*types.CartItem, error) {
	userId := uid(l.ctx)
	if req.ProductId <= 0 {
		return nil, apperror.New(400, "invalid product")
	}
	qty := req.Quantity
	if qty <= 0 {
		qty = 1
	}
	p, err := l.svcCtx.ProductModel.FindOne(l.ctx, req.ProductId)
	if err != nil {
		return nil, apperror.New(400, "product not found")
	}
	if p.Stock <= 0 {
		return nil, apperror.New(400, "product out of stock")
	}
	existing, err := l.svcCtx.CartItemModel.FindOneByUserIdProductId(l.ctx, userId, req.ProductId)
	if errors.Is(err, model.ErrNotFound) {
		_, err = l.svcCtx.CartItemModel.Insert(l.ctx, &model.CartItem{
			UserId:    userId,
			ProductId: req.ProductId,
			Quantity:  qty,
		})
		if err != nil {
			return nil, err
		}
		return &types.CartItem{ProductId: req.ProductId, Quantity: qty}, nil
	}
	if err != nil {
		return nil, err
	}
	existing.Quantity += qty
	if p.Stock < existing.Quantity {
		existing.Quantity = p.Stock
	}
	if err := l.svcCtx.CartItemModel.Update(l.ctx, existing); err != nil {
		return nil, err
	}
	return &types.CartItem{Id: existing.Id, ProductId: existing.ProductId, Quantity: existing.Quantity}, nil
}

func (l *UpdateCartLogic) UpdateCart(req *types.UpdateCartRequest) (*types.CartItem, error) {
	userId := uid(l.ctx)
	item, err := l.svcCtx.CartItemModel.FindOne(l.ctx, req.Id)
	if err != nil {
		return nil, apperror.New(404, "cart item not found")
	}
	if item.UserId != userId {
		return nil, apperror.New(403, "forbidden")
	}
	if req.Quantity <= 0 {
		return nil, apperror.New(400, "quantity must be > 0")
	}
	p, err := l.svcCtx.ProductModel.FindOne(l.ctx, item.ProductId)
	if err == nil && p.Stock < req.Quantity {
		return nil, apperror.New(400, "exceeds stock")
	}
	item.Quantity = req.Quantity
	if err := l.svcCtx.CartItemModel.Update(l.ctx, item); err != nil {
		return nil, err
	}
	return &types.CartItem{Id: item.Id, ProductId: item.ProductId, Quantity: item.Quantity}, nil
}

func (l *RemoveCartItemLogic) RemoveCartItem(id int64) (*types.EmptyResponse, error) {
	userId := uid(l.ctx)
	item, err := l.svcCtx.CartItemModel.FindOne(l.ctx, id)
	if err != nil {
		return nil, apperror.New(404, "cart item not found")
	}
	if item.UserId != userId {
		return nil, apperror.New(403, "forbidden")
	}
	if err := l.svcCtx.CartItemModel.Delete(l.ctx, id); err != nil {
		return nil, err
	}
	return &types.EmptyResponse{Ok: true}, nil
}

func (l *ClearCartLogic) ClearCart() (*types.EmptyResponse, error) {
	userId := uid(l.ctx)
	if err := l.svcCtx.CartItemModel.DeleteByUser(l.ctx, userId); err != nil {
		return nil, err
	}
	return &types.EmptyResponse{Ok: true}, nil
}

func genOrderNo(userId int64) string {
	return fmt.Sprintf("LUM%s%04d", time.Now().UTC().Format("20060102150405"), userId%10000) +
		fmt.Sprintf("%03d", time.Now().Nanosecond()%1000)
}

func (l *CreateOrderLogic) CreateOrder(req *types.CreateOrderRequest) (*types.Order, error) {
	userId := uid(l.ctx)
	items, err := l.svcCtx.CartItemModel.FindByUser(l.ctx, userId)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, apperror.New(400, "cart is empty")
	}
	var oItems []*model.OrderItem
	var total float64
	currency := "USD"
	for _, ci := range items {
		p, err := l.svcCtx.ProductModel.FindOne(l.ctx, ci.ProductId)
		if err != nil {
			continue
		}
		currency = p.Currency
		oItems = append(oItems, &model.OrderItem{
			ProductId: p.Id,
			Name:      p.Name,
			Price:     p.Price,
			Currency:  p.Currency,
			Quantity:  ci.Quantity,
		})
		total += p.Price * float64(ci.Quantity)
	}
	if len(oItems) == 0 {
		return nil, apperror.New(400, "cart is empty")
	}
	provider := l.svcCtx.Config.Payment.Provider
	if provider == "" {
		provider = "mock"
	}
	order := &model.Orders{
		OrderNo:         genOrderNo(userId),
		UserId:          userId,
		Status:          "pending",
		TotalAmount:     total,
		Currency:        currency,
		ContactName:     req.ContactName,
		ContactEmail:    req.ContactEmail,
		ShippingAddress: nullString(req.ShippingAddress),
		PaymentProvider: provider,
	}
	if err := l.svcCtx.OrdersModel.CreateWithItems(l.ctx, order, oItems); err != nil {
		return nil, err
	}
	// 清空购物车
	_ = l.svcCtx.CartItemModel.DeleteByUser(l.ctx, userId)
	// 邮件通知（本地为日志桩；配置 SMTP 后真实发送）
	_ = l.svcCtx.Notifier.OrderConfirm(order.OrderNo, order.ContactEmail, total, currency)

	// 创建支付会话（mock 或 Stripe），返回支付跳转地址
	var coItems []pay.CheckoutItem
	for _, it := range oItems {
		coItems = append(coItems, pay.CheckoutItem{
			Name:      it.Name,
			UnitCents: int64(it.Price*100 + 0.5),
			Quantity:  it.Quantity,
		})
	}
	paymentUrl, err := l.svcCtx.PaymentGateway.CreateCheckout(pay.CheckoutRequest{
		OrderNo:    order.OrderNo,
		Currency:   currency,
		Email:      order.ContactEmail,
		SuccessURL: l.svcCtx.Config.Payment.SuccessURL,
		CancelURL:  l.svcCtx.Config.Payment.CancelURL,
		Items:      coItems,
	})
	if err != nil {
		return nil, apperror.New(500, "failed to create payment session")
	}
	return &types.Order{
		Id:              order.Id,
		OrderNo:         order.OrderNo,
		Status:          order.Status,
		TotalAmount:     order.TotalAmount,
		Currency:        order.Currency,
		ContactName:     order.ContactName,
		ContactEmail:    order.ContactEmail,
		PaymentProvider: provider,
		PaymentUrl:      paymentUrl,
	}, nil
}

func (l *MockPayLogic) MockPay(id int64) (*types.Order, error) {
	userId := uid(l.ctx)
	order, err := l.svcCtx.OrdersModel.FindOne(l.ctx, id)
	if err != nil {
		return nil, apperror.New(404, "order not found")
	}
	if order.UserId != userId {
		return nil, apperror.New(403, "forbidden")
	}
	if order.Status == "paid" {
		return toOrderType(order, nil), nil
	}
	order.Status = "paid"
	order.PaidAt = nullTime(time.Now())
	if err := l.svcCtx.OrdersModel.Update(l.ctx, order); err != nil {
		return nil, err
	}
	return toOrderType(order, nil), nil
}

func (l *ListOrdersLogic) ListOrders() (*types.OrderListResponse, error) {
	userId := uid(l.ctx)
	orders, err := l.svcCtx.OrdersModel.FindByUser(l.ctx, userId)
	if err != nil {
		return nil, err
	}
	resp := &types.OrderListResponse{Orders: []*types.Order{}}
	for _, o := range orders {
		resp.Orders = append(resp.Orders, toOrderType(o, nil))
	}
	return resp, nil
}

func (l *GetOrderLogic) GetOrder(id int64) (*types.Order, error) {
	userId := uid(l.ctx)
	order, err := l.svcCtx.OrdersModel.FindOne(l.ctx, id)
	if err != nil {
		return nil, apperror.New(404, "order not found")
	}
	if order.UserId != userId {
		return nil, apperror.New(403, "forbidden")
	}
	items, _ := l.svcCtx.OrderItemModel.FindByOrderId(l.ctx, order.Id)
	return toOrderType(order, items), nil
}

func (l *ListInquiriesLogic) ListInquiries() (*types.InquiryListResponse, error) {
	userId := uid(l.ctx)
	list, err := l.svcCtx.InquiryModel.FindByUser(l.ctx, userId)
	if err != nil {
		return nil, err
	}
	resp := &types.InquiryListResponse{Inquiries: []*types.Inquiry{}}
	for _, inq := range list {
		items, _ := l.svcCtx.InquiryItemModel.FindByInquiryId(l.ctx, inq.Id)
		resp.Inquiries = append(resp.Inquiries, toInquiryType(inq, items))
	}
	return resp, nil
}

func (l *GetInquiryLogic) GetInquiry(id int64) (*types.Inquiry, error) {
	userId := uid(l.ctx)
	inq, err := l.svcCtx.InquiryModel.FindOne(l.ctx, id)
	if err != nil {
		return nil, apperror.New(404, "inquiry not found")
	}
	if inq.UserId != userId {
		return nil, apperror.New(403, "forbidden")
	}
	items, _ := l.svcCtx.InquiryItemModel.FindByInquiryId(l.ctx, inq.Id)
	return toInquiryType(inq, items), nil
}

func (l *CreateInquiryLogic) CreateInquiry(req *types.CreateInquiryRequest) (*types.Inquiry, error) {
	userId := uid(l.ctx)
	email, _ := l.ctx.Value("email").(string)
	if len(req.Items) == 0 {
		return nil, apperror.New(400, "inquiry is empty")
	}
	contactEmail := req.ContactEmail
	if contactEmail == "" {
		contactEmail = email
	}
	var iItems []*model.InquiryItem
	for _, it := range req.Items {
		iItems = append(iItems, &model.InquiryItem{
			ProductId: it.ProductId,
			Name:      it.Name,
			Price:     it.Price,
			Currency:  it.Currency,
			Quantity:  it.Quantity,
		})
	}
	inq := &model.Inquiry{
		UserId:       userId,
		Status:       "open",
		ContactEmail: contactEmail,
		Note:         nullString(req.Note),
	}
	if err := l.svcCtx.InquiryModel.CreateWithItems(l.ctx, inq, iItems); err != nil {
		return nil, err
	}
	_ = l.svcCtx.Notifier.Inquiry(contactEmail, len(iItems))
	return toInquiryType(inq, iItems), nil
}
