import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import {
  ApiError,
  checkout,
  clearSession,
  fetchProducts,
  fetchTables,
  getStoredUser,
  getToken,
  login as loginRequest,
  SESSION_EXPIRED_EVENT,
  storeSession,
  updateTableStatus,
} from "../lib/api";
import type {
  AuthUser,
  CategoryRef,
  DiningTable,
  Product,
  Sale,
  TableStatus,
} from "../lib/types";

export type CartLine = {
  productId: number;
  qty: number;
  note: string;
};

type PosContextValue = {
  token: string | null;
  user: AuthUser | null;
  products: Product[];
  categories: CategoryRef[];
  catalogLoading: boolean;
  catalogError: string | null;
  tables: DiningTable[];
  tablesLoading: boolean;
  tablesError: string | null;
  cart: CartLine[];
  itemCount: number;
  subtotal: number;
  tableId: number | null;
  lastReceipt: Sale | null;
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
  reloadCatalog: () => Promise<void>;
  reloadTables: () => Promise<void>;
  findProduct: (id: number) => Product | undefined;
  findTable: (id: number) => DiningTable | undefined;
  addItem: (productId: number) => void;
  setQty: (productId: number, qty: number) => void;
  setNote: (productId: number, note: string) => void;
  removeItem: (productId: number) => void;
  clearCart: () => void;
  setTableId: (tableId: number | null) => void;
  setTableStatus: (tableId: number, status: TableStatus) => Promise<void>;
  pay: (paid: number) => Promise<Sale>;
};

const PosContext = createContext<PosContextValue | null>(null);

export function PosProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState<string | null>(() => getToken());
  const [user, setUser] = useState<AuthUser | null>(() => getStoredUser());
  const [products, setProducts] = useState<Product[]>([]);
  const [catalogLoading, setCatalogLoading] = useState(false);
  const [catalogError, setCatalogError] = useState<string | null>(null);
  const [tables, setTables] = useState<DiningTable[]>([]);
  const [tablesLoading, setTablesLoading] = useState(false);
  const [tablesError, setTablesError] = useState<string | null>(null);
  const [cart, setCart] = useState<CartLine[]>([]);
  const [tableId, setTableId] = useState<number | null>(null);
  const [lastReceipt, setLastReceipt] = useState<Sale | null>(null);

  const logout = useCallback(() => {
    clearSession();
    setToken(null);
    setUser(null);
    setProducts([]);
    setTables([]);
    setCart([]);
    setTableId(null);
    setLastReceipt(null);
  }, []);

  useEffect(() => {
    function handleExpired() {
      logout();
    }
    window.addEventListener(SESSION_EXPIRED_EVENT, handleExpired);
    return () => window.removeEventListener(SESSION_EXPIRED_EVENT, handleExpired);
  }, [logout]);

  const login = useCallback(async (email: string, password: string) => {
    const session = await loginRequest(email, password);
    storeSession(session.token, session.user);
    setToken(session.token);
    setUser(session.user);
  }, []);

  const reloadCatalog = useCallback(async () => {
    if (!getToken()) {
      return;
    }
    setCatalogLoading(true);
    setCatalogError(null);
    try {
      const page = await fetchProducts();
      setProducts(page.items);
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        logout();
        return;
      }
      setCatalogError(
        error instanceof ApiError ? error.message : "Katalog gagal dimuat.",
      );
    } finally {
      setCatalogLoading(false);
    }
  }, [logout]);

  const reloadTables = useCallback(async () => {
    if (!getToken()) {
      return;
    }
    setTablesLoading(true);
    setTablesError(null);
    try {
      setTables(await fetchTables());
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        logout();
        return;
      }
      setTablesError(
        error instanceof ApiError ? error.message : "Daftar meja gagal dimuat.",
      );
    } finally {
      setTablesLoading(false);
    }
  }, [logout]);

  useEffect(() => {
    if (token) {
      void reloadCatalog();
      void reloadTables();
    }
  }, [token, reloadCatalog, reloadTables]);

  const findProduct = useCallback(
    (id: number) => products.find((product) => product.id === id),
    [products],
  );

  const findTable = useCallback(
    (id: number) => tables.find((table) => table.id === id),
    [tables],
  );

  const addItem = useCallback((productId: number) => {
    setCart((current) => {
      const existing = current.find((line) => line.productId === productId);
      if (!existing) {
        return [...current, { productId, qty: 1, note: "" }];
      }
      return current.map((line) =>
        line.productId === productId ? { ...line, qty: line.qty + 1 } : line,
      );
    });
  }, []);

  const setQty = useCallback((productId: number, qty: number) => {
    setCart((current) => {
      if (qty < 1) {
        return current.filter((line) => line.productId !== productId);
      }
      return current.map((line) =>
        line.productId === productId ? { ...line, qty } : line,
      );
    });
  }, []);

  const setNote = useCallback((productId: number, note: string) => {
    setCart((current) =>
      current.map((line) =>
        line.productId === productId ? { ...line, note } : line,
      ),
    );
  }, []);

  const removeItem = useCallback((productId: number) => {
    setCart((current) => current.filter((line) => line.productId !== productId));
  }, []);

  const clearCart = useCallback(() => {
    setCart([]);
    setTableId(null);
  }, []);

  const setTableStatus = useCallback(
    async (id: number, status: TableStatus) => {
      try {
        const updated = await updateTableStatus(id, status);
        setTables((current) =>
          current.map((table) => (table.id === id ? updated : table)),
        );
        setTableId((current) =>
          current === id && updated.status !== "available" ? null : current,
        );
        setTablesError(null);
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          logout();
        }
        throw error;
      }
    },
    [logout],
  );

  const categories = useMemo(() => {
    const seen = new Map<number, CategoryRef>();
    for (const product of products) {
      if (!seen.has(product.category.id)) {
        seen.set(product.category.id, product.category);
      }
    }
    return [...seen.values()].sort((a, b) => a.id - b.id);
  }, [products]);

  const subtotal = useMemo(
    () =>
      cart.reduce((sum, line) => {
        const product = findProduct(line.productId);
        return sum + (product ? Number(product.price) * line.qty : 0);
      }, 0),
    [cart, findProduct],
  );

  const itemCount = useMemo(
    () => cart.reduce((sum, line) => sum + line.qty, 0),
    [cart],
  );

  const pay = useCallback(
    async (paid: number): Promise<Sale> => {
      const tableLabel = tableId ? findTable(tableId)?.name ?? "" : "";
      const sale = await checkout({
        tableLabel,
        paid,
        items: cart.map((line) => ({
          productId: line.productId,
          quantity: line.qty,
          note: line.note.trim(),
        })),
      });
      setLastReceipt(sale);
      setCart([]);
      setTableId(null);
      return sale;
    },
    [cart, tableId, findTable],
  );

  const value: PosContextValue = {
    token,
    user,
    products,
    categories,
    catalogLoading,
    catalogError,
    tables,
    tablesLoading,
    tablesError,
    cart,
    itemCount,
    subtotal,
    tableId,
    lastReceipt,
    login,
    logout,
    reloadCatalog,
    reloadTables,
    findProduct,
    findTable,
    addItem,
    setQty,
    setNote,
    removeItem,
    clearCart,
    setTableId,
    setTableStatus,
    pay,
  };

  return <PosContext.Provider value={value}>{children}</PosContext.Provider>;
}

export function usePos(): PosContextValue {
  const context = useContext(PosContext);
  if (!context) {
    throw new Error("usePos harus dipakai di dalam PosProvider");
  }
  return context;
}
