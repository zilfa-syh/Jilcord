import { Search, X } from 'lucide-react';

export default function SidebarSearch({
    label,
    value,
    change,
}: {
    label: string;
    value: string;
    change: (value: string) => void;
}) {
    return (
        <div className="mb-3 flex items-center gap-2 rounded-xl border border-line bg-ink px-3 text-muted focus-within:border-mint">
            <Search size={16} className="shrink-0" aria-hidden />
            <input
                aria-label={label}
                type="text"
                placeholder={label}
                value={value}
                onChange={(event) => change(event.currentTarget.value)}
                onKeyDown={(event) => {
                    if (event.key === 'Escape') change('');
                }}
                className="min-w-0 flex-1 bg-transparent py-2.5 text-sm text-white placeholder:text-muted focus:outline-none"
            />
            {value && (
                <button
                    type="button"
                    aria-label={'Hapus pencarian ' + label.replace('Cari ', '')}
                    className="grid size-7 shrink-0 place-items-center rounded-lg hover:bg-raised hover:text-white"
                    onClick={() => change('')}
                >
                    <X size={15} />
                </button>
            )}
        </div>
    );
}
