<script lang="ts">
    import { Fingerprint, X, Loader2, CheckCircle, AlertCircle } from 'lucide-svelte';
    import { BiometricService } from '../../bindings/gympro';
    import { app } from '../lib/app-store.svelte';
    import type { SensorMode } from '../lib/app-store.svelte';
    import { errMessage } from '../lib/errors';

    interface Props {
        /** Contrato React: `isOpen`. Con default `true` para que también funcione renderizado condicional. */
        isOpen?: boolean;
        onClose: () => void;
        userId?: string;
        userName?: string;
        onSuccess?: () => void;
        onCapture?: (template: string) => Promise<void>;
        /** Sin prop → usa `app.fingerprintSteps` (default 4). */
        steps?: number;
        /* ---- Contrato ampliado (alias aceptados por otras páginas) ---- */
        memberId?: string;
        memberName?: string;
        /** Modo del sensor mientras el modal está abierto (React siempre usaba 'enrollment'). */
        mode?: SensorMode;
    }

    let {
        isOpen = true,
        onClose,
        userId,
        memberId,
        userName,
        memberName,
        mode = 'enrollment',
        onSuccess,
        onCapture,
        steps,
    }: Props = $props();

    // Native audio synthesizer utilizing Web Audio API for zero-asset premium acoustic feedback
    const playBeep = (type: 'success' | 'error' | 'next' | 'complete') => {
        try {
            const AudioContextClass = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
            if (!AudioContextClass) return;
            const ctx = new AudioContextClass();
            const osc = ctx.createOscillator();
            const gain = ctx.createGain();

            osc.connect(gain);
            gain.connect(ctx.destination);

            const now = ctx.currentTime;

            if (type === 'next') {
                // Clean high pitch double-bip for correct step capture
                osc.frequency.setValueAtTime(987.77, now); // B5 note
                gain.gain.setValueAtTime(0.05, now);
                gain.gain.exponentialRampToValueAtTime(0.001, now + 0.08);
                osc.start(now);
                osc.stop(now + 0.08);
            } else if (type === 'complete') {
                // Arpeggio chord sweep (C5 -> E5 -> G5 -> C6) for enrollment success
                const notes = [523.25, 659.25, 783.99, 1046.5];
                notes.forEach((freq, idx) => {
                    const noteOsc = ctx.createOscillator();
                    const noteGain = ctx.createGain();
                    noteOsc.connect(noteGain);
                    noteGain.connect(ctx.destination);
                    noteOsc.frequency.setValueAtTime(freq, now + idx * 0.08);
                    noteGain.gain.setValueAtTime(0.06, now + idx * 0.08);
                    noteGain.gain.exponentialRampToValueAtTime(0.001, now + idx * 0.08 + 0.15);
                    noteOsc.start(now + idx * 0.08);
                    noteOsc.stop(now + idx * 0.08 + 0.15);
                });
            } else if (type === 'error') {
                // Deep warning buzz
                osc.type = 'triangle';
                osc.frequency.setValueAtTime(140, now);
                gain.gain.setValueAtTime(0.12, now);
                gain.gain.exponentialRampToValueAtTime(0.001, now + 0.25);
                osc.start(now);
                osc.stop(now + 0.25);
            }
        } catch (e) {
            console.warn('Web Audio Context audio play failed or was blocked by gesture:', e);
        }
    };

    const sleep = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));

    let status = $state<'idle' | 'scanning' | 'success' | 'error' | 'preparing'>('idle');
    let message = $state('Coloca tu dedo en el lector');
    let step = $state(0);
    let templates = $state<string[]>([]);
    let currentImage = $state<string | null>(null);
    let isStopping = $state(true);
    let shouldStart = $state(false);

    // El paso es el de la sesión; se lee una sola vez por intento igual que en React
    const maxSteps = $derived(steps ?? app.fingerprintSteps ?? 4);
    const targetId = $derived(userId ?? memberId);
    const displayUserName = $derived(memberName ?? userName ?? 'Cliente');

    // Cancelación: evita que el bucle de captura siga vivo tras cerrar el modal
    let sessionActive = false;
    let autoCloseTimer: ReturnType<typeof setTimeout> | null = null;

    // Initial setup and release of background USB scanner context
    $effect(() => {
        if (!isOpen) return;

        sessionActive = true;
        app.setSensorMode(mode);
        currentImage = null;
        step = 0;
        templates = [];
        status = 'preparing';
        isStopping = true;
        shouldStart = false;
        message = 'Liberando sensor para el registro...';

        const stopScan = async () => {
            try {
                await BiometricService.StopBackgroundScan();
                // Sleep to guarantee OS native driver channel release
                await sleep(800);
                if (!sessionActive) return;
                isStopping = false;
                status = 'idle';
                message = 'Coloca tu dedo en el lector';
                shouldStart = true; // Automatically trigger scan flow hands-free!
            } catch (err) {
                console.error('Error releasing biometric sensor:', errMessage(err));
                if (!sessionActive) return;
                isStopping = false;
                status = 'idle';
                shouldStart = true; // Retry anyway
            }
        };

        void stopScan();

        return () => {
            sessionActive = false;
            if (autoCloseTimer) {
                clearTimeout(autoCloseTimer);
                autoCloseTimer = null;
            }
            console.log('FP_MODAL_CLEANUP: Re-enabling attendance polling...');
            app.setSensorMode('attendance');
            currentImage = null;
            BiometricService.StartBackgroundScan().catch((err) => {
                console.error('FP_MODAL_CLEANUP ERROR: Failed to restart scan:', errMessage(err));
            });
        };
    });

    // Automatically trigger enrollment scan when scanner is released
    $effect(() => {
        if (shouldStart && status === 'idle') {
            shouldStart = false;
            void startEnrollment();
        }
    });

    async function startEnrollment() {
        status = 'scanning';
        message = 'Preparando lector... Por favor espera';

        try {
            await BiometricService.StopBackgroundScan().catch(() => {});
            await sleep(300);
            if (!sessionActive) return;

            const localTemplates: string[] = [];
            const totalSteps = maxSteps;

            if (step === 0) {
                templates = [];
                currentImage = null;
            }

            // Loop to request captures
            for (let i = step; i < totalSteps; i++) {
                if (!sessionActive) return;

                if (totalSteps > 1) {
                    message = `Paso ${i + 1} de ${totalSteps}: Coloca tu dedo en el lector`;
                } else {
                    message = 'Coloca tu dedo en el lector';
                }
                status = 'scanning';

                // 1. Capture biometric FID template and raw preview
                const captured = await BiometricService.StartFingerprintCapture();
                if (!sessionActive) return;
                if (!captured) throw new Error('Error al leer huella. Inténtalo de nuevo.');

                // Load live preview image
                currentImage = captured.image;

                const template = captured.fid;
                localTemplates.push(template);
                templates = [...templates, template];

                // Progress counter (1-indexed for screen)
                step = i + 1;

                // If we need more steps, signal acoustic confirmation and snappy 1000ms delay to lift finger
                if (i < totalSteps - 1) {
                    playBeep('next');
                    message = '¡Dedo capturado! Levántalo por favor...';
                    await sleep(1000);
                    if (!sessionActive) return;
                    currentImage = null; // Clear preview for next scan
                } else {
                    // Final step captured successfully!
                    playBeep('complete');
                    status = 'success';
                    message = totalSteps > 1 ? 'Fusionando capturas biométricas...' : 'Registrando huella...';

                    let finalTemplate = template;

                    // Fusion process (Option A)
                    if (totalSteps > 1) {
                        try {
                            finalTemplate = await BiometricService.FuseEnrollmentTemplates(localTemplates);
                            if (!sessionActive) return;
                            message = '¡Fusión e inscripción exitosa!';
                        } catch (fuseErr) {
                            console.warn('Biome_Fusion failed, utilizing backup template:', errMessage(fuseErr));
                            // Fallback to the last successful capture as backup
                        }
                    }

                    // 2. Register template with DB/Backend
                    if (onCapture) {
                        await onCapture(finalTemplate);
                    } else if (targetId) {
                        await BiometricService.RegisterFingerprint({
                            user_id: targetId,
                            template_data: finalTemplate,
                        });
                    } else {
                        throw new Error('Missing parameters for registration');
                    }
                    if (!sessionActive) return;

                    onSuccess?.();

                    // Auto-close modal after success message display
                    autoCloseTimer = setTimeout(() => {
                        autoCloseTimer = null;
                        if (!sessionActive) return;
                        onClose();
                        step = 0;
                        templates = [];
                        status = 'idle';
                        currentImage = null;
                    }, 2000);
                    return;
                }
            }
        } catch (error) {
            if (!sessionActive) return;
            playBeep('error');
            console.error('Biometric registration error:', error);
            status = 'error';
            const raw = errMessage(error);
            const errorMsg = raw && raw !== 'undefined' && raw !== '[object Object]' ? raw : 'Error al leer huella. Inténtalo de nuevo.';
            message = errorMsg.length > 50 ? errorMsg.substring(0, 47) + '...' : errorMsg;
            currentImage = null;
        }
    }

    function handleBegin() {
        if (status === 'preparing') return;
        step = 0;
        templates = [];
        void startEnrollment();
    }
