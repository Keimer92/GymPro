<script lang="ts">
    import { ChevronDown, Phone } from 'lucide-svelte';
    import { COUNTRIES, flagUrl, type Country } from '../../lib/countries';

    interface Props {
        country: Country;
        local: string;
        onCountryChange: (country: Country) => void;
        onLocalInput: (local: string) => void;
        placeholder?: string;
    }

    let { country, local, onCountryChange, onLocalInput, placeholder = 'Ej: 8888 8888' }: Props = $props();

    let open = $state(false);
    let triggerEl = $state<HTMLButtonElement | undefined>(undefined);
    let pickerPos = $state({ top: 0, left: 0, width: 230, maxHeight: 260, flipped: false });

    function positionPicker() {
        if (!triggerEl) return;
        const margin = 12;
        const rect = triggerEl.getBoundingClientRect();
        const width = Math.max(230, rect.width);
        const estimatedHeight = 280;
        let top = rect.bottom + 4;
        let flipped = false;
        if (top + estimatedHeight > window.innerHeight - margin) {
            top = Math.max(margin, rect.top - estimatedHeight - 4);
            flipped = true;
        }
        pickerPos = {
            top,
            left: Math.max(margin, Math.min(rect.left, window.innerWidth - width - margin)),
            width,
            maxHeight: Math.max(160, window.innerHeight - top - margin),
            flipped,
        };
    }

    function toggle() {
        open = !open;
        if (open) requestAnimationFrame(positionPicker);
    }

    function select(c: Country) {
        onCountryChange(c);
        open = false;
    }

    $effect(() => {
        if (!open) return;
        const onResize = () => positionPicker();
        window.addEventListener('resize', onResize);
        return () => window.removeEventListener('resize', onResize);
    });
</script>

<div class="flex items-start gap-2">
    <div class="relative shrink-0">
        <button
            type="button"
            bind:this={triggerEl}
            onclick={toggle}
            class="h-[38px] px-2.5 flex items-center gap-1.5 bg-slate-800 border border-slate-700 rounded-lg text-slate-200 hover:border-slate-500 focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-colors"
            title="Seleccionar país"
            aria-label="Seleccionar país"
            aria-expanded={open}
        >
            <img src={flagUrl(country)} alt={country.name} class="w-5 h-3.5 object-cover rounded-[2px]" />
            <span class="text-sm font-semibold">{country.dial}</span>
            <ChevronDown size={14} class="text-slate-400" />
        </button>

        {#if open}
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div class="fixed inset-0 z-[70]" onclick={() => (open = false)}></div>
            <div
                class="fixed z-[80] bg-slate-900 border border-slate-700 rounded-xl shadow-2xl overflow-y-auto custom-scrollbar p-1"
                style="top: {pickerPos.top}px; left: {pickerPos.left}px; width: {pickerPos.width}px; max-height: {pickerPos.maxHeight}px;"
            >
                {#each COUNTRIES as c (c.iso)}
                    {@const selected = c.iso === country.iso && c.dial === country.dial}
                    <button
                        type="button"
                        onclick={() => select(c)}
                        class="w-full flex items-center gap-2.5 px-2.5 py-2 rounded-lg text-left text-xs transition-colors {selected
                            ? 'bg-indigo-500/20 text-indigo-200'
                            : 'text-slate-300 hover:bg-slate-800'}"
                    >
                        <img src={flagUrl(c)} alt="" class="w-5 h-3.5 object-cover rounded-[2px] shrink-0" />
                        <span class="flex-1 truncate">{c.name}</span>
                        <span class="text-slate-400 font-semibold">{c.dial}</span>
                    </button>
                {/each}
            </div>
        {/if}
    </div>

    <div class="relative flex-1 min-w-0">
        <Phone size={18} class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
        <input
            type="tel"
            id="phone"
            name="phone"
            value={local}
            oninput={(e) => onLocalInput((e.currentTarget as HTMLInputElement).value)}
            inputmode="tel"
            class="w-full pl-10 pr-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-slate-200 focus:outline-none focus:ring-1 focus:ring-indigo-500"
            {placeholder}
        />
    </div>
</div>
