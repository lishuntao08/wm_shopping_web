import request from '../utils/request'
import type {
  Category,
  Product,
  CreateCategoryRequest,
  UpdateCategoryRequest,
  CreateProductRequest,
  UpdateProductRequest,
} from '../types/catalog'

// 管理端写接口（需 admin 角色 JWT），列表复用 catalog 公开接口。

export function adminCreateCategory(req: CreateCategoryRequest) {
  return request.post<Category>('/admin/categories', req).then((r) => r.data)
}

export function adminUpdateCategory(id: number, req: UpdateCategoryRequest) {
  return request.put<Category>(`/admin/categories/${id}`, req).then((r) => r.data)
}

export function adminDeleteCategory(id: number) {
  return request.delete(`/admin/categories/${id}`).then((r) => r.data)
}

export function adminCreateProduct(req: CreateProductRequest) {
  return request.post<Product>('/admin/products', req).then((r) => r.data)
}

export function adminUpdateProduct(id: number, req: UpdateProductRequest) {
  return request.put<Product>(`/admin/products/${id}`, req).then((r) => r.data)
}

export function adminDeleteProduct(id: number) {
  return request.delete(`/admin/products/${id}`).then((r) => r.data)
}

// 后台商品图片上传：multipart/form-data，字段名 file，返回 { url }
export function adminUpload(file: File): Promise<{ url: string }> {
  const form = new FormData()
  form.append('file', file)
  return request.post<{ url: string }>('/admin/upload', form).then((r) => r.data)
}
