import { useEffect, useState } from 'react';
import { api, extractErrorMessage } from '../services/api';
import { StatusBadge } from '../components/StatusBadge';
import type { Product, StockMovement } from '../types';

export function InventoryPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [movements, setMovements] = useState<StockMovement[]>([]);
  const [op, setOp] = useState<'stock-in' | 'stock-out' | 'adjustments' | 'returns'>('stock-in');
  const [productId, setProductId] = useState('');
  const [quantity, setQuantity] = useState('1');
  const [note, setNote] = useState('');
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const load = async () => {
    try {
      const [prodRes, moveRes] = await Promise.all([
        api.get('/products?limit=100'),
        api.get('/inventory/movements?limit=50'),
      ]);
      const prods: Product[] = prodRes.data.data.data || [];
      setProducts(prods);
      if (!productId && prods.length > 0) {
        setProductId(prods[0].id);
      }
      setMovements(moveRes.data.data || []);
    } catch (err) {
      setError(extractErrorMessage(err, 'Failed to load inventory data'));
    }
  };

  useEffect(() => {
    load();
  }, []);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    try {
      if (op === 'adjustments') {
        await api.post('/inventory/adjustments', {
          productId,
          newQuantity: Number(quantity),
          reason: note || 'Physical count adjustment',
        });
      } else {
        await api.post(`/inventory/${op}`, {
          productId,
          quantity: Number(quantity),
          note,
        });
      }
      setSuccess('Inventory updated successfully');
      setNote('');
      load();
    } catch (err) {
      setError(extractErrorMessage(err, 'Inventory operation failed'));
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">Inventory</h1>
        <p className="text-sm text-slate-500">Record stock-in, stock-out, returns, and physical count adjustments.</p>
      </div>

      {error && <div className="rounded-lg border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">{error}</div>}
      {success && <div className="rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-700">{success}</div>}

      <form onSubmit={handleSubmit} className="grid grid-cols-1 gap-3 rounded-xl border border-slate-200 bg-white p-5 sm:grid-cols-2 lg:grid-cols-5">
        <select
          value={op}
          onChange={(e) => setOp(e.target.value as typeof op)}
          className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
        >
          <option value="stock-in">Stock In (+)</option>
          <option value="stock-out">Stock Out (-)</option>
          <option value="adjustments">Adjustment (Set Qty)</option>
          <option value="returns">Return (+)</option>
        </select>

        <select
          value={productId}
          onChange={(e) => setProductId(e.target.value)}
          className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
        >
          {products.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name} ({p.quantity} in stock)
            </option>
          ))}
        </select>

        <input
          type="number"
          min={op === 'adjustments' ? 0 : 1}
          required
          value={quantity}
          onChange={(e) => setQuantity(e.target.value)}
          placeholder={op === 'adjustments' ? 'New total qty' : 'Quantity'}
          className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
        />

        <input
          required={op === 'adjustments'}
          value={note}
          onChange={(e) => setNote(e.target.value)}
          placeholder={op === 'adjustments' ? 'Reason (required)' : 'Note (optional)'}
          className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
        />

        <button
          type="submit"
          className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold text-white hover:bg-indigo-700"
        >
          Apply
        </button>
      </form>

      <div className="overflow-hidden rounded-xl border border-slate-200 bg-white">
        <div className="border-b border-slate-200 px-4 py-3">
          <h2 className="text-base font-semibold text-slate-900">Movement History</h2>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase text-slate-500">
              <tr>
                <th className="px-4 py-3">Product</th>
                <th className="px-4 py-3">Type</th>
                <th className="px-4 py-3">Change</th>
                <th className="px-4 py-3">User</th>
                <th className="px-4 py-3">Note</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {movements.map((m) => (
                <tr key={m.id}>
                  <td className="px-4 py-3 font-medium text-slate-900">{m.productName}</td>
                  <td className="px-4 py-3">
                    <StatusBadge
                      label={m.movementType}
                      variant={m.quantity > 0 ? 'green' : 'amber'}
                    />
                  </td>
                  <td className="px-4 py-3 font-mono">{m.quantity > 0 ? `+${m.quantity}` : m.quantity}</td>
                  <td className="px-4 py-3 text-slate-600">{m.userName}</td>
                  <td className="px-4 py-3 text-slate-500">{m.note || '—'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

