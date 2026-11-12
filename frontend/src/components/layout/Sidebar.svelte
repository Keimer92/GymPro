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
    import { logoEffectClass } from '../../lib/logoEffect';
    import SidebarItem from './SidebarItem.svelte';
</script>

<aside
    class="relative h-full flex flex-col glossy-sidebar z-30 print:hidden transition-all duration-300"
    style="width: {app.isSidebarOpen ? '260px' : '80px'}"
>
    <div class="flex items-center justify-between p-6 h-20 shrink-0 border-b border-white/5">
        <div class="flex items-center gap-3 group/logo">
            <div
                class="flex-shrink-0 w-11 h-11 bg-gradient-to-br from-indigo-500 to-purple-600 rounded-xl flex items-center justify-center shadow-lg shadow-indigo-500/30 group-hover/logo:scale-110 transition-all duration-300 {logoEffectClass(
                    app.logoEffect,
                )}"
            >
                <BicepsFlexed class="w-6 h-6 text-white" />
            </div>
            {#if app.isSidebarOpen}
                <span class="font-black text-xl tracking-tighter text-white uppercase">GymPro</span>
            {/if}
        </div>
        <button
            onclick={() => app.toggleSidebar()}
            class="p-1.5 rounded-lg bg-slate-900/50 border border-slate-800 text-slate-400 hover:text-white hover:bg-indigo-600 transition-all focus-visible:outline-none shrink-0"
        >
            {#if app.isSidebarOpen}
                <ChevronLeft size={18} />
            {:else}
                <ChevronRight size={18} />
            {/if}
        </button>
    </div>

    <nav class="flex flex-col flex-grow overflow-y-auto px-4 mt-6 space-y-1 pb-8 custom-scrollbar">
        <SidebarItem to="/" label="Dashboard" shortcut="F1" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <LayoutDashboard size={20} />
            {/snippet}
        </SidebarItem>

        <!-- Gimnasio Section -->
        {#if app.isSidebarOpen}
            <div class="text-xs font-semibold text-slate-400 uppercase tracking-wider mt-8 mb-2 px-2 whitespace-nowrap">Gimnasio</div>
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
        <SidebarItem to="/reports" label="Reporte Gimnasio" shortcut="F5" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <BarChart3 size={20} />
            {/snippet}
        </SidebarItem>

        <!-- Ventas Section -->
        {#if app.isSidebarOpen}
            <div class="text-xs font-semibold text-slate-400 uppercase tracking-wider mt-8 mb-2 px-2 whitespace-nowrap">Ventas</div>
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
        <SidebarItem to="/sales-reports" label="Reporte Ventas" shortcut="F8" collapsed={!app.isSidebarOpen}>
            {#snippet icon()}
                <Receipt size={20} />
            {/snippet}
        </SidebarItem>
    </nav>
</aside>
