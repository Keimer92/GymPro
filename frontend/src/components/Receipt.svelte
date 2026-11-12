<script lang="ts">
    import { addDays, parseISO } from 'date-fns';
    import type { ReceiptSettings } from '../lib/app-store.svelte';

    interface ReceiptItem {
        quantity: number;
        description: string;
        unitPrice: number;
        total: number;
    }

    interface ReceiptData {
        id: string;
        memberId?: string;
        memberName?: string;
        planName?: string;
        amount: number;
        discount: number;
        date: string;
        expiryDate?: string;
        weight?: number;
        items?: ReceiptItem[];
    }

    interface ReceiptProps {
        logo: string | null;
        settings: ReceiptSettings;
        data?: ReceiptData;
    }

    let { logo, settings, data }: ReceiptProps = $props();

    // Default values if settings are missing (fallback)
    const gymName = $derived(settings.gymName || 'MALPAISILLO GYM');
    const address = $derived(settings.address || 'Ferreteria Narvaez 2C. al Oeste.');
    const phone = $derived(settings.phone || 'Tel.: 8624 - 2306');
    const headerText = $derived(settings.headerText || 'RECIBO');
    const footerText = $derived(settings.footerText || '¡GRACIAS POR TU PREFERENCIA!');

    // Use provided data or fallback to preview data
    const displayData = $derived<ReceiptData>(
        data || {
            id: 'BB1433A7',
            memberId: 'CF3EDCCD',
            memberName: 'Raul Mendez',
            planName: 'Mensual',
            amount: 550.0,
            discount: 0.0,
            date: new Date().toISOString(),
            expiryDate: new Date(new Date().getFullYear(), new Date().getMonth() + 1, 1).toISOString(),
        },
    );

    function formatEmissionDate(dateValue: string): string {
        try {
            const d = new Date(dateValue);
            const mesesES = ['Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio', 'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre'];
            const dia = d.getDate().toString().padStart(2, '0');
            const mes = mesesES[d.getMonth()];
            const anio = d.getFullYear();
            const horas = d.getHours();
            const minutos = d.getMinutes().toString().padStart(2, '0');
            const ampm = horas >= 12 ? 'PM' : 'AM';
            const horas12 = (horas % 12 || 12).toString().padStart(2, '0');
            return `${dia}/${mes}/${anio} ${horas12}:${minutos} ${ampm}`;
        } catch (e) {
            return 'FECHA DE EMISIÓN';
        }
    }

    const nextPaymentDay = $derived.by(() => {
        if (!displayData.expiryDate) return null;
        try {
            const nextDay = addDays(parseISO(displayData.expiryDate), 1);
            const days = ['DOMINGO', 'LUNES', 'MARTES', 'MIÉRCOLES', 'JUEVES', 'VIERNES', 'SÁBADO'];
            const months = ['ENERO', 'FEBRERO', 'MARZO', 'ABRIL', 'MAYO', 'JUNIO', 'JULIO', 'AGOSTO', 'SEPTIEMBRE', 'OCTUBRE', 'NOVIEMBRE', 'DICIEMBRE'];
            return {
                dayName: days[nextDay.getDay()],
                day: nextDay.getDate().toString().padStart(2, '0'),
                month: months[nextDay.getMonth()],
                year: nextDay.getFullYear(),
            };
        } catch (e) {
            return null;
        }
    });

    const addressLines = $derived(address.split(/[|\n]/));
    const footerLines = $derived(footerText.split(/[|\n]/));
</script>

<div
    class="receipt-container bg-white text-black px-0 py-4 mx-auto"
    style="width:100%;max-width:550px;font-family:'Inter', 'system-ui', 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;line-height:1.2"
