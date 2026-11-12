<script lang="ts">
    import type { Snippet } from 'svelte';
    import { Shield, Users, Database, FileText, Lock, Activity, Server, AlertTriangle, ArrowLeft } from 'lucide-svelte';
    import UserManagement from '../components/admin/UserManagement.svelte';
    import BackupManagement from '../components/admin/BackupManagement.svelte';
    import AuditLogViewer from '../components/admin/AuditLogViewer.svelte';
    import RoleManagement from '../components/admin/RoleManagement.svelte';
    import { UserService } from '../../bindings/gympro';
    import { app } from '../lib/app-store.svelte';

    type Section = 'overview' | 'users' | 'backups' | 'logs' | 'roles';

    let activeSection = $state<Section>('overview');
    let userCount = $state<number>(0);

    $effect(() => {
        const section = activeSection;
        void section;
        const trigger = app.refreshTrigger;
        void trigger;
        fetchStats();
    });

    async function fetchStats() {
        try {
            const users = (await UserService.GetUsers()) ?? [];
            userCount = users.length;
        } catch (error) {
            console.error("Failed to fetch admin stats", error);
        }
    }

    interface AdminCardProps {
        title: string;
        description: string;
        icon: Snippet;
        actionLabel: string;
        onClick: () => void;
        danger?: boolean;
    }

</script>

