<script lang="ts">
    import { X, Upload, FileType, Check, AlertCircle, Loader2 } from 'lucide-svelte';
    import * as XLSX from 'xlsx';
    import { format } from 'date-fns';
    import { toast } from 'svelte-sonner';
    import { MemberService } from '../../../bindings/gympro';
    import { errMessage } from '../../lib/errors';

    interface Props {
        isOpen: boolean;
        onClose: () => void;
        onSuccess: () => void;
    }

    interface ImportRow {
        full_name: string;
        phone?: string;
        sex?: string;
        registration_date: string;
        status: 'valid' | 'invalid';
        errors: string[];
    }

    let { isOpen, onClose, onSuccess }: Props = $props();

    let data = $state<ImportRow[]>([]);
    let isProcessing = $state(false);
    let isImporting = $state(false);
    let fileName = $state<string | null>(null);

    function processFile(file: File) {
        isProcessing = true;
        fileName = file.name;

        const reader = new FileReader();
        reader.onload = (e) => {
            try {
                const bstr = (e.target as FileReader | null)?.result;
                const workbook = XLSX.read(bstr, { type: 'binary' });
                const firstSheetName = workbook.SheetNames[0];
                const worksheet = workbook.Sheets[firstSheetName];
                const jsonData = XLSX.utils.sheet_to_json<Record<string, any>>(worksheet);

                const processedData: ImportRow[] = jsonData.map((row): ImportRow => {
                    const errors: string[] = [];

                    // Basic mapping - accepting multiple possible header names
                    const full_name = (row['Cliente'] || row['Nombre'] || row['Full Name'] || row['full_name'] || '').toString().trim();
                    const phone = (row['Telefono'] || row['Teléfono'] || row['Phone'] || row['phone'] || '').toString().trim();
                    const sexRaw = (row['Sexo'] || row['Genero'] || row['Género'] || row['Sex'] || row['Gender'] || '').toString().trim();

                    let sex = '';
                    if (sexRaw.toLowerCase().startsWith('m')) sex = 'Masculino';
                    if (sexRaw.toLowerCase().startsWith('f')) sex = 'Femenino';

                    if (!full_name) {
                        errors.push('El nombre es obligatorio');
                    }

                    return {
                        full_name,
                        phone: phone || undefined,
                        sex: sex || undefined,
                        registration_date: format(new Date(), 'yyyy-MM-dd'),
                        status: errors.length === 0 ? 'valid' : 'invalid',
                        errors,
                    };
                });

                data = processedData;
            } catch (error) {
                console.error('Error processing excel:', error);
                toast.error('Error al procesar el archivo Excel');
            } finally {
                isProcessing = false;
            }
        };
        reader.readAsBinaryString(file);
    }

    function handleFileChange(e: Event) {
        const input = e.currentTarget as HTMLInputElement;
        if (input.files && input.files[0]) {
            processFile(input.files[0]);
        }
    }

    async function handleImport() {
        const validData = data.filter((row) => row.status === 'valid');
        if (validData.length === 0) {
            toast.error('No hay datos válidos para importar');
            return;
        }

        isImporting = true;
        try {
            await MemberService.RegisterMembersBulk(
                validData.map((row) => ({
                    full_name: row.full_name,
                    email: null,
                    phone: row.phone || null,
                    sex: row.sex || null,
                    fingerprint_id: null,
                    registration_date: row.registration_date,
                })),
            );

            toast.success(`${validData.length} clientes importados correctamente`);
            onSuccess();
            onClose();
        } catch (error) {
            console.error('Error importing members:', error);
            toast.error('Error al importar clientes: ' + errMessage(error));
        } finally {
            isImporting = false;
        }
    }
</script>

