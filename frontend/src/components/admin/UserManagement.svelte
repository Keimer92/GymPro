<script lang="ts">
    import { User, Plus, Edit2, Trash2, X, Check, Shield, Lock, Fingerprint } from 'lucide-svelte';
    import { PrinterService, RoleService, UserService } from '../../../bindings/gympro';
    import type { CommandActor, CreateUserDto, UpdateUserDto } from '../../../bindings/gympro/internal/models/models.js';
    import FingerprintModal from '../FingerprintModal.svelte';
    import { app } from '../../lib/app-store.svelte';
    import { errMessage } from '../../lib/errors';
    import { usePermissions } from '../../lib/permissions';
    import type { Role, User as AppUser } from '../../lib/types';

    let users = $state<AppUser[]>([]);
    let roles = $state<Role[]>([]);
    let loading = $state(true);
    const { can } = usePermissions();
    let isModalOpen = $state(false);
    let isFingerprintModalOpen = $state(false);
    let selectedUserForFingerprint = $state<AppUser | null>(null);
    let editingUser = $state<AppUser | null>(null);
    let previewUrl = $state<string | null>(null);
    let deleteConfirm = $state<{ open: boolean; user: AppUser | null }>({ open: false, user: null });
    let saveSuccess = $state<{ open: boolean; message: string }>({ open: false, message: '' });
    let formData = $state({
        username: '',
        full_name: '',
        password: '',
        role: 'staff',
        is_active: true,
        photo_url: ''
    });

    // Foto de perfil: las rutas locales se leen como base64 (no existe convertFileSrc).
    let photoMap = $state<Record<string, string>>({});
    let fileInput = $state<HTMLInputElement | null>(null);

    function ensurePhoto(url: string | null | undefined) {
        if (!url || photoMap[url] !== undefined) return;
        if (url.startsWith('http') || url.startsWith('data:')) {
            photoMap = { ...photoMap, [url]: url };
            return;
        }
        photoMap = { ...photoMap, [url]: '' };
        PrinterService.ReadFileAsBase64(url)
            .then((dataUrl) => { photoMap = { ...photoMap, [url!]: dataUrl }; })
            .catch(() => { photoMap = { ...photoMap, [url!]: '' }; });
    }

    function getPhotoUrl(url: string | null | undefined): string | null {
        if (!url) return null;
        if (url.startsWith('http') || url.startsWith('data:')) return url;
        return photoMap[url] || null;
    }

    async function loadData() {
        loading = true;
        try {
            const [usersRaw, rolesRaw] = await Promise.all([
                UserService.GetUsers(),
                RoleService.GetRoles()
            ]);
            const usersData = usersRaw ?? [];
            users = usersData;
            roles = rolesRaw ?? [];
            usersData.forEach((u) => ensurePhoto(u.photo_url));
        } catch (error) {
            console.error('Error loading data:', error);
            alert('Error al cargar datos de usuarios y roles: ' + errMessage(error));
        } finally {
            loading = false;
        }
    }

    async function loadUsers() {
        try {
            const data = (await UserService.GetUsers()) ?? [];
            users = data;
            data.forEach((u) => ensurePhoto(u.photo_url));
        } catch (error) {
            console.error('Error loading users:', error);
        }
    }

    loadData();

    const SYSTEM_ADMIN_ID = '00000000-0000-0000-0000-000000000001';

    function canDeleteUser(user: AppUser): boolean {
        const currentUser = app.user;
        if (!currentUser || !can('users:delete')) return false;

        // Can't delete yourself
        if (user.id === currentUser.id) return false;

        // Can't delete the system default admin (fixed UUID)
        if (user.id === SYSTEM_ADMIN_ID) return false;

        // Can't delete the last admin (coincide con la lógica del backend: cuenta todos, activos e inactivos)
        if (user.role === 'admin') {
            const adminCount = users.filter((u) => u.role === 'admin').length;
            if (adminCount <= 1) return false;
        }

        return true;
    }

    async function handleSubmit(e: SubmitEvent) {
        e.preventDefault();
        const currentUser = app.user;
        try {
            const actor: CommandActor | null = currentUser ? { id: currentUser.id, username: currentUser.username } : null;

            if (editingUser) {
                const payload: UpdateUserDto = {
                    id: editingUser.id,
                    username: formData.username,
                    full_name: formData.full_name,
                    role: formData.role,
                    is_active: formData.is_active,
                    password: formData.password || null,
                    photo_url: formData.photo_url || null,
                    actor
                };
                await UserService.UpdateUser(payload);

                // Update global state if editing self
                if (currentUser && currentUser.id === editingUser.id) {
                    app.login({
                        ...currentUser,
                        username: formData.username,
                        full_name: formData.full_name,
                        role: formData.role,
                        photo_url: formData.photo_url || undefined
                    });
                }
            } else {
                const payload: CreateUserDto = {
                    username: formData.username,
                    password: formData.password,
                    full_name: formData.full_name,
                    role: formData.role,
                    photo_url: formData.photo_url || null,
                    actor
                };
                await UserService.CreateUser(payload);
            }
            isModalOpen = false;
            saveSuccess = {
                open: true,
                message: editingUser ? `Usuario "${formData.username}" actualizado exitosamente` : `Usuario "${formData.username}" creado exitosamente`
            };

            // El tick de fondo sube el cambio; sólo refrescamos la UI
            app.triggerRefresh();

            loadUsers();
            resetForm();
        } catch (error) {
            console.error('Error saving user:', error);
            const errorMsg = errMessage(error);

            if (errorMsg.includes('usuario ya existe') || errorMsg.includes('ya existe')) {
                alert('⚠️ El nombre de usuario ya está en uso.');
            } else if (errorMsg.includes('password')) {
                alert('⚠️ Error en la contraseña.');
            } else {
                alert('Error al guardar usuario: ' + errorMsg);
            }
        }
    }

    function handleDelete(id: string) {
        const user = users.find((u) => u.id === id);
        if (user) {
            deleteConfirm = { open: true, user };
        }
    }

    async function confirmDelete() {
        if (!deleteConfirm.user) return;

        try {
            const currentUser = app.user;
            const actor: CommandActor | null = currentUser ? { id: currentUser.id, username: currentUser.username } : null;
            await UserService.DeleteUser(deleteConfirm.user.id, actor);
            deleteConfirm = { open: false, user: null };

            // El tick de fondo sube el borrado; sólo refrescamos la UI
            app.triggerRefresh();

            loadUsers();
        } catch (error) {
            console.error('Error deleting user:', error);
            const errorMsg = errMessage(error);

            // Show user-friendly error messages
            if (errorMsg.includes('último administrador')) {
                alert('⚠️ No se puede eliminar: debe haber al menos un administrador activo.');
            } else if (errorMsg.includes('propio usuario')) {
                alert('⚠️ No puedes eliminar tu propio usuario.');
            } else if (errorMsg.includes('predeterminado') || errorMsg.includes('sistema')) {
                alert('⚠️ El administrador predeterminado del sistema no se puede eliminar.');
            } else {
                alert('Error al eliminar usuario: ' + errorMsg);
            }
        }
    }

    function cancelDelete() {
        deleteConfirm = { open: false, user: null };
    }

    function pickPhoto() {
        fileInput?.click();
    }

    async function handleFileSelect(e: Event) {
        const input = e.currentTarget as HTMLInputElement;
        const file = input.files?.[0];
        if (!file) return;

        try {
            const dataUrl = await new Promise<string>((resolve, reject) => {
                const reader = new FileReader();
                reader.onload = () => resolve(String(reader.result));
                reader.onerror = () => reject(new Error('No se pudo leer la imagen'));
                reader.readAsDataURL(file);
            });

            const base64 = dataUrl.split(',')[1] ?? '';
            previewUrl = dataUrl;

            const absolutePath = await UserService.UploadUserPhoto(
                editingUser?.id || 'new',
                base64
            );

            ensurePhoto(absolutePath);
            formData = { ...formData, photo_url: absolutePath };
        } catch (error) {
            console.error('Error selecting file:', error);
            alert('Error al seleccionar la imagen: ' + errMessage(error));
        } finally {
            input.value = '';
        }
    }

    function startEdit(user: AppUser) {
        editingUser = user;
        previewUrl = null;
        ensurePhoto(user.photo_url);
        formData = {
            username: user.username,
            full_name: user.full_name,
            password: '',
            role: user.role,
            is_active: user.is_active,
            photo_url: user.photo_url || ''
        };
        isModalOpen = true;
    }

    function resetForm() {
        editingUser = null;
        previewUrl = null;
        formData = {
            username: '',
            full_name: '',
            password: '',
            role: 'staff',
            is_active: true,
            photo_url: ''
        };
    }

    function roleBadgeName(roleName: string): string {
        return roles.find((r) => r.name === roleName)?.name || roleName;
    }

    function avatarFallback(name: string) {
        return 'https://ui-avatars.com/api/?name=' + encodeURIComponent(name);
    }
