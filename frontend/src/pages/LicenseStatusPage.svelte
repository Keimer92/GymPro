<script lang="ts">
    import { onMount } from 'svelte';
    import {
        RefreshCw,
        Key,
        Shield,
        CircleCheck as CheckCircle2,
        CircleAlert as AlertCircle,
        Clock,
    } from 'lucide-svelte';
    import { toast } from 'svelte-sonner';
    import { LicenseService } from '../../bindings/gympro';
    import { onEvent } from '../lib/events';
    import { isDevActivationActive } from '../lib/activation-bypass';

    let licenseKey = $state<string>('');
    let status = $state<string>('NO ACTIVADA');
    let loading = $state<boolean>(false);
    let lastVerification = $state<string>('');

    const activated = $derived(status === 'ACTIVADA');

    const statusConfig = $derived(
        activated
            ? {
                  bg: 'from-emerald-50 to-green-50 dark:from-emerald-900/20 dark:to-green-900/20',
                  border: 'border-emerald-200 dark:border-emerald-800',
                  badge: 'bg-emerald-100 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-300',
                  iconBg: 'bg-emerald-100 dark:bg-emerald-500/10',
              }
            : {
                  bg: 'from-amber-50 to-yellow-50 dark:from-amber-900/20 dark:to-yellow-900/20',
                  border: 'border-amber-200 dark:border-amber-800',
                  badge: 'bg-amber-100 dark:bg-amber-900/30 text-amber-700 dark:text-amber-300',
                  iconBg: 'bg-amber-100 dark:bg-amber-500/10',
              },
    );

    async function refreshStatus() {
        loading = true;

        const key = licenseKey || localStorage.getItem('license_key') || '';

        if (!key) {
            status = 'NO ACTIVADA';
            loading = false;
            toast.info('Ingresa una clave de licencia para verificar');
            return;
        }

        // Acceso de pruebas (desarrollo): se reconoce como activación plena sin
        // necesidad de verificar una firma externa.
        if (isDevActivationActive()) {
            status = 'ACTIVADA';
            loading = false;
            toast.success('Licencia de pruebas activada');
            lastVerification = new Date().toLocaleString('es-NI');
            return;
        }

        const loadingToast = toast.loading('Verificando licencia...');

        try {
            let hwid = '';
            try {
                hwid = await LicenseService.GetHWID();
            } catch {}

            const isValid = await LicenseService.VerifyLicense(hwid, key);

            if (isValid) {
                status = 'ACTIVADA';
                toast.dismiss(loadingToast);
                toast.success('Licencia verificada correctamente');
            } else {
                status = 'NO ACTIVADA';
                toast.dismiss(loadingToast);
                toast.error('Licencia no válida');
            }
        } catch {
            status = 'NO ACTIVADA';
            toast.dismiss(loadingToast);
            toast.error('Error al verificar licencia');
        }

        loading = false;
        lastVerification = new Date().toLocaleString('es-NI');
    }

    onMount(() => {
        const k = localStorage.getItem('license_key') || '';
        licenseKey = k;
        if (isDevActivationActive()) {
            status = 'ACTIVADA';
        } else if (!k) {
            status = 'NO ACTIVADA';
        }
        loading = false;

        return onEvent('license-updated', () => {
            refreshStatus();
        });
    });
</script>

{#snippet statusIcon()}
    {#if activated}
        <CheckCircle2 size={24} class="text-emerald-600 dark:text-emerald-400" />
    {:else}
        <AlertCircle size={24} class="text-amber-600 dark:text-amber-400" />
    {/if}
{/snippet}

<div class="space-y-6 animate-in fade-in duration-500">
    <div
        class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm"
    >
        <div
            class="p-6 border-b border-slate-200 dark:border-slate-800 bg-gradient-to-r {statusConfig.bg} flex items-center gap-3"
        >
            <div class="p-2 rounded-lg {statusConfig.iconBg}">
                {@render statusIcon()}
            </div>
            <div>
                <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100">Estado de Licencia</h2>
                <p class="text-xs text-slate-500 dark:text-slate-500">Visualiza y gestiona tu licencia activa</p>
            </div>
        </div>

        <div class="p-8">
            <div class="max-w-2xl mx-auto space-y-6">
                <div class="p-6 rounded-xl border {statusConfig.border} bg-slate-50 dark:bg-slate-800/50">
                    <div class="flex items-center gap-2 mb-4">
                        <Key size={18} class="text-indigo-600 dark:text-indigo-400" />
                        <span class="font-semibold text-slate-700 dark:text-slate-300">Clave de Licencia</span>
                    </div>
                    <div class="flex gap-3">
                        <input
                            class="flex-1 px-4 py-2.5 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500 dark:focus:ring-indigo-400"
                            placeholder="Ingresa tu clave de licencia"
                            bind:value={licenseKey}
                        />
                        <button
                            class="px-6 py-2.5 rounded-lg font-medium transition-all flex items-center gap-2 disabled:opacity-50 disabled:cursor-not-allowed {loading
                                ? 'bg-slate-400 dark:bg-slate-600 cursor-not-allowed'
                                : 'bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-700 hover:to-purple-700 text-white shadow-lg hover:shadow-xl hover:-translate-y-0.5 active:translate-y-0'}"
                            onclick={refreshStatus}
                            disabled={loading}
                        >
                            {#if loading}
                                <RefreshCw size={16} class="animate-spin" />
                                Verificando...
                            {:else}
                                <Key size={16} />
                                Verificar
                            {/if}
                        </button>
                    </div>
                </div>

                <div class="p-6 rounded-xl border {statusConfig.border} {statusConfig.bg}">
                    <div class="flex items-center justify-between">
                        <div class="flex items-center gap-3">
                            {@render statusIcon()}
                            <div>
                                <p class="text-sm font-medium text-slate-600 dark:text-slate-400 mb-1">Estado actual</p>
                                <span
                                    class="inline-block px-4 py-2 rounded-full text-sm font-bold {statusConfig.badge}"
                                >
                                    {status}
                                </span>
                            </div>
                        </div>
                        <Shield size={32} class="text-slate-300 dark:text-slate-600 opacity-50" />
                    </div>

                    {#if lastVerification}
                        <div class="mt-4 pt-4 border-t border-slate-200 dark:border-slate-700">
                            <div class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
                                <Clock size={14} />
                                <span>Última verificación: {lastVerification}</span>
                            </div>
                        </div>
                    {/if}
                </div>

                <div
                    class="bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800 rounded-xl p-4"
                >
                    <div class="flex items-start gap-3">
                        <AlertCircle size={18} class="text-amber-600 dark:text-amber-400 flex-shrink-0 mt-0.5" />
                        <div>
                            <p class="text-sm text-amber-700 dark:text-amber-300 font-medium mb-1">Nota importante</p>
                            <p class="text-xs text-amber-600/80 dark:text-amber-400/80">
                                La activación se realiza en la pantalla de Activación del sistema al iniciar el programa.
                            </p>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</div>