</script>

{#if isOpen}
    <div class="fixed inset-0 bg-slate-950/80 flex items-center justify-center z-[100] p-4 backdrop-blur-md animate-in fade-in duration-300">
        <!-- Main Premium Card -->
        <div class="relative bg-gradient-to-b from-slate-900 via-slate-950 to-indigo-950/30 border border-slate-800/80 w-full max-w-md p-8 shadow-2xl rounded-3xl overflow-hidden animate-in zoom-in-95 duration-200">
            <!-- Glow bar -->
            <div class="absolute top-0 inset-x-0 h-[3px] bg-gradient-to-r from-transparent via-indigo-500 to-transparent opacity-60"></div>

            <!-- Modal Header -->
            <div class="flex justify-between items-center mb-6 relative z-10">
                <h3 class="text-xl font-black text-white flex items-center gap-2.5 tracking-tight">
                    <div class="w-9 h-9 rounded-xl bg-indigo-500/10 border border-indigo-500/20 text-indigo-400 flex items-center justify-center">
                        <Fingerprint size={20} class={status === 'scanning' ? 'animate-pulse' : ''} />
                    </div>
                    Registro Biométrico
                </h3>
                <button
                    type="button"
                    onclick={() => onClose()}
                    class="w-8 h-8 rounded-full bg-slate-800/50 hover:bg-slate-800 text-slate-400 hover:text-white transition-all flex items-center justify-center border border-slate-700/50"
                >
                    <X size={16} />
                </button>
            </div>

            <!-- Body Content -->
            <div class="text-center py-4 relative z-10">
                <!-- Visual Progress Steps (Option A indicator) -->
                <div class="flex justify-center gap-2 mb-8">
                    {#each Array.from({ length: maxSteps }, (_, idx) => idx) as idx (idx)}
                        <div class="relative flex flex-col items-center">
                            <div
                                class="h-2.5 rounded-full transition-all duration-300 {idx < step
                                    ? 'w-9 bg-emerald-500 shadow-md shadow-emerald-500/30'
                                    : idx === step && status === 'scanning'
                                        ? 'w-9 bg-indigo-500 animate-pulse'
                                        : 'w-7 bg-slate-800 border border-slate-700/50'}"></div>
                            <span
                                class="text-[9px] font-black mt-1.5 transition-colors {idx < step
                                    ? 'text-emerald-500'
                                    : idx === step && status === 'scanning'
                                        ? 'text-indigo-400'
                                        : 'text-slate-600'}"
                            >
                                P{idx + 1}
                            </span>
                        </div>
                    {/each}
                </div>

                <!-- Sensor Scanning Hub with ripples -->
                <div class="mb-8 relative flex justify-center items-center h-32">
                    {#if status === 'scanning'}
                        <!-- Dynamic visual ripples -->
                        <div class="absolute w-28 h-28 rounded-full border border-indigo-500/20 animate-ping duration-1000 pointer-events-none"></div>
                        <div class="absolute w-36 h-36 rounded-full border border-indigo-500/5 animate-pulse duration-700 pointer-events-none"></div>
                    {/if}

                    <div
                        class="w-28 h-28 rounded-full flex items-center justify-center border-4 transition-all duration-500 overflow-hidden relative shadow-lg {status === 'scanning'
                            ? 'border-indigo-500/80 bg-indigo-950/40 shadow-indigo-500/10'
                            : status === 'success'
                                ? 'border-emerald-500 bg-emerald-950/40 shadow-emerald-500/10'
                                : status === 'error'
                                    ? 'border-rose-500 bg-rose-950/40 shadow-rose-500/10'
                                    : 'border-slate-800 bg-slate-900 shadow-inner'}"
                    >
                        {#if currentImage}
                            <img
                                src="data:image/bmp;base64,{currentImage}"
                                alt="Huella capturada"
                                class="w-full h-full object-cover opacity-90 scale-[1.05]"
                            />
                        {:else if status === 'scanning'}
                            <Fingerprint size={56} class="text-indigo-400 animate-pulse" />
                        {:else if status === 'success'}
                            <CheckCircle size={56} class="text-emerald-400 animate-bounce" />
                        {:else if status === 'error'}
                            <AlertCircle size={56} class="text-rose-400" />
                        {:else}
                            <Fingerprint size={56} class="text-slate-700" />
                        {/if}
                    </div>
                </div>

                <!-- Client Name & Interactive Subtitle -->
                <h4 class="text-xl font-bold text-white mb-2 tracking-tight">
                    {displayUserName}
                </h4>

                <!-- Dynamic state instruction message -->
                <div class="min-h-[50px] flex items-center justify-center px-4 mb-6">
                    <p
                        class="text-sm font-semibold transition-colors duration-300 {status === 'error'
                            ? 'text-rose-400 bg-rose-500/5 px-4 py-2.5 rounded-2xl border border-rose-500/10'
                            : status === 'success'
                                ? 'text-emerald-400'
                                : status === 'preparing'
                                    ? 'text-indigo-400'
                                    : 'text-slate-300'}"
                    >
                        {message}
                    </p>
                </div>

                <!-- Actions Hub -->
                <div class="flex gap-3 justify-center">
                    <button
                        type="button"
                        onclick={() => onClose()}
                        class="px-5 py-2.5 bg-slate-900 hover:bg-slate-850 text-slate-400 hover:text-white rounded-xl transition-all font-bold text-xs border border-slate-800/80 shadow-md"
                    >
                        Cancelar
                    </button>

                    {#if status === 'idle' || status === 'error' || status === 'preparing'}
                        <button
                            type="button"
                            onclick={handleBegin}
                            disabled={status === 'preparing'}
                            class="px-6 py-2.5 rounded-xl shadow-lg font-bold text-xs flex items-center gap-2 transition-all active:scale-[0.98] {status === 'preparing'
                                ? 'bg-slate-850 text-slate-650 cursor-not-allowed opacity-60'
                                : 'bg-indigo-600 hover:bg-indigo-700 text-white shadow-indigo-600/10'}"
                        >
                            {#if status === 'preparing'}
                                <Loader2 size={14} class="animate-spin text-slate-500" />
                                Iniciando lector...
                            {:else}
                                {status === 'error' ? 'Reintentar Registro' : 'Comenzar Registro'}
                                <Fingerprint size={14} />
                            {/if}
                        </button>
                    {/if}
                </div>
            </div>

            <!-- Modal Footer Info -->
            <div class="mt-6 pt-4 border-t border-slate-900/60 text-center relative z-10 flex items-center justify-center gap-2">
                <span class="w-1.5 h-1.5 rounded-full bg-indigo-500 animate-pulse"></span>
                <p class="text-[10px] font-black uppercase tracking-wider text-slate-500">
                    DigitalPersona U.are.U 4500
                </p>
            </div>
        </div>
    </div>
{/if}
