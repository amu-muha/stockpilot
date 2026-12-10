import { useEffect, useState } from 'react';
import { CheckCheck, Trash2 } from 'lucide-react';
import { api, extractErrorMessage } from '../services/api';
import { StatusBadge } from '../components/StatusBadge';
import type { NotificationItem } from '../types';

export function NotificationsPage() {
  const [items, setItems] = useState<NotificationItem[]>([]);
  const [error, setError] = useState('');

  const load = async () => {
    try {
      const res = await api.get('/notifications');
      setItems(res.data.data || []);
    } catch (err) {
      setError(extractErrorMessage(err, 'Failed to load notifications'));
    }
  };

  useEffect(() => {
    load();
  }, []);

  const markRead = async (id: string) => {
    await api.patch(`/notifications/${id}/read`);
    load();
  };

  const markAllRead = async () => {
    await api.patch('/notifications/read-all');
    load();
  };

  const remove = async (id: string) => {
    await api.delete(`/notifications/${id}`);
    load();
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">Notifications</h1>
          <p className="text-sm text-slate-500">Low-stock alerts, sales updates, and system messages.</p>
        </div>
        <button
          type="button"
          onClick={markAllRead}
          className="inline-flex items-center gap-2 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
        >
          <CheckCheck className="h-4 w-4" /> Mark all read
        </button>
      </div>

      {error && <div className="rounded-lg border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">{error}</div>}

      <div className="space-y-3">
        {items.map((n) => (
          <div
            key={n.id}
            className={`flex items-start justify-between rounded-xl border p-4 ${
              n.isRead ? 'border-slate-200 bg-white' : 'border-indigo-200 bg-indigo-50/40'
            }`}
          >
            <div>
              <div className="flex items-center gap-2">
                <StatusBadge label={n.type} variant={n.type === 'LOW_STOCK' ? 'amber' : 'blue'} />
                <span className="font-semibold text-slate-900">{n.title}</span>
              </div>
              <p className="mt-1 text-sm text-slate-600">{n.message}</p>
              <p className="mt-1 text-xs text-slate-400">{new Date(n.createdAt).toLocaleString()}</p>
            </div>
            <div className="flex items-center gap-2">
              {!n.isRead && (
                <button
                  type="button"
                  onClick={() => markRead(n.id)}
                  className="rounded px-2 py-1 text-xs font-medium text-indigo-600 hover:bg-indigo-50"
                >
                  Mark read
                </button>
              )}
              <button
                type="button"
                onClick={() => remove(n.id)}
                className="rounded p-1 text-slate-400 hover:bg-slate-100 hover:text-rose-600"
              >
                <Trash2 className="h-4 w-4" />
              </button>
            </div>
          </div>
        ))}
        {items.length === 0 && (
          <div className="rounded-xl border border-slate-200 bg-white p-8 text-center text-sm text-slate-500">
            No notifications yet.
          </div>
        )}
      </div>
    </div>
  );
}

