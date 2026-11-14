<script lang="ts">
    import { Search, X } from 'lucide-svelte';
    import { scale, fade } from 'svelte/transition';

    type Props = {
        value?: string;
        placeholder?: string;
        side?: 'left' | 'right';
        onfocus?: () => void;
        onblur?: () => void;
        oninput?: (value: string) => void;
    };

    let {
        value = $bindable(''),
        placeholder = 'Buscar...',
        side = 'right',
        onfocus,
        onblur,
        oninput,
    }: Props = $props();

    let expanded = $state(false);
    let inputEl = $state<HTMLInputElement>();

    // El input crece automáticamente con el texto (ancho por caracteres).
    const sizeValue = $derived(Math.max(value?.length ?? 0, placeholder.length) + 1);

    // Overlay siempre fuera del flujo; 'right' crece hacia la derecha (por
    // defecto) y 'left' hacia la izquierda (para buscadores a la derecha).
    const overlayStyle = $derived(
        side === 'left'
            ? 'transform-origin: top right; position: absolute; right: 0; top: 0; z-index: 50;'
            : 'transform-origin: top left; position: absolute; left: 0; top: 0; z-index: 50;'
    );

    function toggle() {
        expanded = !expanded;
        if (expanded) {
            queueMicrotask(() => {
                inputEl?.focus();
                inputEl?.select();
            });
        }
    }

    function handleBlur() {
        // Si hay texto, se queda expandido para no perder el filtro; si está
        // vacío, colapsa de nuevo a la lupa.
        if (!value) expanded = false;
        onblur?.();
    }

    function handleInput(e: Event) {
        value = (e.currentTarget as HTMLInputElement).value;
        oninput?.(value);
    }

    function clear() {
        value = '';
        oninput?.('');
        queueMicrotask(() => inputEl?.focus());
    }
</script>

<!-- Tono distintivo índigo + animación de entrada/salida al expandirse. -->
<!-- Overlay: al expandirse flota por encima de la página y no empuja a los
     elementos vecinos (position: absolute respecto al wrapper relative). -->
<div class="relative flex items-center shrink-0">
    {#if expanded}
        <div
            in:scale={{ start: 0.92, opacity: 0, duration: 160 }}
            out:scale={{ start: 0.92, opacity: 0, duration: 120 }}
            style={overlayStyle}
            class="flex items-center gap-1.5 bg-slate-900 border border-indigo-500/60 rounded-lg pl-2 pr-1 py-1.5 shadow-2xl shadow-indigo-900/50 ring-1 ring-indigo-500/20 transition-colors focus-within:border-indigo-400 focus-within:ring-indigo-400/50"
        >
            <Search size={16} class="text-indigo-400 shrink-0" />
            <input
                bind:this={inputEl}
                {value}
                {placeholder}
                size={sizeValue}
                oninput={handleInput}
                onfocus={() => onfocus?.()}
                onblur={handleBlur}
                class="bg-transparent text-slate-100 text-sm outline-none border-none p-0 m-0 min-w-[60px] placeholder:text-slate-500"
            />
            {#if value}
                <button
                    type="button"
                    onclick={clear}
                    class="shrink-0 p-0.5 rounded-full bg-slate-800 hover:bg-rose-500/20 text-slate-400 hover:text-rose-300 transition-colors"
                    aria-label="Limpiar"
                    title="Limpiar"
                >
                    <X size={14} />
                </button>
            {/if}
        </div>
    {:else}
        <button
            type="button"
            in:fade={{ duration: 120 }}
            out:fade={{ duration: 120 }}
            onclick={toggle}
            {placeholder}
            aria-label="Buscar"
            title="Buscar"
            class="p-2 rounded-lg text-slate-300 hover:bg-indigo-500/15 hover:text-indigo-300 border border-indigo-500/30 hover:border-indigo-500/60 shadow-lg shadow-indigo-500/25 hover:shadow-indigo-500/60 transition-all"
        >
            <Search size={18} class="drop-shadow-[0_0_6px_rgba(99,102,241,0.5)]" />
        </button>
    {/if}
</div>
