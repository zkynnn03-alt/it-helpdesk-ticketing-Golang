import type { ReactNode } from 'react';
import type { BreadcrumbItem } from '@/types/navigation';

export type AppLayoutProps = {
    children: ReactNode;
    breadcrumbs?: BreadcrumbItem[];
};

export type AppVariant = 'header' | 'sidebar';

export type FlashToast = {
    type: 'success' | 'info' | 'warning' | 'error';
    message: string;
};

export type AppearanceColors = {
    status: Record<string, string>;
    priority: Record<string, string>;
    status_by_id: Record<string, string>;
    priority_by_id: Record<string, string>;
};

export type AuthLayoutProps = {
    children?: ReactNode;
    name?: string;
    title?: string;
    description?: string;
};

export type SharedProps = {
    auth: {
        user?: {
            id: number;
            name: string;
            email: string;
            permissions?: string[];
            roles?: string[];
        } | null;
    };
    appearance?: {
        colors?: AppearanceColors;
    };
};
