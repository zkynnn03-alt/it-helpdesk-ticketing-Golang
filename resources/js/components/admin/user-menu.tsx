import { router } from '@inertiajs/react';
import { ChevronsUpDown, LogOut, User as UserIcon } from 'lucide-react';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

type Props = {
    user?: {
        name?: string;
        email?: string;
        roles?: string[];
    } | null;
};

export function UserMenu({ user }: Props) {
    const handleLogout = () => {
        router.post('/go-logout');
    };

    const roles = Array.isArray(user?.roles) ? user.roles : [];
    const initial = user?.name ? user.name.charAt(0).toUpperCase() : '';

    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <button
                    type="button"
                    className="flex items-center gap-1 rounded-lg p-1 transition-colors hover:bg-[#E8F1FC] focus-visible:ring-2 focus-visible:ring-[#174A8B]/40 focus-visible:outline-none"
                    aria-label="Menu akun"
                >
                    <span
                        aria-hidden
                        className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[#E8F1FC] text-xs font-bold text-[#174A8B]"
                    >
                        {initial || <UserIcon className="size-4" />}
                    </span>
                    <ChevronsUpDown className="hidden size-3.5 text-[#526174] sm:block" />
                </button>
            </DropdownMenuTrigger>

            <DropdownMenuContent align="end" className="w-64 p-0">
                <DropdownMenuLabel className="border-b border-[#D9E0E8] px-3 py-3">
                    <div className="flex min-w-0 items-center gap-2.5">
                        <span
                            aria-hidden
                            className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[#E8F1FC] text-sm font-bold text-[#174A8B]"
                        >
                            {initial || <UserIcon className="size-4" />}
                        </span>
                        <div className="min-w-0">
                            <p className="truncate text-xs font-bold text-[#172B4D]">
                                {user?.name || 'Pengguna'}
                            </p>
                            <p className="truncate text-[11px] text-[#526174]">
                                {user?.email || '-'}
                            </p>
                            {roles.length > 0 && (
                                <div className="mt-1 flex flex-wrap gap-1">
                                    {roles.map((role) => (
                                        <span
                                            key={role}
                                            className="rounded bg-[#E8F1FC] px-1.5 py-0.5 text-[10px] font-semibold text-[#174A8B]"
                                        >
                                            {role}
                                        </span>
                                    ))}
                                </div>
                            )}
                        </div>
                    </div>
                </DropdownMenuLabel>

                <div className="p-1">
                    <DropdownMenuItem
                        onSelect={handleLogout}
                        className="cursor-pointer rounded-lg px-3 py-2.5 text-sm font-semibold text-[#526174] focus:bg-red-50 focus:text-[#B42318]"
                    >
                        <LogOut className="size-4" />
                        Keluar
                    </DropdownMenuItem>
                </div>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
