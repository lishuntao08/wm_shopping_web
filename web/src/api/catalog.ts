import request from '../utils/request'
import type {
  HomeResponse,
  ListProductsResponse,
  ListCategoriesResponse,
  Product,
  Category,
  ListProductsParams,
} from '../types/catalog'

// 公开商品目录接口（无需登录）

export function getHome() {
  return request.get<HomeResponse>('/home').then((r) => r.data)
}

export function listCategories() {
  return request.get<ListCategoriesResponse>('/categories').then((r) => r.data)
}

export function listProducts(params: ListProductsParams = {}) {
  return request.get<ListProductsResponse>('/products', { params }).then((r) => r.data)
}

export function getProduct(id: number) {
  return request.get<Product>(`/products/${id}`).then((r) => r.data)
}

export function searchProducts(keyword: string, page = 1) {
  return listProducts({ keyword, page })
}

export type { Category, Product }
