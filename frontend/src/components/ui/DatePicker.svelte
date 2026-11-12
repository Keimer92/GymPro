<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import {
        addMonths,
        eachDayOfInterval,
        endOfMonth,
        endOfWeek,
        format,
        isSameDay,
        isSameMonth,
        isValid,
        parseISO,
        setMonth,
        setYear,
        startOfMonth,
        startOfWeek,
        subMonths,
    } from 'date-fns';
    import { es } from 'date-fns/locale';
    import { Calendar as CalendarIcon, ChevronLeft, ChevronRight, X } from 'lucide-svelte';

    type ViewMode = 'days' | 'months' | 'years';

    interface DatePickerProps {
        value: string;
        onChange: (date: string) => void;
        label?: string;
        class?: string;
        required?: boolean;
        minDate?: string;
        maxDate?: string;
        placeholder?: string;
        direction?: 'up' | 'down';
        disabled?: boolean;
    }

    let {
        value,
        onChange,
        label,
        class: className = '',
        required = false,
        minDate,
        maxDate,
        placeholder = 'Seleccionar fecha',
        direction = 'down',
        disabled = false,
    }: DatePickerProps = $props();

    let isOpen = $state(false);
    let viewMode = $state<ViewMode>('days');
    let currentMonth = $state(new Date());
    let selectedDate = $state<Date | null>(null);
    let yearRangeStart = $state(new Date().getFullYear() - 5);

    let container: HTMLDivElement | undefined = $state();
    let viewModeTimer: ReturnType<typeof setTimeout> | null = null;
    const fieldId = `dp-${Math.random().toString(36).slice(2, 9)}`;

    // Inicializar estado desde la prop value
    $effect(() => {
        const current = value;
        if (current) {
            const date = parseISO(current);
            if (isValid(date)) {
                selectedDate = date;
                currentMonth = date;
            } else {
                selectedDate = null;
            }
        } else {
            selectedDate = null;
        }
    });

    // Resetear el modo de vista al cerrar
    $effect(() => {
        if (!isOpen) {
            viewModeTimer = setTimeout(() => (viewMode = 'days'), 300);
        }
        return () => {
            if (viewModeTimer) clearTimeout(viewModeTimer);
        };
    });

    onMount(() => {
        document.addEventListener('mousedown', handleClickOutside);
    });

    onDestroy(() => {
        document.removeEventListener('mousedown', handleClickOutside);
        if (viewModeTimer) clearTimeout(viewModeTimer);
    });

    function handleClickOutside(event: MouseEvent) {
        if (container && !container.contains(event.target as Node)) {
            isOpen = false;
        }
    }

    const monthStart = $derived(startOfMonth(currentMonth));
    const monthEnd = $derived(endOfMonth(monthStart));
    // date-fns: weekStartsOn 1 = lunes (el locale 'es' ya lo usa, pero se fija explícito)
    const weekStart = $derived(startOfWeek(monthStart, { locale: es, weekStartsOn: 1 }));
    const weekEnd = $derived(endOfWeek(monthEnd, { locale: es, weekStartsOn: 1 }));
    const weekDays = ['Lu', 'Ma', 'Mi', 'Ju', 'Vi', 'Sa', 'Do'];
    const months = $derived(Array.from({ length: 12 }, (_, i) => format(new Date(2000, i, 1), 'MMMM', { locale: es })));
    const days = $derived(eachDayOfInterval({ start: weekStart, end: weekEnd }));
    const years = $derived(Array.from({ length: 12 }, (_, i) => yearRangeStart + i));

    function handlePrev() {
        if (viewMode === 'days') {
            currentMonth = subMonths(currentMonth, 1);
        } else if (viewMode === 'years') {
            yearRangeStart -= 12;
        }
    }

    function handleNext() {
        if (viewMode === 'days') {
            currentMonth = addMonths(currentMonth, 1);
        } else if (viewMode === 'years') {
            yearRangeStart += 12;
        }
    }

    function handleDateClick(date: Date) {
        onChange(format(date, 'yyyy-MM-dd'));
        isOpen = false;
    }

    function handleMonthClick(monthIndex: number) {
        currentMonth = setMonth(currentMonth, monthIndex);
        viewMode = 'days';
    }

    function handleYearClick(year: number) {
        currentMonth = setYear(currentMonth, year);
        viewMode = 'months';
    }

    function handleClear(event: MouseEvent) {
        event.stopPropagation();
        onChange('');
        isOpen = false;
    }

    function goToYearSelector() {
        yearRangeStart = currentMonth.getFullYear() - 5;
        viewMode = 'years';
    }

    function isDayDisabled(day: Date) {
        if (minDate && day < parseISO(minDate)) return true;
        if (maxDate && day > parseISO(maxDate)) return true;
        return false;
    }
