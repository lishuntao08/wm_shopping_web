import request from '../utils/request'
import type {
  CartListResponse,
  Order,
  OrderListResponse,
  Inquiry,
  InquiryListResponse,
  CreateOrderRequest,
  CreateInquiryRequest,
  ContactRequest,
} from '../types/store'

// 用户态交易接口（购物车/订单需登录；创建询价/联系公开）

export function getCart() {
  return request.get<CartListResponse>('/cart').then((r) => r.data)
}

export function addToCart(productId: number, quantity = 1, spec?: string) {
  return request.post('/cart', { productId, quantity, spec }).then((r) => r.data)
}

export function updateCart(id: number, quantity: number) {
  return request.put(`/cart/${id}`, { quantity }).then((r) => r.data)
}

export function removeCartItem(id: number) {
  return request.delete(`/cart/${id}`).then((r) => r.data)
}

export function clearCart() {
  return request.delete('/cart').then((r) => r.data)
}

export function listOrders() {
  return request.get<OrderListResponse>('/orders').then((r) => r.data)
}

export function getOrder(id: number) {
  return request.get<Order>(`/orders/${id}`).then((r) => r.data)
}

export function getOrderByNo(orderNo: string) {
  return request.get<Order>(`/orders/by-no/${orderNo}`).then((r) => r.data)
}

export function createOrder(payload: CreateOrderRequest) {
  return request.post<Order>('/orders', payload).then((r) => r.data)
}

export function mockPay(id: number) {
  return request.post<Order>(`/orders/${id}/pay`).then((r) => r.data)
}

export function listInquiries() {
  return request.get<InquiryListResponse>('/inquiries').then((r) => r.data)
}

export function createInquiry(payload: CreateInquiryRequest) {
  return request.post<Inquiry>('/inquiries', payload).then((r) => r.data)
}

export function submitContact(payload: ContactRequest) {
  return request.post('/contact', payload).then((r) => r.data)
}
