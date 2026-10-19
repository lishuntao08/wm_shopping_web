package types

// 购物车 / 订单 / 询价 / 联系 的扩展类型（单独文件，避免被 goctl 重新生成覆盖）

type CartItem struct {
	Id        int64    `json:"id"`
	ProductId int64    `json:"productId"`
	Quantity  int64    `json:"quantity"`
	Product   *Product `json:"product,optional"`
}

type CartListResponse struct {
	Items       []*CartItem `json:"items"`
	TotalCount  int64       `json:"totalCount"`
	TotalAmount float64     `json:"totalAmount"`
}

type AddToCartRequest struct {
	ProductId int64 `json:"productId"`
	Quantity  int64 `json:"quantity,optional"`
}

type UpdateCartRequest struct {
	Id       int64 `path:"id"`
	Quantity int64 `json:"quantity"`
}

type OrderItem struct {
	ProductId int64   `json:"productId"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Currency  string  `json:"currency"`
	Quantity  int64   `json:"quantity"`
}

type Order struct {
	Id              int64        `json:"id"`
	OrderNo         string       `json:"orderNo"`
	Status          string       `json:"status"`
	TotalAmount     float64      `json:"totalAmount"`
	Currency        string       `json:"currency"`
	ContactName     string       `json:"contactName"`
	ContactEmail    string       `json:"contactEmail"`
	ShippingAddress string       `json:"shippingAddress,optional"`
	PaymentProvider string       `json:"paymentProvider,optional"`
	PaymentUrl      string       `json:"paymentUrl,optional"`
	Items           []*OrderItem `json:"items,optional"`
	CreateTime      string       `json:"createTime"`
}

type CreateOrderRequest struct {
	ContactName     string `json:"contactName"`
	ContactEmail    string `json:"contactEmail"`
	ShippingAddress string `json:"shippingAddress,optional"`
}

type OrderListResponse struct {
	Orders []*Order `json:"orders"`
}

type InquiryItem struct {
	ProductId int64   `json:"productId"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Currency  string  `json:"currency"`
	Quantity  int64   `json:"quantity"`
}

type Inquiry struct {
	Id           int64          `json:"id"`
	Status       string         `json:"status"`
	ContactEmail string         `json:"contactEmail"`
	Note         string         `json:"note,optional"`
	Items        []*InquiryItem `json:"items,optional"`
	CreateTime   string         `json:"createTime"`
}

type CreateInquiryRequest struct {
	ContactEmail string         `json:"contactEmail"`
	Note         string         `json:"note,optional"`
	Items        []*InquiryItem `json:"items"`
}

type InquiryListResponse struct {
	Inquiries []*Inquiry `json:"inquiries"`
}

type ContactRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject,optional"`
	Message string `json:"message"`
}

type EmptyResponse struct {
	Ok bool `json:"ok"`
}

type GetOrderRequest struct {
	Id int64 `path:"id"`
}

type RemoveCartItemRequest struct {
	Id int64 `path:"id"`
}

type GetInquiryRequest struct {
	Id int64 `path:"id"`
}

type MockPayRequest struct {
	Id int64 `path:"id"`
}

type GetOrderByNoRequest struct {
	OrderNo string `path:"orderNo"`
}
