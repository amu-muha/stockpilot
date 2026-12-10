interface StatusBadgeProps {
  label: string;
  variant?: 'green' | 'amber' | 'red' | 'blue' | 'slate';
}

const STYLES: Record<NonNullable<StatusBadgeProps['variant']>, string> = {
  green: 'bg-emerald-50 text-emerald-700 ring-emerald-600/20',
  amber: 'bg-amber-50 text-amber-700 ring-amber-600/20',
  red: 'bg-rose-50 text-rose-700 ring-rose-600/20',
  blue: 'bg-sky-50 text-sky-700 ring-sky-600/20',
  slate: 'bg-slate-100 text-slate-700 ring-slate-500/20',
};

export function StatusBadge({ label, variant = 'slate' }: StatusBadgeProps) {
  return (
    <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset ${STYLES[variant]}`}>
      {label}
    </span>
  );
}

