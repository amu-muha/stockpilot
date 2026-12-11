import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { AlertTriangle, DollarSign, Package, RefreshCw, ShoppingCart, TrendingUp } from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { api, extractErrorMessage, formatCurrency } from '../services/api';
import { StatusBadge } from '../components/StatusBadge';
import type {
  AnalyticsOverview,
  CategoryInventoryPoint,
  DailySalesPoint,
  Product,
  Sale,
  StockMovement,
  TopProduct,
} from '../types';

export function DashboardPage() {
  const { user } = useAuth();
  const isManagerOrAdmin = user?.role === 'ADMIN' || user?.role === 'MANAGER';

  const [overview, setOverview] = useState<AnalyticsOverview | null>(null);
  const [dailySales, setDailySales] = useState<DailySalesPoint[]>([]);
  const [catInventory, setCatInventory] = useState<CategoryInventoryPoint[]>([]);
  const [lowStock, setLowStock] = useState<Product[]>([]);
  const [recentSales, setRecentSales] = useState<Sale[]>([]);
  const [recentMoves, setRecentMoves] = useState<StockMovement[]>([]);
  const [topProducts, setTopProducts] = useState<TopProduct[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadDashboard = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      if (isManagerOrAdmin) {
        const [ovRes, salesChartRes, invChartRes, lowRes, salesRes, movesRes, topRes] = await Promise.all([
          api.get('/analytics/overview'),
          api.get('/analytics/sales'),
          api.get('/analytics/inventory'),
          api.get('/products/low-stock'),
          api.get('/sales?limit=5'),
          api.get('/inventory/movements?limit=5'),
          api.get('/analytics/top-products?limit=5'),
        ]);
        setOverview(ovRes.data.data);
        setDailySales(salesChartRes.data.data || []);
        setCatInventory(invChartRes.data.data || []);
        setLowStock(lowRes.data.data || []);
        setRecentSales(salesRes.data.data || []);
        setRecentMoves(movesRes.data.data || []);
        setTopProducts(topRes.data.data || []);
      } else {
        const prodRes = await api.get('/products?limit=5');
        setOverview({
          totalProducts: prodRes.data.data?.pagination?.total ?? 0,
          totalCategories: 0,
          totalSuppliers: 0,
          totalInventoryValue: 0,
          lowStockProducts: 0,
          todaySales: 0,
          monthlySales: 0,
        });
      }
    } catch (err) {
      setError(extractErrorMessage(err, 'Failed to load dashboard'));
    } finally {
      setLoading(false);
    }
  }, [isManagerOrAdmin]);

  useEffect(() => {
    loadDashboard();
  }, [loadDashboard]);

  if (loading) {
    return <div className="py-12 text-center text-sm text-slate-500">Loading dashboard...</div>;
  }

  if (error) {
    return <div className="rounded-lg border border-rose-200 bg-rose-50 p-4 text-sm text-rose-700">{error}</div>;
  }

  const maxDailySale = Math.max(...dailySales.map((d) => d.totalSales), 1);
  const maxCatValue = Math.max(...catInventory.map((c) => c.totalValue), 1);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">Dashboard</h1>
          <p className="text-sm text-slate-500">Welcome back, {user?.name}. Here is your business overview.</p>
        </div>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={loadDashboard}
            className="inline-flex items-center gap-2 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
          >
            <RefreshCw className="h-4 w-4" /> Refresh
          </button>
          <Link
            to="/sales"
            className="inline-flex items-center gap-2 rounded-lg bg-indigo-600 px-3.5 py-2 text-sm font-semibold text-white hover:bg-indigo-700"
          >
            <ShoppingCart className="h-4 w-4" /> New Sale
          </Link>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <SummaryCard
          title="Total Products"
          value={String(overview?.totalProducts ?? 0)}
          subtitle={
            isManagerOrAdmin
              ? `${overview?.totalCategories ?? 0} categories • ${overview?.totalSuppliers ?? 0} suppliers`
              : undefined
          }
          icon={<Package className="h-5 w-5 text-indigo-600" />}
        />
        <SummaryCard
          title="Inventory Value"
          value={formatCurrency(overview?.totalInventoryValue ?? 0)}
          icon={<DollarSign className="h-5 w-5 text-emerald-600" />}
        />
        <SummaryCard
          title="Today's Sales"
          value={formatCurrency(overview?.todaySales ?? 0)}
          subtitle={`Month: ${formatCurrency(overview?.monthlySales ?? 0)}`}
          icon={<TrendingUp className="h-5 w-5 text-sky-600" />}
        />
        <SummaryCard
          title="Low Stock Items"
          value={String(overview?.lowStockProducts ?? 0)}
          icon={<AlertTriangle className="h-5 w-5 text-amber-600" />}
        />
      </div>

      {isManagerOrAdmin && (
        <>
          <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
            <div className="rounded-xl border border-slate-200 bg-white p-5">
              <h2 className="text-base font-semibold text-slate-900">Recent Daily Sales</h2>
              {dailySales.length === 0 ? (
                <p className="mt-4 text-sm text-slate-500">No sales recorded in this period.</p>
              ) : (
                <div className="mt-4 space-y-3">
                  {dailySales.slice(-7).map((pt) => (
                    <div key={pt.date} className="space-y-1">
                      <div className="flex justify-between text-xs text-slate-600">
                        <span>{pt.date}</span>
                        <span className="font-medium text-slate-900">
                          {formatCurrency(pt.totalSales)} ({pt.saleCount} sales)
                        </span>
                      </div>
                      <div className="h-2 w-full rounded-full bg-slate-100">
                        <div
                          className="h-2 rounded-full bg-indigo-600"
                          style={{ width: `${Math.max(4, (pt.totalSales / maxDailySale) * 100)}%` }}
                        />
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="rounded-xl border border-slate-200 bg-white p-5">
              <h2 className="text-base font-semibold text-slate-900">Inventory Value by Category</h2>
              {catInventory.length === 0 ? (
                <p className="mt-4 text-sm text-slate-500">No inventory data available.</p>
              ) : (
                <div className="mt-4 space-y-3">
                  {catInventory.map((cat) => (
                    <div key={cat.categoryName} className="space-y-1">
                      <div className="flex justify-between text-xs text-slate-600">
                        <span>{cat.categoryName}</span>
                        <span className="font-medium text-slate-900">
                          {formatCurrency(cat.totalValue)} ({cat.totalUnits} units)
                        </span>
                      </div>
                      <div className="h-2 w-full rounded-full bg-slate-100">
                        <div
                          className="h-2 rounded-full bg-emerald-600"
                          style={{ width: `${Math.max(4, (cat.totalValue / maxCatValue) * 100)}%` }}
                        />
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>

          <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
            <div className="rounded-xl border border-slate-200 bg-white p-5">
              <h2 className="mb-3 text-base font-semibold text-slate-900">Low-Stock Products</h2>
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead className="border-b border-slate-200 text-xs uppercase text-slate-500">
                    <tr>
                      <th className="py-2">Product</th>
                      <th className="py-2">Stock</th>
                      <th className="py-2">Reorder</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {lowStock.slice(0, 5).map((p) => (
                      <tr key={p.id}>
                        <td className="py-2 font-medium text-slate-900">{p.name}</td>
                        <td className="py-2">
                          <StatusBadge label={String(p.quantity)} variant={p.quantity === 0 ? 'red' : 'amber'} />
                        </td>
                        <td className="py-2 text-slate-600">{p.reorderLevel}</td>
                      </tr>
                    ))}
                    {lowStock.length === 0 && (
                      <tr>
                        <td colSpan={3} className="py-4 text-center text-slate-500">
                          All products are well stocked.
                        </td>
                      </tr>
                    )}
                  </tbody>
                </table>
              </div>
            </div>

            <div className="rounded-xl border border-slate-200 bg-white p-5">
              <h2 className="mb-3 text-base font-semibold text-slate-900">Recent Sales</h2>
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead className="border-b border-slate-200 text-xs uppercase text-slate-500">
                    <tr>
                      <th className="py-2">Cashier</th>
                      <th className="py-2">Total</th>
                      <th className="py-2">Status</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {recentSales.map((s) => (
                      <tr key={s.id}>
                        <td className="py-2 font-medium text-slate-900">{s.cashierName}</td>
                        <td className="py-2">{formatCurrency(s.totalAmount)}</td>
                        <td className="py-2">
                          <StatusBadge label={s.status} variant={s.status === 'COMPLETED' ? 'green' : 'red'} />
                        </td>
                      </tr>
                    ))}
                    {recentSales.length === 0 && (
                      <tr>
                        <td colSpan={3} className="py-4 text-center text-slate-500">
                          No sales recorded yet.
                        </td>
                      </tr>
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
            <div className="rounded-xl border border-slate-200 bg-white p-5">
              <h2 className="mb-3 text-base font-semibold text-slate-900">Top-Selling Products</h2>
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead className="border-b border-slate-200 text-xs uppercase text-slate-500">
                    <tr>
                      <th className="py-2">Product</th>
                      <th className="py-2">Units Sold</th>
                      <th className="py-2 text-right">Revenue</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {topProducts.map((tp) => (
                      <tr key={tp.productId}>
                        <td className="py-2 font-medium text-slate-900">{tp.name}</td>
                        <td className="py-2 text-slate-600">{tp.unitsSold}</td>
                        <td className="py-2 text-right font-medium">{formatCurrency(tp.totalSales)}</td>
                      </tr>
                    ))}
                    {topProducts.length === 0 && (
                      <tr>
                        <td colSpan={3} className="py-4 text-center text-slate-500">
                          No top products recorded yet.
                        </td>
                      </tr>
                    )}
                  </tbody>
                </table>
              </div>
            </div>

            <div className="rounded-xl border border-slate-200 bg-white p-5">
              <h2 className="mb-3 text-base font-semibold text-slate-900">Recent Inventory Movements</h2>
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead className="border-b border-slate-200 text-xs uppercase text-slate-500">
                    <tr>
                      <th className="py-2">Product</th>
                      <th className="py-2">Type</th>
                      <th className="py-2">Delta</th>
                      <th className="py-2">By</th>
                      <th className="py-2">Note</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {recentMoves.map((m) => (
                      <tr key={m.id}>
                        <td className="py-2 font-medium text-slate-900">{m.productName}</td>
                        <td className="py-2">
                          <StatusBadge label={m.movementType} variant="blue" />
                        </td>
                        <td className="py-2 font-mono">{m.quantity > 0 ? `+${m.quantity}` : m.quantity}</td>
                        <td className="py-2 text-slate-600">{m.userName}</td>
                        <td className="py-2 text-slate-500">{m.note}</td>
                      </tr>
                    ))}
                    {recentMoves.length === 0 && (
                      <tr>
                        <td colSpan={5} className="py-4 text-center text-slate-500">
                          No movements recorded yet.
                        </td>
                      </tr>
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </>
      )}
    </div>
  );
}

function SummaryCard({
  title,
  value,
  subtitle,
  icon,
}: {
  title: string;
  value: string;
  subtitle?: string;
  icon: React.ReactNode;
}) {
  return (
    <div className="rounded-xl border border-slate-200 bg-white p-5">
      <div className="flex items-center justify-between">
        <span className="text-sm font-medium text-slate-500">{title}</span>
        <div className="rounded-lg bg-slate-50 p-2">{icon}</div>
      </div>
      <p className="mt-3 text-2xl font-bold text-slate-900">{value}</p>
      {subtitle && <p className="mt-1 text-xs text-slate-500">{subtitle}</p>}
    </div>
  );
}

