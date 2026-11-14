<script lang="ts">
    import { Search, X } from 'lucide-svelte';

    type Props = {
        value?: string;
        placeholder?: string;
        onfocus?: () => void;
        onblur?: () => void;
        oninput?: (value: string) => void;
    };

    let {
        value = $bindable(''),
        placeholder = 'Buscar...',
        onfocus,
        onblur,
        oninput,
    }: Props = $props();

    let expanded = $state(false);
    let inputEl = $state<HTMLInputElement>();

    // El input crece automáticamente con el texto (ancho por caracteres).
    const sizeValue = $derived(Math.max(value?.length ?? 0, placeholder.length) + 1);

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

<div class="flex items-center shrink-0">
    {#if expanded}
        <div
            class="flex items-center gap-1.5 bg-slate-900 border border-slate-700 rounded-lg pl-2 pr-1 py-1.5 shadow-lg shadow-black/30"
        >
            <Search size={16} class="text-slate-400 shrink-0" />
            <input
                bind:this={inputEl}
                {value}
                {placeholder}
                size={sizeValue}
                oninput={handleInput}
                onfocus={() => onfocus?.()}
                onblur={handleBlur}
                class="bg-transparent text-slate-200 text-sm outline-none border-none p-0 m-0 min-w-[60px]"
            />
            {#if value}
                <button type="button" onclick={clear} class="shrink-0 p-0.5 rounded hover:bg-slate-700" aria-label="Limpiar">
                    <X size={14} class="text-slate-400 hover:text-slate-200" />
                </button>
            {/if}
        </div>
    {:else}
        <button
            type="button"
            onclick={toggle}
            {placeholder}
            aria-label="Buscar"
            title="Buscar"
            class="p-2 rounded-lg text-slate-300 hover:bg-slate-700 hover:text-white transition-colors"
        >
            <Search size={18} />
        </button>
    {/if}
</div>
