<script lang="ts">
    import { onMount } from 'svelte';
    import {
        Package,
        Search,
        Plus,
        Edit,
        Check,
        Trash2,
        AlertTriangle,
        Filter,
        X,
        Save,
        RefreshCw,
        TrendingUp,
        TrendingDown,
        DollarSign,
        Barcode,
        Tag,
        Loader2,
    } from 'lucide-svelte';
    import { toast } from 'svelte-sonner';
    import { ProductService, CategoryService } from '../../bindings/gympro';
    import type {
        Product,
        Category,
        PaginatedProducts,
        CreateProductDto,
        UpdateProductDto,
        CreateCategoryDto,
        UpdateCategoryDto,
    } from '../lib/types';
    import { app } from '../lib/app-store.svelte';
    import { errMessage } from '../lib/errors';
    import Pagination from '../components/ui/Pagination.svelte';

    // La página se monta desde routes.ts y no recibe props; se declara por convención del port (regla 17).
    interface Props {}
    const {} = $props() as Props;

    // Estado de datos
    let paginatedData = $state<PaginatedProducts | null>(null);
    let currentPage = $state(1);
    let pageSize = $state(50);
    let categories = $state<Category[]>([]);
    let loading = $state(false);
    let searchTerm = $state('');
    let categoryFilter = $state<string>('all');
    let showLowStockOnly = $state(false);

    // Datos derivados (antes de los efectos)
    const products = $derived(paginatedData?.products || []);

    // Estado de modales
    let isModalOpen = $state(false);
    let isCategoryModalOpen = $state(false);
    let editingCategoryId = $state<string | null>(null);
    let deleteCategoryConfirm = $state<{ isOpen: boolean; categoryId: string | null; categoryName: string }>({
        isOpen: false,
        categoryId: null,
        categoryName: '',
    });
    // currentProduct guarda los datos del formulario (Partial<Product> con campos mutables).
    let currentProduct = $state<Partial<Product>>({});
    let currentCategory = $state<{ name: string; description: string }>({ name: '', description: '' });
    let isEditing = $state(false);
    let modalError = $state<string | null>(null);

    // Estado de ajuste de stock
    let isStockModalOpen = $state(false);
    let stockAdjustment = $state<{ id: string; amount: number; type: 'add' | 'subtract' }>({
        id: '',
        amount: 1,
        type: 'add',
    });

    let previewImage = $state<string | null>(null);
    let foundImages = $state<string[]>([]);
    let isImageSelectionModalOpen = $state(false);
    let isSearchingImage = $state(false);
    let isSearchingBarcode = $state(false);
    let deleteConfirm = $state<{ isOpen: boolean; productId: string | null; productName: string | null }>({
        isOpen: false,
        productId: null,
        productName: null,
    });

    // Referencias a inputs (equivalentes a useRef)
    let searchRef: HTMLInputElement | undefined = $state();
    let modalBarcodeInputRef: HTMLInputElement | undefined = $state();

    // Helper de stock bajo: min_stock puede venir null; JS coerciona `<= null` a `<= 0`.
    function isLowStock(p: Product): boolean {
        return p.stock <= (p.min_stock ?? 0);
    }

    // Depuración de estado inicial (espejo del useEffect [] de React)
    onMount(() => {
        console.log('InventoryPage initialized:', $state.snapshot({ previewImage, foundImages }));
    });

    // Cargar productos y categorías al montar y cuando cambia refreshTrigger / paginación
    $effect(() => {
        const trigger = app.refreshTrigger;
        void trigger;
        fetchProducts(currentPage);
        fetchCategories();
    });

    // Enfocar el input de código de barras cuando se abre el modal de nuevo producto
    $effect(() => {
        const open = isModalOpen;
        const editing = isEditing;
        if (open && !editing) {
            const timer = setTimeout(() => {
                if (modalBarcodeInputRef) modalBarcodeInputRef.focus();
            }, 100);
            return () => clearTimeout(timer);
        }
    });

    // Búsqueda automática de imagen cuando cambia el nombre (debounce 1 s)
    $effect(() => {
        const name = currentProduct.name;
        void name;
        const timer = setTimeout(async () => {
            if (name && name.length > 2) {
                isSearchingImage = true;
                try {
                    const images = (await ProductService.SearchProductImage(name)) ?? [];
                    foundImages = images;
                    // Auto-seleccionar la primera si no hay imagen definida
                    if (images.length > 0 && !currentProduct.image_url) {
                        currentProduct.image_url = images[0];
                    }
                } catch (error) {
                    console.error('Failed to auto-search image:', error);
                } finally {
                    isSearchingImage = false;
                }
            }
        }, 1000);

        return () => clearTimeout(timer);
    });

    // Autocompletado desde el código de barras (Open Food Facts, debounce 500 ms)
    $effect(() => {
        const barcode = currentProduct.barcode;
        const editing = isEditing;
        void barcode;
        void editing;
        const timer = setTimeout(async () => {
            if (barcode && barcode.length >= 8 && !editing) {
                isSearchingBarcode = true;
                try {
                    const info = await ProductService.GetProductInfoByBarcode(barcode);
                    if (info) {
                        currentProduct.name = info.name || currentProduct.name;
                        currentProduct.image_url = info.image_url || currentProduct.image_url;
                    }
                } catch (error) {
                    console.error('Failed to get product info by barcode:', error);
                } finally {
                    isSearchingBarcode = false;
                }
            }
        }, 500);

        return () => clearTimeout(timer);
    });

    async function fetchProducts(page = 1) {
        loading = true;
        try {
            // El filtrado por búsqueda/categoría era cliente en React: se pasa null al backend.
            const data = await ProductService.GetProductsPaginated(page, pageSize, null, null);
            paginatedData = data;
        } catch (error) {
            console.error('Failed to fetch products:', error);
        } finally {
            loading = false;
        }
    }

    async function fetchCategories() {
        try {
            categories = (await CategoryService.GetCategories()) ?? [];
        } catch (error) {
            console.error('Failed to fetch categories:', error);
        }
    }

    function handlePageChange(page: number) {
        // Cambiar currentPage re-dispara el $effect de carga (equivale a setCurrentPage + fetch).
        currentPage = page;
    }

    function handlePageSizeChange(newSize: number) {
        pageSize = newSize;
        currentPage = 1;
    }

    async function handleCreateCategory(e: SubmitEvent) {
        e.preventDefault();
        modalError = null;
        try {
            if (editingCategoryId) {
                // Actualizar categoría existente
                const dto: UpdateCategoryDto = {
                    name: currentCategory.name,
                    description: currentCategory.description || null,
                };
                await CategoryService.UpdateCategory(editingCategoryId, dto);
                toast.success('Categoría actualizada correctamente');
                editingCategoryId = null;
            } else {
                // Crear nueva categoría
                const dto: CreateCategoryDto = {
                    name: currentCategory.name,
                    description: currentCategory.description || null,
                };
                await CategoryService.CreateCategory(dto);
                toast.success('Categoría creada correctamente');
            }
            await fetchCategories();
            // No cerrar el modal - permitir agregar múltiples categorías
            currentCategory = { name: '', description: '' };
        } catch (error) {
            console.error('Failed to save category:', error);
            modalError = 'Error al guardar la categoría. Verifica que no exista ya.';
        }
    }

    function handleEditCategory(cat: Category) {
        editingCategoryId = cat.id;
        currentCategory = {
            name: cat.name,
            description: cat.description || '',
        };
        modalError = null;
    }

    function handleCancelEditCategory() {
        editingCategoryId = null;
        currentCategory = { name: '', description: '' };
        modalError = null;
    }

    async function handleSaveProduct(e: SubmitEvent) {
        e.preventDefault();
        modalError = null;

        const name = currentProduct.name;
        if (!name || currentProduct.price === undefined) {
            modalError = 'Nombre y precio son obligatorios';
            return;
        }

        try {
            if (isEditing && currentProduct.id) {
                const updateDto: UpdateProductDto = {
                    name,
                    description: currentProduct.description || null,
                    price: Number(currentProduct.price),
                    cost: currentProduct.cost !== undefined ? Number(currentProduct.cost) : null,
                    stock: Number(currentProduct.stock),
                    min_stock: Number(currentProduct.min_stock),
                    barcode: currentProduct.barcode || null,
                    category: currentProduct.category || null,
                    image_url: currentProduct.image_url || null,
                };
                await ProductService.UpdateProduct(currentProduct.id, updateDto);
            } else {
                const createDto: CreateProductDto = {
                    name,
                    description: currentProduct.description || null,
                    price: Number(currentProduct.price),
                    cost: currentProduct.cost !== undefined ? Number(currentProduct.cost) : null,
                    stock: Number(currentProduct.stock || 0),
                    min_stock: Number(currentProduct.min_stock || 5),
                    barcode: currentProduct.barcode || null,
                    category: currentProduct.category || null,
                    image_url: currentProduct.image_url || null,
                };
                await ProductService.CreateProduct(createDto);
            }

            isModalOpen = false;
            fetchProducts();
            app.triggerRefresh();
        } catch (error) {
            console.error('Error saving product:', error);
            modalError = typeof error === 'string' ? error : errMessage(error) || 'Error al guardar el producto';
        }
    }

    function handleDeleteProduct(product: Product) {
        deleteConfirm = {
            isOpen: true,
            productId: product.id,
            productName: product.name,
        };
    }

    async function handleConfirmDelete() {
        if (!deleteConfirm.productId) return;

        try {
            await ProductService.DeleteProduct(deleteConfirm.productId);
            if (paginatedData) {
                const removedId = deleteConfirm.productId;
                const rows = paginatedData.products ?? [];
                paginatedData = {
                    ...paginatedData,
                    products: rows.filter((p) => p.id !== removedId),
                };
            }
            deleteConfirm = { isOpen: false, productId: null, productName: null };
        } catch (error) {
            console.error('Error deleting product:', error);
            toast.error('Error al eliminar el producto');
        }
    }

    function openNewProductModal() {
        currentProduct = {
            name: '',
            description: '',
            price: 0,
            cost: 0,
            stock: 0,
            min_stock: 1,
            category: 'General',
            barcode: '',
        };
        isEditing = false;
        isModalOpen = true;
    }

    function openEditProductModal(product: Product) {
        currentProduct = { ...product };
        isEditing = true;
        isModalOpen = true;
    }

    function openStockModal(product: Product) {
        stockAdjustment = {
            id: product.id,
            amount: 1,
            type: 'add',
        };
        currentProduct = { ...product };
        isStockModalOpen = true;
    }

    async function handleStockSubmit(e: SubmitEvent) {
        e.preventDefault();
        const productId = currentProduct.id;
        if (!productId) return;

        try {
            await ProductService.UpdateProductStock(
                productId,
                Number(stockAdjustment.amount),
                stockAdjustment.type
            );

            // Actualización optimista
            const amount = Number(stockAdjustment.amount);
            const multiplier = stockAdjustment.type === 'add' ? 1 : -1;
            const change = amount * multiplier;

            if (paginatedData) {
                const rows = paginatedData.products ?? [];
                paginatedData = {
                    ...paginatedData,
                    products: rows.map((p) =>
                        p.id === productId ? { ...p, stock: p.stock + change } : p
                    ),
                };
            }

            isStockModalOpen = false;
            // Reenfocar la búsqueda tras cerrar el modal
            setTimeout(() => {
                if (searchRef) searchRef.focus();
            }, 100);
        } catch (error) {
            console.error('Error updating stock:', error);
            toast.error('Error al actualizar stock');
        }
    }

    function handleSearch(e: Event) {
        const value = (e.currentTarget as HTMLInputElement).value;
        searchTerm = value;

        // Abrir ajuste de stock automáticamente si hay coincidencia exacta de código de barras
        if (value.length >= 3) {
            const product = products.find((p) => p.barcode === value);
            if (product) {
                searchTerm = ''; // Limpiar para evitar búsqueda recursiva
                openStockModal(product);
            }
        }
    }

    // Lógica de filtrado (cliente, como en el original)
    const filteredProducts = $derived(
        products.filter((product) => {
            const term = searchTerm.toLowerCase();
            const matchesSearch =
                product.name.toLowerCase().includes(term) || (!!product.barcode && product.barcode.includes(searchTerm));
            const matchesCategory = categoryFilter === 'all' || product.category === categoryFilter;
            const matchesLowStock = !showLowStockOnly || isLowStock(product);
            return matchesSearch && matchesCategory && matchesLowStock;
        })
    );

    // Estadísticas
    const totalValue = $derived(products.reduce((sum, p) => sum + p.price * p.stock, 0));
    const lowStockCount = $derived(products.filter((p) => isLowStock(p)).length);

    // Formateo "Title Case" con conectores en español (espejo del onChange de nombre)
    function formatProductName(value: string): string {
        const connectors = [
            'de', 'del', 'la', 'las', 'los', 'y', 'e', 'con', 'sin', 'para', 'por',
            'en', 'a', 'o', 'u', 'ni', 'pero', 'como', 'que', 'se', 'un', 'una',
            'unos', 'unas', 'el',
        ];
        return value
            .split(' ')
            .map((word, index) => {
                const lowerWord = word.toLowerCase();
                if (index === 0) return word.charAt(0).toUpperCase() + word.slice(1);
                if (connectors.includes(lowerWord)) return lowerWord;
                return word.charAt(0).toUpperCase() + word.slice(1).toLowerCase();
            })
            .join(' ');
    }

    async function confirmDeleteCategory() {
        if (deleteCategoryConfirm.categoryId) {
            try {
                await CategoryService.DeleteCategory(deleteCategoryConfirm.categoryId);
                fetchCategories();
                if (editingCategoryId === deleteCategoryConfirm.categoryId) {
                    handleCancelEditCategory();
                }
                toast.success('Categoría eliminada correctamente');
            } catch (e) {
                console.error(e);
                toast.error('Error al eliminar la categoría');
            }
        }
        deleteCategoryConfirm = { isOpen: false, categoryId: null, categoryName: '' };
    }
