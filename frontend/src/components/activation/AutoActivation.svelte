<script lang="ts">
    import { onMount } from 'svelte';
    import {
        Key,
        CircleCheck as CheckCircle2,
        CircleAlert as AlertCircle,
        LoaderCircle as Loader2,
        Shield,
        Copy,
        FingerprintPattern as Fingerprint,
        RefreshCw,
    } from 'lucide-svelte';
    import { toast } from 'svelte-sonner';
    // El paquete `qrcode` no trae tipos; TS lo resuelve como JS (allowJs).
    import QRCode from 'qrcode';
    import { LicenseService } from '../../../bindings/gympro';
    import { errMessage } from '../../lib/errors';
    import { emitEvent } from '../../lib/events';
    import { syncActivation } from '../../lib/activation';

    let { onActivationSuccess }: { onActivationSuccess?: () => void } = $props();

    let hwid = $state<string>('');
    let hwidQr = $state<string>('');
    let copied = $state(false);
    let licenseKey = $state('');
    let status = $state<'loading' | 'pending' | 'activating' | 'activated' | 'error' | 'revoked'>(
        'loading',
    );
    let message = $state('Verificando estado...');
    let showManual = $state(false);
    let pollTimer: ReturnType<typeof setInterval> | undefined;

    function stopPolling() {
        if (pollTimer) {
            clearInterval(pollTimer);
            pollTimer = undefined;
        }
    }

    function startPolling() {
        stopPolling();
        pollTimer = setInterval(() => {
            void requestActivation(true);
        }, 5000);
    }

    onMount(() => {
        void init();
        return () => stopPolling();
    });

    function applyApproved(token: string) {
        if (!token) return;
        localStorage.setItem('license_key', token);
        status = 'activated';
        message = '¡Licencia activada exitosamente!';
        stopPolling();
        toast.success('✅ Licencia activada correctamente');
        emitEvent('license-updated', {});
        if (onActivationSuccess) onActivationSuccess();
    }

    async function requestActivation(auto = false) {
        if (!auto) {
            status = 'loading';
            message = 'Registrando este equipo...';
        }
        try {
            const res = await syncActivation();
            if (res.status === 'approved' && res.token) {
                applyApproved(res.token);
                return;
            }
            if (res.status === 'revoked') {
                stopPolling();
                status = 'revoked';
                message = res.message || 'La licencia de este equipo fue revocada.';
                return;
            }
            if (res.status === 'pending') {
                status = 'pending';
                message = res.message || 'Solicitud enviada; esperando aprobación en Compass Go';
                if (!pollTimer) startPolling();
                return;
            }
            stopPolling();
            status = 'error';
            message = 'Respuesta inesperada del servidor de activaciones.';
        } catch (err) {
            // Durante el polling un fallo de red no cambia el estado: se reintenta.
            if (auto) return;
            stopPolling();
            status = 'error';
            message =
                'No se pudo contactar el servidor de activaciones: ' +
                (errMessage(err) || 'error desconocido');
            console.error('Error requesting activation:', err);
        }
    }

    async function init() {
        stopPolling();
        try {
            const existingKey = localStorage.getItem('license_key');
            if (existingKey) {
                try {
                    const isValid = await LicenseService.VerifyLicense('', existingKey);
                    if (isValid) {
                        status = 'activated';
                        message = 'Licencia ya activada';
                        if (onActivationSuccess) onActivationSuccess();
                        return;
                    }
                } catch {}
            }

            const deviceHwid = await LicenseService.GetHWID();
            hwid = deviceHwid;
            try {
                hwidQr = await QRCode.toDataURL(deviceHwid, { width: 180, margin: 1 });
            } catch (qrErr) {
                console.warn('No se pudo generar el QR del HWID:', qrErr);
            }
            await requestActivation(false);
        } catch (err) {
            status = 'error';
            message = 'Error al iniciar la activación';
            console.error('Error initializing activation:', err);
        }
    }

    async function retryInit() {
        hwid = '';
        hwidQr = '';
        licenseKey = '';
        showManual = false;
        message = 'Verificando el identificador de este equipo...';
        status = 'loading';
        await init();
    }

    async function retryRequest() {
        status = 'loading';
        message = 'Consultando estado de la solicitud...';
        await requestActivation(false);
    }

    async function handleActivate() {
        const key = licenseKey.trim();
        if (!key) {
            toast.warning('Ingresa una clave de licencia');
            return;
        }

        status = 'activating';
        message = 'Activando licencia...';

        try {
            const isValid = await LicenseService.VerifyLicense(hwid, key);

            if (isValid) {
                localStorage.setItem('license_key', key);
                status = 'activated';
                message = '¡Licencia activada exitosamente!';
                stopPolling();
                toast.success('✅ Licencia activada correctamente');
                emitEvent('license-updated', {});
                if (onActivationSuccess) onActivationSuccess();
            } else {
                status = 'error';
                message = 'Clave de licencia inválida';
            }
        } catch (err) {
            status = 'error';
            message = 'Error al verificar: ' + (errMessage(err) || 'desconocido');
            console.error('Error verifying activation license:', err);
        }
    }

    function copyHwid() {
        navigator.clipboard.writeText(hwid);
        copied = true;
        setTimeout(() => (copied = false), 2000);
    }
