import { useEffect, useState } from 'react';
import { Plus, ShoppingCart, XCircle } from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { api, extractErrorMessage, formatCurrency } from '../services/api';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { StatusBadge } from '../components/StatusBadge';
import type { Product, Sale } from '../types';

interface CartItem {
  product: Product;
  quantity: number;
}

export function SalesPage() {
  const { user } = useAuth();
  const canViewAllSales = user?.role === 'ADMIN' || user?.role === 'MANAGER';

  const [products, setProducts] = useState<Product[]>([]);
  const [sales, setSales] = useState<Sale[]>([]);
  const [cart, setCart] = useState<CartItem[]>([]);
  const [search, setSearch] = useState('');
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [cancelTarget, setCancelTarget] = useState<Sale | null>(null);

  const load = async () => {
    try {
      const prodRes = await api.get('/products?limit=100');
      setProducts(prodRes.data.data.data || []);
      if (canViewAllSales) {
        const salesRes = await api.get('/sales?limit=50');
        setSales(salesRes.data.data || []);
      }
    } catch (err) {
      setError(extractErrorMessage(err, 'Failed to load sales data'));
    }
  };

  useEffect(() => {
    load();
  }, [canViewAllSales]);

  const addToCart = (product: Product) => {
    if (product.quantity <= 0) return;
    setCart((prev) => {
      const existing = prev.find((it) => it.product.id === product.id);
      if (existing) {
        if (existing.quantity >= product.quantity) return prev;
        return prev.map((it) => (it.product.id === product.id ? { ...it, quantity: it.quantity + 1 } : it));
      }
      return [...prev, { product, quantity: 1 }];
    });
  };

  const updateCartQty = (productId: string, qty: number) => {
    if (qty <= 0) {
      setCart((prev) => prev.filter((it) => it.product.id !== productId));
      return;
    }
    setCart((prev) =>
      prev.map((it) =>
        it.product.id === productId ? { ...it, quantity: Math.min(qty, it.product.quantity) } : it
      )
    );
  };

  const cartTotal = cart.reduce((acc, it) => acc + it.product.price * it.quantity, 0);

  const handleCheckout = async () => {
    if (cart.length === 0) return;
    setError('');
    setSuccess('');
    try {
      await api.post('/sales', {
        items: cart.map((it) => ({ productId: it.product.id, quantity: it.quantity })),
      });
      setCart([]);
      setSuccess('Sale completed successfully');
      load();
    } catch (err) {
      setError(extractErrorMessage(err, 'Checkout failed'));
    }
  };

  const handleCancelSale = async () => {
    if (!cancelTarget) return;
    try {
      await api.post(`/sales/${cancelTarget.id}/cancel`);
      setCancelTarget(null);
      setSuccess('Sale cancelled and stock restored');
      load();
    } catch (err) {
      setError(extractErrorMessage(err, 'Failed to cancel sale'));
    }
  };

  const filteredProducts = products.filter(
    (p) =>
      p.name.toLowerCase().includes(search.toLowerCase()) ||
      p.sku.toLowerCase().includes(search.toLowerCase())
  );

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">Sales</h1>
        <p className="text-sm text-slate-500">Create atomic sales checkouts and review transaction history.</p>
      </div>

      {error && <div className="rounded-lg border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">{error}</div>}
      {success && <div className="rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-700">{success}</div>}

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div className="space-y-4 rounded-xl border border-slate-200 bg-white p-5 lg:col-span-2">
          <div className="flex items-center justify-between gap-3">
            <h2 className="text-base font-semibold text-slate-900">Select Products</h2>
            <input
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Search products..."
              className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
            />
          </div>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            {filteredProducts.map((p) => (
              <div key={p.id} className="flex items-center justify-between rounded-lg border border-slate-200 p-3">
                <div>
                  <p className="font-medium text-slate-900">{p.name}</p>
                  <p className="text-xs text-slate-500">
                    {formatCurrency(p.price)} • {p.quantity} available
                  </p>
                </div>
                <button
                  type="button"
                  disabled={p.quantity <= 0}
                  onClick={() => addToCart(p)}
                  className="inline-flex items-center gap-1 rounded-lg bg-indigo-50 px-3 py-1.5 text-xs font-semibold text-indigo-700 hover:bg-indigo-100 disabled:opacity-40"
                >
                  <Plus className="h-3.5 w-3.5" /> Add
                </button>
              </div>
            ))}
          </div>
        </div>

        <div className="flex flex-col justify-between rounded-xl border border-slate-200 bg-white p-5">
          <div>
            <div className="flex items-center gap-2">
              <ShoppingCart className="h-5 w-5 text-indigo-600" />
              <h2 className="text-base font-semibold text-slate-900">Current Cart</h2>
            </div>

            <div className="mt-4 space-y-3">
              {cart.length === 0 ? (
                <p className="text-sm text-slate-500">Cart is empty.</p>
              ) : (
                cart.map((it) => (
                  <div key={it.product.id} className="flex items-center justify-between border-b border-slate-100 pb-2 text-sm">
                    <div className="min-w-0 flex-1 pr-2">
                      <p className="truncate font-medium text-slate-900">{it.product.name}</p>
                      <p className="text-xs text-slate-500">{formatCurrency(it.product.price)} each</p>
                    </div>
                    <input
                      type="number"
                      min={0}
                      max={it.product.quantity}
                      value={it.quantity}
                      onChange={(e) => updateCartQty(it.product.id, Number(e.target.value))}
                      className="w-16 rounded border border-slate-300 px-2 py-1 text-center text-sm"
                    />
                  </div>
                ))
              )}
            </div>
          </div>

          <div className="mt-6 border-t border-slate-200 pt-4">
            <div className="flex items-center justify-between text-base font-bold text-slate-900">
              <span>Estimated Total</span>
              <span>{formatCurrency(cartTotal)}</span>
            </div>
            <button
              type="button"
              disabled={cart.length === 0}
              onClick={handleCheckout}
              className="mt-4 w-full rounded-lg bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-indigo-700 disabled:opacity-50"
            >
              Complete Checkout
            </button>
          </div>
        </div>
      </div>

      {canViewAllSales && (
        <div className="overflow-hidden rounded-xl border border-slate-200 bg-white">
          <div className="border-b border-slate-200 px-4 py-3">
            <h2 className="text-base font-semibold text-slate-900">Sales History</h2>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase text-slate-500">
                <tr>
                  <th className="px-4 py-3">Cashier</th>
                  <th className="px-4 py-3">Total</th>
                  <th className="px-4 py-3">Status</th>
                  <th className="px-4 py-3">Date</th>
                  <th className="px-4 py-3 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {sales.map((s) => (
                  <tr key={s.id}>
                    <td className="px-4 py-3 font-medium text-slate-900">{s.cashierName}</td>
                    <td className="px-4 py-3 font-medium">{formatCurrency(s.totalAmount)}</td>
                    <td className="px-4 py-3">
                      <StatusBadge label={s.status} variant={s.status === 'COMPLETED' ? 'green' : 'red'} />
                    </td>
                    <td className="px-4 py-3 text-slate-500">{new Date(s.createdAt).toLocaleString()}</td>
                    <td className="px-4 py-3 text-right">
                      {s.status === 'COMPLETED' && (
                        <button
                          type="button"
                          onClick={() => setCancelTarget(s)}
                          className="inline-flex items-center gap-1 rounded px-2 py-1 text-xs font-medium text-rose-600 hover:bg-rose-50"
                        >
                          <XCircle className="h-3.5 w-3.5" /> Cancel
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      <ConfirmDialog
        open={!!cancelTarget}
        title="Cancel Sale"
        message="Cancelling this sale will restore all sold item quantities back to inventory. Continue?"
        confirmLabel="Cancel Sale"
        onConfirm={handleCancelSale}
        onCancel={() => setCancelTarget(null)}
      />
    </div>
  );
}

