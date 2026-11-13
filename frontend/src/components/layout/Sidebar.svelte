<script lang="ts">
    import {
        LayoutDashboard,
        Users,
        CreditCard,
        CalendarCheck,
        ChevronLeft,
        ChevronRight,
        BicepsFlexed,
        Package,
        ShoppingCart,
        BarChart3,
        Receipt,
    } from 'lucide-svelte';
    import { app } from '../../lib/app-store.svelte';
    import SidebarItem from './SidebarItem.svelte';
</script>

<aside
    class="app-sidebar relative h-full flex flex-col glossy-sidebar z-30 print:hidden transition-all duration-200"
    style="width: 100%"
>
    <div class="flex items-center shrink-0 border-b border-slate-200 dark:border-slate-700 {app.isSidebarOpen ? 'justify-between px-4 h-14' : 'justify-center px-0 h-14'}">
        {#if app.isSidebarOpen}
            <div class="flex items-center gap-3 min-w-0">
                <div
                    class="flex-shrink-0 w-8 h-8 bg-indigo-600 rounded-lg flex items-center justify-center"
                >
                    <BicepsFlexed class="w-4 h-4 text-white" />
                </div>
                <span class="sidebar-wordmark text-sm font-semibold tracking-tight text-slate-900 dark:text-slate-100">GymPro</span>
            </div>
        {/if}
        <button
            type="button"
            onclick={() => app.toggleSidebar()}
            class="sidebar-toggle flex h-10 w-10 items-center justify-center rounded-lg text-slate-500 hover:text-slate-900 hover:bg-slate-200 dark:text-slate-400 dark:hover:text-slate-100 dark:hover:bg-slate-700 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 shrink-0"
            aria-label={app.isSidebarOpen ? 'Contraer navegación' : 'Expandir navegación'}
            aria-expanded={app.isSidebarOpen}
            aria-controls="primary-navigation"
            title={app.isSidebarOpen ? 'Contraer navegación' : 'Expandir navegación'}
        >
            {#if app.isSidebarOpen}
                <ChevronLeft size={18} />
            {:else}
                <ChevronRight size={18} />
            {/if}
        </button>
    </div>

    <nav id="primary-navigation" class="flex flex-col flex-grow overflow-y-auto px-3 mt-4 space-y-0.5 pb-6 custom-scrollbar">
        <SidebarItem to="/" label="Resumen" shortcut="F1" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <LayoutDashboard size={20} />
            {/snippet}
        </SidebarItem>

        <!-- Gimnasio Section -->
        {#if app.isSidebarOpen}
            <div class="sidebar-section-title text-[10px] font-semibold text-slate-500 uppercase tracking-wider mt-5 mb-1 px-2 whitespace-nowrap">Gimnasio</div>
        {:else}
            <div class="my-2 border-t border-slate-800/50"></div>
        {/if}

        <SidebarItem to="/members" label="Clientes" shortcut="F2" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <Users size={20} />
            {/snippet}
        </SidebarItem>
        <SidebarItem to="/payments" label="Pagos" shortcut="F3" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <CreditCard size={20} />
            {/snippet}
        </SidebarItem>
        <SidebarItem to="/attendance" label="Asistencia" shortcut="F4" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <CalendarCheck size={20} />
            {/snippet}
        </SidebarItem>
        <SidebarItem to="/reports" label="Reportes" shortcut="F5" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <BarChart3 size={20} />
            {/snippet}
        </SidebarItem>

        <!-- Ventas Section -->
        {#if app.isSidebarOpen}
            <div class="sidebar-section-title text-[10px] font-semibold text-slate-500 uppercase tracking-wider mt-5 mb-1 px-2 whitespace-nowrap">Ventas</div>
        {:else}
            <div class="my-2 border-t border-slate-800/50"></div>
        {/if}

        <SidebarItem to="/sales" label="Punto de Venta" shortcut="F6" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <ShoppingCart size={20} />
            {/snippet}
        </SidebarItem>
        <SidebarItem to="/inventory" label="Inventario" shortcut="F7" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <Package size={20} />
            {/snippet}
        </SidebarItem>
        <SidebarItem to="/sales-reports" label="Reporte de ventas" shortcut="F8" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <Receipt size={20} />
            {/snippet}
        </SidebarItem>
    </nav>
</aside>
