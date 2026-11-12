<script lang="ts">
    import { onMount } from 'svelte';
    import {
        BicepsFlexed,
        Lock,
        User as UserIcon,
        ArrowRight,
        CircleAlert as AlertCircle,
        ChevronDown,
        KeyRound,
        ArrowLeft,
    } from 'lucide-svelte';
    import { push } from 'svelte-spa-router';
    import { toast } from 'svelte-sonner';
    import { UserService } from '../../bindings/gympro';
    import { app, type SessionUser } from '../lib/app-store.svelte';
    import { errMessage } from '../lib/errors';
    import type { LoginResponse, User as UserModel } from '../lib/types';

    let username = $state('');
    let password = $state('');
    let users = $state<UserModel[]>([]);
    let error = $state('');
    let loading = $state(false);
    let rememberSession = $state(false);
    let showRecovery = $state(false);
    let recoverUsername = $state('');
    let newPassword = $state('');
    let confirmPassword = $state('');
    let recoveryLoading = $state(false);
    let recoveryError = $state('');
    let recoverySuccess = $state(false);
    let userHasPassword = $state<boolean | null>(null);
    let checkingPassword = $state(false);

    // El binding `Login` puede devolver null (Go *LoginResponse); se aplanó
    // explícitamente para construir el SessionUser de la tienda.
    function toSessionUser(response: LoginResponse): SessionUser {
        return {
            ...response.user,
            photo_url: response.user.photo_url ?? undefined,
            permissions: response.permissions ?? [],
        };
    }

    // Check if selected user has a password set
    $effect(() => {
        const u = username;
        const inRecovery = showRecovery;
        if (!u || inRecovery) {
            userHasPassword = null;
            return;
        }
        checkingPassword = true;
        UserService.UserHasPassword(u)
            .then((hasPw) => (userHasPassword = hasPw))
            .catch(() => (userHasPassword = null))
            .finally(() => (checkingPassword = false));
    });

    onMount(() => {
        const loadUsers = async () => {
            try {
                const data = (await UserService.GetUsers()) ?? [];
                users = data;
                if (data.length > 0) {
                    username = data[0].username;
                } else {
                    username = 'Admin';
                }
            } catch {
                console.warn('Backend not available (web mode). Using default admin user.');
                // Fallback for web mode: default admin user
                const defaultUser = {
                    id: 'default-admin',
                    username: 'Admin',
                    full_name: 'Admin',
                    role: '',
                    created_at: null,
                    is_active: true,
                    photo_url: null,
                    sync_status: '',
                } satisfies UserModel;
                users = [defaultUser];
                username = 'Admin';
            }
        };
        loadUsers();

        // Auto-login if credentials are saved
        const savedUsername = localStorage.getItem('gympro_remember_username');
        const savedPassword = localStorage.getItem('gympro_remember_password');
        if (savedUsername && savedPassword) {
            username = savedUsername;
            password = savedPassword;
            rememberSession = true;
            // Trigger auto-login after a short delay to ensure state is ready
            setTimeout(() => {
                handleAutoLogin(savedUsername, savedPassword);
            }, 100);
        }
    });

    // Recargar usuarios cuando termine una sincronización de nube
    // (el sync inicial al abrir la app puede tardar; así los usuarios
    // descargados de la nube aparecen en la lista de login)
    $effect(() => {
        const trigger = app.refreshTrigger;
        if (trigger === 0) return;
        UserService.GetUsers()
            .then((data) => {
                const rows = data ?? [];
                users = rows;
                if (rows.length > 0) {
                    username = rows.some((u) => u.username === username) ? username : rows[0].username;
                }
            })
            .catch(() => {});
    });

    async function handleAutoLogin(user: string, pass: string) {
        loading = true;
        try {
            const response = await UserService.Login({ username: user, password: pass });
            if (!response) throw new Error('login falló');

            app.login(toSessionUser(response));
            push('/');
        } catch {
            localStorage.removeItem('gympro_remember_username');
            localStorage.removeItem('gympro_remember_password');
            error = 'La sesión guardada ha expirado. Inicia sesión nuevamente.';
        } finally {
            loading = false;
        }
    }

    async function handleSubmit(e: Event) {
        e.preventDefault();
        error = '';
        loading = true;

        try {
            let response: LoginResponse | null = null;
            try {
                response = await UserService.Login({ username, password });
            } catch (invokeError) {
                const errorMsg = errMessage(invokeError).toLowerCase();
                console.error('Login error raw:', invokeError);

                // Parse specific error messages from backend (case-insensitive)
                if (errorMsg.includes('requiere contraseña') || errorMsg.includes('requiere password')) {
                    throw new Error('Se requiere contraseña para este usuario.');
                } else if (
                    errorMsg.includes('contraseña incorrecto') ||
                    errorMsg.includes('contraseña incorrecta') ||
                    errorMsg.includes('incorrecto')
                ) {
                    throw new Error('La contraseña es incorrecta. Inténtalo de nuevo.');
                } else if (errorMsg.includes('usuario') && errorMsg.includes('existe')) {
                    throw new Error('El usuario no existe.');
                } else if (errorMsg.includes('inactivo') || errorMsg.includes('desactivado')) {
                    throw new Error('Este usuario está desactivado. Contacta al administrador.');
                } else if (errorMsg.includes('hash')) {
                    throw new Error('Error interno del sistema. Contacta al administrador.');
                } else {
                    throw new Error('Error al iniciar sesión. Inténtalo de nuevo.');
                }
            }
            if (!response) {
                throw new Error('Error al iniciar sesión. Inténtalo de nuevo.');
            }

            app.login(toSessionUser(response));

            if (rememberSession) {
                localStorage.setItem('gympro_remember_username', username);
                localStorage.setItem('gympro_remember_password', password);
            } else {
                localStorage.removeItem('gympro_remember_username');
                localStorage.removeItem('gympro_remember_password');
            }

            // Always navigate to Dashboard after login
            push('/');

            // If password needs setup, show a reminder toast
            if (response.password_needs_setup) {
                toast.info('⚠️ Recuerda configurar una contraseña en Configuración para mayor seguridad.', {
                    duration: 8000,
                    // svelte-sonner espera Component de Svelte 5; lucide exporta una clase tipada distinto.
                    icon: KeyRound as unknown as import('svelte').Component,
                });
            }
        } catch (err) {
            console.error('Login error:', err);
            // Extract message from Error object, fallback to generic
            error =
                (err as Error)?.message || (typeof err === 'string' ? err : 'Error al iniciar sesión');
            // Clear password field after error so user can retry
            password = '';
        } finally {
            loading = false;
        }
    }

    async function handleRecovery(e: Event) {
        e.preventDefault();
        recoveryError = '';
        recoverySuccess = false;

        if (newPassword.length < 4) {
            recoveryError = 'La contraseña debe tener al menos 4 caracteres.';
            return;
        }
        if (newPassword !== confirmPassword) {
            recoveryError = 'Las contraseñas no coinciden.';
            return;
        }

        recoveryLoading = true;
        try {
            await UserService.ResetPassword(recoverUsername, newPassword);
            recoverySuccess = true;
            toast.success('Contraseña restablecida correctamente. Ahora puedes iniciar sesión.');
            setTimeout(() => {
                showRecovery = false;
                username = recoverUsername;
                password = '';
                newPassword = '';
                confirmPassword = '';
                recoverySuccess = false;
            }, 2000);
        } catch (err) {
            recoveryError = errMessage(err);
        } finally {
            recoveryLoading = false;
        }
    }

    const logo = $derived(app.logo);
