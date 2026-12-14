<script lang="ts">
    import { Search, X } from 'lucide-svelte';

    type Props = {
        value?: string;
        placeholder?: string;
        onfocus?: () => void;
        onblur?: () => void;
        oninput?: (value: string) => void;
    };

    let { value = $bindable(''), placeholder = 'Buscar...', onfocus, onblur, oninput }: Props = $props();

    let expanded = $state(false);
    let inputEl = $state<HTMLInputElement>();

    function open() {
        expanded = true;
        queueMicrotask(() => {
            inputEl?.focus();
            inputEl?.select();
        });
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

    function handleKeydown(e: KeyboardEvent) {
        if (e.key === 'Escape' && !value) {
            expanded = false;
            onblur?.();
        }
    }

    function clear() {
        value = '';
        oninput?.('');
        queueMicrotask(() => inputEl?.focus());
    }
</script>

<!-- Se expande dentro de su propia fila: el contenedor crece de ancho y empuja
     a los elementos vecinos en lugar de flotar por encima de la página. -->
<div
    class="flex h-10 shrink-0 items-center overflow-hidden rounded-xl border transition-all duration-200 ease-out {expanded
        ? 'w-56 gap-2 border-indigo-500/60 bg-slate-900 pl-3 pr-1.5 sm:w-72'
        : 'w-10 justify-center border-slate-700 bg-slate-800/60 hover:border-indigo-500/60 hover:bg-indigo-500/15'}"
>
    {#if expanded}
        <Search size={16} class="shrink-0 text-indigo-400" />
        <input
            bind:this={inputEl}
            {value}
            {placeholder}
            oninput={handleInput}
            onfocus={() => onfocus?.()}
            onblur={handleBlur}
            onkeydown={handleKeydown}
            class="min-w-0 flex-1 bg-transparent p-0 text-sm text-slate-100 outline-none placeholder:text-slate-500"
        />
        {#if value}
            <button
                type="button"
                onclick={clear}
                class="shrink-0 rounded-full bg-slate-800 p-0.5 text-slate-400 transition-colors hover:bg-rose-500/20 hover:text-rose-300"
                aria-label="Limpiar"
                title="Limpiar"
            >
                <X size={14} />
            </button>
        {/if}
    {:else}
        <button
            type="button"
            onclick={open}
            aria-label="Buscar"
            title="Buscar"
            class="flex h-full w-full items-center justify-center text-slate-300 transition-colors hover:text-indigo-300"
        >
            <Search size={18} />
        </button>
    {/if}
</div>
