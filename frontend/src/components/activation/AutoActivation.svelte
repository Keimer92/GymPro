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
    } from 'lucide-svelte';
    import { toast } from 'svelte-sonner';
    // El paquete `qrcode` no trae tipos; TS lo resuelve como JS (allowJs).
    import QRCode from 'qrcode';
    import { LicenseService } from '../../../bindings/gympro';
    import { errMessage } from '../../lib/errors';
    import { emitEvent } from '../../lib/events';
    import { isDevActivationActive } from '../../lib/activation-bypass';

    let { onActivationSuccess }: { onActivationSuccess?: () => void } = $props();

    let hwid = $state<string>('');
    let hwidQr = $state<string>('');
    let copied = $state(false);
    let licenseKey = $state('');
    let status = $state<'loading' | 'ready' | 'activating' | 'activated' | 'error'>('loading');
    let message = $state('Verificando estado...');

    onMount(() => {
        init();
    });

    async function init() {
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

            // Acceso de pruebas (desarrollo): el programa ya está "full activado".
            if (isDevActivationActive()) {
                status = 'activated';
                message = 'Licencia de pruebas activada';
                if (onActivationSuccess) onActivationSuccess();
                return;
            }

            const deviceHwid = await LicenseService.GetHWID();
            hwid = deviceHwid;
            try {
                hwidQr = await QRCode.toDataURL(deviceHwid, { width: 180, margin: 1 });
            } catch (qrErr) {
                console.warn('No se pudo generar el QR del HWID:', qrErr);
            }
            status = 'ready';
            message = 'Ingresa tu clave de licencia';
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
        message = 'Verificando el identificador de este equipo...';
        status = 'loading';
        await init();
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
                                <p class="text-xs text-slate-500">
                                    Escanea este código con la app activadora para obtener el HWID
                                </p>
                            </div>
                        {/if}
                    </div>

                    <!-- Status indicator -->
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

                    {#if status === 'error'}
                        <div class="flex items-center gap-3 p-4 bg-rose-50 border border-rose-200 dark:bg-rose-950/30 dark:border-rose-900/50 rounded-xl">
                            <div
                                class="w-10 h-10 rounded-full bg-rose-100 dark:bg-rose-500/20 flex items-center justify-center flex-shrink-0"
                            >
                                <AlertCircle class="w-6 h-6 text-rose-700 dark:text-rose-300" />
                            </div>
                            <div>
                                <p class="text-rose-900 dark:text-rose-200 font-medium">Error</p>
                                <p class="text-rose-800 dark:text-rose-300 text-xs mt-0.5">{message}</p>
                            </div>
                        </div>
                    {/if}

                    <!-- License Key Input -->
                    {#if status !== 'activated'}
                        <div>
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-2 flex items-center gap-2">
                                <Key class="w-4 h-4 text-indigo-600 dark:text-indigo-400" />
                                Clave de Licencia
                            </label>
                            <!-- svelte-ignore a11y_autofocus -->
                            <textarea
                                bind:value={licenseKey}
                                onkeydown={(e) => e.key === 'Enter' && (e.metaKey || e.ctrlKey) && handleActivate()}
                                rows={3}
                                placeholder={hwid
                                    ? 'Pega aquí el token de activación generado por la app Activator...'
                                    : 'Se habilitará al obtener el identificador del equipo.'}
                                class="w-full px-4 py-3 bg-slate-50 dark:bg-slate-950/30 border border-slate-300 dark:border-slate-700 rounded-xl text-xs text-slate-900 dark:text-slate-100 placeholder-slate-500 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all font-mono break-all resize-none disabled:cursor-not-allowed disabled:opacity-70"
                                autofocus
                                spellcheck="false"
                                disabled={status === 'activating' || !hwid}
                            ></textarea>
                            <p class="text-xs text-slate-500 mt-2">
                                {#if hwidQr}
                                    Escanea el QR con la app Activator para obtener el token y pégalo aquí. La licencia queda vinculada a este equipo.
                                {:else if hwid}
                                    No se pudo generar el QR. Copia el HWID y obtén el token desde la app Activator.
                                {:else}
                                    No se pudo obtener el identificador de este equipo. Pulsa «Intentar de Nuevo» para volver a intentarlo.
                                {/if}
                            </p>
                        </div>
                    {/if}

                    <!-- Activate Button -->
                    {#if status !== 'activated'}
                        <button
                            onclick={handleActivate}
                            title="Activar (Ctrl+Enter)"
                            disabled={status === 'activating' || !hwid || !licenseKey.trim()}
                            class="w-full py-3 {status === 'activating' || !licenseKey.trim()
                                ? 'bg-slate-300 text-slate-700 dark:bg-slate-700 dark:text-slate-200 cursor-not-allowed'
                                : 'bg-indigo-600 hover:bg-indigo-700 text-white'} font-semibold rounded-xl transition-colors duration-150 flex items-center justify-center gap-2"
                        >
                            {#if status === 'activating'}
                                <Loader2 class="w-5 h-5 animate-spin" />
                                Activando...
                            {:else}
                                <Key class="w-5 h-5" />
                                Activar Licencia
                            {/if}
                        </button>
                    {/if}

                    <!-- Reactivate -->
                    {#if status === 'activated'}
                        <button
                            onclick={() => window.location.reload()}
                            class="w-full py-3 bg-emerald-600 hover:bg-emerald-700 text-white font-semibold rounded-xl transition-colors duration-150"
                        >
                            Ingresar al Sistema
                        </button>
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
                </div>
            </div>

            <!-- Footer -->
            <p class="text-center text-slate-500 dark:text-slate-400 text-xs mt-6">
                GymPro v1.1.0 — Todos los derechos reservados
            </p>
        </div>
    </div>
{/if}
