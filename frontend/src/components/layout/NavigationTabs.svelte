<script lang="ts">
    import { push, router } from 'svelte-spa-router';
    import {
        LayoutDashboard,
        Users,
        CreditCard,
        CalendarCheck,
        Package,
        ShoppingCart,
        BarChart3,
        Receipt,
    } from 'lucide-svelte';
    import { app } from '../../lib/app-store.svelte';
    import { isActivePath } from '../../lib/routes';

    interface NavTab {
        path: string;
        label: string;
        icon: typeof LayoutDashboard;
        permission?: string;
        shortcut?: string;
    }

    interface NavGroup {
        label: string;
        tabs: NavTab[];
    }

    const navGroups: NavGroup[] = [
        {
            label: 'Gimnasio',
            tabs: [
                { path: '/', label: 'Dashboard', icon: LayoutDashboard, shortcut: 'F1' },
                { path: '/members', label: 'Clientes', icon: Users, permission: 'members:read', shortcut: 'F2' },
                { path: '/payments', label: 'Pagos', icon: CreditCard, permission: 'payments:read', shortcut: 'F3' },
                { path: '/attendance', label: 'Asistencia', icon: CalendarCheck, permission: 'attendance:read', shortcut: 'F4' },
                { path: '/reports', label: 'Reporte Gimnasio', icon: BarChart3, permission: 'reports:read', shortcut: 'F5' },
            ],
        },
        {
            label: 'Ventas',
            tabs: [
                { path: '/sales', label: 'Punto de Venta', icon: ShoppingCart, permission: 'sales:read', shortcut: 'F6' },
                { path: '/inventory', label: 'Inventario', icon: Package, permission: 'products:read', shortcut: 'F7' },
                { path: '/sales-reports', label: 'Reporte Ventas', icon: Receipt, permission: 'reports:read', shortcut: 'F8' },
            ],
        },
    ];
</script>

<div class="border-b border-slate-200 dark:border-slate-800 bg-white/80 dark:bg-slate-900/80 backdrop-blur-sm">
    <div class="px-4">
        <div class="flex items-stretch gap-4 overflow-x-auto custom-scrollbar py-2" role="tablist">
            {#each navGroups as group, groupIndex}
                {#if group.tabs.length === 0}
                    <!-- / -->
                {:else}
                    {#if groupIndex > 0}
                        <div class="w-px h-8 bg-slate-300 dark:bg-slate-700 self-center flex-shrink-0"></div>
                    {/if}
                    <div class="flex items-center gap-1">
                        <span class="text-[10px] font-semibold uppercase tracking-wider text-slate-400 dark:text-slate-500 px-2 flex-shrink-0 self-center">
                            {group.label}
                        </span>
                        {#each group.tabs as tab}
                            {@const active = isActivePath(router.location, tab.path)}
                            <button
                                onclick={() => push(tab.path)}
                                role="tab"
                                aria-selected={active}
                                class="group/tab relative flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium transition-all duration-200 whitespace-nowrap flex-shrink-0 {active
                                    ? 'text-white shadow-sm'
                                    : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 hover:scale-105 hover:bg-slate-100 dark:hover:bg-slate-800'}"
                                style={active ? `background-color: ${app.accentColor}` : ''}
                                title={tab.shortcut ? `${tab.label} (${tab.shortcut})` : tab.label}
                            >
                                <span
                                    class="absolute bottom-0 left-1/2 -translate-x-1/2 w-0 h-0.5 bg-current rounded-full transition-all duration-200 group-hover/tab:w-3/5 {active
                                        ? 'w-3/5'
                                        : ''}"
                                ></span>
                                <span class="flex-shrink-0 transition-transform duration-200 group-hover/tab:-translate-y-0.5">
                                    <!-- svelte-ignore svelte_component_deprecated -->
                                    <svelte:component this={tab.icon} size={16} />
                                </span>
                                <span class="hidden md:inline">{tab.label}</span>
                                {#if tab.shortcut}
                                    <span
                                        class="hidden md:inline text-[9px] font-black px-1.5 py-0.5 rounded border transition-opacity opacity-50 group-hover/tab:opacity-100 {active
                                            ? 'bg-white/20 text-white/80 border-white/30'
                                            : 'bg-slate-200/50 text-slate-500 dark:bg-slate-700/50 dark:text-slate-400 border-slate-300/30 dark:border-slate-600/30'}"
                                    >
                                        {tab.shortcut}
                                    </span>
                                {/if}
                            </button>
                        {/each}
                    </div>
                {/if}
            {/each}
        </div>
    </div>
</div>
