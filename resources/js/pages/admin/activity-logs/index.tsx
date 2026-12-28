import {
    FilterBar,
    FilterDateRange,
    FilterField,
    FilterSearchField,
    FilterSelect,
} from '@/components/filter-bar';
import { InfoTooltip } from '@/components/info-tooltip';
import { TablePagination } from '@/components/table-pagination';
import { TableSummary } from '@/components/table-summary';
import AdminLayout from '@/layouts/admin-layout';
import { Head, router } from '@inertiajs/react';
import {
    ArrowRight,
    ChevronDown,
    Clock,
    FileText,
    RotateCcw,
    ShieldCheck,
    User,
} from 'lucide-react';
import { Fragment, useState } from 'react';
import type { FormEvent, KeyboardEvent } from 'react';
import type { PaginationLink } from '@/components/table-pagination';

type ActivityLogItem = {
    id: number;
    user_id?: number | null;
    user?: { id: number; name: string } | null;
    action: string;
    subject_type?: string | null;
    subject_id?: number | null;
    description?: string | null;
    old_values?: Record<string, unknown> | null;
    new_values?: Record<string, unknown> | null;
    ip_address?: string | null;
    user_agent?: string | null;
    created_at: string;
};

type UserItem = { id: number; name: string };

type FieldChange = {
    key: string;
    label: string;
    oldValue: string;
    newValue: string;
};

type Props = {
    logs: {
        data: ActivityLogItem[];
        links: PaginationLink[];
        total: number;
        from: number;
        to: number;
    };
    filters: {
        keyword?: string;
        user_id?: string;
        action?: string;
        date_from?: string;
        date_to?: string;
    };
    users: UserItem[];
    actions: string[];
};

function formatValue(val: unknown): string {
    if (val === null || val === undefined) return '-';
    if (typeof val === 'boolean') return val ? 'Ya' : 'Tidak';
    if (typeof val === 'object') return JSON.stringify(val);
    if (typeof val === 'string') return val;
    if (typeof val === 'number' || typeof val === 'bigint') return String(val);
    return '-';
}

function labelize(key: string): string {
    return key
        .split('_')
        .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
        .join(' ');
}

/**
 * Daftar perubahan nilai per field, siap dirender sebagai baris
 * "nilai lama → nilai baru". Field yang tidak berubah dilewati.
 */
function getFieldChanges(
    oldValues: Record<string, unknown> | null | undefined,
    newValues: Record<string, unknown> | null | undefined,
): FieldChange[] {
    const oldKeys = oldValues ? Object.keys(oldValues) : [];
    const newKeys = newValues ? Object.keys(newValues) : [];
    const allKeys = [...new Set([...oldKeys, ...newKeys])];

    const changes: FieldChange[] = [];

    for (const key of allKeys) {
        const oldVal = oldValues?.[key];
        const newVal = newValues?.[key];

        if (oldVal === newVal) continue;

        changes.push({
            key,
            label: labelize(key),
            oldValue: formatValue(oldVal),
            newValue: formatValue(newVal),
        });
    }

    return changes;
}

function summarizeChanges(changes: FieldChange[]): string {
    if (changes.length === 0) return '-';

    return changes
        .map(
            (change) =>
                `${change.label}: ${change.oldValue} → ${change.newValue}`,
        )
        .join('; ');
}

function getActionColor(action: string): string {
    const lower = action.toLowerCase();
    if (lower.includes('created')) return 'text-[#176B50] bg-[#E4F4EE]';
    if (lower.includes('updated') || lower.includes('changed'))
        return 'text-[#8B5700] bg-[#FDF3E0]';
    if (lower.includes('deleted')) return 'text-[#B42318] bg-[#FDECEA]';
    return 'text-[#526174] bg-gray-100';
}

function getShortSubjectType(subjectType?: string | null): string {
    if (!subjectType) return '-';

    return subjectType.split('\\').pop() || subjectType;
}

