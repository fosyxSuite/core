export type UserRow = { id: number; username: string; email: string; role: string; blocked: boolean; created_at: string };
export type UserPage = { items: UserRow[]; total: number; limit: number; offset: number };
export type NewUserInput = { username: string; email: string; password: string; role: string };
export type UserPatch = { email?: string; role?: string; active?: boolean };
export type KeyRow = { id: number; user_id: number; name: string; prefix: string; revoked: boolean; status: string; created_at: string };
export type KeyCreated = KeyRow & { secret: string };
export type ListQuery = { q: string; role: string; limit: number; offset: number };
export type ApiErrorBody = { error?: string; code?: string; fields?: Record<string, string> };
