<script module lang="ts">
    import { format } from 'date-fns';

    export const defaultFormData = {
        fullName: '',
        phone: '',
        sex: '',
        fingerprint: '',
        registrationDate: format(new Date(), 'yyyy-MM-dd'),
    };
</script>

<script lang="ts">
    import { ChevronDown, Fingerprint, X, User } from 'lucide-svelte';
    import DatePicker from '../ui/DatePicker.svelte';

    interface Props {
        isOpen: boolean;
        editingId: string | null;
        initialData: {
            fullName: string;
            phone: string;
            sex: string;
            fingerprint: string;
            registrationDate: string;
        };
        isSubmitting: boolean;
        onSubmit: (e: SubmitEvent) => void | Promise<void>;
        onClose: () => void;
        onOpenFingerprintModal: () => void;
    }

    let { isOpen, editingId, initialData, isSubmitting, onSubmit, onClose, onOpenFingerprintModal }: Props = $props();

    // svelte-ignore state_referenced_locally
    let formData = $state({ ...initialData });

    $effect(() => {
        const src = initialData;
        const open = isOpen;
        void open;
        formData = { ...src };
    });

    const formatName = (value: string) => {
        const exceptions = ['de', 'del', 'la', 'las', 'los', 'y'];
        return value
            .split(' ')
            .map((word, index) => {
                if (word.length === 0) return '';
                const lowerWord = word.toLowerCase();
                if (index > 0 && exceptions.includes(lowerWord)) {
                    return lowerWord;
                }
                return lowerWord.charAt(0).toUpperCase() + lowerWord.slice(1);
            })
            .join(' ');
    };

    function handleFullNameInput(e: Event) {
        formData = { ...formData, fullName: formatName((e.currentTarget as HTMLInputElement).value) };
    }

    function handlePhoneInput(e: Event) {
        formData = { ...formData, phone: (e.currentTarget as HTMLInputElement).value };
    }

    function handleSexChange(e: Event) {
        formData = { ...formData, sex: (e.currentTarget as HTMLSelectElement).value };
    }
</script>

{#if isOpen}
    <div
        class="absolute inset-0 z-10 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center p-4"
        onclick={(e) => e.target === e.currentTarget && onClose()}
        onkeydown={(e) => e.key === 'Escape' && onClose()}
        role="presentation"
    >
        <div class="bg-slate-900 rounded-xl shadow-2xl border border-slate-800 w-full max-w-md overflow-hidden animate-in fade-in zoom-in-95 duration-300">
            <div class="flex items-center justify-between p-4 border-b border-slate-800">
                <div class="flex items-center gap-3">
                    <div class="p-2 bg-indigo-500/10 rounded-lg">
                        <User size={20} class="text-indigo-400" />
                    </div>
                    <h2 class="text-lg font-semibold text-white">
                        {editingId ? 'Editar Cliente' : 'Nuevo Cliente'}
                    </h2>
                </div>
                <button
                    type="button"
                    onclick={onClose}
                    class="p-1.5 text-slate-400 hover:text-white hover:bg-slate-800 rounded-lg transition-colors"
                >
                    <X size={20} />
                </button>
            </div>

            <form onsubmit={onSubmit} class="p-4 space-y-4">
                <div>
                    <label for="fullName" class="block text-sm font-medium text-slate-300 mb-1">
                        Nombre Completo *
                    </label>
                    <input
                        type="text"
                        id="fullName"
                        name="fullName"
                        value={formData.fullName}
                        oninput={handleFullNameInput}
                        required
                        class="w-full pl-10 pr-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-slate-200 focus:outline-none focus:ring-1 focus:ring-indigo-500"
                        placeholder="Nombre del cliente"
                    />
                </div>

                <div>
                    <label for="phone" class="block text-sm font-medium text-slate-300 mb-1">
                        Teléfono
                    </label>
                    <input
                        type="tel"
                        id="phone"
                        name="phone"
                        value={formData.phone}
                        oninput={handlePhoneInput}
                        class="w-full pl-10 pr-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-slate-200 focus:outline-none focus:ring-1 focus:ring-indigo-500"
                        placeholder="Número de teléfono"
                    />
                </div>

                <div>
                    <label for="sex" class="block text-sm font-medium text-slate-300 mb-1">
                        Sexo
                    </label>
                    <div class="relative">
                        <select
                            id="sex"
                            name="sex"
                            value={formData.sex}
                            onchange={handleSexChange}
                            class="w-full pl-10 pr-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-slate-200 focus:outline-none focus:ring-1 focus:ring-indigo-500 appearance-none"
                        >
                            <option value="">Seleccionar</option>
                            <option value="Masculino">Masculino</option>
                            <option value="Femenino">Femenino</option>
                        </select>
                        <ChevronDown size={18} class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-500 pointer-events-none" />
                    </div>
                </div>

                <div>
                    <!-- svelte-ignore a11y_label_has_associated_control -->
                    <label class="block text-sm font-medium text-slate-300 mb-1">Huella Dactilar</label>
                    <div class="flex items-center gap-4 bg-slate-800 p-3 rounded-lg border border-slate-700">
                        <div class="p-2 rounded-full {formData.fingerprint ? 'bg-emerald-500/10 text-emerald-400' : 'bg-slate-700 text-slate-400'}">
                            <Fingerprint size={24} />
                        </div>
                        <div class="flex-1">
                            <p class="text-sm font-medium {formData.fingerprint ? 'text-emerald-400' : 'text-slate-400'}">
                                {formData.fingerprint ? 'Huella registrada' : 'No registrada'}
                            </p>
                            {#if formData.fingerprint}
                                <p class="text-xs text-slate-500 truncate max-w-[200px]">
                                    Hash: {formData.fingerprint.substring(0, 15)}...
                                </p>
                            {/if}
                        </div>
                        <button
                            type="button"
                            onclick={onOpenFingerprintModal}
                            class="px-3 py-1.5 rounded-lg text-sm font-medium transition-colors {formData.fingerprint
                                ? 'bg-slate-700 text-slate-300 hover:bg-slate-600'
                                : 'bg-indigo-600 text-white hover:bg-indigo-700'}"
                        >
                            {formData.fingerprint ? 'Recapturar' : 'Capturar'}
                        </button>
                        {#if formData.fingerprint}
                            <button
                                type="button"
                                onclick={() => (formData = { ...formData, fingerprint: '' })}
                                class="p-1.5 text-rose-400 hover:bg-rose-400/10 rounded-lg transition-colors"
                                title="Eliminar huella"
                            >
                                <X size={16} />
                            </button>
                        {/if}
                    </div>
                </div>

                <div>
                    <label for="registrationDate" class="block text-sm font-medium text-slate-300 mb-1">
                        Fecha de Registro
                    </label>
                    <DatePicker
                        value={formData.registrationDate}
                        onChange={(date) => (formData = { ...formData, registrationDate: date })}
                        placeholder="Seleccionar fecha"
                        direction="up"
                    />
                </div>

                <button
                    type="submit"
                    disabled={isSubmitting}
                    class="w-full px-4 py-2 bg-indigo-600 text-white rounded-lg shadow-md hover:bg-indigo-700 transition-colors font-semibold flex items-center justify-center gap-2 {isSubmitting
                        ? 'opacity-70 cursor-not-allowed'
                        : ''}"
                >
                    {#if isSubmitting}
                        <div class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
                    {/if}
                    {editingId ? 'Guardar Cambios' : 'Registrar Cliente'}
                </button>
            </form>
        </div>
    </div>
{/if}
