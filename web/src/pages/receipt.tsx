import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Shell } from "../components/layout";
import { Button, Card, CardHeader, EmptyState } from "../components/ui";
import { IconCheck, IconPrint } from "../components/icons";
import { formatDateTime, formatRupiah, formatTime } from "../lib/format";
import { ApiError, fetchSale, fetchSales } from "../lib/api";
import type { Sale, SaleDetail } from "../lib/types";
import { usePos } from "../store/pos";

const logLabels: Record<string, string> = {
  "sale.created": "Transaksi dibuat",
};

function logLabel(action: string): string {
  return logLabels[action] ?? action;
}

export function ReceiptPage() {
  const { lastReceipt } = usePos();
  const [history, setHistory] = useState<Sale[]>([]);
  const [historyLoading, setHistoryLoading] = useState(true);
  const [historyError, setHistoryError] = useState("");
  const [selected, setSelected] = useState<SaleDetail | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState("");

  const loadHistory = useCallback(async () => {
    setHistoryLoading(true);
    setHistoryError("");
    try {
      const page = await fetchSales(10);
      setHistory(page.items);
    } catch (error) {
      setHistoryError(
        error instanceof ApiError ? error.message : "Riwayat gagal dimuat.",
      );
    } finally {
      setHistoryLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadHistory();
  }, [loadHistory, lastReceipt?.id]);

  async function openDetail(id: number) {
    if (selected?.id === id) {
      setSelected(null);
      return;
    }

    setDetailLoading(true);
    setDetailError("");
    try {
      setSelected(await fetchSale(id));
    } catch (error) {
      setDetailError(
        error instanceof ApiError ? error.message : "Detail transaksi gagal dimuat.",
      );
    } finally {
      setDetailLoading(false);
    }
  }

  const payment = lastReceipt?.payment;

  return (
    <Shell page="struk">
      <div className="receipt">
        {lastReceipt ? (
          <Card className="receipt__card">
            <div className="receipt__success">
              <span className="receipt__check" aria-hidden="true">
                <IconCheck />
              </span>
              <div>
                <h1 className="receipt__title">Pembayaran diterima</h1>
                <p className="receipt__subtitle">Struk {lastReceipt.invoice_number}</p>
              </div>
            </div>

            <dl className="receipt__meta">
              <div>
                <dt>Waktu</dt>
                <dd>{formatDateTime(new Date(lastReceipt.created_at))}</dd>
              </div>
              <div>
                <dt>Kasir</dt>
                <dd>{lastReceipt.cashier.name}</dd>
              </div>
              <div>
                <dt>Meja</dt>
                <dd>{lastReceipt.table_label || "Tanpa meja"}</dd>
              </div>
            </dl>

            <ul className="receipt__lines">
              {(lastReceipt.items ?? []).map((line) => (
                <li key={line.product_id} className="receipt__line">
                  <div>
                    <p className="receipt__line-name">
                      {line.quantity} x {line.name}
                    </p>
                    <p className="receipt__line-meta">
                      {line.sku}
                      {line.note ? ` · ${line.note}` : ""}
                    </p>
                  </div>
                  <p className="receipt__line-price">
                    {formatRupiah(Number(line.subtotal))}
                  </p>
                </li>
              ))}
            </ul>

            <div className="receipt__totals">
              <div className="total-row total-row--strong">
                <span>Total</span>
                <span>{formatRupiah(Number(lastReceipt.total))}</span>
              </div>
              <div className="total-row">
                <span>Tunai</span>
                <span>{formatRupiah(Number(payment?.amount_paid ?? 0))}</span>
              </div>
              <div className="total-row">
                <span>Kembali</span>
                <span>{formatRupiah(Number(payment?.change_amount ?? 0))}</span>
              </div>
            </div>

            <div className="receipt__actions">
              <Button variant="subtle" onClick={() => window.print()}>
                <IconPrint /> Cetak
              </Button>
              <Link className="btn btn--primary" to="/order">
                Pesanan baru
              </Link>
            </div>
          </Card>
        ) : (
          <EmptyState
            title="Belum ada struk"
            description="Struk muncul setelah pembayaran selesai."
            action={
              <Link className="btn btn--primary" to="/order">
                Mulai pesanan
              </Link>
            }
          />
        )}

        <Card className="history">
          <CardHeader
            title="Riwayat transaksi"
            detail="Tersimpan permanen, tidak bisa dihapus"
          />

          {historyLoading ? (
            <p className="hint">Memuat riwayat transaksi...</p>
          ) : historyError ? (
            <EmptyState
              title="Riwayat gagal dimuat"
              description={historyError}
              action={
                <button type="button" className="btn btn--primary" onClick={() => void loadHistory()}>
                  Coba lagi
                </button>
              }
            />
          ) : history.length === 0 ? (
            <EmptyState
              title="Belum ada transaksi"
              description="Transaksi yang sudah dibayar akan tercatat di sini."
            />
          ) : (
            <ul className="rows">
              {history.map((sale) => (
                <li key={sale.id} className="row">
                  <button
                    type="button"
                    className="row__link"
                    onClick={() => void openDetail(sale.id)}
                    aria-expanded={selected?.id === sale.id}
                  >
                    <span className="row__title">{sale.invoice_number}</span>
                    <span className="row__meta">
                      {sale.table_label ? `${sale.table_label} · ` : ""}
                      {sale.item_count} item · {sale.cashier.name}
                    </span>
                  </button>
                  <div className="row__right">
                    <p className="row__value">{formatRupiah(Number(sale.total))}</p>
                    <p className="row__meta">
                      {formatTime(new Date(sale.created_at))}
                    </p>
                  </div>
                </li>
              ))}
            </ul>
          )}

          {detailError ? (
            <p className="field__error" role="alert">
              {detailError}
            </p>
          ) : null}

          {detailLoading ? <p className="hint">Memuat detail transaksi...</p> : null}

          {selected ? (
            <div className="history__detail">
              <h3 className="history__title">
                {selected.invoice_number}
                <span className="chip">{selected.status === "paid" ? "Lunas" : selected.status}</span>
              </h3>
              <ul className="receipt__lines">
                {(selected.items ?? []).map((line) => (
                  <li key={line.product_id} className="receipt__line">
                    <div>
                      <p className="receipt__line-name">
                        {line.quantity} x {line.name}
                      </p>
                      <p className="receipt__line-meta">
                        {line.sku}
                        {line.note ? ` · ${line.note}` : ""}
                      </p>
                    </div>
                    <p className="receipt__line-price">
                      {formatRupiah(Number(line.subtotal))}
                    </p>
                  </li>
                ))}
              </ul>

              <h4 className="history__subtitle">Log transaksi</h4>
              <ul className="logs">
                {selected.logs.map((log, index) => (
                  <li key={`${log.created_at}-${index}`} className="logs__row">
                    <span>{logLabel(log.action)}</span>
                    <span className="row__meta">
                      {formatDateTime(new Date(log.created_at))}
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          ) : null}
        </Card>
      </div>
    </Shell>
  );
}
