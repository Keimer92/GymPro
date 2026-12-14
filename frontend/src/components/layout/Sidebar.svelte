<script lang="ts">
    import {
        LayoutDashboard,
        Users,
        CreditCard,
        CalendarCheck,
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

    // El sidebar vive comprimido (solo iconos). El menú de configuración se
    // abre como panel lateral a su derecha, sin expandir la navegación.
    let settingsMenuOpen = $state(false);
    let settingsBtnEl = $state<HTMLButtonElement>();
    let menuPos = $state<{ top: number; left: number } | null>(null);

    function updateMenuPos() {
        if (!settingsBtnEl) return;
        const r = settingsBtnEl.getBoundingClientRect();
        menuPos = { top: r.top, left: r.right + 8 };
    }

    function toggleSettingsMenu() {
        settingsMenuOpen = !settingsMenuOpen;
        if (settingsMenuOpen) updateMenuPos();
    }

    // Mantiene el panel pegado al botón si la ventana cambia de tamaño o la
    // navegación hace scroll.
    $effect(() => {
        if (!settingsMenuOpen) return;
        const handler = () => updateMenuPos();
        window.addEventListener('scroll', handler, true);
        window.addEventListener('resize', handler);
        return () => {
            window.removeEventListener('scroll', handler, true);
            window.removeEventListener('resize', handler);
        };
    });

    function cycleTheme() {
        const next = app.theme === 'system' ? 'light' : app.theme === 'light' ? 'dark' : 'system';
        app.setTheme(next);
    }
</script>

<svelte:window
    onkeydown={(e) => {
        if (e.key === 'Escape') settingsMenuOpen = false;
    }}
/>

<aside
    class="app-sidebar relative h-full flex flex-col glossy-sidebar z-30 print:hidden"
    style="width: 100%"
>
    <div
        class="flex items-center justify-center shrink-0 border-b border-slate-200 dark:border-slate-700 h-16"
    >
        <img src="/app-icon.png" alt="GymPro" class="h-9 w-9 shrink-0 object-contain" />
    </div>

    <nav
        id="primary-navigation"
        class="flex flex-col flex-grow overflow-y-auto px-3 mt-4 space-y-0.5 pb-6 custom-scrollbar"
    >
        <SidebarItem to="/" label="Resumen" shortcut="F1" collapsed={true}>
            {#snippet icon()}
                <LayoutDashboard size={20} />
            {/snippet}
        </SidebarItem>

        <div class="my-2 border-t border-slate-800/50"></div>

        <SidebarItem to="/members" label="Clientes" shortcut="F2" collapsed={true}>
            {#snippet icon()}
                <Users size={20} />
            {/snippet}
        </SidebarItem>
        <SidebarItem to="/payments" label="Pagos" shortcut="F3" collapsed={true}>
            {#snippet icon()}
                <CreditCard size={20} />
            {/snippet}
        </SidebarItem>
        <SidebarItem to="/attendance" label="Asistencia" shortcut="F4" collapsed={true}>
            {#snippet icon()}
                <CalendarCheck size={20} />
            {/snippet}
        </SidebarItem>
        <SidebarItem to="/reports" label="Reportes" shortcut="F5" collapsed={true}>
            {#snippet icon()}
                <BarChart3 size={20} />
            {/snippet}
        </SidebarItem>

        <div class="my-2 border-t border-slate-800/50"></div>

        <SidebarItem to="/sales" label="Punto de Venta" shortcut="F6" collapsed={true}>
            {#snippet icon()}
                <ShoppingCart size={20} />
            {/snippet}
        </SidebarItem>
        <SidebarItem to="/inventory" label="Inventario" shortcut="F7" collapsed={true}>
            {#snippet icon()}
                <Package size={20} />
            {/snippet}
        </SidebarItem>
        <SidebarItem to="/sales-reports" label="Reporte de ventas" shortcut="F8" collapsed={true}>
            {#snippet icon()}
                <Receipt size={20} />
            {/snippet}
        </SidebarItem>

        {#if isAdmin}
            <button
                type="button"
                bind:this={settingsBtnEl}
                onclick={toggleSettingsMenu}
                class="sidebar-item group relative flex items-center justify-center w-full min-h-9 rounded-lg px-3 py-2 transition-colors duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 {isSettingsRoute
                    ? 'sidebar-item-active'
                    : 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/70 dark:hover:bg-slate-700/70 hover:text-slate-900 dark:hover:text-slate-100'}"
                aria-label="Abrir menú de configuración"
                aria-haspopup="menu"
                aria-expanded={settingsMenuOpen}
                title="Configuración"
            >
                <span class="sidebar-item-icon mx-auto shrink-0">
                    <Settings size={20} />
                </span>
            </button>
        {/if}
    </nav>

    <!-- Theme selector -->
    <div class="px-3 pb-3 mt-auto">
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
    </div>
</aside>

{#if settingsMenuOpen && isAdmin}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="fixed inset-0 z-40" onclick={() => (settingsMenuOpen = false)}></div>
    <div
        role="menu"
        aria-label="Opciones de configuración"
        style="position: fixed; top: {menuPos?.top ?? 0}px; left: {menuPos?.left ?? 0}px;"
        class="z-50 w-60 rounded-xl border border-slate-200 bg-white p-2 shadow-2xl dark:border-slate-700 dark:bg-slate-800"
    >
        <div
            class="px-2 pb-1.5 pt-1 text-[10px] font-semibold uppercase tracking-wider text-slate-500"
        >Configuración</div>
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="space-y-0.5" onclick={() => (settingsMenuOpen = false)}>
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
        </div>
    </div>
{/if}
