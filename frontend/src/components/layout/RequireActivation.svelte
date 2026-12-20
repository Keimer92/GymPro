<script lang="ts">
    import type { Snippet } from 'svelte';
    import { onMount } from 'svelte';
    import { replace } from 'svelte-spa-router';
    import { LoaderCircle } from 'lucide-svelte';
    import { LicenseService } from '../../../bindings/gympro';
    import { syncActivation } from '../../lib/activation';

    let { children }: { children?: Snippet } = $props();

    // null = verificando, true = activado, false = falta activar
    let activated = $state<boolean | null>(null);

    // En desarrollo se omite el gate para poder recorrer la app sin licencia.
    // Las builds de release siempre verifican la licencia emitida por Compass Go.
    const devBypassGate = import.meta.env.MODE === 'development';

    onMount(() => {
        checkActivation();
    });

    $effect(() => {
        if (activated === false) replace('/activation');
    });

    async function checkActivation() {
        if (devBypassGate) {
            activated = true;
            return;
        }
        try {
            const storedKey = localStorage.getItem('license_key');
            if (!storedKey) {
                activated = false;
                return;
            }

            let hwid = '';
            try {
                hwid = await LicenseService.GetHWID();
            } catch (hwidError) {
                console.warn('HWID no disponible (modo web o plataforma no soportada):', hwidError);
            }

            // Offline: validación del token Ed25519 firmado por Compass Go.
            const offlineOk = await LicenseService.VerifyLicense(hwid, storedKey).catch((invokeError) => {
                console.warn('Backend no disponible (modo web).', invokeError);
                return false;
            });
            activated = offlineOk;

            // Si hay red, comprueba en segundo plano si Compass Go revocó el equipo.
            // Sin conexión la licencia sigue siendo válida (verificación offline).
            if (offlineOk) {
                void syncActivation()
                    .then((res) => {
                        if (res.status === 'revoked') {
                            localStorage.removeItem('license_key');
                            activated = false;
                        }
                    })
                    .catch(() => {});
            }
        } catch (error) {
            console.error('Activation check failed:', error);
            activated = false;
        }
    }
</script>

{#if activated === null}
    <div class="flex h-screen items-center justify-center bg-[var(--app-canvas)] text-slate-900 dark:text-slate-100" role="status" aria-live="polite">
        <div class="flex flex-col items-center gap-4">
            <div class="flex h-12 w-12 items-center justify-center rounded-full border border-indigo-200 bg-indigo-50 dark:border-indigo-500/30 dark:bg-indigo-500/10">
                <LoaderCircle class="h-6 w-6 animate-spin text-indigo-600 dark:text-indigo-400" />
            </div>
            <p class="text-sm font-medium text-slate-600 dark:text-slate-300">Verificando licencia...</p>
        </div>
    </div>
{:else if activated}
    {@render children?.()}
{/if}
