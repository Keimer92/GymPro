<script lang="ts">
    import { Edit, Trash2, Users, Fingerprint, Phone, Calendar } from 'lucide-svelte';
    import { format, parseISO, isValid, isBefore, startOfToday } from 'date-fns';
    import { es } from 'date-fns/locale';

    interface Member {
        id: string;
        full_name: string;
        email?: string;
        phone: string;
        sex?: string;
        fingerprint_id?: string;
        registration_date: string;
        created_at: string;
        updated_at: string;
        is_active: boolean;
        sync_status: string;
        last_payment_expiry_date?: string;
    }

    interface Props {
        members: Member[];
        onEdit: (member: Member) => void;
        onDelete: (id: string) => void;
        onCaptureFingerprint: (member: { id: string; name: string }) => void;
    }

    let { members, onEdit, onDelete, onCaptureFingerprint }: Props = $props();

    function getExpiryStatus(member: Member) {
        if (!member.last_payment_expiry_date) {
            return { status: 'expired', className: 'bg-rose-500/10 text-rose-400 border-rose-500/20' };
        }

        const expiryDate = parseISO(member.last_payment_expiry_date);
        if (!isValid(expiryDate)) {
            return { status: 'expired', className: 'bg-rose-500/10 text-rose-400 border-rose-500/20' };
        }

        const today = startOfToday();
        if (isBefore(expiryDate, today)) {
            return { status: 'expired', className: 'bg-rose-500/10 text-rose-400 border-rose-500/20' };
        }

        const daysRemaining = Math.ceil((expiryDate.getTime() - today.getTime()) / (1000 * 60 * 60 * 24));
        if (daysRemaining <= 7) {
            return { status: 'expiring-soon', className: 'bg-amber-500/10 text-amber-400 border-amber-500/20' };
        }

        return { status: 'active', className: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20' };
    }

    function formatExpiryDate(dateStr?: string) {
        if (!dateStr) return 'Sin pagos';
        try {
            const date = parseISO(dateStr);
            if (!isValid(date)) return 'Fecha inválida';
            return format(date, "d 'de' MMM, yyyy", { locale: es });
        } catch {
            return 'Fecha inválida';
        }
    }
</script>

<div class="overflow-x-auto">
    <table class="min-w-full divide-y divide-slate-800">
        <thead class="bg-slate-900/50">
            <tr>
                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Nombre Completo</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Teléfono</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Sexo</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Fecha Registro</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Vencimiento</th>
                <th class="px-4 py-3 text-right text-xs font-medium text-slate-400 uppercase tracking-wider align-middle">Acciones</th>
            </tr>
        </thead>
        <tbody class="divide-y divide-slate-800">
            {#if members.length === 0}
                <tr>
                    <td colspan={6} class="px-4 py-12 text-center text-slate-500">
                        <Users size={48} class="mx-auto mb-4 opacity-50" />
                        <p class="text-lg font-medium">No se encontraron clientes</p>
                        <p class="text-sm">Intenta con otro término de búsqueda o ajusta los filtros</p>
                    </td>
                </tr>
            {:else}
                {#each members as member (member.id)}
                    {@const expiry = getExpiryStatus(member)}
                    <tr class="hover:bg-slate-800/50 transition-colors">
                        <td class="px-4 py-3">
                            <div class="flex items-center gap-3">
                                <div class="w-10 h-10 rounded-full bg-slate-700 flex items-center justify-center text-slate-300 font-medium">
                                    {member.full_name?.charAt(0)?.toUpperCase() || '?'}
                                </div>
                                <div>
                                    <p class="text-sm font-medium text-slate-200">{member.full_name}</p>
                                    <p class="text-xs text-slate-500">{member.email || 'Sin email'}</p>
                                </div>
                            </div>
                        </td>
                        <td class="px-4 py-3">
                            <div class="flex items-center gap-2 text-sm text-slate-400">
                                <Phone size={14} class="text-slate-500" />
                                {member.phone || 'Sin teléfono'}
                            </div>
                        </td>
                        <td class="px-4 py-3">
                            <span class="text-sm text-slate-400">
                                {member.sex || '-'}
                            </span>
                        </td>
                        <td class="px-4 py-3">
                            <div class="flex items-center gap-2 text-sm text-slate-400">
                                <Calendar size={14} class="text-slate-500" />
                                {format(parseISO(member.registration_date), 'dd/MM/yyyy')}
                            </div>
                        </td>
                        <td class="px-4 py-3">
                            <div class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium border {expiry.className}">
                                {formatExpiryDate(member.last_payment_expiry_date)}
                            </div>
                        </td>
                        <td class="px-4 py-3">
                            <div class="flex justify-end gap-1">
                                <button
                                    type="button"
                                    onclick={() => onCaptureFingerprint({ id: member.id, name: member.full_name })}
                                    class="p-2 text-slate-400 hover:text-indigo-400 hover:bg-indigo-400/10 rounded-lg transition-colors"
                                    title="Capturar huella"
                                >
                                    <Fingerprint size={18} />
                                </button>
                                <button
                                    type="button"
                                    onclick={() => onEdit(member)}
                                    class="p-2 text-slate-400 hover:text-amber-400 hover:bg-amber-400/10 rounded-lg transition-colors"
                                    title="Editar"
                                >
                                    <Edit size={18} />
                                </button>
                                <button
                                    type="button"
                                    onclick={() => onDelete(member.id)}
                                    class="p-2 text-slate-400 hover:text-rose-400 hover:bg-rose-400/10 rounded-lg transition-colors"
                                    title="Eliminar"
                                >
                                    <Trash2 size={18} />
                                </button>
                            </div>
                        </td>
                    </tr>
                {/each}
            {/if}
        </tbody>
    </table>
</div>
