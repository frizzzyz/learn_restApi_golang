import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Shell } from "../components/layout";
import { Button, Card, EmptyState, Field } from "../components/ui";
import { formatRupiah } from "../lib/format";
import { ApiError } from "../lib/api";
import { usePos } from "../store/pos";

const quickAmounts = [50000, 100000, 200000];

const thousand = new Intl.NumberFormat("id-ID");

export function PaymentPage() {
  const navigate = useNavigate();
  const { cart, itemCount, subtotal, findProduct, pay } = usePos();
  const [cash, setCash] = useState("");
  const [touched, setTouched] = useState(false);
  const [paying, setPaying] = useState(false);
  const [payError, setPayError] = useState("");

  const paid = Number(cash) || 0;
  const cashDisplay = cash ? thousand.format(Number(cash)) : "";
  const change = paid - subtotal;
  const insufficient = paid > 0 && paid < subtotal;
  const canPay = paid >= subtotal && subtotal > 0;

  async function handlePay() {
    setTouched(true);
    if (!canPay || paying) {
      return;
    }

    setPaying(true);
    setPayError("");
    try {
      await pay(paid);
      navigate("/receipt");
    } catch (error) {
      setPayError(
        error instanceof ApiError
          ? error.message
          : "Pembayaran gagal diproses. Coba lagi.",
      );
    } finally {
      setPaying(false);
    }
  }

  return (
    <Shell page="pembayaran">
      <div className="payment">
        <div className="payment__main">
          <Card>
            <div className="payment__head">
              <div>
                <h1 className="payment__title">Pembayaran</h1>
                <p className="payment__subtitle">{itemCount} item, tunai</p>
              </div>
              <Link className="icon-btn" to="/order" aria-label="Kembali ke pesanan">
                Kembali
              </Link>
            </div>

            {cart.length === 0 ? (
              <EmptyState
                title="Tidak ada pesanan aktif"
                description="Tambahkan produk terlebih dahulu sebelum membayar."
                action={
                  <Link className="btn btn--primary" to="/order">
                    Buka pesanan
                  </Link>
                }
              />
            ) : (
              <>
                <div className="payment__total">
                  <span>Total tagihan</span>
                  <strong>{formatRupiah(subtotal)}</strong>
                </div>

                <div className="payment__methods" role="group" aria-label="Metode pembayaran">
                  <div className="method is-active" aria-current="true">
                    <span className="method__name">Tunai</span>
                    <span className="method__meta">Dihitung otomatis</span>
                  </div>
                  <div className="method is-disabled">
                    <span className="method__name">Kartu</span>
                    <span className="method__meta">Belum tersedia</span>
                  </div>
                  <div className="method is-disabled">
                    <span className="method__name">QRIS</span>
                    <span className="method__meta">Belum tersedia</span>
                  </div>
                </div>

                <Field
                  label="Uang diterima"
                  inputMode="numeric"
                  placeholder="Contoh: 100.000"
                  value={cashDisplay}
                  onChange={(event) => {
                    setCash(event.target.value.replace(/\D/g, "").slice(0, 9));
                    setTouched(false);
                    setPayError("");
                  }}
                  error={
                    (touched || insufficient) && insufficient
                      ? `Kurang ${formatRupiah(subtotal - paid)} dari total.`
                      : undefined
                  }
                />

                <div className="quick">
                  {quickAmounts.map((amount) => (
                    <button
                      key={amount}
                      type="button"
                      className="quick__btn"
                      onClick={() => {
                        setCash(String(amount));
                        setTouched(false);
                        setPayError("");
                      }}
                    >
                      {formatRupiah(amount)}
                    </button>
                  ))}
                  <button
                    type="button"
                    className="quick__btn"
                    onClick={() => {
                      setCash(String(subtotal));
                      setTouched(false);
                      setPayError("");
                    }}
                  >
                    Uang pas
                  </button>
                </div>

                <div className="change">
                  <span>Kembalian</span>
                  <strong className={change < 0 ? "is-negative" : ""}>
                    {paid > 0 ? formatRupiah(Math.max(change, 0)) : formatRupiah(0)}
                  </strong>
                </div>

                {payError ? (
                  <p className="field__error" role="alert">
                    {payError}
                  </p>
                ) : null}

                <Button block onClick={() => void handlePay()} disabled={!canPay || paying}>
                  {paying ? "Menyimpan pembayaran..." : `Bayar ${formatRupiah(subtotal)}`}
                </Button>
              </>
            )}
          </Card>
        </div>

        <aside className="payment__side">
          <Card>
            <h2 className="card__title">Ringkasan</h2>
            <ul className="mini-list">
              {cart.map((line) => (
                <li key={line.productId} className="mini-list__row">
                  <span>
                    {line.qty} x {findProduct(line.productId)?.name ?? "Produk"}
                  </span>
                </li>
              ))}
            </ul>
            <div className="total-row total-row--strong">
              <span>Subtotal</span>
              <span>{formatRupiah(subtotal)}</span>
            </div>
            <p className="hint">
              Pajak dan diskon belum termasuk MVP, sesuai PRD.
            </p>
          </Card>
        </aside>
      </div>
    </Shell>
  );
}