</script>

{#if status === 'loading'}
    <div class="min-h-screen flex flex-col items-center justify-center px-4 bg-[var(--app-canvas)]">
        <div class="w-14 h-14 rounded-full bg-indigo-50 dark:bg-indigo-500/10 flex items-center justify-center border border-indigo-200 dark:border-indigo-500/30">
            <Loader2 class="w-6 h-6 text-indigo-600 dark:text-indigo-400 animate-spin" />
        </div>
        <p class="mt-5 text-slate-600 dark:text-slate-300 text-sm font-medium">{message}</p>
    </div>
{:else}
    <div class="h-screen overflow-y-auto bg-[var(--app-canvas)] text-slate-900 dark:text-slate-100">
        <div class="min-h-screen w-full max-w-md mx-auto flex flex-col justify-center p-4">
            <!-- Brand Header -->
            <div class="text-center mb-8">
                <div
                    class="inline-flex items-center justify-center w-14 h-14 rounded-xl bg-indigo-600 mb-4"
                >
                    <Shield class="w-7 h-7 text-white" />
                </div>
                <h1 class="text-2xl font-semibold text-slate-900 dark:text-slate-100 tracking-tight">GymPro</h1>
                <p class="text-slate-600 dark:text-slate-400 text-sm mt-1">Sistema de Gestión Deportiva</p>
            </div>

            <!-- Activation Card -->
            <div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden">
                <!-- Header -->
                <div class="px-6 py-4 border-b border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/50">
                    <h2 class="text-lg font-semibold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                        <Key class="w-5 h-5 text-indigo-600 dark:text-indigo-400" />
                        Activación de Licencia
                    </h2>
                </div>

                <!-- Body -->
                <div class="p-6 space-y-6">
                    <!-- HWID -->
                    <div>
                        <!-- svelte-ignore a11y_label_has_associated_control -->
                        <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2 flex items-center gap-2">
                            <Fingerprint class="w-4 h-4 text-indigo-600 dark:text-indigo-400" />
                            Identificador del Equipo (HWID)
                        </label>
                        <div class="flex gap-2">
                            <div
                                class="flex-1 px-4 py-2.5 bg-slate-50 dark:bg-slate-950/30 border border-slate-200 dark:border-slate-700 rounded-lg text-sm text-slate-700 dark:text-slate-300 {hwid
                                    ? 'font-mono truncate select-all'
                                    : 'text-slate-500 italic'}"
                            >
                                {hwid || 'No disponible'}
                            </div>
                            <button
                                onclick={copyHwid}
                                disabled={!hwid}
                                class="px-3 py-2.5 bg-white dark:bg-slate-800 hover:bg-slate-50 dark:hover:bg-slate-700 border border-slate-200 dark:border-slate-700 rounded-lg text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white transition-colors disabled:cursor-not-allowed disabled:opacity-50"
                                title="Copiar HWID"
                            >
                                {#if copied}
                                    <CheckCircle2 class="w-4 h-4 text-emerald-400" />
                                {:else}
                                    <Copy class="w-4 h-4" />
                                {/if}
                            </button>
                        </div>
                        {#if hwidQr}
                            <div class="mt-4 flex flex-col items-center gap-2">
                                <img
                                    src={hwidQr}
                                    alt="QR del HWID"
                                    class="w-44 h-44 rounded-lg border border-slate-200 dark:border-slate-700 bg-white p-1"
                                />
                                <p class="text-xs text-slate-500 text-center">
                                    Este equipo se registra solo. La aprobación se hace en Compass Go → Activador → Dispositivos.
                                </p>
                            </div>
                        {/if}
                    </div>

                    <!-- Status: pending -->
                    {#if status === 'pending'}
                        <div class="flex items-start gap-3 p-4 bg-indigo-500/10 border border-indigo-500/25 rounded-xl">
                            <div
                                class="w-10 h-10 rounded-full bg-indigo-500/20 flex items-center justify-center flex-shrink-0"
                            >
                                <Loader2 class="w-5 h-5 text-indigo-400 animate-spin" />
                            </div>
                            <div>
                                <p class="text-indigo-300 font-medium">Esperando aprobación</p>
                                <p class="text-indigo-300/70 text-xs mt-0.5">
                                    Tu solicitud ya llegó a Compass Go. En cuanto se apruebe, GymPro se activará automáticamente en unos segundos.
                                </p>
                            </div>
                        </div>
                    {/if}

                    <!-- Status: activated -->
                    {#if status === 'activated'}
                        <div class="flex items-center gap-3 p-4 bg-emerald-500/10 border border-emerald-500/20 rounded-xl">
                            <div
                                class="w-10 h-10 rounded-full bg-emerald-500/20 flex items-center justify-center flex-shrink-0"
                            >
                                <CheckCircle2 class="w-6 h-6 text-emerald-400" />
                            </div>
                            <div>
                                <p class="text-emerald-300 font-medium">¡Licencia Activada!</p>
                                <p class="text-emerald-400/70 text-xs mt-0.5">El software está listo para usar</p>
                            </div>
                        </div>
                    {/if}

                    <!-- Status: revoked -->
                    {#if status === 'revoked'}
                        <div class="flex items-center gap-3 p-4 bg-rose-50 border border-rose-200 dark:bg-rose-950/30 dark:border-rose-900/50 rounded-xl">
                            <div
                                class="w-10 h-10 rounded-full bg-rose-100 dark:bg-rose-500/20 flex items-center justify-center flex-shrink-0"
                            >
                                <AlertCircle class="w-6 h-6 text-rose-700 dark:text-rose-300" />
                            </div>
                            <div>
                                <p class="text-rose-900 dark:text-rose-200 font-medium">Licencia revocada</p>
                                <p class="text-rose-800 dark:text-rose-300 text-xs mt-0.5">{message}</p>
                            </div>
                        </div>
                    {/if}

                    <!-- Status: error -->
                    {#if status === 'error'}
                        <div class="flex items-center gap-3 p-4 bg-rose-50 border border-rose-200 dark:bg-rose-950/30 dark:border-rose-900/50 rounded-xl">
                            <div
                                class="w-10 h-10 rounded-full bg-rose-100 dark:bg-rose-500/20 flex items-center justify-center flex-shrink-0"
                            >
                                <AlertCircle class="w-6 h-6 text-rose-700 dark:text-rose-300" />
                            </div>
                            <div>
                                <p class="text-rose-900 dark:text-rose-200 font-medium">No se pudo activar</p>
                                <p class="text-rose-800 dark:text-rose-300 text-xs mt-0.5">{message}</p>
                            </div>
                        </div>
                    {/if}

                    <!-- Pending / revoked actions -->
                    {#if status === 'pending' || status === 'revoked'}
                        <button
                            onclick={retryRequest}
                            class="w-full py-3 bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 font-medium rounded-xl transition-colors duration-150 border border-slate-200 dark:border-slate-700 flex items-center justify-center gap-2"
                        >
                            <RefreshCw class="w-4 h-4" />
                            Comprobar ahora
                        </button>
                    {/if}

                    <!-- Manual token fallback -->
                    {#if status !== 'activated'}
                        {#if !showManual}
                            <button
                                onclick={() => (showManual = true)}
                                class="w-full text-center text-xs text-slate-500 hover:text-indigo-400 transition-colors"
                            >
                                ¿Tienes un token de activación? Pégalo manualmente
                            </button>
                        {:else}
                            <div>
                                <!-- svelte-ignore a11y_label_has_associated_control -->
                                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2 flex items-center gap-2">
                                    <Key class="w-4 h-4 text-indigo-600 dark:text-indigo-400" />
                                    Token de Licencia
                                </label>
                                <!-- svelte-ignore a11y_autofocus -->
                                <textarea
                                    bind:value={licenseKey}
                                    onkeydown={(e) => e.key === 'Enter' && (e.metaKey || e.ctrlKey) && handleActivate()}
                                    rows={3}
                                    placeholder="Pega aquí el token generado por Compass Go (Activador)..."
                                    class="w-full px-4 py-3 bg-slate-50 dark:bg-slate-950/30 border border-slate-300 dark:border-slate-700 rounded-xl text-xs text-slate-900 dark:text-slate-100 placeholder-slate-500 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all font-mono break-all resize-none disabled:cursor-not-allowed disabled:opacity-70"
                                    spellcheck="false"
                                    disabled={status === 'activating' || !hwid}
                                ></textarea>
                                <button
                                    onclick={handleActivate}
                                    title="Activar (Ctrl+Enter)"
                                    disabled={status === 'activating' || !hwid || !licenseKey.trim()}
                                    class="mt-3 w-full py-3 {status === 'activating' || !licenseKey.trim()
                                        ? 'bg-slate-300 text-slate-700 dark:bg-slate-700 dark:text-slate-200 cursor-not-allowed'
                                        : 'bg-indigo-600 hover:bg-indigo-700 text-white'} font-semibold rounded-xl transition-colors duration-150 flex items-center justify-center gap-2"
                                >
                                    {#if status === 'activating'}
                                        <Loader2 class="w-5 h-5 animate-spin" />
                                        Activando...
                                    {:else}
                                        <Key class="w-5 h-5" />
                                        Activar con token
                                    {/if}
                                </button>
                            </div>
                        {/if}
                    {/if}

                    <!-- Retry -->
                    {#if status === 'error'}
                        <button
                            onclick={retryInit}
                            class="w-full py-3 bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 font-medium rounded-xl transition-colors duration-150 border border-slate-200 dark:border-slate-700"
                        >
                            Intentar de Nuevo
                        </button>
                    {/if}

                    <!-- Enter system -->
                    {#if status === 'activated'}
                        <button
                            onclick={() => window.location.reload()}
                            class="w-full py-3 bg-emerald-600 hover:bg-emerald-700 text-white font-semibold rounded-xl transition-colors duration-150"
                        >
                            Ingresar al Sistema
                        </button>
                    {/if}
                </div>
            </div>

            <!-- Footer -->
            <p class="text-center text-slate-500 dark:text-slate-400 text-xs mt-6">
                GymPro — Todos los derechos reservados
            </p>
        </div>
    </div>
{/if}
