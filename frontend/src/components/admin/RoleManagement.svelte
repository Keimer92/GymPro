<script lang="ts">
    import { Shield, Plus, Edit2, Trash2, Check, X } from 'lucide-svelte';
    import { RoleService } from '../../../bindings/gympro';
    import type { CommandActor, CreateRoleDto, UpdateRoleDto } from '../../../bindings/gympro/internal/models/models.js';
    import { app } from '../../lib/app-store.svelte';
    import { usePermissions } from '../../lib/permissions';
    import type { Role } from '../../lib/types';

    const PERMISSION_GROUPS = [
        {
            name: 'Clientes',
            permissions: [
                { id: 'members:read', label: 'Ver listado de clientes' },
                { id: 'members:write', label: 'Registrar y editar clientes' },
                { id: 'members:delete', label: 'Eliminar clientes del sistema' },
            ]
        },
        {
            name: 'Control Biométrico',
            permissions: [
                { id: 'biometrics:enroll', label: 'Enrolar nuevas huellas' },
                { id: 'biometrics:verify', label: 'Verificar identidad por huella' },
            ]
        },
        {
            name: 'Pagos y Membresías',
            permissions: [
                { id: 'payments:read', label: 'Consultar historial de pagos' },
                { id: 'payments:write', label: 'Registrar nuevos pagos/renovaciones' },
                { id: 'payments:edit', label: 'Corregir o editar pagos realizados' },
                { id: 'payments:delete', label: 'Anular/Eliminar registros de pago' },
                { id: 'payments:print', label: 'Reimprimir recibos detallados' },
            ]
        },
        {
            name: 'Asistencias',
            permissions: [
                { id: 'attendance:read', label: 'Ver historial de asistencias' },
                { id: 'attendance:write', label: 'Registrar asistencias manualmente' },
            ]
        },
        {
            name: 'Ventas e Inventario',
            permissions: [
                { id: 'sales:read', label: 'Ver reportes de ventas de productos' },
                { id: 'sales:write', label: 'Realizar ventas en punto de venta' },
                { id: 'inventory:read', label: 'Consultar stock de productos' },
                { id: 'inventory:write', label: 'Gestionar productos e inventario' },
            ]
        },
        {
            name: 'Reportes y Estadísticas',
            permissions: [
                { id: 'reports:read', label: 'Ver reportes de ingresos y vencimientos' },
                { id: 'reports:export', label: 'Exportar reportes a PDF o Impresión' },
            ]
        },
        {
            name: 'Configuración del Gimnasio',
            permissions: [
                { id: 'settings:plans', label: 'Gestionar tipos de planes y precios' },
                { id: 'settings:branding', label: 'Personalizar identidad (Logo y Colores)' },
                { id: 'settings:receipt', label: 'Configurar formato y datos de recibos' },
                { id: 'settings:printers', label: 'Configurar impresoras predeterminadas' },
            ]
        },
        {
            name: 'Cuentas de Acceso',
            permissions: [
                { id: 'users:read', label: 'Ver lista de usuarios' },
                { id: 'users:write', label: 'Crear y editar usuarios' },
                { id: 'users:delete', label: 'Eliminar usuarios' },
            ]
        },
        {
            name: 'Seguridad y Sistema',
            permissions: [
                { id: 'roles:read', label: 'Ver niveles de acceso' },
                { id: 'roles:write', label: 'Crear y editar roles' },
                { id: 'roles:delete', label: 'Eliminar roles' },
                { id: 'backups:read', label: 'Listar copias de seguridad' },
                { id: 'backups:write', label: 'Crear nuevos respaldos' },
                { id: 'backups:restore', label: 'Restaurar el sistema' },
                { id: 'backups:delete', label: 'Borrar archivos de respaldo' },
                { id: 'audit:read', label: 'Consultar bitácora de auditoría' },
            ]
        }
    ];

    const allPermissionIds = PERMISSION_GROUPS.flatMap((g) => g.permissions.map((p) => p.id));

    let roles = $state<Role[]>([]);
    let loading = $state(true);
    const { can } = usePermissions();
    let isModalOpen = $state(false);
    let editingRole = $state<Role | null>(null);

    // Form state
    let formData = $state<{ name: string; description: string; permissions: string[] }>({
        name: '',
        description: '',
        permissions: []
    });

    async function loadRoles() {
        loading = true;
        try {
            const data = (await RoleService.GetRoles()) ?? [];
            roles = data;
        } catch (error) {
            console.error('Error loading roles:', error);
        } finally {
            loading = false;
        }
    }

    loadRoles();

    function handleOpenModal(role?: Role) {
        if (role) {
            editingRole = role;
            let parsedPerms: string[] = [];
            try {
                parsedPerms = JSON.parse(role.permissions);
            } catch (e) {
                console.error('Error parsing permissions:', e);
            }

            // Handle wildcard admin permission
            if (parsedPerms.includes('*')) {
                // Select all permissions
                parsedPerms = allPermissionIds;
            }

            formData = {
                name: role.name,
                description: role.description || '',
                permissions: parsedPerms
            };
        } else {
            editingRole = null;
            formData = {
                name: '',
                description: '',
                permissions: []
            };
        }
        isModalOpen = true;
    }

    function handleTogglePermission(permId: string) {
        formData = {
            ...formData,
            permissions: formData.permissions.includes(permId)
                ? formData.permissions.filter((p) => p !== permId)
                : [...formData.permissions, permId]
        };
    }

    async function handleSubmit(e: SubmitEvent) {
        e.preventDefault();

        try {
            const actor: CommandActor | null = app.user ? { id: app.user.id, username: app.user.username } : null;

            if (editingRole) {
                const payload: UpdateRoleDto = {
                    id: editingRole.id,
                    description: formData.description,
                    permissions: formData.permissions,
                    actor
                };
                await RoleService.UpdateRole(payload);
            } else {
                const payload: CreateRoleDto = {
                    name: formData.name,
                    description: formData.description,
                    permissions: formData.permissions,
                    actor
                };
                await RoleService.CreateRole(payload);
            }
            isModalOpen = false;
            loadRoles();
        } catch (error) {
            console.error('Error saving role:', error);
            alert('Error al guardar el rol');
        }
    }

    async function handleDelete(id: string) {
        if (!confirm('¿Estás seguro de eliminar este rol?')) return;
        try {
            const actor: CommandActor | null = app.user ? { id: app.user.id, username: app.user.username } : null;
            await RoleService.DeleteRole(id, actor);
            loadRoles();
        } catch (error) {
            console.error('Error deleting role:', error);
            alert('No se puede eliminar este rol (posiblemente esté en uso o sea del sistema)');
        }
    }

    function countPermissions(role: Role): string | number {
        try {
            const p = JSON.parse(role.permissions);
            return p.includes('*') ? 'Total' : p.length;
        } catch {
            return 0;
        }
    }
