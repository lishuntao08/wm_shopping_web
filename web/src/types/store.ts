import type { Product } from './catalog'

export interface CartItem {
  id: number
  productId: number
  quantity: number
  product?: Product
}

export interface CartListResponse {
  items: CartItem[]
  totalCount: number
  totalAmount: number
}

export interface OrderItem {
  productId: number
  name: string
  price: number
  currency: string
  quantity: number
}

export interface Order {
  id: number
  orderNo: string
  status: string
  totalAmount: number
  currency: string
  contactName?: string
  contactEmail?: string
  paymentProvider?: string
  paymentUrl?: string
  createTime?: string
  items?: OrderItem[]
}

export interface OrderListResponse {
  orders: Order[]
}

export interface InquiryItem {
  productId: number
  name: string
  price: number
  currency: string
  quantity: number
}

export interface Inquiry {
  id: number
  status: string
  contactEmail?: string
  note?: string
  createTime?: string
  items?: InquiryItem[]
}

export interface InquiryListResponse {
  inquiries: Inquiry[]
}

export interface CreateOrderRequest {
  contactName: string
  contactEmail: string
  shippingAddress?: string
}

export interface CreateInquiryRequest {
  contactEmail: string
  note?: string
  items: InquiryItem[]
}

export interface ContactRequest {
  name: string
  email: string
  subject?: string
  message: string
}
