import { useEffect, useState } from 'react';
import { api, extractErrorMessage, formatCurrency } from '../services/api';
import { StatusBadge } from '../components/StatusBadge';
import type { CategoryInventoryPoint, StockAlert, TopProduct } from '../types';

export function ReportsPage() {
  const [topProducts, setTopProducts] = useState<TopProduct[]>([]);
  const [catInventory, setCatInventory] = useState<CategoryInventoryPoint[]>([]);
  const [alerts, setAlerts] = useState<StockAlert[]>([]);
  const [error, setError] = useState('');

  useEffect(() => {
    Promise.all([
      api.get('/analytics/top-products'),
      api.get('/analytics/inventory'),
      api.get('/analytics/stock-alerts'),
    ])
      .then(([topRes, invRes, alertRes]) => {
        setTopProducts(topRes.data.data || []);
        setCatInventory(invRes.data.data || []);
        setAlerts(alertRes.data.data || []);
      })
      .catch((err) => setError(extractErrorMessage(err, 'Failed to load reports')));
  }, []);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">Reports & Analytics</h1>
        <p className="text-sm text-slate-500">Top-selling products, category valuation, and stock alerts.</p>
      </div>

      {error && <div className="rounded-lg border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">{error}</div>}

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <div className="rounded-xl border border-slate-200 bg-white p-5">
          <h2 className="mb-3 text-base font-semibold text-slate-900">Best-Selling Products</h2>
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-200 text-xs uppercase text-slate-500">
              <tr>
                <th className="py-2">Product</th>
                <th className="py-2">Units Sold</th>
                <th className="py-2 text-right">Revenue</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {topProducts.map((p) => (
                <tr key={p.productId}>
                  <td className="py-2 font-medium text-slate-900">{p.name}</td>
                  <td className="py-2">{p.unitsSold}</td>
                  <td className="py-2 text-right font-medium">{formatCurrency(p.totalSales)}</td>
                </tr>
              ))}
              {topProducts.length === 0 && (
                <tr>
                  <td colSpan={3} className="py-4 text-center text-slate-500">
                    No sales data yet.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        <div className="rounded-xl border border-slate-200 bg-white p-5">
          <h2 className="mb-3 text-base font-semibold text-slate-900">Inventory by Category</h2>
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-200 text-xs uppercase text-slate-500">
              <tr>
                <th className="py-2">Category</th>
                <th className="py-2">Units</th>
                <th className="py-2 text-right">Value</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {catInventory.map((c) => (
                <tr key={c.categoryName}>
                  <td className="py-2 font-medium text-slate-900">{c.categoryName}</td>
                  <td className="py-2">{c.totalUnits}</td>
                  <td className="py-2 text-right font-medium">{formatCurrency(c.totalValue)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      <div className="rounded-xl border border-slate-200 bg-white p-5">
        <h2 className="mb-3 text-base font-semibold text-slate-900">Stock Alerts</h2>
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 text-xs uppercase text-slate-500">
            <tr>
              <th className="py-2">Product</th>
              <th className="py-2">SKU</th>
              <th className="py-2">Current Qty</th>
              <th className="py-2">Reorder Level</th>
              <th className="py-2">Status</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {alerts.map((a) => (
              <tr key={a.productId}>
                <td className="py-2 font-medium text-slate-900">{a.name}</td>
                <td className="py-2 font-mono text-xs text-slate-600">{a.sku}</td>
                <td className="py-2">{a.quantity}</td>
                <td className="py-2">{a.reorderLevel}</td>
                <td className="py-2">
                  <StatusBadge label={a.status} variant={a.status === 'OUT_OF_STOCK' ? 'red' : 'amber'} />
                </td>
              </tr>
            ))}
            {alerts.length === 0 && (
              <tr>
                <td colSpan={5} className="py-4 text-center text-slate-500">
                  No active stock alerts.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