>
    <!-- Logo Section -->
    <div class="flex justify-center mb-6">
        <img src={logo || '/logo.png'} alt="Logo Gym" class="grayscale object-contain" style="max-height:250px;width:auto" />
    </div>

    <!-- Gym Name Section -->
    <div class="text-center mb-2">
        <h1 class="text-5xl font-[1000] uppercase tracking-tighter leading-[0.8] mb-8">{gymName}</h1>

        <!-- Receipt ID Box - centered vertically with flexbox and offset padding to pull text UP for printing -->
        <div class="border-y-[8px] border-black flex items-center justify-center pt-1 pb-4 my-6 overflow-visible">
            <p class="text-4xl font-[1000] uppercase tracking-tighter leading-tight m-0 p-0 text-center">
                {headerText} #{displayData.id.slice(0, 8).toUpperCase()}
            </p>
        </div>

        <!-- Date and Time -->
        <div class="flex justify-center py-1">
            <p class="text-[28px] font-[1000] tracking-tight mb-4 text-center leading-none uppercase">
                {formatEmissionDate(displayData.date)}
            </p>
        </div>
    </div>

    <!-- Member and Plan Details -->
    <div class="space-y-1.5 text-[26px] font-[1000] mb-2 px-1">
        {#if displayData.items}
            <!-- Product Sale Layout -->
            <table class="w-full text-left mb-2 text-[26px] font-[1000] border-collapse">
                <thead>
                    <tr class="border-b-[3px] border-black border-dashed">
                        <th class="py-2">Cant</th>
                        <th class="py-2">Desc</th>
                        <th class="py-2 text-right">Total</th>
                    </tr>
                </thead>
                <tbody>
                    {#each displayData.items as item, index (index)}
                        <tr>
                            <td class="py-2 align-top">{item.quantity}</td>
                            <td class="py-2 align-top">{item.description}</td>
                            <td class="py-2 text-right align-top">C$ {item.total.toFixed(2)}</td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        {:else}
            <!-- Membership Layout -->
            <div class="flex flex-col gap-1.5 mt-3">
                <div class="flex justify-between items-center py-0.5">
                    <span class="uppercase whitespace-nowrap">CODIGO CLIENTE:</span>
                    <span class="text-right ml-2 uppercase">{displayData.memberId?.slice(0, 8).toUpperCase() || '---'}</span>
                </div>
                <div class="flex justify-between items-center py-0.5">
                    <span class="uppercase whitespace-nowrap">PLAN:</span>
                    <span class="text-right ml-2">{displayData.planName || 'Personalizado'}</span>
                </div>
                <div class="flex justify-between items-center py-0.5">
                    <span class="uppercase whitespace-nowrap">CLIENTE:</span>
                    <span class="text-right ml-2">{displayData.memberName || '---'}</span>
                </div>
                {#if displayData.weight}
                    <div class="flex justify-between items-center py-0.5">
                        <span class="uppercase whitespace-nowrap">PESO:</span>
                        <span class="text-right ml-2">{displayData.weight} lb</span>
                    </div>
                {/if}
            </div>
        {/if}
    </div>

    <!-- Dotted line before Subtotal -->
    <div class="border-t-[3.5px] border-dotted border-black my-2 mx-1"></div>

    <!-- Totals Section -->
    <div class="space-y-2 text-[26px] font-[1000] px-1">
        <div class="flex justify-between items-center py-1">
            <span>Subtotal:</span>
            <span>C$ {(displayData.amount + (displayData.discount || 0)).toFixed(2)}</span>
        </div>

        {#if displayData.discount > 0}
            <div class="flex justify-between items-center py-1 text-red-600">
                <span>Descuento:</span>
                <span>- C$ {(displayData.discount || 0).toFixed(2)}</span>
            </div>
        {/if}

        <!-- Double line before TOTAL -->
        <div class="border-t-[5px] border-double border-black mt-3"></div>

        <div class="flex justify-between items-center text-[44px] font-[1000] py-2 tracking-tighter leading-none">
            <span>TOTAL:</span>
            <span>C$ {displayData.amount.toFixed(2)}</span>
        </div>

        <!-- Line after TOTAL (Above Next Payment) -->
        <div class="h-[3px] bg-black w-full mt-3 mb-4"></div>

        <!-- Next Payment Day Section -->
        {#if nextPaymentDay}
            <div class="text-center mb-6">
                <p class="text-[28px] font-[1000] uppercase mb-3 tracking-tighter leading-none">PRÓXIMO DÍA DE PAGO:</p>
                <div class="flex flex-col items-center justify-center space-y-1 pb-4">
                    <p class="text-[80px] font-[1000] uppercase leading-none tracking-tighter">{nextPaymentDay.dayName}</p>
                    <p class="text-[60px] font-[1000] uppercase leading-none tracking-tighter">
                        {nextPaymentDay.day} DE {nextPaymentDay.month} DE {nextPaymentDay.year}
                    </p>
                </div>

                <!-- Line Below the Date Section -->
                <div class="h-[3px] bg-black w-full mb-3"></div>
            </div>
        {/if}
    </div>

    <!-- Footer Section -->
    <div class="mt-6 pt-3 text-center space-y-1 px-1">
        {#each addressLines as line, i (i)}
            <p class="text-[22px] font-[1000] leading-tight">{line.trim()}</p>
        {/each}
        <p class="text-[22px] font-[1000] mt-2 tracking-tight">{phone}</p>

        <div class="mt-6 pt-2 flex flex-col items-center justify-center leading-[0.9]">
            {#each footerLines as line, i (i)}
                <p class="text-[38px] font-[1000] uppercase tracking-tighter">{line.trim()}</p>
            {/each}
        </div>
    </div>
</div>
