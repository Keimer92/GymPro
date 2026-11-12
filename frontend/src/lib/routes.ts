import type { Component } from 'svelte';
import DashboardPage from '../pages/DashboardPage.svelte';
import MembersPage from '../pages/MembersPage.svelte';
import PaymentsPage from '../pages/PaymentsPage.svelte';
import AttendancePage from '../pages/AttendancePage.svelte';
import ReportsPage from '../pages/ReportsPage.svelte';
import SalesPage from '../pages/SalesPage.svelte';
import InventoryPage from '../pages/InventoryPage.svelte';
import SalesReportsPage from '../pages/SalesReportsPage.svelte';
import AdminPage from '../pages/AdminPage.svelte';
import SettingsPage from '../pages/SettingsPage.svelte';

/** Tabla de rutas del layout (espejo de los <Route> hijos de MainLayout en React). */
export const appRoutes: Record<string, Component> = {
    '/': DashboardPage,
    '/members': MembersPage,
    '/payments': PaymentsPage,
    '/attendance': AttendancePage,
    '/reports': ReportsPage,
    '/sales': SalesPage,
    '/inventory': InventoryPage,
    '/sales-reports': SalesReportsPage,
    '/admin': AdminPage,
    '/settings': SettingsPage,
};

/** `/admin` es la única ruta con guard de rol (AdminRoute en App.tsx). */
export const adminRoutePaths = new Set(['/admin']);

/**
 * Rutas con componente propio en el Router, fuera del shell. El shell lee la
 * ubicación global, así que debe ignorarlas: si las tratara como desconocidas
 * redirigiría a '/' en plena transición y armaría un bucle de navegación.
 */
export const shellOutsidePaths = new Set(['/activation', '/login']);

/** Ruta desconocida → null, y el shell redirige a '/' (Navigate to="/" replace). */
export function resolveRoute(location: string): string | null {
    const path = location.split('?')[0];
    return Object.hasOwn(appRoutes, path) ? path : null;
}

/**
 * Exactitud de NavLink/useLocation de React: '/' solo activa en '/' y `/sales`
 * no debe activar con `/sales-reports`.
 */
export function isActivePath(current: string, path: string): boolean {
    if (path === '/') return current === '/';
    return (
        current === path ||
        current.startsWith(path + '/') ||
        current.startsWith(path + '?') ||
        current.startsWith(path + '#')
    );
}
