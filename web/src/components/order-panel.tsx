import { Link } from "react-router-dom";
import { usePos } from "../store/pos";
import { formatRupiah, initials, tintFor } from "../lib/format";
import { EmptyState } from "./ui";
import { IconMinus, IconPlus } from "./icons";

export function OrderPanel() {
  const { cart, itemCount, subtotal, setQty, setNote, tableId, findProduct, findTable, products } =
    usePos();
  const table = tableId ? findTable(tableId) : undefined;

  return (
    <aside className="order-panel" aria-labelledby="order-panel-title">
      <header className="order-panel__header">
        <h2 id="order-panel-title">Detail pesanan</h2>
        {table ? <span className="chip chip--strong">{table.name}</span> : null}
      </header>

      {cart.length === 0 ? (
        <EmptyState
          title="Keranjang kosong"
          description="Pilih produk di sebelah kiri untuk mulai mencatat pesanan."
          action={
            <Link className="btn btn--subtle" to="/table">
              Pilih meja
            </Link>
          }
        />
      ) : (
        <ul className="cart">
          {cart.map((line) => {
            const product = findProduct(line.productId);
            if (!product) {
              return null;
            }
            const index = products.findIndex((entry) => entry.id === product.id);
            return (
              <li key={line.productId} className="cart__item">
                <span className="thumb thumb--sm" style={{ background: tintFor(index) }} aria-hidden="true">
                  {initials(product.name)}
                </span>
                <div className="cart__body">
                  <div className="cart__top">
                    <p className="cart__name">{product.name}</p>
                    <p className="cart__price">
                      {formatRupiah(Number(product.price) * line.qty)}
                    </p>
                  </div>
                  <label className="sr-only" htmlFor={`note-${line.productId}`}>
                    Catatan untuk {product.name}
                  </label>
                  <input
                    id={`note-${line.productId}`}
                    className="cart__note"
                    placeholder="Catatan, misal tanpa gula"
                    value={line.note}
                    onChange={(event) => setNote(line.productId, event.target.value)}
                  />
                  <div className="cart__controls">
                    <div className="stepper">
                      <button
                        type="button"
                        className="stepper__btn"
                        onClick={() => setQty(line.productId, line.qty - 1)}
                        aria-label={`Kurangi ${product.name}`}
                      >
                        <IconMinus size={16} />
                      </button>
                      <span className="stepper__value" aria-live="polite">
                        {line.qty}
                      </span>
                      <button
                        type="button"
                        className="stepper__btn"
                        onClick={() => setQty(line.productId, line.qty + 1)}
                        aria-label={`Tambah ${product.name}`}
                      >
                        <IconPlus size={16} />
                      </button>
                    </div>
                    <span className="cart__unit">
                      {formatRupiah(Number(product.price))} / item
                    </span>
                  </div>
                </div>
              </li>
            );
          })}
        </ul>
      )}

      <div className="order-panel__totals">
        <div className="total-row">
          <span>Jumlah item</span>
          <span>{itemCount}</span>
        </div>
        <div className="total-row total-row--strong">
          <span>Total</span>
          <span>{formatRupiah(subtotal)}</span>
        </div>
      </div>

      <div className="order-panel__actions">
        <Link className="btn btn--subtle" to="/table">
          Meja
        </Link>
        {cart.length === 0 ? (
          <span className="btn btn--primary is-disabled" aria-disabled="true">
            Lanjut bayar
          </span>
        ) : (
          <Link className="btn btn--primary" to="/payment">
            Lanjut bayar
          </Link>
        )}
      </div>
    </aside>
  );
}
