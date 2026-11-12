<script lang="ts">
    import { onMount } from 'svelte';
    import { replace, router } from 'svelte-spa-router';
    import { toast } from 'svelte-sonner';
    import {
        devActivationBypassStorageKey,
        devActivationTestEnabled,
        matchesDevActivationCredentials,
    } from '../../lib/dev-activation';

    let isOpen = $state(false);
    let username = $state('');
    let password = $state('');
    let errorMessage = $state('');

    onMount(() => {
        if (!devActivationTestEnabled) return;

        window.addEventListener('keydown', handleKeydown, true);
        return () => window.removeEventListener('keydown', handleKeydown, true);
    });

    function handleKeydown(event: KeyboardEvent) {
        if (isOpen && event.key === 'Escape') {
            closeModal();
            return;
        }

        if (
            event.key.toLowerCase() !== 'k' ||
            !event.ctrlKey ||
            !event.shiftKey ||
            event.altKey ||
            event.metaKey
        ) {
            return;
        }

        event.preventDefault();
        event.stopPropagation();
        isOpen = !isOpen;
        errorMessage = '';
    }

    function closeModal() {
        isOpen = false;
        password = '';
        errorMessage = '';
    }

    function handleSubmit(event: SubmitEvent) {
        event.preventDefault();

        if (!matchesDevActivationCredentials(username, password)) {
            errorMessage = 'Usuario o contraseña incorrectos.';
            return;
        }

        try {
            localStorage.setItem(devActivationBypassStorageKey, 'true');
            closeModal();
            toast.success('Acceso de pruebas habilitado');
            if (router.location === '/activation') replace('/login');
        } catch (error) {
            console.error('Error al habilitar el acceso de pruebas:', error);
            errorMessage = 'No se pudo guardar el acceso de prueba en este equipo.';
        }
    }
</script>

{#if devActivationTestEnabled && isOpen}
    <div
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/80 p-4 backdrop-blur-sm"
        role="presentation"
        onclick={(event) => event.target === event.currentTarget && closeModal()}
    >
        <dialog
            open
            class="relative m-0 w-full max-w-sm overflow-hidden rounded-xl border border-slate-700 bg-slate-900 p-0 text-left shadow-2xl shadow-black/40"
            aria-modal="true"
            aria-labelledby="dev-activation-title"
            aria-describedby="dev-activation-description"
        >
            <header class="border-b border-slate-800 px-5 py-4">
                <h2 id="dev-activation-title" class="text-lg font-semibold text-white">Acceso de pruebas</h2>
                <p id="dev-activation-description" class="mt-1 text-sm text-slate-400">
                    Función disponible únicamente en modo de desarrollo.
                </p>
            </header>

            <form onsubmit={handleSubmit} class="space-y-4 p-5">
                <div>
                    <label for="dev-activation-username" class="mb-1 block text-sm font-medium text-slate-300">
                        Usuario
                    </label>
                    <!-- svelte-ignore a11y_autofocus -->
                    <input
                        id="dev-activation-username"
                        type="text"
                        bind:value={username}
                        autocomplete="username"
                        required
                        autofocus
                        class="w-full rounded-lg border border-slate-700 bg-slate-800 px-3 py-2.5 text-white focus:border-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-500/30"
                    />
                </div>

                <div>
                    <label for="dev-activation-password" class="mb-1 block text-sm font-medium text-slate-300">
                        Contraseña
                    </label>
                    <input
                        id="dev-activation-password"
                        type="password"
                        bind:value={password}
                        autocomplete="current-password"
                        required
                        class="w-full rounded-lg border border-slate-700 bg-slate-800 px-3 py-2.5 text-white focus:border-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-500/30"
                    />
                </div>

                {#if errorMessage}
                    <p class="text-sm text-red-300" role="alert">{errorMessage}</p>
                {/if}

                <div class="flex justify-end gap-3 pt-1">
                    <button
                        type="button"
                        onclick={closeModal}
                        class="rounded-lg border border-slate-700 px-4 py-2 text-sm font-medium text-slate-300 transition-colors hover:bg-slate-800 hover:text-white focus:outline-none focus:ring-2 focus:ring-indigo-500"
                    >
                        Cancelar
                    </button>
                    <button
                        type="submit"
                        class="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold text-white transition-colors hover:bg-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-400 focus:ring-offset-2 focus:ring-offset-slate-900"
                    >
                        Habilitar pruebas
                    </button>
                </div>
            </form>
        </dialog>
    </div>
{/if}
