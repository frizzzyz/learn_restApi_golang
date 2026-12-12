import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Shell } from "../components/layout";
import { Card, CardHeader, EmptyState } from "../components/ui";
import { IconChart, IconCup, IconReceipt, IconWallet } from "../components/icons";
import {
  formatDayLabel,
  formatRupiah,
  formatTime,
  initials,
  tintFor,
} from "../lib/format";
import { ApiError, fetchSummary } from "../lib/api";
import type { Summary } from "../lib/types";

type WeeklyPoint = {
  label: string;
  amount: number;
};

function SalesChart({ points }: { points: WeeklyPoint[] }) {
  const width = 640;
  const height = 200;
  const pad = 10;
  const max = Math.max(...points.map((point) => point.amount), 1);
  const step = points.length > 1 ? (width - pad * 2) / (points.length - 1) : 0;

  const coords = points.map((point, index) => ({
    x: pad + index * step,
    y: height - pad - (point.amount / max) * (height - pad * 2),
  }));

  const line = coords.map((coord) => `${coord.x},${coord.y}`).join(" ");
  const area = `M ${pad},${height - pad} L ${coords
    .map((coord) => `${coord.x},${coord.y}`)
    .join(" L ")} L ${width - pad},${height - pad} Z`;

  return (
    <div className="chart">
      <div className="chart__canvas">
        <svg
          viewBox={`0 0 ${width} ${height}`}
          role="img"
          aria-label="Grafik penjualan tujuh hari terakhir"
          preserveAspectRatio="none"
        >
          {[0.25, 0.5, 0.75].map((ratio) => (
            <line
              key={ratio}
              x1={pad}
              x2={width - pad}
              y1={height * ratio}
              y2={height * ratio}
              className="chart__grid"
            />
          ))}
          <path d={area} className="chart__area" />
          <polyline points={line} className="chart__line" />
          {coords.map((coord, index) => (
            <circle key={index} cx={coord.x} cy={coord.y} r="3.5" className="chart__dot" />
          ))}
        </svg>
        <div className="chart__labels" aria-hidden="true">
          {points.map((point) => (
            <span key={point.label}>{point.label}</span>
          ))}
        </div>
      </div>
      <span className="sr-only">
        {points.map((point) => `${point.label}: ${formatRupiah(point.amount)}.`).join(" ")}
      </span>
    </div>
  );
}

export function DashboardPage() {
  const [summary, setSummary] = useState<Summary | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      setSummary(await fetchSummary(7));
    } catch (caught) {
      setError(
        caught instanceof ApiError ? caught.message : "Ringkasan gagal dimuat.",
      );
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  if (loading && !summary) {
    return (
      <Shell page="beranda">
        <EmptyState
          title="Memuat ringkasan"
          description="Menghitung penjualan dari server."
        />
      </Shell>
    );
  }

  if (error || !summary) {
    return (
      <Shell page="beranda">
        <EmptyState
          title="Ringkasan gagal dimuat"
          description={error || "Data ringkasan tidak tersedia."}
          action={
            <button type="button" className="btn btn--primary" onClick={() => void load()}>
              Coba lagi
            </button>
          }
        />
      </Shell>
    );
  }

  const series: WeeklyPoint[] = summary.days.map((day) => ({
    label: formatDayLabel(day.date),
    amount: Number(day.total),
  }));
  const total = series.reduce((sum, point) => sum + point.amount, 0);

  return (
    <Shell page="beranda">
      <div className="dash">
        <div className="stat-grid">
          <Card className="stat">
            <div className="stat__head">
              <span className="stat__icon stat__icon--green" aria-hidden="true">
                <IconWallet />
              </span>
            </div>
            <p className="stat__label">Penjualan hari ini</p>
            <p className="stat__value">{formatRupiah(Number(summary.today_total))}</p>
          </Card>
          <Card className="stat">
            <div className="stat__head">
              <span className="stat__icon" aria-hidden="true">
                <IconReceipt />
              </span>
            </div>
            <p className="stat__label">Pesanan hari ini</p>
            <p className="stat__value">{summary.today_orders}</p>
          </Card>
          <Card className="stat">
            <div className="stat__head">
              <span className="stat__icon" aria-hidden="true">
                <IconChart />
              </span>
            </div>
            <p className="stat__label">Rata-rata pesanan</p>
            <p className="stat__value">{formatRupiah(Number(summary.today_average))}</p>
          </Card>
          <Card className="stat">
            <div className="stat__head">
              <span className="stat__icon" aria-hidden="true">
                <IconCup />
              </span>
            </div>
            <p className="stat__label">Produk aktif</p>
            <p className="stat__value">{summary.active_products}</p>
          </Card>
        </div>

        <div className="dash__grid">
          <div className="dash__main">
            <Card>
              <CardHeader title="Penjualan" detail="Tujuh hari terakhir, transaksi tersimpan" />
              <p className="chart__total">{formatRupiah(total)}</p>
              <SalesChart points={series} />
            </Card>

            <Card>
              <CardHeader title="Pesanan terakhir" detail="Transaksi terbaru" />
              {summary.recent.length === 0 ? (
                <EmptyState
                  title="Belum ada pesanan"
                  description="Pesanan yang selesai dibayar akan muncul di sini."
                  action={
                    <Link className="btn btn--primary" to="/order">
                      Mulai pesanan
                    </Link>
                  }
                />
              ) : (
                <ul className="rows">
                  {summary.recent.map((sale) => (
                    <li key={sale.id} className="row">
                      <div>
                        <p className="row__title">{sale.invoice_number}</p>
                        <p className="row__meta">
                          {sale.table_label ? `${sale.table_label} · ` : ""}
                          {sale.item_count} item
                        </p>
                      </div>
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
            </Card>
          </div>

          <aside className="dash__side">
            <Card>
              <CardHeader title="Produk terlaris" detail="Tujuh hari terakhir" />
              {summary.popular.length === 0 ? (
                <EmptyState title="Belum ada data" description="Produk terlaris muncul setelah ada pesanan." />
              ) : (
                <ul className="popular">
                  {summary.popular.map((entry, index) => (
                    <li key={entry.product_id} className="popular__item">
                      <span
                        className="thumb"
                        style={{ background: tintFor(index) }}
                        aria-hidden="true"
                      >
                        {initials(entry.name)}
                      </span>
                      <div className="popular__body">
                        <p className="popular__name">{entry.name}</p>
                        <p className="popular__meta">Terjual {entry.quantity} item</p>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </Card>
          </aside>
        </div>
      </div>
    </Shell>
  );
}
