export type AuthUser = {
  id: number;
  name: string;
  email: string;
  role: string;
};

export type CategoryRef = {
  id: number;
  name: string;
};

export type Product = {
  id: number;
  category: CategoryRef;
  name: string;
  sku: string;
  price: string;
  is_active: boolean;
};

export type SaleItem = {
  product_id: number;
  name: string;
  sku: string;
  quantity: number;
  unit_price: string;
  subtotal: string;
  note: string;
};

export type SalePayment = {
  method: string;
  amount_paid: string;
  change_amount: string;
  paid_at: string;
};

export type Sale = {
  id: number;
  invoice_number: string;
  cashier: { id: number; name: string };
  table_label: string;
  status: string;
  total: string;
  item_count: number;
  items?: SaleItem[];
  payment?: SalePayment;
  created_at: string;
};

export type AuditLog = {
  action: string;
  detail: string;
  created_at: string;
};

export type SaleDetail = Sale & {
  logs: AuditLog[];
};

export type Page<T> = {
  items: T[];
  meta: {
    page: number;
    limit: number;
    total: number;
    total_pages: number;
  };
};

export type TableStatus = "available" | "booked" | "maintenance" | "billed";

export type DiningTable = {
  id: number;
  name: string;
  capacity: number;
  status: TableStatus;
  updated_at: string;
};

export type Summary = {
  days: { date: string; total: string; orders: number }[];
  today_total: string;
  today_orders: number;
  today_average: string;
  popular: { product_id: number; name: string; quantity: number }[];
  recent: Sale[];
  active_products: number;
};