{#if isOpen}
    <div class="fixed inset-0 bg-black/80 backdrop-blur-sm flex items-center justify-center z-[60] p-4">
        <div class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl w-full max-w-4xl max-h-[90vh] flex flex-col overflow-hidden animate-in zoom-in-95 duration-200">
            <div class="p-6 border-b border-slate-800 flex justify-between items-center bg-slate-900/50">
                <div>
                    <h3 class="text-2xl font-bold text-white flex items-center gap-2">
                        <FileType class="text-indigo-400" />
                        Importar Clientes
                    </h3>
                    <p class="text-slate-400 text-sm mt-1">Sube un archivo Excel (.xlsx, .xls) para importar clientes masivamente.</p>
                </div>
                <button onclick={onClose} class="p-2 hover:bg-slate-800 rounded-full text-slate-400 hover:text-white transition-colors" type="button">
                    <X size={24} />
                </button>
            </div>

            <div class="flex-1 overflow-y-auto p-6 space-y-6">
                {#if !data.length}
                    <label class="flex flex-col items-center justify-center border-2 border-dashed border-slate-700 rounded-2xl p-12 bg-slate-800/30 hover:bg-slate-800/50 transition-colors group cursor-pointer relative overflow-hidden">
                        <input
                            type="file"
                            accept=".xlsx, .xls"
                            onchange={handleFileChange}
                            class="hidden"
                        />
                        <div class="w-16 h-16 bg-indigo-500/10 rounded-full flex items-center justify-center mb-4 group-hover:scale-110 transition-transform">
                            <Upload class="text-indigo-400" size={32} />
                        </div>
                        <p class="text-lg font-medium text-slate-200">Selecciona o arrastra tu archivo Excel</p>
                        <p class="text-sm text-slate-500 mt-2">Formatos aceptados: .xlsx, .xls</p>
                        <div class="mt-6 flex flex-wrap justify-center gap-2">
                            <span class="px-3 py-1 bg-slate-700/50 text-slate-300 text-xs rounded-full border border-slate-600">Columna: Cliente (Requerido)</span>
                            <span class="px-3 py-1 bg-slate-700/50 text-slate-300 text-xs rounded-full border border-slate-600">Columna: Teléfono</span>
                            <span class="px-3 py-1 bg-slate-700/50 text-slate-300 text-xs rounded-full border border-slate-600">Columna: Sexo</span>
                        </div>
                    </label>
                {:else}
                    <div class="space-y-4">
                        <div class="flex items-center justify-between bg-slate-800/50 p-4 rounded-xl border border-slate-700">
                            <div class="flex items-center gap-3">
                                <div class="p-2 bg-indigo-500/10 rounded-lg">
                                    <FileType class="text-indigo-400" size={20} />
                                </div>
                                <div>
                                    <p class="text-sm font-medium text-slate-200">{fileName}</p>
                                    <p class="text-xs text-slate-500">{data.length} filas encontradas</p>
                                </div>
                            </div>
                            <button
                                type="button"
                                onclick={() => (data = [])}
                                class="text-xs font-semibold text-indigo-400 hover:text-indigo-300 transition-colors"
                            >
                                Cambiar archivo
                            </button>
                        </div>

                        <div class="border border-slate-700 rounded-xl overflow-hidden bg-slate-800/30">
                            <table class="w-full text-left border-collapse">
                                <thead class="bg-slate-800 text-slate-400 text-xs uppercase tracking-wider">
                                    <tr>
                                        <th class="px-4 py-3 font-semibold">Cliente</th>
                                        <th class="px-4 py-3 font-semibold">Teléfono</th>
                                        <th class="px-4 py-3 font-semibold">Sexo</th>
                                        <th class="px-4 py-3 font-semibold">Estado</th>
                                    </tr>
                                </thead>
                                <tbody class="divide-y divide-slate-700">
                                    {#each data.slice(0, 50) as row, i}
                                        <tr class="hover:bg-slate-700/30 transition-colors">
                                            <td class="px-4 py-3 text-sm text-slate-200">
                                                {#if row.full_name}
                                                    {row.full_name}
                                                {:else}
                                                    <span class="text-rose-400 italic">Nombre faltante</span>
                                                {/if}
                                            </td>
                                            <td class="px-4 py-3 text-sm text-slate-400">{row.phone || '-'}</td>
                                            <td class="px-4 py-3 text-sm text-slate-400">{row.sex || '-'}</td>
                                            <td class="px-4 py-3 text-sm">
                                                {#if row.status === 'valid'}
                                                    <span class="flex items-center gap-1 text-emerald-400">
                                                        <Check size={14} /> Válido
                                                    </span>
                                                {:else}
                                                    <span class="flex items-center gap-1 text-rose-400" title={row.errors.join(', ')}>
                                                        <AlertCircle size={14} /> Inválido
                                                    </span>
                                                {/if}
                                            </td>
                                        </tr>
                                    {/each}
                                </tbody>
                            </table>
                            {#if data.length > 50}
                                <div class="p-3 text-center bg-slate-800/50 text-xs text-slate-500 italic">
                                    Mostrando las primeras 50 filas de {data.length}
                                </div>
                            {/if}
                        </div>
                    </div>
                {/if}
            </div>

            <div class="p-6 border-t border-slate-800 flex justify-end gap-3 bg-slate-900/50">
                <button
                    type="button"
                    onclick={onClose}
                    class="px-6 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold rounded-xl transition-all border border-slate-700"
                >
                    Cancelar
                </button>
                <button
                    type="button"
                    onclick={handleImport}
                    disabled={isImporting || !data.some((r) => r.status === 'valid')}
                    class="flex-1 sm:flex-none px-8 py-2.5 bg-gradient-to-r from-indigo-600 to-violet-600 hover:from-indigo-500 hover:to-violet-500 text-white font-semibold rounded-xl transition-all shadow-lg shadow-indigo-500/25 disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center gap-2"
                >
                    {#if isImporting}
                        <Loader2 size={20} class="animate-spin" />
                        Importando...
                    {:else}
                        <div class="flex flex-col items-center">
                            <span>Importar {data.filter((r) => r.status === 'valid').length} Clientes</span>
                        </div>
                    {/if}
                </button>
            </div>
        </div>
    </div>
{/if}
