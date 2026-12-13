import type {
  AuthUser,
  DiningTable,
  Page,
  Product,
  Sale,
  SaleDetail,
  Summary,
  TableStatus,
} from "./types";

const API_BASE = import.meta.env.VITE_API_BASE ?? "/api/v1";
const TOKEN_KEY = "pos.token";
const USER_KEY = "pos.user";

export const SESSION_EXPIRED_EVENT = "pos:session-expired";

export type ApiFieldError = { field: string; message: string };

type Envelope<T> = {
  success: boolean;
  message: string;
  data: T;
  errors: ApiFieldError[] | null;
};

export class ApiError extends Error {
  status: number;
  fields: ApiFieldError[];

  constructor(message: string, status: number, fields: ApiFieldError[] = []) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.fields = fields;
  }
}

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function getStoredUser(): AuthUser | null {
  const raw = localStorage.getItem(USER_KEY);
  if (!raw) {
    return null;
  }
  try {
    return JSON.parse(raw) as AuthUser;
  } catch {
    return null;
  }
}

export function storeSession(token: string, user: AuthUser): void {
  localStorage.setItem(TOKEN_KEY, token);
  localStorage.setItem(USER_KEY, JSON.stringify(user));
}

export function clearSession(): void {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
}

type RequestOptions = {
  method?: "GET" | "POST" | "PATCH" | "DELETE";
  body?: unknown;
};

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = {};
  if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
  }
  const token = getToken();
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  let response: Response;
  const controller = new AbortController();
  const timeout = window.setTimeout(() => controller.abort(), 15000);
  try {
    response = await fetch(`${API_BASE}${path}`, {
      method: options.method ?? "GET",
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
      signal: controller.signal,
      cache: "no-store",
    });
  } catch (error) {
    const message =
      error instanceof DOMException && error.name === "AbortError"
        ? "Server terlalu lama merespons. Coba lagi."
        : "Tidak bisa menghubungi server. Periksa koneksi lalu coba lagi.";
    throw new ApiError(message, 0);
  } finally {
    window.clearTimeout(timeout);
  }

  let payload: Envelope<T> | null = null;
  try {
    payload = (await response.json()) as Envelope<T>;
  } catch {
    payload = null;
  }

  if (!response.ok || !payload || !payload.success) {
    if (response.status === 401 && token) {
      clearSession();
      window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT));
    }
    throw new ApiError(
      payload?.message ?? "Permintaan gagal diproses.",
      response.status,
      payload?.errors ?? [],
    );
  }

  return payload.data;
}

export function login(email: string, password: string) {
  return request<{ token: string; user: AuthUser }>("/auth/login", {
    method: "POST",
    body: { email, password },
  });
}

export function fetchProducts() {
  return request<Page<Product>>("/products?limit=100&is_active=true");
}

export function fetchTables() {
  return request<DiningTable[]>("/tables");
}

export function updateTableStatus(id: number, status: TableStatus) {
  return request<DiningTable>(`/tables/${id}/status`, {
    method: "PATCH",
    body: { status },
  });
}

export function fetchSales(limit = 10) {
  return request<Page<Sale>>(`/sales?limit=${limit}`);
}

export function fetchSale(id: number) {
  return request<SaleDetail>(`/sales/${id}`);
}

export function fetchSummary(days = 7) {
  return request<Summary>(`/reports/summary?days=${days}`);
}

export type CheckoutLine = { productId: number; quantity: number; note: string };

export function checkout(input: {
  tableLabel: string;
  paid: number;
  items: CheckoutLine[];
}) {
  return request<Sale>("/sales", {
    method: "POST",
    body: {
      table_label: input.tableLabel,
      paid_amount: input.paid,
      items: input.items.map((line) => ({
        product_id: line.productId,
        quantity: line.quantity,
        note: line.note,
      })),
    },
  });
}
