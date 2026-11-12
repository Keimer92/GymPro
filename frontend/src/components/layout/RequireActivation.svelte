<script lang="ts">
    import type { Snippet } from 'svelte';
    import { onMount } from 'svelte';
    import { replace } from 'svelte-spa-router';
    import { LicenseService } from '../../../bindings/gympro';
    import { devActivationTestEnabled, hasDevActivationBypass } from '../../lib/dev-activation';

    let { children }: { children?: Snippet } = $props();

    // null = verificando, true = activado, false = falta activar
    let activated = $state<boolean | null>(null);

    // En desarrollo se omite el gate salvo cuando se prueba el flujo de activación.
    const devBypassGate = import.meta.env.MODE === 'development' && !devActivationTestEnabled;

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
            if (hasDevActivationBypass()) {
                activated = true;
                return;
            }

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

            // Offline: validación del token firmado por el Activator
            const offlineOk = await LicenseService.VerifyLicense(hwid, storedKey).catch((invokeError) => {
                console.warn('Backend no disponible (modo web).', invokeError);
                return false;
            });
            activated = offlineOk;
        } catch (error) {
            console.error('Activation check failed:', error);
            activated = false;
        }
    }
</script>

{#if activated === null}
    <div class="flex h-screen items-center justify-center bg-gradient-to-br from-slate-950 via-indigo-950 to-slate-900">
        <div class="flex flex-col items-center gap-6">
            <!-- Animated rings -->
            <div class="relative">
                <!-- Glow -->
                <div class="absolute inset-0 w-24 h-24 rounded-full bg-indigo-500/20 blur-2xl animate-pulse"></div>

                <!-- Outer ring -->
                <div class="relative w-24 h-24">
                    <div
                        class="absolute inset-0 rounded-full border-4 border-transparent border-t-indigo-500 border-r-indigo-400 animate-spin"
                        style="animation-duration: 1.2s"
                    ></div>
                    <!-- Middle ring -->
                    <div
                        class="absolute inset-2 rounded-full border-4 border-transparent border-b-purple-500 border-l-purple-400 animate-spin"
                        style="animation-duration: 1.8s; animation-direction: reverse"
                    ></div>
                    <!-- Inner ring -->
                    <div
                        class="absolute inset-4 rounded-full border-4 border-transparent border-t-emerald-500 border-r-emerald-400 animate-spin"
                        style="animation-duration: 0.8s"
                    ></div>
                    <!-- Center -->
                    <div class="absolute inset-0 flex items-center justify-center">
                        <div class="w-10 h-10 rounded-full bg-indigo-500/20 backdrop-blur flex items-center justify-center border border-indigo-500/30">
                            <svg class="w-5 h-5 text-indigo-400 animate-pulse" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                <path
                                    stroke-linecap="round"
                                    stroke-linejoin="round"
                                    stroke-width="2"
                                    d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"
                                />
                            </svg>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Text -->
            <div class="text-center">
                <p class="text-indigo-300 text-sm font-medium animate-pulse tracking-wide">Verificando licencia...</p>
                <div class="flex gap-1.5 mt-3 justify-center">
                    <div class="w-1.5 h-1.5 rounded-full bg-indigo-500 animate-bounce" style="animation-delay: 0ms"></div>
                    <div class="w-1.5 h-1.5 rounded-full bg-purple-500 animate-bounce" style="animation-delay: 150ms"></div>
                    <div class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-bounce" style="animation-delay: 300ms"></div>
                </div>
            </div>
        </div>
    </div>
{:else if activated}
    {@render children?.()}
{/if}
