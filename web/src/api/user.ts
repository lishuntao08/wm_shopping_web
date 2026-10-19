import request from '../utils/request'
import type {
  RegisterRequest,
  LoginRequest,
  LoginResponse,
  CreateUserRequest,
  UpdateUserRequest,
  UserResponse,
  ListUserResponse,
} from '../types/user'

export function register(req: RegisterRequest) {
  return request.post<UserResponse>('/users/register', req).then((r) => r.data)
}

export function login(req: LoginRequest) {
  return request.post<LoginResponse>('/users/login', req).then((r) => r.data)
}

export function createUser(req: CreateUserRequest) {
  return request.post<UserResponse>('/users', req).then((r) => r.data)
}

export function getUser(id: number) {
  return request.get<UserResponse>(`/users/${id}`).then((r) => r.data)
}

export function updateUser(req: UpdateUserRequest) {
  return request.put<UserResponse>(`/users/${req.id}`, { name: req.name }).then((r) => r.data)
}

export function deleteUser(id: number) {
  return request.delete<UserResponse>(`/users/${id}`).then((r) => r.data)
}

export function listUsers(page = 1) {
  return request.get<ListUserResponse>('/users', { params: { page } }).then((r) => r.data)
}
