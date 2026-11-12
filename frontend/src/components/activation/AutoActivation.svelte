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
            toast.error('Error al inicializar: ' + (errMessage(err) || 'desconocido'));
        }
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
                toast.error('❌ Clave de licencia no válida');
            }
        } catch (err) {
            status = 'error';
            message = 'Error al verificar: ' + (errMessage(err) || 'desconocido');
            toast.error('❌ Error al activar: ' + (errMessage(err) || 'desconocido'));
        }
    }

    function copyHwid() {
        navigator.clipboard.writeText(hwid);
        copied = true;
        setTimeout(() => (copied = false), 2000);
    }
</script>

{#if status === 'loading'}
    <div class="flex flex-col items-center justify-center py-24 px-4">
        <div class="relative">
            <div class="absolute inset-0 w-32 h-32 rounded-full bg-indigo-500/20 blur-2xl animate-pulse"></div>
            <div class="relative w-32 h-32 flex items-center justify-center">
                <div
                    class="w-16 h-16 rounded-full bg-gradient-to-br from-indigo-500/20 to-purple-500/20 backdrop-blur flex items-center justify-center border border-indigo-500/30"
                >
                    <Loader2 class="w-8 h-8 text-indigo-400 animate-spin" />
                </div>
            </div>
        </div>
        <p class="mt-8 text-slate-300 text-sm font-medium animate-pulse">{message}</p>
    </div>
{:else}
    <div class="h-screen overflow-y-auto flex flex-col items-center bg-gradient-to-br from-slate-950 via-indigo-950 to-slate-900 p-4">
        <div class="w-full max-w-md my-auto">
            <!-- Brand Header -->
            <div class="text-center mb-8">
                <div
                    class="inline-flex items-center justify-center w-20 h-20 rounded-2xl bg-gradient-to-br from-indigo-500 to-purple-600 shadow-lg shadow-indigo-500/25 mb-4"
                >
                    <Shield class="w-10 h-10 text-white" />
                </div>
                <h1 class="text-3xl font-bold text-white tracking-tight">GymPro</h1>
                <p class="text-slate-400 text-sm mt-1">Sistema de Gestión Deportiva</p>
            </div>

            <!-- Activation Card -->
            <div class="bg-white/5 backdrop-blur-xl rounded-2xl border border-white/10 shadow-xl overflow-hidden">
                <!-- Header -->
                <div class="px-6 py-4 border-b border-white/10 bg-gradient-to-r from-indigo-500/10 to-purple-500/10">
                    <h2 class="text-lg font-semibold text-white flex items-center gap-2">
                        <Key class="w-5 h-5 text-indigo-400" />
                        Activación de Licencia
                    </h2>
                </div>

                <!-- Body -->
                <div class="p-6 space-y-6">
                    <!-- HWID -->
                    <div>
                        <!-- svelte-ignore a11y_label_has_associated_control -->
                        <label class="block text-sm font-medium text-slate-300 mb-2 flex items-center gap-2">
                            <Fingerprint class="w-4 h-4 text-indigo-400" />
                            Identificador del Equipo (HWID)
                        </label>
                        <div class="flex gap-2">
                            <div
                                class="flex-1 px-4 py-2.5 bg-slate-900/50 border border-slate-700/50 rounded-lg text-sm text-slate-300 font-mono truncate select-all"
                            >
                                {hwid}
                            </div>
                            <button
                                onclick={copyHwid}
                                class="px-3 py-2.5 bg-slate-800 hover:bg-slate-700 border border-slate-700/50 rounded-lg text-slate-400 hover:text-white transition-colors"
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
                                    class="w-44 h-44 rounded-lg border border-slate-700/50 bg-white p-1"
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
                        <div class="flex items-center gap-3 p-4 bg-red-500/10 border border-red-500/20 rounded-xl">
                            <div
                                class="w-10 h-10 rounded-full bg-red-500/20 flex items-center justify-center flex-shrink-0"
                            >
                                <AlertCircle class="w-6 h-6 text-red-400" />
                            </div>
                            <div>
                                <p class="text-red-300 font-medium">Error</p>
                                <p class="text-red-400/70 text-xs mt-0.5">{message}</p>
                            </div>
                        </div>
                    {/if}

                    <!-- License Key Input -->
                    {#if status !== 'activated'}
                        <div>
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-sm font-medium text-slate-300 mb-2 flex items-center gap-2">
                                <Key class="w-4 h-4 text-indigo-400" />
                                Clave de Licencia
                            </label>
                            <!-- svelte-ignore a11y_autofocus -->
                            <textarea
                                bind:value={licenseKey}
                                onkeydown={(e) => e.key === 'Enter' && (e.metaKey || e.ctrlKey) && handleActivate()}
                                rows={3}
                                placeholder="Pega aquí el token de activación generado por la app Activator..."
                                class="w-full px-4 py-3 bg-slate-900/50 border border-slate-700/50 rounded-xl text-xs text-white placeholder-slate-500 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all font-mono break-all resize-none"
                                autofocus
                                spellcheck="false"
                                disabled={status === 'activating'}
                            ></textarea>
                            <p class="text-xs text-slate-500 mt-2">
                                Escanéa el QR de arriba con la app Activator para obtener el token y pégalo aquí.
                                La licencia queda vinculada a este equipo.
                            </p>
                        </div>
                    {/if}

                    <!-- Activate Button -->
                    {#if status !== 'activated'}
                        <button
                            onclick={handleActivate}
                            title="Activar (Ctrl+Enter)"
                            disabled={status === 'activating' || !licenseKey.trim()}
                            class="w-full py-3 bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-500 hover:to-purple-500 disabled:from-slate-700 disabled:to-slate-700 disabled:text-slate-400 text-white font-semibold rounded-xl transition-all duration-200 flex items-center justify-center gap-2 shadow-lg shadow-indigo-500/20 disabled:shadow-none"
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
                            class="w-full py-3 bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-500 hover:to-teal-500 text-white font-semibold rounded-xl transition-all duration-200"
                        >
                            Ingresar al Sistema
                        </button>
                    {/if}

                    <!-- Retry -->
                    {#if status === 'error'}
                        <button
                            onclick={() => {
                                status = 'ready';
                                message = 'Ingresa tu clave de licencia';
                                licenseKey = '';
                            }}
                            class="w-full py-3 bg-slate-800 hover:bg-slate-700 text-white font-medium rounded-xl transition-all duration-200 border border-slate-700/50"
                        >
                            Intentar de Nuevo
                        </button>
                    {/if}
                </div>
            </div>

            <!-- Footer -->
            <p class="text-center text-slate-600 text-xs mt-6">
                GymPro v1.1.0 — Todos los derechos reservados
            </p>
        </div>
    </div>
{/if}