</script>

<div class="space-y-6 space-y-8 animate-in fade-in duration-500">
    <!-- Header -->
    <header class="flex flex-col md:flex-row md:justify-between md:items-center gap-4">
        <div>
            <h1 class="text-3xl font-black text-slate-100">Inventario</h1>
            <p class="text-slate-400">Gestiona tus productos, existencias y precios.</p>
        </div>
        <div class="flex gap-2">
            <button
                type="button"
                onclick={openNewProductModal}
                class="flex-1 flex items-center justify-center gap-2 bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-3 rounded-2xl transition-all shadow-lg shadow-indigo-500/20 active:scale-95 text-sm font-bold"
            >
                <Plus size={20} />
                <span>Nuevo Producto</span>
            </button>
            <button
                type="button"
                onclick={() => (isCategoryModalOpen = true)}
                class="flex items-center justify-center gap-2 transition-colors bg-slate-700 hover:bg-slate-600 text-white px-4 py-2 rounded-lg"
            >
                <Tag size={20} />
                <span>Categorías</span>
            </button>
        </div>
    </header>

    <!-- Stats Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div class="bg-slate-800 p-4 rounded-2xl border border-slate-700 shadow-sm flex items-center gap-4">
            <div class="p-3 bg-emerald-500/20 text-emerald-400 rounded-xl">
                <DollarSign size={20} />
            </div>
            <div>
                <p class="text-slate-500 text-[10px] uppercase font-bold tracking-wider">Valor Total</p>
                <p class="text-lg font-black text-slate-100">${totalValue.toFixed(2)}</p>
            </div>
        </div>
        <div class="bg-slate-800 p-4 rounded-2xl border border-slate-700 shadow-sm flex items-center gap-4">
            <div class="p-3 bg-blue-500/20 text-blue-400 rounded-xl">
                <Package size={20} />
            </div>
            <div>
                <p class="text-slate-500 text-[10px] uppercase font-bold tracking-wider">Productos</p>
                <p class="text-lg font-black text-slate-100">{products.length}</p>
            </div>
        </div>
        <button
            type="button"
            onclick={() => (showLowStockOnly = !showLowStockOnly)}
            class="bg-slate-800 p-4 rounded-2xl border shadow-sm flex items-center gap-4 transition-all text-left group {showLowStockOnly
                ? 'border-amber-500 ring-1 ring-amber-500/50 bg-amber-500/5'
                : 'border-slate-700 active:bg-slate-800/80'}"
        >
            <div class={`p-3 rounded-xl transition-colors ${lowStockCount > 0 || showLowStockOnly
                    ? 'bg-amber-500/20 text-amber-400'
                    : 'bg-slate-700 text-slate-500'}`}>
                <AlertTriangle size={20} />
            </div>
            <div>
                <p class={`text-[10px] uppercase font-bold tracking-wider ${showLowStockOnly ? 'text-amber-400' : 'text-slate-500'}`}>Bajo Stock</p>
                <p class="text-lg font-black text-slate-100">{lowStockCount}</p>
            </div>
        </button>
    </div>

    <!-- Filters -->
    <div class="flex flex-col md:flex-row gap-4">
        <div class="relative flex-1">
            <Search class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" size={18} />
            <input
                bind:this={searchRef}
                type="text"
                placeholder="Buscar por nombre o código de barras..."
                class="pl-10 pr-4 py-2.5 bg-slate-800 border border-slate-700 rounded-2xl text-sm text-slate-200 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 w-full transition-all"
                value={searchTerm}
                oninput={handleSearch}
            />
        </div>
        <div class="relative min-w-[200px]">
            <Filter class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" size={18} />
            <select
                title="Filtrar por categoría"
                class="pl-10 pr-4 py-2.5 bg-slate-800 border border-slate-700 rounded-2xl text-sm text-slate-200 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 w-full appearance-none transition-all"
                value={categoryFilter}
                onchange={(e) => (categoryFilter = e.currentTarget.value)}
            >
                <option value="all">Todas las Categorías</option>
                {#each categories as cat (cat.id)}
                    <option value={cat.name}>{cat.name}</option>
                {/each}
            </select>
        </div>
    </div>

    <!-- Inventory List -->
    <div class="bg-slate-900 rounded-2xl border border-slate-800 shadow-sm overflow-hidden">
        <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-slate-800">
                <thead class="bg-slate-900/50">
                    <tr>
                        <th class="px-6 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Producto</th>
                        <th class="px-6 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Categoría</th>
                        <th class="px-6 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Precio</th>
                        <th class="px-6 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Existencias</th>
                        <th class="px-6 py-3 text-right text-xs font-medium text-slate-400 uppercase tracking-wider">Acciones</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-800 bg-slate-900">
                    {#if loading}
                        <tr>
                            <td colspan="5" class="px-6 py-4 text-center text-slate-500">Cargando inventario...</td>
                        </tr>
                    {:else if filteredProducts.length === 0}
                        <tr>
                            <td colspan="5" class="px-6 py-4 text-center text-slate-500">No se encontraron productos.</td>
                        </tr>
                    {:else}
                        {#each filteredProducts as product (product.id)}
                            <tr class={`transition-colors ${isLowStock(product)
                                    ? 'bg-amber-500/10 hover:bg-amber-500/20'
                                    : 'hover:bg-slate-800/50'}`}>
                                <td class="px-6 py-4 whitespace-nowrap">
                                    <div class="flex items-center">
                                        <div class="h-10 w-10 flex-shrink-0 bg-indigo-500/10 rounded-lg flex items-center justify-center text-indigo-500 overflow-hidden relative group">
                                            <Package size={20} class="absolute" />
                                            {#if product.image_url}
                                                <!-- svelte-ignore a11y_click_events_have_key_events -->
                                                <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
                                                <img
                                                    src={product.image_url}
                                                    alt={product.name}
                                                    class="h-full w-full object-cover relative z-10 bg-slate-900 cursor-zoom-in transition-transform group-hover:scale-110"
                                                    onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')}
                                                    onclick={() => (previewImage = product.image_url || null)}
                                                />
                                            {/if}
                                        </div>
                                        <div class="ml-4">
                                            <div class="text-sm font-medium text-slate-200">{product.name}</div>
                                            <div class="text-xs text-slate-500">{product.barcode || 'Sin código'}</div>
                                        </div>
                                    </div>
                                </td>
                                <td class="px-6 py-4 whitespace-nowrap">
                                    <span class="px-2 py-1 inline-flex text-xs leading-5 font-semibold rounded-full bg-slate-800 text-slate-300 border border-slate-700">
                                        {product.category || 'General'}
                                    </span>
                                </td>
                                <td class="px-6 py-4 whitespace-nowrap text-sm text-slate-300">
                                    ${product.price.toFixed(2)}
                                </td>
                                <td class="px-6 py-4 whitespace-nowrap">
                                    <div class="flex items-center gap-2">
                                        <span class={`text-sm font-medium ${isLowStock(product) ? 'text-rose-400' : 'text-emerald-400'}`}>
                                            {product.stock} un.
                                        </span>
                                        {#if isLowStock(product)}
                                            <span title="Existencias bajas">
                                                <AlertTriangle size={14} class="text-rose-500" />
                                            </span>
                                        {/if}
                                    </div>
                                </td>
                                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                                    <div class="flex items-center justify-end gap-2">
                                        <button
                                            type="button"
                                            onclick={() => openStockModal(product)}
                                            class="p-1.5 text-blue-400 hover:text-blue-300 hover:bg-blue-400/10 rounded-lg transition-colors"
                                            title="Ajustar Existencias"
                                        >
                                            <RefreshCw size={18} />
                                        </button>
                                        <button
                                            type="button"
                                            onclick={() => openEditProductModal(product)}
                                            class="p-1.5 text-indigo-400 hover:text-indigo-300 hover:bg-indigo-400/10 rounded-lg transition-colors"
                                            title="Editar"
                                        >
                                            <Edit size={18} />
                                        </button>
                                        <button
                                            type="button"
                                            onclick={() => handleDeleteProduct(product)}
                                            class="p-1.5 text-slate-500 hover:text-rose-400 hover:bg-rose-400/10 rounded-lg transition-colors"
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
    </div>

    <!-- Pagination -->
    {#if paginatedData && paginatedData.total_pages > 1}
        <Pagination
            {currentPage}
            totalPages={paginatedData.total_pages}
            totalItems={paginatedData.total}
            {pageSize}
            onPageChange={handlePageChange}
            onPageSizeChange={handlePageSizeChange}
            pageSizeOptions={[25, 50, 100, 200]}
        />
    {/if}

    {#if previewImage}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="fixed inset-0 z-[100] bg-black/90 flex items-center justify-center p-4 animate-in fade-in duration-200"
            onclick={() => (previewImage = null)}
        >
            <div class="relative max-w-4xl max-h-[90vh] w-full flex items-center justify-center">
                <button
                    type="button"
                    title="Cerrar previsualización"
                    onclick={() => (previewImage = null)}
                    class="absolute -top-12 right-0 text-white/70 hover:text-white transition-colors"
                >
                    <X size={32} />
                </button>
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
                <img
                    src={previewImage}
                    alt="Preview"
                    class="max-w-full max-h-[85vh] rounded-lg shadow-2xl object-contain"
                    onclick={(e) => e.stopPropagation()}
                />
            </div>
        </div>
    {/if}

    <!-- Category Modal -->
    {#if isCategoryModalOpen}
        <div class="fixed inset-0 bg-black/50 flex items-center justify-center p-4 z-[60] backdrop-blur-sm animate-in fade-in duration-200">
            <div class="bg-slate-900 rounded-2xl border border-slate-800 w-full max-w-md overflow-hidden shadow-2xl">
                <div class="p-6 border-b border-slate-800 flex justify-between items-center bg-slate-900/50">
                    <h2 class="text-xl font-bold text-white flex items-center gap-2">
                        <Tag class="text-indigo-500" />
                        {editingCategoryId ? 'Editar Categoría' : 'Gestión de Categorías'}
                    </h2>
                    <button
                        type="button"
                        title="Cerrar gestión de categorías"
                        onclick={() => {
                            isCategoryModalOpen = false;
                            editingCategoryId = null;
                            currentCategory = { name: '', description: '' };
                        }}
                        class="text-slate-400 hover:text-white transition-colors"
                    >
                        <X size={24} />
                    </button>
                </div>

                <div class="p-6">
                    <!-- Error message -->
                    {#if modalError}
                        <div class="mb-4 p-3 bg-rose-500/10 border border-rose-500/20 rounded-lg text-rose-400 text-sm flex items-center gap-2">
                            <AlertTriangle size={16} />
                            {modalError}
                        </div>
                    {/if}

                    <form onsubmit={handleCreateCategory} class="space-y-4 mb-6">
                        <div class="space-y-2">
                            <label for="cat-name" class="text-sm font-medium text-slate-400">
                                {editingCategoryId ? 'Editando categoría' : 'Nueva Categoría'}
                            </label>
                            <div class="flex gap-2">
                                <input
                                    id="cat-name"
                                    type="text"
                                    required
                                    title="Nombre de la categoría"
                                    class="flex-1 bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500"
                                    value={currentCategory.name}
                                    oninput={(e) => (currentCategory.name = e.currentTarget.value)}
                                    placeholder="Nombre de categoría"
                                />
                                <button
                                    type="submit"
                                    title={editingCategoryId ? 'Actualizar categoría' : 'Agregar categoría'}
                                    class={`${editingCategoryId ? 'bg-amber-600 hover:bg-amber-700' : 'bg-indigo-600 hover:bg-indigo-700'} text-white px-4 py-2 rounded-lg transition-colors`}
                                >
                                    {#if editingCategoryId}
                                        <Check size={20} />
                                    {:else}
                                        <Plus size={20} />
                                    {/if}
                                </button>
                            </div>
                            {#if editingCategoryId}
                                <button
                                    type="button"
                                    onclick={handleCancelEditCategory}
                                    class="w-full py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-lg text-sm transition-colors"
                                >
                                    Cancelar edición
                                </button>
                            {/if}
                            <input
                                type="text"
                                class="w-full bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500 text-sm"
                                value={currentCategory.description || ''}
                                oninput={(e) => (currentCategory.description = e.currentTarget.value)}
                                placeholder="Descripción (opcional)"
                            />
                        </div>
                    </form>

                    <div class="space-y-2 max-h-60 overflow-y-auto pr-2">
                        <p class="text-sm font-medium text-slate-400 block mb-2">Categorías Existentes</p>
                        {#if categories.length === 0}
                            <p class="text-slate-500 text-sm italic">No hay categorías registradas.</p>
                        {:else}
                            <div class="space-y-2">
                                {#each categories as cat (cat.id)}
                                    <div class={`bg-slate-800 p-3 rounded-lg border flex justify-between items-center transition-all ${editingCategoryId === cat.id
                                            ? 'border-amber-500/50 bg-amber-500/10'
                                            : 'border-slate-700 hover:border-slate-600'}`}>
                                        <div class="flex-1 min-w-0">
                                            <p class="text-slate-200 font-medium truncate">{cat.name}</p>
                                            {#if cat.description}
                                                <p class="text-xs text-slate-500 truncate">{cat.description}</p>
                                            {/if}
                                        </div>
                                        <div class="flex items-center gap-1 ml-2">
                                            <button
                                                type="button"
                                                title="Editar categoría"
                                                onclick={() => handleEditCategory(cat)}
                                                class={`p-1.5 rounded-lg transition-colors ${editingCategoryId === cat.id
                                                        ? 'bg-amber-500/20 text-amber-400'
                                                        : 'text-slate-500 hover:text-indigo-400 hover:bg-indigo-500/10'}`}
                                            >
                                                <Edit size={14} />
                                            </button>
                                            <button
                                                type="button"
                                                title="Eliminar categoría"
                                                onclick={() =>
                                                    (deleteCategoryConfirm = {
                                                        isOpen: true,
                                                        categoryId: cat.id,
                                                        categoryName: cat.name,
                                                    })}
                                                class="p-1.5 rounded-lg text-slate-500 hover:text-red-400 hover:bg-red-500/10 transition-colors"
                                            >
                                                <Trash2 size={14} />
                                            </button>
                                        </div>
                                    </div>
                                {/each}
                            </div>
                        {/if}
                    </div>
                </div>
            </div>
        </div>
    {/if}

    <!-- Delete Category Confirmation Modal -->
    {#if deleteCategoryConfirm.isOpen}
        <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div
                class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
                onclick={() => (deleteCategoryConfirm = { isOpen: false, categoryId: null, categoryName: '' })}></div>
            <div class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-6 w-full max-w-sm relative z-10 animate-in zoom-in-95 duration-200">
                <div class="flex flex-col items-center text-center">
                    <div class="w-16 h-16 rounded-full bg-rose-500/10 flex items-center justify-center text-rose-500 mb-4">
                        <Trash2 size={32} />
                    </div>
                    <h3 class="text-xl font-bold text-white mb-2">¿Eliminar Categoría?</h3>
                    <p class="text-slate-400 mb-2 text-sm">
                        Esta acción no se puede deshacer. La categoría <span class="text-white font-semibold">"{deleteCategoryConfirm.categoryName}"</span> será eliminada permanentemente.
                    </p>
                    <p class="text-xs text-amber-400 mb-8">
                        Los productos en esta categoría quedarán sin categoría asignada.
                    </p>
                    <div class="flex w-full gap-3">
                        <button
                            type="button"
                            onclick={() => (deleteCategoryConfirm = { isOpen: false, categoryId: null, categoryName: '' })}
                            class="flex-1 px-4 py-2.5 rounded-xl bg-slate-800 text-slate-300 font-semibold hover:bg-slate-700 transition-colors"
                        >
                            Cancelar
                        </button>
                        <button
                            type="button"
                            onclick={confirmDeleteCategory}
                            class="flex-1 px-4 py-2.5 rounded-xl bg-gradient-to-r from-rose-500 to-pink-600 text-white font-semibold hover:opacity-90 transition-opacity shadow-lg shadow-rose-500/20"
                        >
                            Eliminar
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}

    <!-- Image Selection Modal -->
    {#if isImageSelectionModalOpen}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="fixed inset-0 z-[70] bg-black/60 flex items-center justify-center p-4 animate-in fade-in duration-200"
            onclick={() => (isImageSelectionModalOpen = false)}
        >
            <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
            <div class="bg-slate-900 rounded-2xl border border-slate-800 w-full max-w-3xl p-6 shadow-2xl overflow-hidden flex flex-col max-h-[85vh]" onclick={(e) => e.stopPropagation()}>
                <div class="flex justify-between items-center mb-4">
                    <h3 class="text-xl font-bold text-white flex items-center gap-2">
                        <Search class="text-indigo-500" />
                        Seleccionar Imagen
                    </h3>
                    <button
                        type="button"
                        onclick={() => (isImageSelectionModalOpen = false)}
                        class="text-slate-400 hover:text-white transition-colors"
                    >
                        <X size={24} />
                    </button>
                </div>

                <div class="mb-4">
                    <p class="text-sm text-slate-400 mb-2">
                        Imágenes sugeridas para: <span class="text-white font-semibold">{currentProduct.name}</span>
                    </p>
                    {#if foundImages.length === 0}
                        <div class="p-8 border-2 border-dashed border-slate-700 rounded-xl flex flex-col items-center justify-center text-slate-500">
                            <Package size={48} class="mb-2 opacity-50" />
                            <p>No se encontraron imágenes sugeridas.</p>
                            <p class="text-xs mt-1">Intenta cambiar el nombre del producto.</p>
                        </div>
                    {:else}
                        <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-4 overflow-y-auto pr-2 pb-2 custom-scrollbar">
                            {#each foundImages as img, idx (idx)}
                                <button
                                    type="button"
                                    onclick={() => {
                                        currentProduct.image_url = img;
                                        isImageSelectionModalOpen = false;
                                    }}
                                    class={`group relative aspect-square rounded-xl overflow-hidden border-2 transition-all ${currentProduct.image_url === img
                                            ? 'border-indigo-500 ring-2 ring-indigo-500/50'
                                            : 'border-slate-700 hover:border-indigo-400'}`}
                                >
                                    <img
                                        src={img}
                                        alt={`Option ${idx}`}
                                        class="h-full w-full object-cover transition-transform duration-500 group-hover:scale-110"
                                        loading="lazy"
                                    />
                                    <div class="absolute inset-0 bg-black/0 group-hover:bg-black/20 transition-colors flex items-center justify-center opacity-0 group-hover:opacity-100">
                                        <span class="bg-indigo-600 text-white text-xs px-2 py-1 rounded-full shadow-lg transform translate-y-2 group-hover:translate-y-0 transition-transform">
                                            Seleccionar
                                        </span>
                                    </div>
                                </button>
                            {/each}
                        </div>
                    {/if}
                </div>

                <div class="mt-auto pt-4 border-t border-slate-800 text-xs text-slate-500 flex justify-between">
                    <span>Powered by Open Food Facts</span>
                    <span>{foundImages.length} resultados</span>
                </div>
            </div>
        </div>
    {/if}

    <!-- Product Modal -->
    {#if isModalOpen}
        <div class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm animate-in fade-in">
            <div class="bg-slate-900 rounded-2xl border border-slate-800 w-full max-w-2xl p-6 shadow-2xl max-h-[90vh] overflow-y-auto">
                <div class="flex justify-between items-center mb-6">
                    <h3 class="text-xl font-bold text-white flex items-center gap-2">
                        {#if isEditing}
                            <Edit class="text-indigo-500" />
                        {:else}
                            <Plus class="text-indigo-500" />
                        {/if}
                        {isEditing ? 'Editar Producto' : 'Nuevo Producto'}
                    </h3>
                    <button
                        type="button"
                        onclick={() => (isModalOpen = false)}
                        class="text-slate-400 hover:text-white transition-colors"
                    >
                        <X size={24} />
                    </button>
                </div>

                {#if modalError}
                    <div class="mb-4 p-3 bg-rose-500/10 border border-rose-500/20 text-rose-400 rounded-lg text-sm">
                        {modalError}
                    </div>
                {/if}

                <form onsubmit={handleSaveProduct} class="space-y-4">
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div class="space-y-2">
                            <label for="p-name" class="text-sm font-medium text-slate-400">Nombre del Producto</label>
                            <div class="relative">
                                <input
                                    id="p-name"
                                    type="text"
                                    required
                                    placeholder="Nombre del producto"
                                    title="Ingrese el nombre del producto"
                                    class="w-full bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 pr-10 text-white focus:outline-none focus:border-indigo-500"
                                    value={currentProduct.name || ''}
                                    oninput={(e) => (currentProduct.name = formatProductName(e.currentTarget.value))}
                                />
                                {#if currentProduct.name}
                                    <button
                                        type="button"
                                        onclick={() => (currentProduct.name = '')}
                                        class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-500 hover:text-white transition-colors"
                                        title="Limpiar nombre"
                                    >
                                        <X size={16} />
                                    </button>
                                {/if}
                            </div>
                        </div>
                        <div class="space-y-2">
                            <label for="p-barcode" class="text-sm font-medium text-slate-400">Código de Barras</label>
                            <div class="relative">
                                <Barcode class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" size={18} />
                                <input
                                    id="p-barcode"
                                    bind:this={modalBarcodeInputRef}
                                    type="text"
                                    placeholder="Escanee o ingrese código"
                                    title="Código de barras del producto"
                                    class="w-full pl-10 pr-10 bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500"
                                    value={currentProduct.barcode || ''}
                                    oninput={(e) => (currentProduct.barcode = e.currentTarget.value)}
                                />
                                <div class="absolute right-3 top-1/2 -translate-y-1/2 flex items-center gap-2">
                                    {#if isSearchingBarcode}
                                        <Loader2 size={18} class="text-indigo-500 animate-spin" />
                                    {/if}
                                    {#if currentProduct.barcode}
                                        <button
                                            type="button"
                                            onclick={() => (currentProduct.barcode = '')}
                                            class="text-slate-500 hover:text-white transition-colors"
                                            title="Limpiar código"
                                        >
                                            <X size={16} />
                                        </button>
                                    {/if}
                                </div>
                            </div>
                        </div>
                    </div>

                    <div class="space-y-2">
                        <label for="p-desc" class="text-sm font-medium text-slate-400">Descripción</label>
                        <textarea
                            id="p-desc"
                            placeholder="Descripción breve del producto"
                            title="Descripción del producto"
                            class="w-full bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500 h-20 resize-none"
                            value={currentProduct.description || ''}
                            oninput={(e) => (currentProduct.description = e.currentTarget.value)}
                        ></textarea>
                    </div>

                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div class="space-y-2">
                            <label for="p-cat" class="text-sm font-medium text-slate-400">Categoría</label>
                            <div class="flex gap-2">
                                <select
                                    id="p-cat"
                                    title="Seleccionar categoría"
                                    class="w-full bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500 appearance-none"
                                    value={currentProduct.category || ''}
                                    onchange={(e) => (currentProduct.category = e.currentTarget.value)}
                                >
                                    <option value="">Seleccionar Categoría...</option>
                                    {#each categories as cat (cat.id)}
                                        <option value={cat.name}>{cat.name}</option>
                                    {/each}
                                </select>
                                <button
                                    type="button"
                                    onclick={() => (isCategoryModalOpen = true)}
                                    class="bg-slate-700 hover:bg-slate-600 text-white px-3 rounded-lg transition-colors"
                                    title="Gestionar Categorías"
                                >
                                    <Tag size={18} />
                                </button>
                            </div>
                        </div>
                        <div class="space-y-2">
                            <label for="p-image" class="text-sm font-medium text-slate-400">Imagen del Producto</label>
                            <div class="flex gap-3 items-center">
                                <div class="flex-1 space-y-2">
                                    <input
                                        id="p-image"
                                        type="text"
                                        class="w-full bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500 text-sm"
                                        value={currentProduct.image_url || ''}
                                        oninput={(e) => (currentProduct.image_url = e.currentTarget.value)}
                                        placeholder="URL de la imagen..."
                                        title="URL de la imagen del producto"
                                    />
                                    {#if foundImages.length > 0}
                                        <p class="text-xs text-slate-500 flex items-center gap-1">
                                            <Search size={12} />
                                            {foundImages.length} imágenes sugeridas encontradas. Click en la miniatura para ver.
                                        </p>
                                    {/if}
                                </div>

                                <button
                                    type="button"
                                    class={`h-24 w-24 rounded-lg border-2 overflow-hidden flex-shrink-0 relative group cursor-pointer shadow-lg transition-all ${currentProduct.image_url
                                            ? 'border-slate-700 bg-slate-800'
                                            : 'border-dashed border-slate-600 bg-slate-800/50 hover:bg-slate-800 hover:border-indigo-500'}`}
                                    onclick={() => (isImageSelectionModalOpen = true)}
                                    title="Click para seleccionar imagen"
                                >
                                    {#if isSearchingImage}
                                        <div class="absolute inset-0 z-20 bg-slate-900/60 flex items-center justify-center backdrop-blur-[1px]">
                                            <Loader2 size={24} class="text-indigo-500 animate-spin" />
                                        </div>
                                    {/if}
                                    {#if currentProduct.image_url}
                                        <img
                                            src={currentProduct.image_url}
                                            alt="Preview"
                                            class="h-full w-full object-cover relative z-10 bg-slate-800"
                                            onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')}
                                        />
                                        <div class="absolute inset-0 flex items-center justify-center bg-black/0 group-hover:bg-black/40 transition-colors z-20">
                                            <Search size={24} class="text-white opacity-0 group-hover:opacity-100 transition-all duration-300 transform scale-50 group-hover:scale-100 drop-shadow-md" />
                                        </div>
                                    {:else}
                                        <div class="h-full w-full flex flex-col items-center justify-center text-slate-500 group-hover:text-indigo-400 transition-colors">
                                            <Package size={24} class="mb-1" />
                                            <span class="text-[10px] font-medium text-center px-1">Elegir</span>
                                        </div>
                                    {/if}
                                </button>
                            </div>
                        </div>
                    </div>

                    <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
                        <div class="space-y-2">
                            <label for="p-price" class="text-sm font-medium text-slate-400">Precio Venta</label>
                            <div class="relative">
                                <span class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500">$</span>
                                <input
                                    id="p-price"
                                    type="number"
                                    min="0"
                                    step="0.01"
                                    required
                                    placeholder="0.00"
                                    title="Precio de venta"
                                    class="w-full pl-8 bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500"
                                    value={currentProduct.price || ''}
                                    oninput={(e) => (currentProduct.price = parseFloat(e.currentTarget.value))}
                                />
                            </div>
                        </div>
                        <div class="space-y-2">
                            <label for="p-cost" class="text-sm font-medium text-slate-400">Costo</label>
                            <div class="relative">
                                <span class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500">$</span>
                                <input
                                    id="p-cost"
                                    type="number"
                                    min="0"
                                    step="0.01"
                                    placeholder="0.00"
                                    title="Costo unitario"
                                    class="w-full pl-8 bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500"
                                    value={currentProduct.cost || ''}
                                    oninput={(e) => (currentProduct.cost = parseFloat(e.currentTarget.value))}
                                />
                            </div>
                        </div>
                        <div class="space-y-2">
                            <label for="p-stock" class="text-sm font-medium text-slate-400">Existencias Iniciales</label>
                            <input
                                id="p-stock"
                                type="number"
                                min="0"
                                placeholder="0"
                                title="Cantidad en stock inicial"
                                class="w-full bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500"
                                value={currentProduct.stock || ''}
                                oninput={(e) => (currentProduct.stock = parseInt(e.currentTarget.value))}
                                disabled={isEditing}
                            />
                        </div>
                        <div class="space-y-2">
                            <label for="p-min" class="text-sm font-medium text-slate-400">Existencias Mínimas</label>
                            <input
                                id="p-min"
                                type="number"
                                min="0"
                                placeholder="5"
                                title="Mínimo para alerta de stock bajo"
                                class="w-full bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500"
                                value={currentProduct.min_stock || ''}
                                oninput={(e) => (currentProduct.min_stock = parseInt(e.currentTarget.value))}
                            />
                        </div>
                    </div>

                    <div class="flex justify-end gap-4 mt-6 pt-4 border-t border-slate-800">
                        <button
                            type="button"
                            onclick={() => (isModalOpen = false)}
                            class="px-4 py-2 text-slate-400 hover:text-white transition-colors"
                        >
                            Cancelar
                        </button>
                        <button
                            type="submit"
                            class="px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg shadow-lg shadow-indigo-500/20 transition-colors flex items-center gap-2"
                        >
                            <Save size={18} />
                            <span>Guardar Producto</span>
                        </button>
                    </div>
                </form>
            </div>
        </div>
    {/if}

    <!-- Stock Adjustment Modal -->
    {#if isStockModalOpen}
        <div class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm animate-in fade-in">
            <div class="bg-slate-900 rounded-2xl border border-slate-800 w-full max-w-md p-6 shadow-2xl">
                <div class="flex justify-between items-center mb-6">
                    <h3 class="text-xl font-bold text-white flex items-center gap-2">
                        <RefreshCw class="text-blue-500" />
                        Ajuste de Existencias
                    </h3>
                    <button
                        type="button"
                        onclick={() => (isStockModalOpen = false)}
                        class="text-slate-400 hover:text-white transition-colors"
                    >
                        <X size={24} />
                    </button>
                </div>

                <div class="mb-6 p-4 bg-slate-800 rounded-xl">
                    <p class="text-slate-400 text-sm mb-1">Producto</p>
                    <p class="text-white font-medium text-lg">{currentProduct.name}</p>
                    <p class="text-slate-400 text-sm mt-2">Existencias Actuales: <span class="text-white font-bold">{currentProduct.stock}</span></p>
                </div>

                <form onsubmit={handleStockSubmit} class="space-y-6">
                    <div class="flex gap-4 p-1 bg-slate-800 rounded-lg">
                        <button
                            type="button"
                            onclick={() => (stockAdjustment.type = 'add')}
                            class={`flex-1 py-2 px-4 rounded-md text-sm font-medium transition-all ${stockAdjustment.type === 'add'
                                    ? 'bg-emerald-500/20 text-emerald-400 shadow-sm'
                                    : 'text-slate-400 hover:text-white'}`}
                        >
                            <div class="flex items-center justify-center gap-2">
                                <TrendingUp size={16} />
                                Agregar
                            </div>
                        </button>
                        <button
                            type="button"
                            onclick={() => (stockAdjustment.type = 'subtract')}
                            class={`flex-1 py-2 px-4 rounded-md text-sm font-medium transition-all ${stockAdjustment.type === 'subtract'
                                    ? 'bg-rose-500/20 text-rose-400 shadow-sm'
                                    : 'text-slate-400 hover:text-white'}`}
                        >
                            <div class="flex items-center justify-center gap-2">
                                <TrendingDown size={16} />
                                Quitar
                            </div>
                        </button>
                    </div>

                    <div class="space-y-2">
                        <label for="stock-amount" class="text-sm font-medium text-slate-400">Cantidad</label>
                        <input
                            id="stock-amount"
                            type="number"
                            min="1"
                            required
                            class="w-full bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-indigo-500 text-center text-xl font-bold"
                            value={stockAdjustment.amount}
                            oninput={(e) => (stockAdjustment.amount = parseInt(e.currentTarget.value))}
                        />
                    </div>

                    <button
                        type="submit"
                        class="w-full py-3 bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg shadow-lg shadow-indigo-500/20 transition-colors font-medium"
                    >
                        Confirmar Ajuste
                    </button>
                </form>
            </div>
        </div>
    {/if}

    <!-- Delete Confirmation Modal -->
    {#if deleteConfirm.isOpen}
        <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div
                class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
                onclick={() => (deleteConfirm = { isOpen: false, productId: null, productName: null })}></div>
            <div class="bg-slate-900 border border-slate-800 rounded-2xl shadow-2xl p-6 w-full max-w-sm relative z-10 animate-in zoom-in-95 duration-200">
                <div class="flex flex-col items-center text-center">
                    <div class="w-16 h-16 bg-red-500/10 rounded-full flex items-center justify-center mb-4 border border-red-500/20">
                        <AlertTriangle class="text-red-500" size={32} />
                    </div>
                    <h3 class="text-xl font-bold text-slate-100 mb-2">
                        ¿Eliminar Producto?
                    </h3>
                    <p class="text-slate-400 text-sm mb-6">
                        Esta acción no se puede deshacer. El producto <span class="text-white font-semibold">"{deleteConfirm.productName}"</span> y su historial se perderán permanentemente.
                    </p>
                    <div class="flex gap-3 w-full">
                        <button
                            type="button"
                            onclick={() => (deleteConfirm = { isOpen: false, productId: null, productName: null })}
                            class="flex-1 px-4 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold rounded-xl transition-colors border border-slate-700"
                        >
                            Cancelar
                        </button>
                        <button
                            type="button"
                            onclick={handleConfirmDelete}
                            class="flex-1 px-4 py-2.5 bg-red-600 hover:bg-red-700 text-white font-semibold rounded-xl transition-all shadow-lg shadow-red-600/20 active:scale-95"
                        >
                            Eliminar
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}
</div>