</script>

<div class={`relative ${className}`} bind:this={container}>
    {#if label}
        <label for={fieldId} class="block text-sm font-medium text-slate-300 mb-1">{label}</label>
    {/if}

    <div
        class="relative flex items-center w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-slate-200 transition-all {disabled
            ? 'opacity-50 cursor-not-allowed'
            : 'cursor-pointer'} {!disabled && isOpen ? 'ring-2 ring-indigo-500/50 border-indigo-500' : ''} {!disabled && !isOpen
            ? 'hover:border-slate-600'
            : ''}"
        role="button"
        id={fieldId}
        tabindex={disabled ? -1 : 0}
        onclick={() => {
            if (!disabled) isOpen = !isOpen;
        }}
        onkeydown={(e) => {
            if (!disabled && (e.key === 'Enter' || e.key === ' ')) {
                e.preventDefault();
                isOpen = !isOpen;
            }
        }}
    >
        <CalendarIcon size={18} class={`mr-2 transition-colors ${isOpen ? 'text-indigo-500' : 'text-slate-400'}`} />

        <span class={`flex-1 text-sm ${!selectedDate ? 'text-slate-500' : ''}`}>
            {selectedDate ? format(selectedDate, "d 'de' MMMM, yyyy", { locale: es }) : placeholder}
        </span>

        {#if selectedDate && !required}
            <button
                type="button"
                onclick={handleClear}
                aria-label="Limpiar fecha"
                class="p-1 hover:bg-slate-700 rounded-full text-slate-400 hover:text-slate-200 transition-colors ml-1"
            >
                <X size={14} />
            </button>
        {/if}
    </div>

    {#if isOpen}
        <div
            class="absolute z-50 w-72 bg-slate-800 border border-slate-700 rounded-lg shadow-xl animate-in fade-in zoom-in-95 duration-200 overflow-hidden {direction ===
            'up' ? 'bottom-full mb-1' : 'mt-1'}"
        >
            <!-- Header -->
            <div class="flex items-center justify-between p-3 border-b border-slate-700 bg-slate-900/50">
                {#if viewMode !== 'months'}
                    <button
                        type="button"
                        onclick={(e) => {
                            e.stopPropagation();
                            handlePrev();
                        }}
                        class="p-1 hover:bg-slate-700 rounded-full text-slate-400 hover:text-white transition-colors"
                    >
                        <ChevronLeft size={20} />
                    </button>
                {/if}

                <div class="flex items-center gap-1 font-semibold text-slate-200">
                    {#if viewMode === 'days'}
                        <button
                            type="button"
                            onclick={(e) => {
                                e.stopPropagation();
                                viewMode = 'months';
                            }}
                            class="hover:bg-slate-700 px-2 py-1 rounded capitalize transition-colors"
                        >
                            {format(currentMonth, 'MMMM', { locale: es })}
                        </button>
                        <button
                            type="button"
                            onclick={(e) => {
                                e.stopPropagation();
                                goToYearSelector();
                            }}
                            class="hover:bg-slate-700 px-2 py-1 rounded transition-colors"
                        >
                            {format(currentMonth, 'yyyy', { locale: es })}
                        </button>
                    {:else if viewMode === 'months'}
                        <button
                            type="button"
                            onclick={(e) => {
                                e.stopPropagation();
                                goToYearSelector();
                            }}
                            class="hover:bg-slate-700 px-2 py-1 rounded transition-colors w-full text-center"
                        >
                            {format(currentMonth, 'yyyy', { locale: es })}
                        </button>
                    {:else if viewMode === 'years'}
                        <span class="text-slate-200">{yearRangeStart} - {yearRangeStart + 11}</span>
                    {/if}
                </div>

                {#if viewMode !== 'months'}
                    <button
                        type="button"
                        onclick={(e) => {
                            e.stopPropagation();
                            handleNext();
                        }}
                        class="p-1 hover:bg-slate-700 rounded-full text-slate-400 hover:text-white transition-colors"
                    >
                        <ChevronRight size={20} />
                    </button>
                {/if}
            </div>

            <!-- Days View -->
            {#if viewMode === 'days'}
                <div class="grid grid-cols-7 gap-1 p-2 border-b border-slate-700/50">
                    {#each weekDays as d}
                        <div class="text-center text-xs font-medium text-slate-500">{d}</div>
                    {/each}
                </div>

                <div class="grid grid-cols-7 gap-1 p-2">
                    {#each days as dayItem}
                        {@const isSelected = selectedDate ? isSameDay(dayItem, selectedDate) : false}
                        {@const inCurrentMonth = isSameMonth(dayItem, monthStart)}
                        {@const isToday = isSameDay(dayItem, new Date())}
                        {@const isDisabled = isDayDisabled(dayItem)}
                        <button
                            type="button"
                            onclick={(e) => {
                                e.stopPropagation();
                                if (!isDisabled) handleDateClick(dayItem);
                            }}
                            class="h-8 w-8 flex items-center justify-center rounded-full text-sm cursor-pointer transition-all {inCurrentMonth
                                ? 'text-slate-300'
                                : 'text-slate-600'} {isSelected
                                ? 'bg-indigo-600 text-white font-bold shadow-lg shadow-indigo-500/30 scale-110'
                                : 'hover:bg-slate-700'} {isToday && !isSelected ? 'border border-indigo-500 text-indigo-400' : ''} {isDisabled
                                ? 'opacity-30 cursor-not-allowed pointer-events-none'
                                : ''}"
                        >
                            {format(dayItem, 'd')}
                        </button>
                    {/each}
                </div>
            {/if}

            <!-- Months View -->
            {#if viewMode === 'months'}
                <div class="grid grid-cols-3 gap-2 p-3">
                    {#each months as month, index}
                        {@const isSelected = currentMonth.getMonth() === index}
                        {@const isThisMonth =
                            new Date().getMonth() === index && new Date().getFullYear() === currentMonth.getFullYear()}
                        <button
                            type="button"
                            onclick={(e) => {
                                e.stopPropagation();
                                handleMonthClick(index);
                            }}
                            class="p-2 flex items-center justify-center rounded-lg text-sm cursor-pointer transition-all capitalize {isSelected
                                ? 'bg-indigo-600 text-white font-bold shadow-lg shadow-indigo-500/30'
                                : 'text-slate-300 hover:bg-slate-700'} {isThisMonth && !isSelected
                                ? 'border border-indigo-500 text-indigo-400'
                                : ''}"
                        >
                            {month}
                        </button>
                    {/each}
                </div>
            {/if}

            <!-- Years View -->
            {#if viewMode === 'years'}
                <div class="grid grid-cols-4 gap-2 p-3">
                    {#each years as year}
                        {@const isSelected = currentMonth.getFullYear() === year}
                        {@const isThisYear = new Date().getFullYear() === year}
                        <button
                            type="button"
                            onclick={(e) => {
                                e.stopPropagation();
                                handleYearClick(year);
                            }}
                            class="p-2 flex items-center justify-center rounded-lg text-sm cursor-pointer transition-all {isSelected
                                ? 'bg-indigo-600 text-white font-bold shadow-lg shadow-indigo-500/30'
                                : 'text-slate-300 hover:bg-slate-700'} {isThisYear && !isSelected
                                ? 'border border-indigo-500 text-indigo-400'
                                : ''}"
                        >
                            {year}
                        </button>
                    {/each}
                </div>
            {/if}

            <div class="p-2 border-t border-slate-700 bg-slate-900/30 flex justify-center">
                <button
                    type="button"
                    onclick={(e) => {
                        e.stopPropagation();
                        const today = new Date();
                        currentMonth = today;
                        if (viewMode === 'days') {
                            handleDateClick(today);
                        } else {
                            viewMode = 'days';
                        }
                    }}
                    class="text-xs font-medium text-indigo-400 hover:text-indigo-300 transition-colors px-2 py-1 rounded hover:bg-indigo-500/10"
                >
                    Ir a Hoy
                </button>
            </div>
        </div>
    {/if}
</div>