</script>

<div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden">
    <div class="p-6 border-b border-slate-200 dark:border-slate-800 flex justify-between items-center">
        <div>
            <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                <User size={24} class="text-indigo-600" />
                Gestión de Personal
            </h2>
            <p class="text-sm text-slate-500">Administra cuentas de acceso al sistema</p>
        </div>
        {#if can('users:write')}
            <button
                onclick={() => { resetForm(); isModalOpen = true; }}
                class="bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-2 rounded-lg flex items-center gap-2 text-sm font-medium transition-colors"
            >
                <Plus size={18} />
                Nuevo Usuario
            </button>
        {/if}
    </div>

    <div class="overflow-x-auto">
        <table class="w-full text-sm text-left">
            <thead class="bg-slate-50 dark:bg-slate-950 text-slate-500 dark:text-slate-400 font-medium">
                <tr>
                    <th class="px-6 py-4">Usuario</th>
                    <th class="px-6 py-4">Nombre Completo</th>
                    <th class="px-6 py-4">Rol</th>
                    <th class="px-6 py-4">Estado</th>
                    <th class="px-6 py-4 text-right">Acciones</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-slate-200 dark:divide-slate-800">
                {#if loading}
                    <tr><td colspan="5" class="text-center py-8">Cargando...</td></tr>
                {:else if users.length === 0}
                    <tr><td colspan="5" class="text-center py-8 text-slate-500">No hay usuarios registrados</td></tr>
                {:else}
                    {#each users as user (user.id)}
                        <tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors">
                            <td class="px-6 py-4 font-medium text-slate-900 dark:text-slate-100">
                                <div class="flex items-center gap-3">
                                    <div class="w-8 h-8 rounded-full bg-indigo-100 dark:bg-indigo-900/30 flex items-center justify-center overflow-hidden border border-indigo-200 dark:border-indigo-700">
                                        {#if user.photo_url}
                                            <img
                                                src={getPhotoUrl(user.photo_url) || ''}
                                                alt={user.username}
                                                class="w-full h-full object-cover"
                                                onerror={(e) => {
                                                    console.error('Table Image Load Error:', user.photo_url);
                                                    (e.currentTarget as HTMLImageElement).src = avatarFallback(user.username);
                                                }}
                                            />
                                        {:else}
                                            <User size={16} class="text-indigo-600 dark:text-indigo-400" />
                                        {/if}
                                    </div>
                                    {user.username}
                                </div>
                            </td>
                            <td class="px-6 py-4 text-slate-600 dark:text-slate-300">{user.full_name}</td>
                            <td class="px-6 py-4">
                                <span class="px-2 py-1 rounded-full text-xs font-medium {user.role === 'admin'
                                    ? 'bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400'
                                    : 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400'}">
                                    {roleBadgeName(user.role)}
                                </span>
                            </td>
                            <td class="px-6 py-4">
                                <span class="px-2 py-1 rounded-full text-xs font-medium {user.is_active
                                    ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400'
                                    : 'bg-rose-100 text-rose-700 dark:bg-rose-900/30 dark:text-rose-400'}">
                                    {user.is_active ? 'Activo' : 'Inactivo'}
                                </span>
                            </td>
                            <td class="px-6 py-4 text-right flex justify-end gap-2">
                                {#if can('users:write')}
                                    <button
                                        onclick={() => startEdit(user)}
                                        class="p-1.5 rounded-lg text-slate-400 hover:text-indigo-500 hover:bg-indigo-50 dark:hover:bg-indigo-900/20 transition-colors"
                                        title="Editar"
                                    >
                                        <Edit2 size={16} />
                                    </button>
                                {/if}
                                {#if can('biometrics:enroll')}
                                    <button
                                        onclick={() => {
                                            selectedUserForFingerprint = user;
                                            isFingerprintModalOpen = true;
                                        }}
                                        class="p-1.5 rounded-lg text-slate-400 hover:text-emerald-500 hover:bg-emerald-50 dark:hover:bg-emerald-900/20 transition-colors"
                                        title="Registrar Huella"
                                    >
                                        <Fingerprint size={16} />
                                    </button>
                                {/if}
                                {#if can('users:delete')}
                                    {#if canDeleteUser(user)}
                                        <button
                                            onclick={() => handleDelete(user.id)}
                                            class="p-1.5 rounded-lg text-slate-400 hover:text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-900/20 transition-colors"
                                            title="Eliminar usuario"
                                        >
                                            <Trash2 size={16} />
                                        </button>
                                    {:else}
                                        <button
                                            disabled
                                            class="p-1.5 rounded-lg text-slate-300 dark:text-slate-600 cursor-not-allowed"
                                            title={user.id === SYSTEM_ADMIN_ID
                                                ? "El administrador del sistema no se puede eliminar"
                                                : user.id === app.user?.id
                                                ? "No puedes eliminar tu propio usuario"
                                                : user.role === 'admin'
                                                ? "Es el último administrador activo"
                                                : "Sin permisos"}
                                        >
                                            <Trash2 size={16} />
                                        </button>
                                    {/if}
                                {/if}
                            </td>
                        </tr>
                    {/each}
                {/if}
            </tbody>
        </table>
    </div>

    <!-- Fingerprint Modal -->
    <FingerprintModal
        isOpen={isFingerprintModalOpen}
        onClose={() => {
            isFingerprintModalOpen = false;
            selectedUserForFingerprint = null;
        }}
        userId={selectedUserForFingerprint?.id}
        userName={selectedUserForFingerprint?.full_name || "Usuario"}
        steps={app.fingerprintSteps}
    />

    <!-- Modal -->
    {#if isModalOpen}
        <div class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm">
            <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl w-full max-w-md shadow-2xl border border-slate-200 dark:border-slate-800 animate-in zoom-in-95 duration-200">
                <div class="p-6 border-b border-slate-200 dark:border-slate-800 flex justify-between items-center">
                    <h3 class="text-lg font-bold text-slate-900 dark:text-slate-100">
                        {editingUser ? 'Editar Usuario' : 'Nuevo Usuario'}
                    </h3>
                    <button onclick={() => (isModalOpen = false)} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200" aria-label="Cerrar">
                        <X size={20} />
                    </button>
                </div>

                <form onsubmit={handleSubmit} class="p-6 space-y-4">
                    <div class="flex flex-col items-center gap-4 mb-6">
                        <div class="relative group">
                            <div class="w-24 h-24 rounded-full bg-slate-100 dark:bg-slate-800 border-2 border-dashed border-slate-300 dark:border-slate-700 flex items-center justify-center overflow-hidden">
                                {#if previewUrl || formData.photo_url}
                                    <img
                                        src={previewUrl || getPhotoUrl(formData.photo_url) || ''}
                                        alt="Profile"
                                        class="w-full h-full object-cover"
                                        onerror={(e) => {
                                            (e.currentTarget as HTMLImageElement).src = 'https://ui-avatars.com/api/?name=' + encodeURIComponent(formData.username || 'User') + '&background=random';
                                        }}
                                    />
                                {:else}
                                    <User size={40} class="text-slate-400" />
                                {/if}
                            </div>
                            <button
                                type="button"
                                onclick={pickPhoto}
                                class="absolute bottom-0 right-0 p-2 bg-indigo-600 text-white rounded-full shadow-lg hover:bg-indigo-700 transition-colors"
                                title="Cambiar Foto"
                            >
                                <Plus size={14} />
                            </button>
                            <input
                                type="file"
                                accept="image/png,image/jpeg,image/jpg,image/webp"
                                class="hidden"
                                bind:this={fileInput}
                                onchange={handleFileSelect}
                            />
                        </div>
                        <p class="text-xs text-slate-500 uppercase tracking-wider font-semibold">Foto de Perfil</p>
                    </div>

                    <div>
                        <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1" for="user-username">Nombre de Usuario</label>
                        <input
                            id="user-username"
                            type="text"
                            required
                            bind:value={formData.username}
                            class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg px-3 py-2 outline-none focus:ring-2 focus:ring-indigo-500"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1" for="user-fullname">Nombre Completo</label>
                        <input
                            id="user-fullname"
                            type="text"
                            required
                            bind:value={formData.full_name}
                            class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg px-3 py-2 outline-none focus:ring-2 focus:ring-indigo-500"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1" for="user-password">
                            {editingUser ? 'Nueva Contraseña (opcional)' : 'Contraseña'}
                        </label>
                        <div class="relative">
                            <Lock size={16} class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
                            <input
                                id="user-password"
                                type="password"
                                required={!editingUser}
                                bind:value={formData.password}
                                class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg pl-9 pr-3 py-2 outline-none focus:ring-2 focus:ring-indigo-500"
                                placeholder={editingUser ? "••••••••" : ""}
                            />
                        </div>
                    </div>

                    <div class="grid grid-cols-2 gap-4">
                        <div>
                            <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1" for="user-role">Rol</label>
                            <select
                                id="user-role"
                                bind:value={formData.role}
                                class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg px-3 py-2 outline-none focus:ring-2 focus:ring-indigo-500"
                            >
                                {#if roles.length > 0}
                                    {#each roles as role (role.id)}
                                        <option value={role.name}>
                                            {role.name.charAt(0).toUpperCase() + role.name.slice(1)}
                                        </option>
                                    {/each}
                                {:else}
                                    <option value="staff">Staff</option>
                                    <option value="admin">Administrador</option>
                                {/if}
                            </select>
                        </div>

                        {#if editingUser}
                            <div>
                                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1" for="user-status">Estado</label>
                                {#if editingUser.id === SYSTEM_ADMIN_ID}
                                    <div class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg px-3 py-2 text-sm text-slate-400 dark:text-slate-500">
                                        Siempre activo (sistema)
                                    </div>
                                {:else}
                                    <select
                                        id="user-status"
                                        value={formData.is_active ? 'true' : 'false'}
                                        onchange={(e) => (formData = { ...formData, is_active: e.currentTarget.value === 'true' })}
                                        class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg px-3 py-2 outline-none focus:ring-2 focus:ring-indigo-500"
                                    >
                                        <option value="true">Activo</option>
                                        <option value="false">Inactivo</option>
                                    </select>
                                {/if}
                            </div>
                        {/if}
                    </div>

                    <div class="pt-4 flex gap-3">
                        <button
                            type="button"
                            onclick={() => (isModalOpen = false)}
                            class="flex-1 px-4 py-2 border border-slate-200 dark:border-slate-700 rounded-lg text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
                        >
                            Cancelar
                        </button>
                        <button
                            type="submit"
                            class="flex-1 px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg font-medium transition-colors"
                        >
                            Guardar
                        </button>
                    </div>
                </form>
            </div>
        </div>
    {/if}

    <!-- Delete Confirmation Modal -->
    {#if deleteConfirm.open && deleteConfirm.user}
        <div class="fixed inset-0 z-[60] flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm animate-in fade-in duration-200">
            <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl w-full max-w-sm shadow-2xl border border-slate-200 dark:border-slate-800 animate-in zoom-in-95 duration-200">
                <div class="p-6 text-center">
                    <div class="mx-auto w-16 h-16 rounded-full flex items-center justify-center mb-4 {deleteConfirm.user.role === 'admin'
                        ? 'bg-amber-100 dark:bg-amber-900/30'
                        : 'bg-rose-100 dark:bg-rose-900/30'}">
                        {#if deleteConfirm.user.role === 'admin'}
                            <Shield size={32} class="text-amber-600 dark:text-amber-400" />
                        {:else}
                            <Trash2 size={32} class="text-rose-600 dark:text-rose-400" />
                        {/if}
                    </div>
                    <h3 class="text-lg font-bold text-slate-900 dark:text-slate-100 mb-2">
                        ¿Eliminar usuario?
                    </h3>
                    <p class="text-sm text-slate-600 dark:text-slate-400 mb-1">
                        Estás a punto de eliminar:
                    </p>
                    <p class="text-base font-semibold text-slate-900 dark:text-slate-100 mb-1">
                        {deleteConfirm.user.full_name} ({deleteConfirm.user.username})
                    </p>
                    {#if deleteConfirm.user.role === 'admin'}
                        <p class="text-xs font-medium text-amber-600 dark:text-amber-400 mb-2">
                            ⚠️ Este usuario tiene rol de Administrador
                        </p>
                    {/if}
                    <p class="text-xs text-slate-500 dark:text-slate-500 mb-6">
                        Esta acción no se puede deshacer y se eliminarán todos los datos asociados.
                    </p>

                    <div class="flex gap-3">
                        <button
                            onclick={cancelDelete}
                            class="flex-1 px-4 py-2.5 border border-slate-200 dark:border-slate-700 rounded-lg text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors font-medium"
                        >
                            Cancelar
                        </button>
                        <button
                            onclick={confirmDelete}
                            class="flex-1 px-4 py-2.5 bg-rose-600 hover:bg-rose-700 text-white rounded-lg font-medium transition-colors flex items-center justify-center gap-2"
                        >
                            <Trash2 size={16} />
                            Eliminar
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}

    <!-- Save Success Modal -->
    {#if saveSuccess.open}
        <div class="fixed inset-0 z-[60] flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm animate-in fade-in duration-200">
            <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl w-full max-w-sm shadow-2xl border border-slate-200 dark:border-slate-800 animate-in zoom-in-95 duration-200">
                <div class="p-6 text-center">
                    <div class="mx-auto w-16 h-16 rounded-full bg-emerald-100 dark:bg-emerald-900/30 flex items-center justify-center mb-4">
                        <Check size={32} class="text-emerald-600 dark:text-emerald-400" />
                    </div>
                    <h3 class="text-lg font-bold text-slate-900 dark:text-slate-100 mb-2">
                        ¡Guardado exitoso!
                    </h3>
                    <p class="text-sm text-slate-600 dark:text-slate-400 mb-6">
                        {saveSuccess.message}
                    </p>

                    <button
                        onclick={() => (saveSuccess = { open: false, message: '' })}
                        class="w-full px-4 py-2.5 bg-emerald-600 hover:bg-emerald-700 text-white rounded-lg font-medium transition-colors"
                    >
                        Aceptar
                    </button>
                </div>
            </div>
        </div>
    {/if}
</div>