</script>

<div class="space-y-6">
    <div class="flex justify-between items-center">
        <h3 class="text-lg font-semibold text-slate-900 dark:text-slate-100">Roles y Permisos</h3>
        {#if can('roles:write')}
            <button
                onclick={() => handleOpenModal()}
                class="flex items-center gap-2 px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg transition-colors"
            >
                <Plus size={18} />
                <span>Nuevo Rol</span>
            </button>
        {/if}
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {#each roles as role (role.id)}
            <div class="bg-white dark:bg-slate-900 glossy-card rounded-xl border border-slate-200 dark:border-slate-800 p-6 flex flex-col">
                <div class="flex justify-between items-start mb-4">
                    <div>
                        <h4 class="text-lg font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                            {role.name}
                            {#if role.is_system_role}
                                <span class="px-2 py-0.5 bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400 text-xs rounded-full">Sistema</span>
                            {/if}
                        </h4>
                        <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">{role.description || 'Sin descripción'}</p>
                    </div>
                    <Shield class="text-indigo-500 opacity-20" size={32} />
                </div>

                <div class="mt-auto pt-4 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between">
                    <span class="text-xs font-medium text-slate-500 bg-slate-100 dark:bg-slate-800 px-2 py-1 rounded">
                        {countPermissions(role)} permisos
                    </span>
                    <div class="flex gap-2">
                        {#if can('roles:write')}
                            <button
                                onclick={() => handleOpenModal(role)}
                                class="p-2 text-slate-400 hover:text-indigo-600 hover:bg-indigo-50 dark:hover:bg-indigo-900/20 rounded-lg transition-colors"
                                aria-label="Editar rol"
                            >
                                <Edit2 size={16} />
                            </button>
                        {/if}
                        {#if !role.is_system_role && can('roles:delete')}
                            <button
                                onclick={() => handleDelete(role.id)}
                                class="p-2 text-slate-400 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-lg transition-colors"
                                aria-label="Eliminar rol"
                            >
                                <Trash2 size={16} />
                            </button>
                        {/if}
                    </div>
                </div>
            </div>
        {/each}
    </div>

    <!-- Modal -->
    {#if isModalOpen}
        <div class="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4">
            <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl w-full max-w-2xl max-h-[90vh] overflow-hidden flex flex-col shadow-2xl">
                <div class="p-6 border-b border-slate-200 dark:border-slate-800 flex justify-between items-center">
                    <h2 class="text-xl font-bold text-slate-900 dark:text-white">
                        {editingRole ? 'Editar Rol' : 'Nuevo Rol'}
                    </h2>
                    <button onclick={() => (isModalOpen = false)} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200" aria-label="Cerrar">
                        <X size={24} />
                    </button>
                </div>

                <div class="p-6 overflow-y-auto flex-1">
                    <form id="role-form" onsubmit={handleSubmit} class="space-y-6">
                        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                            <div>
                                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1" for="role-name">
                                    Nombre del Rol
                                </label>
                                <input
                                    id="role-name"
                                    type="text"
                                    required
                                    disabled={!!editingRole}
                                    bind:value={formData.name}
                                    class="w-full px-4 py-2 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg focus:ring-2 focus:ring-indigo-500 outline-none disabled:opacity-60"
                                    placeholder="ej. supervisor"
                                />
                                {#if editingRole}
                                    <p class="text-xs text-slate-500 mt-1">El nombre no se puede cambiar una vez creado.</p>
                                {/if}
                            </div>
                            <div>
                                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1" for="role-description">
                                    Descripción
                                </label>
                                <input
                                    id="role-description"
                                    type="text"
                                    bind:value={formData.description}
                                    class="w-full px-4 py-2 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg focus:ring-2 focus:ring-indigo-500 outline-none"
                                    placeholder="Descripción breve del rol"
                                />
                            </div>
                        </div>

                        <div>
                            <p class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-3">
                                Permisos del Sistema
                            </p>
                            <div class="space-y-4">
                                {#each PERMISSION_GROUPS as group (group.name)}
                                    <div class="border border-slate-200 dark:border-slate-800 rounded-xl p-4">
                                        <h5 class="font-semibold text-slate-900 dark:text-slate-100 mb-3 border-b border-slate-100 dark:border-slate-800 pb-2">
                                            {group.name}
                                        </h5>
                                        <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                                            {#each group.permissions as perm (perm.id)}
                                                <label class="flex items-start gap-3 cursor-pointer group">
                                                    <div class={`w-5 h-5 rounded border flex items-center justify-center mt-0.5 transition-colors ${
                                                        formData.permissions.includes(perm.id)
                                                            ? 'bg-indigo-600 border-indigo-600 text-white'
                                                            : 'border-slate-300 dark:border-slate-600 bg-white dark:bg-slate-800'
                                                    }`}>
                                                        {#if formData.permissions.includes(perm.id)}
                                                            <Check size={12} strokeWidth={3} />
                                                        {/if}
                                                    </div>
                                                    <input
                                                        type="checkbox"
                                                        class="hidden"
                                                        checked={formData.permissions.includes(perm.id)}
                                                        onchange={() => handleTogglePermission(perm.id)}
                                                    />
                                                    <span class="text-sm text-slate-600 dark:text-slate-300 group-hover:text-indigo-600 dark:group-hover:text-indigo-400 transition-colors">
                                                        {perm.label}
                                                    </span>
                                                </label>
                                            {/each}
                                        </div>
                                    </div>
                                {/each}
                            </div>
                        </div>
                    </form>
                </div>

                <div class="p-6 border-t border-slate-200 dark:border-slate-800 flex justify-end gap-3 bg-slate-50 dark:bg-slate-800/50">
                    <button
                        type="button"
                        onclick={() => (isModalOpen = false)}
                        class="px-4 py-2 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700 rounded-lg transition-colors"
                    >
                        Cancelar
                    </button>
                    <button
                        type="submit"
                        form="role-form"
                        class="px-6 py-2 bg-indigo-600 hover:bg-indigo-700 text-white font-medium rounded-lg transition-colors shadow-sm shadow-indigo-500/20"
                    >
                        {editingRole ? 'Guardar Cambios' : 'Crear Rol'}
                    </button>
                </div>
            </div>
        </div>
    {/if}
</div>