</script>

<div class="min-h-screen bg-[#0f172a] relative">
    <!-- Background Decorative Elements (capa recortada para no generar scroll) -->
    <div class="absolute inset-0 overflow-hidden pointer-events-none">
        <div class="absolute top-[-10%] left-[-10%] w-[40%] h-[40%] bg-indigo-600/20 rounded-full blur-[120px] animate-pulse"></div>
        <div
            class="absolute bottom-[-10%] right-[-10%] w-[40%] h-[40%] bg-purple-600/20 rounded-full blur-[120px] animate-pulse"
            style="animation-delay: 2s"
        ></div>
    </div>

    <!-- Contenido centrado y desplazable en pantallas pequeñas -->
    <div class="relative z-10 h-screen overflow-y-auto flex flex-col items-center p-4">
        <div class="w-full max-w-[440px] my-auto">
        <!-- Logo Section -->
        <div class="flex flex-col items-center mb-10 animate-in fade-in slide-in-from-bottom-4 duration-700">
            {#if logo}
                <div class="relative group">
                    <div
                        class="absolute inset-0 bg-indigo-500/20 rounded-full blur-2xl group-hover:bg-indigo-500/30 transition-all duration-500"
                    ></div>
                    <img src={logo} alt="Logo" class="h-24 w-auto object-contain relative z-10 drop-shadow-2xl" />
                </div>
            {:else}
                <div
                    class="p-4 bg-gradient-to-br from-indigo-500 to-purple-600 rounded-2xl shadow-xl shadow-indigo-500/20 mb-4 transform hover:rotate-12 transition-transform duration-500"
                >
                    <BicepsFlexed class="text-white w-10 h-10" />
                </div>
            {/if}
            <h1 class="text-4xl font-black text-white tracking-tighter mt-4">Gym<span class="text-indigo-500">Pro</span></h1>
            <div class="h-1 w-12 bg-indigo-500 rounded-full mt-2"></div>
        </div>

        <div
            class="bg-slate-800/40 backdrop-blur-xl border border-white/10 p-10 rounded-[32px] shadow-2xl animate-in fade-in zoom-in-95 duration-500"
        >
            <div class="mb-8">
                <h2 class="text-xl font-bold text-white">Bienvenido</h2>
                <p class="text-slate-400 text-sm mt-1">Ingresa tus credenciales para continuar</p>
            </div>

            {#if error}
                <div
                    class="bg-rose-500/10 border border-rose-500/20 text-rose-400 p-4 rounded-2xl flex items-start gap-3 mb-8 text-sm animate-in shake duration-500"
                >
                    <AlertCircle size={18} class="flex-shrink-0 mt-0.5" />
                    <div>
                        <p class="font-semibold">{error}</p>
                        <p class="text-xs opacity-70 mt-1">Por favor verifica los datos e intenta de nuevo.</p>
                    </div>
                </div>
            {/if}

            {#if showRecovery}
                <form onsubmit={handleRecovery} class="space-y-6 animate-in fade-in zoom-in-95 duration-300">
                    <div class="flex items-center gap-3 mb-6">
                        <div class="p-2 bg-amber-500/20 text-amber-400 rounded-xl">
                            <KeyRound size={20} />
                        </div>
                        <div>
                            <h3 class="text-lg font-bold text-white">Recuperar Contraseña</h3>
                            <p class="text-xs text-slate-400">Selecciona tu usuario y establece una nueva contraseña</p>
                        </div>
                    </div>

                    {#if recoverySuccess}
                        <div
                            class="bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 p-4 rounded-2xl text-sm text-center"
                        >
                            <p class="font-semibold">¡Contraseña restablecida!</p>
                            <p class="text-xs mt-1">Redirigiendo al inicio de sesión...</p>
                        </div>
                    {:else}
                        {#if recoveryError}
                            <div class="bg-rose-500/10 border border-rose-500/20 text-rose-400 p-4 rounded-2xl text-sm">
                                {recoveryError}
                            </div>
                        {/if}

                        <div class="space-y-2">
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-xs font-black uppercase tracking-widest text-slate-500 ml-1">Usuario</label>
                            <div class="relative group">
                                <div
                                    class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none text-slate-500"
                                >
                                    <UserIcon size={18} />
                                </div>
                                <select
                                    bind:value={recoverUsername}
                                    class="w-full bg-slate-900/50 border border-white/5 text-white text-sm rounded-2xl focus:ring-2 focus:ring-amber-500/50 focus:border-amber-500 block pl-11 pr-10 py-3.5 outline-none transition-all appearance-none cursor-pointer hover:bg-slate-900/80"
                                    required
                                >
                                    <option value="" disabled class="bg-slate-900">Seleccionar usuario...</option>
                                    {#each users as user (user.id)}
                                        <option value={user.username} class="bg-slate-900">
                                            {user.full_name || user.username}
                                        </option>
                                    {/each}
                                    {#if users.length === 0}
                                        <option value="" disabled class="bg-slate-900">Sincronizando usuarios...</option>
                                    {/if}
                                </select>
                                <ChevronDown
                                    size={16}
                                    class="absolute right-4 top-1/2 -translate-y-1/2 text-slate-500 pointer-events-none"
                                />
                            </div>
                        </div>

                        <div class="space-y-2">
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-xs font-black uppercase tracking-widest text-slate-500 ml-1">
                                Nueva Contraseña
                            </label>
                            <div class="relative group">
                                <div
                                    class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none text-slate-500"
                                >
                                    <Lock size={18} />
                                </div>
                                <input
                                    type="password"
                                    bind:value={newPassword}
                                    class="w-full bg-slate-900/50 border border-white/5 text-white text-sm rounded-2xl focus:ring-2 focus:ring-amber-500/50 focus:border-amber-500 block pl-11 py-3.5 outline-none transition-all placeholder:text-slate-600"
                                    placeholder="Nueva contraseña"
                                    required
                                    minlength={4}
                                />
                            </div>
                        </div>

                        <div class="space-y-2">
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-xs font-black uppercase tracking-widest text-slate-500 ml-1">
                                Confirmar Contraseña
                            </label>
                            <div class="relative group">
                                <div
                                    class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none text-slate-500"
                                >
                                    <Lock size={18} />
                                </div>
                                <input
                                    type="password"
                                    bind:value={confirmPassword}
                                    class="w-full bg-slate-900/50 border border-white/5 text-white text-sm rounded-2xl focus:ring-2 focus:ring-amber-500/50 focus:border-amber-500 block pl-11 py-3.5 outline-none transition-all placeholder:text-slate-600"
                                    placeholder="Confirmar contraseña"
                                    required
                                    minlength={4}
                                />
                            </div>
                        </div>

                        <button
                            type="submit"
                            disabled={recoveryLoading}
                            class="group relative w-full flex items-center justify-center gap-2 text-white bg-amber-600 hover:bg-amber-500 focus:ring-4 focus:outline-none focus:ring-amber-500/50 font-bold rounded-2xl text-sm px-5 py-4 text-center transition-all disabled:opacity-50 disabled:cursor-not-allowed shadow-lg shadow-amber-600/20 active:scale-[0.98]"
                        >
                            {#if recoveryLoading}
                                <div class="flex items-center gap-3">
                                    <div
                                        class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"
                                    ></div>
                                    <span>Restableciendo...</span>
                                </div>
                            {:else}
                                <KeyRound size={18} />
                                <span>Restablecer Contraseña</span>
                            {/if}
                        </button>
                    {/if}

                    <button
                        type="button"
                        onclick={() => {
                            showRecovery = false;
                            recoveryError = '';
                            recoverySuccess = false;
                            newPassword = '';
                            confirmPassword = '';
                        }}
                        class="w-full flex items-center justify-center gap-2 text-sm text-slate-400 hover:text-slate-200 transition-colors font-medium"
                    >
                        <ArrowLeft size={16} />
                        Volver al inicio de sesión
                    </button>
                </form>
            {:else}
                <form onsubmit={handleSubmit} class="space-y-6">
                    <div class="space-y-2">
                        <!-- svelte-ignore a11y_label_has_associated_control -->
                        <label class="block text-xs font-black uppercase tracking-widest text-slate-500 ml-1">Usuario</label>
                        <div class="relative group">
                            <div
                                class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none transition-colors group-focus-within:text-indigo-500 text-slate-500"
                            >
                                <UserIcon size={18} />
                            </div>
                            {#if users.length > 0}
                                <!-- svelte-ignore a11y_autofocus -->
                                <select
                                    bind:value={username}
                                    class="w-full bg-slate-900/50 border border-white/5 text-white text-sm rounded-2xl focus:ring-2 focus:ring-indigo-500/50 focus:border-indigo-500 block pl-11 pr-10 py-3.5 outline-none transition-all appearance-none cursor-pointer hover:bg-slate-900/80"
                                    required
                                    autofocus
                                >
                                    {#each users as user (user.id)}
                                        <option value={user.username} class="bg-slate-900">
                                            {user.full_name || user.username}
                                        </option>
                                    {/each}
                                </select>
                                <ChevronDown
                                    size={16}
                                    class="absolute right-4 top-1/2 -translate-y-1/2 text-slate-500 pointer-events-none group-focus-within:rotate-180 transition-transform"
                                />
                            {:else}
                                <!-- svelte-ignore a11y_autofocus -->
                                <input
                                    type="text"
                                    bind:value={username}
                                    class="w-full bg-slate-900/50 border border-white/5 text-white text-sm rounded-2xl focus:ring-2 focus:ring-indigo-500/50 focus:border-indigo-500 block pl-11 py-3.5 outline-none transition-all placeholder:text-slate-600"
                                    placeholder="Tu nombre de usuario"
                                    required
                                    autofocus
                                />
                                {#if app.isSyncing}
                                    <div class="flex items-center gap-2 mt-2 text-[11px] text-slate-500 font-medium">
                                        <div
                                            class="w-3 h-3 border-2 border-slate-600 border-t-indigo-400 rounded-full animate-spin"
                                        ></div>
                                        Sincronizando usuarios desde la nube...
                                    </div>
                                {/if}
                            {/if}
                        </div>
                    </div>

                    {#if checkingPassword}
                        <div class="space-y-2 animate-pulse">
                            <div class="h-3 w-20 bg-slate-700 rounded"></div>
                            <div class="h-12 bg-slate-700/50 rounded-2xl"></div>
                        </div>
                    {:else if userHasPassword === false}
                        <div
                            class="bg-amber-500/10 border border-amber-500/20 text-amber-400 p-4 rounded-2xl text-sm space-y-2"
                        >
                            <p class="font-semibold">🔑 Sin contraseña configurada</p>
                            <p class="text-xs opacity-80">
                                Este usuario no tiene contraseña. Inicia sesión directamente y configúrala en
                                <strong>Configuración → Seguridad</strong>.
                            </p>
                        </div>
                    {:else}
                        <div class="space-y-2">
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-xs font-black uppercase tracking-widest text-slate-500 ml-1">
                                Contraseña
                            </label>
                            <div class="relative group">
                                <div
                                    class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none transition-colors group-focus-within:text-indigo-500 text-slate-500"
                                >
                                    <Lock size={18} />
                                </div>
                                <input
                                    type="password"
                                    bind:value={password}
                                    class="w-full bg-slate-900/50 border border-white/5 text-white text-sm rounded-2xl focus:ring-2 focus:ring-indigo-500/50 focus:border-indigo-500 block pl-11 py-3.5 outline-none transition-all placeholder:text-slate-600"
                                    placeholder="••••••••"
                                />
                            </div>
                        </div>
                    {/if}

                    {#if userHasPassword !== false}
                        <div class="flex items-center justify-between">
                            <div class="flex items-center">
                                <input
                                    type="checkbox"
                                    id="remember"
                                    bind:checked={rememberSession}
                                    class="w-4 h-4 bg-slate-900/50 border border-white/10 rounded focus:ring-2 focus:ring-indigo-500/50 focus:border-indigo-500 cursor-pointer accent-indigo-600"
                                />
                                <label
                                    for="remember"
                                    class="ml-2 text-sm text-slate-400 cursor-pointer select-none"
                                >
                                    Recordar sesión
                                </label>
                            </div>
                            <button
                                type="button"
                                onclick={() => {
                                    showRecovery = true;
                                    recoveryError = '';
                                    recoverySuccess = false;
                                }}
                                class="text-sm text-indigo-400 hover:text-indigo-300 transition-colors font-medium"
                            >
                                ¿Olvidaste tu contraseña?
                            </button>
                        </div>
                    {/if}

                    <button
                        type="submit"
                        disabled={loading}
                        class="group relative w-full flex items-center justify-center gap-2 text-white bg-indigo-600 hover:bg-indigo-500 focus:ring-4 focus:outline-none focus:ring-indigo-500/50 font-bold rounded-2xl text-sm px-5 py-4 text-center transition-all disabled:opacity-50 disabled:cursor-not-allowed shadow-lg shadow-indigo-600/20 active:scale-[0.98]"
                    >
                        {#if loading}
                            <div class="flex items-center gap-3">
                                <div
                                    class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"
                                ></div>
                                <span>Validando...</span>
                            </div>
                        {:else}
                            <span>Iniciar Sesión</span>
                            <ArrowRight size={18} class="group-hover:translate-x-1 transition-transform" />
                        {/if}
                    </button>
                </form>
            {/if}
        </div>

        <div class="mt-8 text-center animate-in fade-in slide-in-from-top-4 duration-1000 delay-300">
            <p class="text-slate-500 text-xs font-medium uppercase tracking-[0.2em]">
                v1.0.0 • Developed with ❤️ for Fitness
            </p>
        </div>
        </div>
    </div>
</div>
