// 商品目录相关类型，与 product-api 的 JSON 字段一一对应。

export interface Category {
  id: number
  name: string
  slug: string
  image: string
  sort: number
}

export interface ParamItem {
  key: string
  value: string
}

export interface SpecOption {
  label: string
  price?: number
}

export interface SpecGroup {
  name: string
  options: SpecOption[]
}

export interface Product {
  id: number
  categoryId: number
  name: string
  slug: string
  description: string
  price: number
  currency: string
  image: string
  gallery: string[]
  video: string
  params: ParamItem[]
  specs: SpecGroup[]
  detailImages: string[]
  stock: number
  featured: boolean
  createdAt: string
}

export interface HomeResponse {
  banner: string
  categories: Category[]
  featured: Product[]
  newArrivals: Product[]
}

export interface ListProductsResponse {
  total: number
  page: number
  products: Product[]
}

export interface ListCategoriesResponse {
  categories: Category[]
}

export interface ListProductsParams {
  categoryId?: number
  keyword?: string
  sort?: string
  featured?: boolean
  page?: number
}

// 管理端请求体
export interface CreateCategoryRequest {
  name: string
  slug: string
  image?: string
  sort?: number
}

export interface UpdateCategoryRequest {
  name?: string
  slug?: string
  image?: string
  sort?: number
}

export interface CreateProductRequest {
  categoryId: number
  name: string
  slug: string
  description?: string
  price: number
  currency?: string
  image?: string
  gallery?: string[]
  video?: string
  params?: ParamItem[]
  specs?: SpecGroup[]
  detailImages?: string[]
  detailText?: string
  stock?: number
  featured?: boolean
}

export interface UpdateProductRequest {
  categoryId?: number
  name?: string
  slug?: string
  description?: string
  price?: number
  currency?: string
  image?: string
  gallery?: string[]
  video?: string
  params?: ParamItem[]
  specs?: SpecGroup[]
  detailImages?: string[]
  detailText?: string
  stock?: number
  featured?: boolean
}
