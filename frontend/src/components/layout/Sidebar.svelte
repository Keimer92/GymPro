<script lang="ts">
    import {
        LayoutDashboard,
        Users,
        CreditCard,
        CalendarCheck,
        ChevronDown,
        ChevronLeft,
        ChevronRight,
        BicepsFlexed,
        Package,
        ShoppingCart,
        BarChart3,
        Receipt,
        Monitor,
        DollarSign,
        Palette,
        Printer,
        FingerprintPattern as Fingerprint,
        Database,
        Info,
        Settings,
        Sun,
        Moon,
    } from 'lucide-svelte';
    import { router } from 'svelte-spa-router';
    import { app } from '../../lib/app-store.svelte';
    import SidebarItem from './SidebarItem.svelte';

    const isAdmin = $derived((app.user?.role ?? '').toLowerCase() === 'admin');
    const isSettingsRoute = $derived(router.location.startsWith('/settings'));
    let settingsExpanded = $state(false);

    $effect(() => {
        if (isSettingsRoute) settingsExpanded = true;
    });

    // El sidebar se cierra solo 5 s después de que el usuario lo abre, en
    // cualquier pantalla y en cualquier vista, para que no se quede expandido
    // ocupando espacio. No aplica al arranque (en escritorio ya viene abierto).
    let closeTimer: ReturnType<typeof setTimeout> | null = null;
    let wasOpen = app.isSidebarOpen;
    $effect(() => {
        const open = app.isSidebarOpen;
        if (closeTimer) {
            clearTimeout(closeTimer);
            closeTimer = null;
        }
        if (open && !wasOpen) {
            closeTimer = setTimeout(() => {
                closeTimer = null;
                app.isSidebarOpen = false;
            }, 5000);
        }
        wasOpen = open;
        return () => {
            if (closeTimer) {
                clearTimeout(closeTimer);
                closeTimer = null;
            }
        };
    });

    function toggleSettingsMenu() {
        if (!app.isSidebarOpen) {
            app.toggleSidebar();
            settingsExpanded = true;
            return;
        }

        settingsExpanded = !settingsExpanded;
    }

    function cycleTheme() {
        const next = app.theme === 'system' ? 'light' : app.theme === 'light' ? 'dark' : 'system';
        app.setTheme(next);
    }
</script>

<aside
    class="app-sidebar relative h-full flex flex-col glossy-sidebar z-30 print:hidden transition-all duration-200"
    style="width: 100%"
>
    <div class="flex items-center shrink-0 border-b border-slate-200 dark:border-slate-700 {app.isSidebarOpen ? 'justify-between px-4 h-16' : 'justify-center px-0 h-16'}">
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

        {#if isAdmin}
        <button
            type="button"
            onclick={toggleSettingsMenu}
            class="sidebar-item group relative flex items-center w-full min-h-9 rounded-lg px-3 py-2 transition-colors duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 {isSettingsRoute
                ? 'sidebar-item-active'
                : 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/70 dark:hover:bg-slate-700/70 hover:text-slate-900 dark:hover:text-slate-100'}"
            aria-label={!app.isSidebarOpen
                ? 'Expandir navegación y configuración'
                : settingsExpanded
                  ? 'Ocultar opciones de configuración'
                  : 'Mostrar opciones de configuración'}
            aria-expanded={app.isSidebarOpen && settingsExpanded}
            title="Configuración"
        >
            <span class={`sidebar-item-icon ${app.isSidebarOpen ? 'mr-3' : 'mx-auto'} shrink-0`}>
                <Settings size={20} />
            </span>
            {#if app.isSidebarOpen}
                <span class="sidebar-item-label flex-1 text-left font-medium text-[13px]">Configuración</span>
                <ChevronDown size={16} class={`shrink-0 transition-transform duration-150 ${settingsExpanded ? 'rotate-180' : ''}`} />
            {/if}
        </button>

        {#if app.isSidebarOpen && settingsExpanded}
            <div class="ml-3 space-y-0.5 border-l border-slate-300 pl-2 dark:border-slate-700">
                {#if isAdmin}
                    <SidebarItem to="/settings?tab=memberships" label="Membresías">
                        {#snippet icon()}
                            <DollarSign size={16} />
                        {/snippet}
                    </SidebarItem>
                    <SidebarItem to="/settings?tab=branding" label="Personalización">
                        {#snippet icon()}
                            <Palette size={16} />
                        {/snippet}
                    </SidebarItem>
                    <SidebarItem to="/settings?tab=receipt" label="Recibos">
                        {#snippet icon()}
                            <Printer size={16} />
                        {/snippet}
                    </SidebarItem>
                    <SidebarItem to="/settings?tab=biometrics" label="Biometría">
                        {#snippet icon()}
                            <Fingerprint size={16} />
                        {/snippet}
                    </SidebarItem>
                    <SidebarItem to="/settings?tab=data" label="Datos">
                        {#snippet icon()}
                            <Database size={16} />
                        {/snippet}
                    </SidebarItem>
                    <SidebarItem to="/settings?tab=info" label="Info del Sistema">
                        {#snippet icon()}
                            <Info size={16} />
                        {/snippet}
                    </SidebarItem>
                {/if}
            </div>
        {/if}
        {/if}
    </nav>

    <!-- Theme selector -->
    <div class="px-3 pb-3 mt-auto">
        {#if app.isSidebarOpen}
            <div class="flex items-center rounded-xl bg-slate-100 dark:bg-slate-800 p-1 gap-1">
                <button
                    type="button"
                    onclick={() => app.setTheme('system')}
                    title="Tema del sistema"
                    aria-label="Tema del sistema"
                    class="flex-1 flex items-center justify-center gap-1.5 py-1.5 rounded-lg text-xs font-medium transition-colors {app.theme ===
                    'system'
                        ? 'bg-white dark:bg-slate-900 text-indigo-600 shadow-sm'
                        : 'text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'}"
                >
                    <Monitor size={14} /> Sistema
                </button>
                <button
                    type="button"
                    onclick={() => app.setTheme('light')}
                    title="Tema claro"
                    aria-label="Tema claro"
                    class="flex-1 flex items-center justify-center gap-1.5 py-1.5 rounded-lg text-xs font-medium transition-colors {app.theme ===
                    'light'
                        ? 'bg-white dark:bg-slate-900 text-amber-500 shadow-sm'
                        : 'text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'}"
                >
                    <Sun size={14} /> Claro
                </button>
                <button
                    type="button"
                    onclick={() => app.setTheme('dark')}
                    title="Tema oscuro"
                    aria-label="Tema oscuro"
                    class="flex-1 flex items-center justify-center gap-1.5 py-1.5 rounded-lg text-xs font-medium transition-colors {app.theme ===
                    'dark'
                        ? 'bg-white dark:bg-slate-900 text-indigo-600 shadow-sm'
                        : 'text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'}"
                >
                    <Moon size={14} /> Oscuro
                </button>
            </div>
        {:else}
            <button
                type="button"
                onclick={cycleTheme}
                title="Cambiar tema"
                aria-label="Cambiar tema"
                class="w-full flex items-center justify-center py-2 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100 transition-colors"
            >
                {#if app.theme === 'system'}
                    <Monitor size={18} />
                {:else if app.theme === 'light'}
                    <Sun size={18} />
                {:else}
                    <Moon size={18} />
                {/if}
            </button>
        {/if}
    </div>
</aside>