function formatShortDateTime(value: string): string {
    return new Date(value).toLocaleString('id-ID', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
}

function formatFullDateTime(value: string): string {
    return new Date(value).toLocaleString('id-ID', {
        weekday: 'long',
        day: '2-digit',
        month: 'long',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
    });
}

export default function ActivityLogIndex({
    logs,
    filters,
    users,
    actions,
}: Props) {
    const [keyword, setKeyword] = useState(filters.keyword || '');
    const [userId, setUserId] = useState(filters.user_id || '');
    const [action, setAction] = useState(filters.action || '');
    const [dateFrom, setDateFrom] = useState(filters.date_from || '');
    const [dateTo, setDateTo] = useState(filters.date_to || '');
    const [expandedId, setExpandedId] = useState<number | null>(null);

    const safeUsers = Array.isArray(users) ? users : [];
    const safeActions = Array.isArray(actions) ? actions : [];

    const handleSearch = (e: FormEvent) => {
        e.preventDefault();
        router.get(
            '/admin/logs/activity',
            {
                keyword: keyword || undefined,
                user_id: userId || undefined,
                action: action || undefined,
                date_from: dateFrom || undefined,
                date_to: dateTo || undefined,
            },
            { preserveState: true },
        );
    };

    const handleReset = () => {
        setKeyword('');
        setUserId('');
        setAction('');
        setDateFrom('');
        setDateTo('');
        router.get('/admin/logs/activity');
    };

    const toggleRow = (id: number) => {
        setExpandedId((current) => (current === id ? null : id));
    };

    const handleRowKeyDown = (
        event: KeyboardEvent<HTMLTableRowElement>,
        id: number,
    ) => {
        if (event.key === 'Enter' || event.key === ' ') {
            event.preventDefault();
            toggleRow(id);
        }
    };

    const filterSources = [
        filters.keyword,
        filters.user_id,
        filters.action,
        filters.date_from,
        filters.date_to,
    ];
    const activeFilterCount = filterSources.filter(Boolean).length;
    const hasActiveFilters = filterSources.some(Boolean);

    return (
        <AdminLayout title="Log Aktivitas Admin">
            <Head title="Log Aktivitas" />

            <div className="mb-6">
                <FileText className="mr-2 h-6 w-6 text-[#174A8B]" />
                <h1 className="inline text-xl font-bold tracking-tight text-[#172B4D]">
                    Log Aktivitas Admin
                </h1>
                <p className="mt-1 inline-flex items-center gap-1 text-xs text-[#526174]">
                    Audit trail semua aksi admin dalam sistem.
                    <InfoTooltip
                        content="Setiap aksi tercatat otomatis beserta pelaku, aksi, objek, nilai lama & baru, alamat IP, dan perangkat yang dipakai."
                        ariaLabel="Keterangan log aktivitas"
                    />
                </p>
            </div>

            {/* Filter Bar */}
            <FilterBar
                title="Filter Log Aktivitas"
                onSubmit={handleSearch}
                onReset={handleReset}
                activeCount={activeFilterCount}
            >
                <FilterSearchField
                    label="Cari Deskripsi"
                    id="filter-keyword"
                    value={keyword}
                    onChange={setKeyword}
                    placeholder="Cari deskripsi aktivitas..."
                />

                <FilterField label="Pengguna" htmlFor="filter-user">
                    <FilterSelect
                        id="filter-user"
                        value={userId}
                        onChange={(e) => setUserId(e.target.value)}
                    >
                        <option value="">Semua Pengguna</option>
                        {safeUsers.map((u) => (
                            <option key={u.id} value={u.id}>
                                {u.name}
                            </option>
                        ))}
                    </FilterSelect>
                </FilterField>

                <FilterField label="Aksi" htmlFor="filter-action">
                    <FilterSelect
                        id="filter-action"
                        value={action}
                        onChange={(e) => setAction(e.target.value)}
                    >
                        <option value="">Semua Aksi</option>
                        {safeActions.map((a) => (
                            <option key={a} value={a}>
                                {a}
                            </option>
                        ))}
                    </FilterSelect>
                </FilterField>

                <FilterDateRange
                    label="Rentang Tanggal"
                    fromValue={dateFrom}
                    toValue={dateTo}
                    onFromChange={setDateFrom}
                    onToChange={setDateTo}
                    fromId="filter-date-from"
                    toId="filter-date-to"
                />
            </FilterBar>

            {/* Log Table */}
            <div className="rounded-xl border border-[#D9E0E8] bg-white shadow-2xs">
                <TableSummary
                    from={logs.from}
                    to={logs.to}
                    total={logs.total}
                    itemLabel="log aktivitas"
                    hint="Klik baris untuk melihat detail"
                />

                {logs.data.length === 0 ? (
                    <div className="p-12 text-center text-[#526174]">
                        <ShieldCheck className="mx-auto mb-3 h-12 w-12 text-gray-300" />
                        <h3 className="text-sm font-semibold text-[#172B4D]">
                            Belum ada log aktivitas
                        </h3>
                        <p className="mx-auto mt-1 max-w-sm text-xs">
                            Tidak ditemukan log aktivitas dengan parameter
                            filter yang Anda pilih.
                        </p>
                        {hasActiveFilters && (
                            <button
                                type="button"
                                onClick={handleReset}
                                className="mt-4 inline-flex items-center gap-1.5 rounded-lg bg-[#E8F1FC] px-4 py-2 text-xs font-semibold text-[#174A8B] transition-colors hover:bg-[#174A8B] hover:text-white"
                            >
                                <RotateCcw className="h-3.5 w-3.5" />
                                <span>Reset Semua Filter</span>
                            </button>
                        )}
                    </div>
                ) : (
                    <div className="overflow-hidden overflow-x-auto rounded-b-xl lg:overflow-visible">
                        <table className="w-full text-left text-xs sm:text-sm">
                            <thead className="sticky top-0 z-10 border-b border-[#D9E0E8] bg-[#F4F6F9] text-[11px] font-semibold tracking-wider text-[#526174] uppercase shadow-[inset_0_-1px_0_#D9E0E8]">
                                <tr>
                                    <th className="px-4 py-3">Waktu</th>
                                    <th className="px-4 py-3">Pelaku</th>
                                    <th className="px-4 py-3">Aksi</th>
                                    <th className="px-4 py-3">Objek</th>
                                    <th className="px-4 py-3">Ringkasan</th>
                                    <th className="w-10 px-4 py-3">
                                        <span className="sr-only">Detail</span>
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#D9E0E8]/70">
                                {logs.data.map((log) => {
                                    const isExpanded = expandedId === log.id;
                                    const changes = getFieldChanges(
                                        log.old_values,
                                        log.new_values,
                                    );
                                    const summary =
                                        log.description?.trim() ||
                                        summarizeChanges(changes);
                                    const isSummaryTruncated =
                                        summary.length > 70;
                                    const subject = getShortSubjectType(
                                        log.subject_type,
                                    );

                                    return (
                                        <Fragment key={log.id}>
                                            <tr
                                                onClick={() =>
                                                    toggleRow(log.id)
                                                }
                                                onKeyDown={(e) =>
                                                    handleRowKeyDown(e, log.id)
                                                }
                                                tabIndex={0}
                                                aria-expanded={isExpanded}
                                                aria-controls={`log-detail-${log.id}`}
                                                className={`cursor-pointer transition-colors focus-visible:bg-[#EEF4FB] focus-visible:outline-none ${
                                                    isExpanded
                                                        ? 'bg-[#F4F8FD]'
                                                        : 'hover:bg-slate-50'
                                                }`}
                                            >
                                                <td className="px-4 py-3 font-mono text-[11px] whitespace-nowrap text-[#526174]">
                                                    {formatShortDateTime(
                                                        log.created_at,
                                                    )}
                                                </td>
                                                <td className="px-4 py-3 whitespace-nowrap">
                                                    <div className="flex items-center gap-2">
                                                        <User className="h-3 w-3 text-[#526174]" />
                                                        <span className="font-medium text-[#172B4D]">
                                                            {log.user?.name ||
                                                                'Sistem'}
                                                        </span>
                                                    </div>
                                                </td>
                                                <td className="px-4 py-3 whitespace-nowrap">
                                                    <span
                                                        className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[10px] font-semibold ${getActionColor(log.action)}`}
                                                    >
                                                        {labelize(log.action)}
                                                    </span>
                                                </td>
                                                <td className="px-4 py-3 text-[11px] whitespace-nowrap text-[#526174]">
                                                    {subject}
                                                    {log.subject_id
                                                        ? ` #${log.subject_id}`
                                                        : ''}
                                                </td>
                                                <td className="max-w-[22rem] px-4 py-3 text-[#172B4D]">
                                                    <span className="flex items-center gap-1">
                                                        <span className="truncate">
                                                            {summary}
                                                        </span>
                                                        {isSummaryTruncated && (
                                                            <span
                                                                onClick={(e) =>
                                                                    e.stopPropagation()
                                                                }
                                                                onKeyDown={(
                                                                    e,
                                                                ) =>
                                                                    e.stopPropagation()
                                                                }
                                                                className="shrink-0"
                                                            >
                                                                <InfoTooltip
                                                                    content={
                                                                        log.description ||
                                                                        summary
                                                                    }
                                                                    ariaLabel={`Ringkasan lengkap log #${log.id}`}
                                                                />
                                                            </span>
                                                        )}
                                                    </span>
                                                </td>
                                                <td className="px-4 py-3 text-right">
                                                    <ChevronDown
                                                        aria-hidden
                                                        className={`ml-auto h-4 w-4 text-[#526174] transition-transform duration-200 ${
                                                            isExpanded
                                                                ? 'rotate-180'
                                                                : ''
                                                        }`}
                                                    />
                                                </td>
                                            </tr>

                                            {isExpanded && (
                                                <tr
                                                    id={`log-detail-${log.id}`}
                                                    className="bg-[#F7F9FC]"
                                                >
                                                    <td
                                                        colSpan={6}
                                                        className="px-4 py-4"
                                                    >
                                                        <div className="grid gap-5 border-l-2 border-[#174A8B]/30 pl-4 lg:grid-cols-3">
                                                            <div className="space-y-4 lg:col-span-2">
                                                                <div>
                                                                    <p className="text-[10px] font-semibold tracking-wide text-[#526174] uppercase">
                                                                        Deskripsi
                                                                    </p>
                                                                    <p className="mt-1 text-xs leading-relaxed text-[#172B4D]">
                                                                        {log.description ||
                                                                            '-'}
                                                                    </p>
                                                                </div>

                                                                <div>
                                                                    <p className="text-[10px] font-semibold tracking-wide text-[#526174] uppercase">
                                                                        Perubahan
                                                                        Nilai
                                                                    </p>
                                                                    {changes.length >
                                                                    0 ? (
                                                                        <ul className="mt-2 space-y-1.5">
                                                                            {changes.map(
                                                                                (
                                                                                    change,
                                                                                ) => (
                                                                                    <li
                                                                                        key={
                                                                                            change.key
                                                                                        }
                                                                                        className="flex flex-wrap items-center gap-1.5 text-[11px]"
                                                                                    >
                                                                                        <span className="min-w-32 font-semibold text-[#172B4D]">
                                                                                            {
                                                                                                change.label
                                                                                            }
                                                                                        </span>
                                                                                        <span className="rounded bg-[#FDECEA] px-2 py-0.5 font-mono break-all text-[#B42318]">
                                                                                            {
                                                                                                change.oldValue
                                                                                            }
                                                                                        </span>
                                                                                        <ArrowRight
                                                                                            aria-hidden
                                                                                            className="h-3 w-3 shrink-0 text-[#526174]"
                                                                                        />
                                                                                        <span className="rounded bg-[#E4F4EE] px-2 py-0.5 font-mono break-all text-[#176B50]">
                                                                                            {
                                                                                                change.newValue
                                                                                            }
                                                                                        </span>
                                                                                    </li>
                                                                                ),
                                                                            )}
                                                                        </ul>
                                                                    ) : (
                                                                        <p className="mt-1 text-xs text-[#526174]">
                                                                            Tidak
                                                                            ada
                                                                            perubahan
                                                                            nilai
                                                                            yang
                                                                            tercatat.
                                                                        </p>
                                                                    )}
                                                                </div>
                                                            </div>

                                                            <dl className="space-y-3 text-[11px]">
                                                                <div>
                                                                    <dt className="flex items-center gap-1 text-[10px] font-semibold tracking-wide text-[#526174] uppercase">
                                                                        <Clock className="h-3 w-3" />
                                                                        Waktu
                                                                    </dt>
                                                                    <dd className="mt-0.5 text-[#172B4D]">
                                                                        {formatFullDateTime(
                                                                            log.created_at,
                                                                        )}
                                                                    </dd>
                                                                </div>
                                                                <div>
                                                                    <dt className="text-[10px] font-semibold tracking-wide text-[#526174] uppercase">
                                                                        Alamat
                                                                        IP
                                                                    </dt>
                                                                    <dd className="mt-0.5 font-mono text-[#172B4D]">
                                                                        {log.ip_address ||
                                                                            '-'}
                                                                    </dd>
                                                                </div>
                                                                <div>
                                                                    <dt className="text-[10px] font-semibold tracking-wide text-[#526174] uppercase">
                                                                        Perangkat
                                                                    </dt>
                                                                    <dd className="mt-0.5 break-all text-[#172B4D]">
                                                                        {log.user_agent ||
                                                                            '-'}
                                                                    </dd>
                                                                </div>
                                                                <div>
                                                                    <dt className="text-[10px] font-semibold tracking-wide text-[#526174] uppercase">
                                                                        Subjek
                                                                    </dt>
                                                                    <dd className="mt-0.5 text-[#172B4D]">
                                                                        {
                                                                            subject
                                                                        }
                                                                        {log.subject_id
                                                                            ? ` #${log.subject_id}`
                                                                            : ''}
                                                                    </dd>
                                                                </div>
                                                            </dl>
                                                        </div>
                                                    </td>
                                                </tr>
                                            )}
                                        </Fragment>
                                    );
                                })}
                            </tbody>
                        </table>
                    </div>
                )}

                {/* Pagination */}
                <TablePagination
                    links={logs.links}
                    ariaLabel="Navigasi halaman log aktivitas"
                />
            </div>
        </AdminLayout>
    );
}
