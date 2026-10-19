export interface ApiResp<T> {
  code: number
  message: string
  data: T
}

export interface RegisterRequest {
  email: string
  password: string
  name: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface LoginResponse {
  token: string
}

export interface CreateUserRequest {
  email: string
  name: string
  password: string
}

export interface UpdateUserRequest {
  id: number
  name: string
}

export interface UserResponse {
  id: number
  email: string
  name: string
}

export interface ListUserResponse {
  total: number
  users: UserResponse[]
}
