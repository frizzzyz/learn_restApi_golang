import { useMemo, useState } from "react";
import { Shell } from "../components/layout";
import { OrderPanel } from "../components/order-panel";
import { EmptyState } from "../components/ui";
import { IconPlus, IconSearch } from "../components/icons";
import { formatRupiah, initials, tintFor } from "../lib/format";
import { usePos } from "../store/pos";

type Filter = number | "semua";

export function OrderPage() {
  const {
    products,
    categories,
    catalogLoading,
    catalogError,
    reloadCatalog,
    cart,
    addItem,
  } = usePos();
  const [filter, setFilter] = useState<Filter>("semua");
  const [query, setQuery] = useState("");

  const visible = useMemo(() => {
    const term = query.trim().toLowerCase();
    return products.filter((product) => {
      const matchCategory = filter === "semua" || product.category.id === filter;
      const matchQuery =
        term.length === 0 ||
        product.name.toLowerCase().includes(term) ||
        product.sku.toLowerCase().includes(term);
      return matchCategory && matchQuery;
    });
  }, [products, filter, query]);

  const countByCategory = (id: number) =>
    products.filter((product) => product.category.id === id).length;

  function qtyInCart(productId: number): number {
    return cart.find((line) => line.productId === productId)?.qty ?? 0;
  }

  return (
    <Shell page="pesanan">
      <div className="order-layout">
        <div className="order-main">
          <div className="order-toolbar">
            <div className="tabs" role="group" aria-label="Filter kategori">
              <button
                type="button"
                className={`tab ${filter === "semua" ? "is-active" : ""}`.trim()}
                onClick={() => setFilter("semua")}
                aria-pressed={filter === "semua"}
              >
                Semua <span className="tab__count">{products.length}</span>
              </button>
              {categories.map((category) => (
                <button
                  key={category.id}
                  type="button"
                  className={`tab ${filter === category.id ? "is-active" : ""}`.trim()}
                  onClick={() => setFilter(category.id)}
                  aria-pressed={filter === category.id}
                >
                  {category.name} <span className="tab__count">{countByCategory(category.id)}</span>
                </button>
              ))}
            </div>

            <div className="search">
              <span className="search__icon" aria-hidden="true">
                <IconSearch />
              </span>
              <label className="sr-only" htmlFor="search-product">
                Cari produk atau SKU
              </label>
              <input
                id="search-product"
                className="search__input"
                placeholder="Cari produk atau SKU"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
              />
            </div>
          </div>

          {catalogError ? (
            <EmptyState
              title="Katalog gagal dimuat"
              description={catalogError}
              action={
                <button type="button" className="btn btn--primary" onClick={() => void reloadCatalog()}>
                  Coba lagi
                </button>
              }
            />
          ) : catalogLoading && products.length === 0 ? (
            <EmptyState title="Memuat katalog" description="Mengambil daftar produk dari server." />
          ) : visible.length === 0 ? (
            <EmptyState
              title="Produk tidak ditemukan"
              description="Coba kata kunci lain atau ganti kategori."
            />
          ) : (
            <div className="products">
              {visible.map((product) => {
                const inCart = qtyInCart(product.id);
                const index = products.findIndex((entry) => entry.id === product.id);
                return (
                  <article key={product.id} className="product">
                    <div className="product__thumb" style={{ background: tintFor(index) }}>
                      <span className="product__initials" aria-hidden="true">
                        {initials(product.name)}
                      </span>
                      <span className="product__sku">{product.sku}</span>
                    </div>
                    <div className="product__body">
                      <h3 className="product__name">{product.name}</h3>
                      <p className="product__price">{formatRupiah(Number(product.price))}</p>
                      <p className="product__category">
                        {product.category.name}
                        {inCart > 0 ? ` · ${inCart} di keranjang` : ""}
                      </p>
                    </div>
                    <button
                      type="button"
                      className="product__add"
                      onClick={() => addItem(product.id)}
                      aria-label={`Tambah ${product.name}`}
                    >
                      <IconPlus />
                    </button>
                  </article>
                );
              })}
            </div>
          )}
        </div>

        <OrderPanel />
      </div>
    </Shell>
  );
}