{#snippet adminCard(props: AdminCardProps)}
    <div
        role="button"
        tabindex={0}
        onclick={props.onClick}
        onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); props.onClick(); } }}
        class={`p-6 rounded-2xl border transition-all duration-200 hover:shadow-lg group cursor-pointer ${
            props.danger
                ? 'bg-rose-50 dark:bg-rose-900/10 border-rose-200 dark:border-rose-900 hover:border-rose-300 dark:hover:border-rose-800'
                : 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 hover:border-indigo-300 dark:hover:border-indigo-700'
        }`}
    >
        <div class="flex items-start justify-between mb-4">
            <div class={`p-3 rounded-xl ${
                props.danger
                    ? 'bg-rose-100 dark:bg-rose-900/30 text-rose-600 dark:text-rose-400'
                    : 'bg-indigo-50 dark:bg-indigo-900/20 text-indigo-600 dark:text-indigo-400 group-hover:bg-indigo-100 dark:group-hover:bg-indigo-900/40'
            }`}>
                {@render props.icon()}
            </div>
            {#if props.danger}
                <AlertTriangle size={18} class="text-rose-500" />
            {/if}
        </div>
        <h3 class="text-lg font-bold text-slate-900 dark:text-slate-100 mb-2">{props.title}</h3>
        <p class="text-slate-500 dark:text-slate-400 text-sm mb-6 leading-relaxed">
            {props.description}
        </p>
        <span class={`text-sm font-semibold flex items-center gap-2 ${
            props.danger ? 'text-rose-600 dark:text-rose-400' : 'text-indigo-600 dark:text-indigo-400'
        }`}>
            {props.actionLabel}
            <span class="transition-transform group-hover:translate-x-1">→</span>
        </span>
    </div>
{/snippet}

{#if activeSection === 'roles'}
    <div class="space-y-6 animate-in fade-in duration-300">
        <button
            onclick={() => (activeSection = 'overview')}
            class="flex items-center gap-2 text-slate-500 hover:text-indigo-600 transition-colors font-medium"
        >
            <ArrowLeft size={20} />
            <span>Volver al Panel Principal</span>
        </button>
        <RoleManagement />
    </div>
{:else if activeSection === 'users'}
    <div class="space-y-6 animate-in fade-in duration-300">
        <button
            onclick={() => (activeSection = 'overview')}
            class="flex items-center gap-2 text-slate-500 hover:text-indigo-600 transition-colors font-medium"
        >
            <ArrowLeft size={20} />
            <span>Volver al Panel Principal</span>
        </button>
        <UserManagement />
    </div>
{:else if activeSection === 'backups'}
    <div class="space-y-6 animate-in fade-in duration-300">
        <button
            onclick={() => (activeSection = 'overview')}
            class="flex items-center gap-2 text-slate-500 hover:text-indigo-600 transition-colors font-medium"
        >
            <ArrowLeft size={20} />
            <span>Volver al Panel Principal</span>
        </button>
        <BackupManagement />
    </div>
{:else if activeSection === 'logs'}
    <div class="space-y-6 animate-in fade-in duration-300">
        <button
            onclick={() => (activeSection = 'overview')}
            class="flex items-center gap-2 text-slate-500 hover:text-indigo-600 transition-colors font-medium"
        >
            <ArrowLeft size={20} />
            <span>Volver al Panel Principal</span>
        </button>
        <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 p-6">
            <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100 mb-6 flex items-center gap-2">
                <FileText class="text-indigo-500" />
                Registros de Auditoría
            </h2>
            <AuditLogViewer />
        </div>
    </div>
{:else}
    <div class="space-y-8 animate-in fade-in duration-500">
        <header class="flex flex-col md:flex-row md:items-center justify-between gap-4">
            <div>
                <h1 class="text-3xl font-bold text-slate-900 dark:text-slate-100 flex items-center gap-3">
                    <Shield class="text-indigo-600 dark:text-indigo-400" size={32} />
                    Panel de Administración
                </h1>
                <p class="text-slate-500 dark:text-slate-400 mt-2">
                    Centro de control avanzado para la gestión del sistema y seguridad.
                </p>
            </div>
            <div class="flex items-center gap-2 px-4 py-2 bg-emerald-100 dark:bg-emerald-900/20 text-emerald-700 dark:text-emerald-400 rounded-lg text-sm font-medium border border-emerald-200 dark:border-emerald-800">
                <Activity size={16} />
                <span>Sistema Operativo: Normal</span>
            </div>
        </header>

        <!-- System Stats Row -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div class="bg-slate-900 text-white p-6 rounded-2xl relative overflow-hidden">
                <div class="absolute top-0 right-0 p-4 opacity-10">
                    <Server size={100} />
                </div>
                <p class="text-slate-400 text-sm font-medium mb-1">Versión del Sistema</p>
                <h2 class="text-3xl font-bold mb-4">v1.0.0 <span class="text-xs bg-indigo-500 px-2 py-0.5 rounded ml-2">BETA</span></h2>
                <div class="flex items-center gap-2 text-xs text-slate-400">
                    <div class="w-2 h-2 rounded-full bg-emerald-500"></div>
                    Última actualización: Hoy
                </div>
            </div>

            <div class="bg-white dark:bg-slate-900 p-6 rounded-2xl border border-slate-200 dark:border-slate-800">
                <p class="text-slate-500 dark:text-slate-400 text-sm font-medium mb-1">Usuarios del Sistema</p>
                <h2 class="text-3xl font-bold text-slate-900 dark:text-slate-100 mb-4">{userCount}</h2>
                <p class="text-xs text-slate-500">Usuarios registrados</p>
            </div>
        </div>

        <div class="border-t border-slate-200 dark:border-slate-800 my-8"></div>

        <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100 mb-6">Módulos de Gestión</h2>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
            {#snippet usersIcon()}
                <Users size={24} />
            {/snippet}
            {#snippet dbIcon()}
                <Database size={24} />
            {/snippet}
            {#snippet fileIcon()}
                <FileText size={24} />
            {/snippet}
            {#snippet lockIcon()}
                <Lock size={24} />
            {/snippet}

            {@render adminCard({
                title: "Gestión de Personal",
                description: "Administra cuentas de acceso para recepcionistas, entrenadores y administradores. Asigna roles y permisos específicos.",
                icon: usersIcon,
                actionLabel: "Gestionar Usuarios",
                onClick: () => (activeSection = 'users'),
            })}

            {@render adminCard({
                title: "Copias de Seguridad",
                description: "Crea respaldos manuales de la base de datos o configura copias automáticas para prevenir pérdida de información.",
                icon: dbIcon,
                actionLabel: "Configurar Backups",
                onClick: () => (activeSection = 'backups'),
            })}

            {@render adminCard({
                title: "Logs de Auditoría",
                description: "Rastrea todas las acciones sensibles realizadas en el sistema (eliminaciones, ediciones de pagos) por seguridad.",
                icon: fileIcon,
                actionLabel: "Ver Registros",
                onClick: () => (activeSection = 'logs'),
            })}

            {@render adminCard({
                title: "Permisos y Roles",
                description: "Define qué acciones puede realizar cada nivel de usuario dentro del sistema GymPro.",
                icon: lockIcon,
                actionLabel: "Configurar Roles",
                onClick: () => (activeSection = 'roles'),
            })}
        </div>

        <div class="mt-8 p-4 bg-indigo-50 dark:bg-indigo-900/10 border border-indigo-100 dark:border-indigo-900/30 rounded-xl flex items-start gap-4">
            <div class="p-2 bg-indigo-100 dark:bg-indigo-900/30 rounded-lg text-indigo-600 dark:text-indigo-400 shrink-0">
                <Shield size={20} />
            </div>
            <div>
                <h4 class="font-bold text-indigo-900 dark:text-indigo-100 text-sm">Modo Super-Admin Activo</h4>
                <p class="text-indigo-700 dark:text-indigo-300 text-sm mt-1">
                    Tienes acceso total a todas las configuraciones. Ten cuidado al realizar cambios en la base de datos o eliminar usuarios.
                </p>
            </div>
        </div>
    </div>
{/if}
