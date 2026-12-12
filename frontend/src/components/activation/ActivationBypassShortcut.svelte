<script lang="ts">
    import { onMount } from 'svelte';
    import { replace } from 'svelte-spa-router';
    import { toast } from 'svelte-sonner';
    import {
        activationBypassStorageKey,
        devLicenseKey,
        matchesActivationBypassCredentials,
    } from '../../lib/activation-bypass';
    import { emitEvent } from '../../lib/events';

    let isOpen = $state(false);
    let username = $state('');
    let password = $state('');
    let errorMessage = $state('');
    let dialogElement = $state<HTMLDialogElement | undefined>();

    onMount(() => {
        window.addEventListener('keydown', handleKeydown, true);
        return () => window.removeEventListener('keydown', handleKeydown, true);
    });

    $effect(() => {
        if (!dialogElement) return;
        if (isOpen && !dialogElement.open) dialogElement.showModal();
        else if (!isOpen && dialogElement.open) dialogElement.close();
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
        if (isOpen) closeModal();
        else {
            isOpen = true;
            errorMessage = '';
        }
    }

    function closeModal() {
        isOpen = false;
        password = '';
        errorMessage = '';
    }

    function handleCancel(event: Event) {
        event.preventDefault();
        closeModal();
    }

    function handleDialogClick(event: MouseEvent) {
        if (event.target === dialogElement) closeModal();
    }

    function handleSubmit(event: SubmitEvent) {
        event.preventDefault();

        if (!matchesActivationBypassCredentials(username, password)) {
            errorMessage = 'Usuario o contraseña incorrectos.';
            return;
        }

        try {
            localStorage.setItem(activationBypassStorageKey, 'true');
            // Deja el programa "full activado": la licencia de prueba se reconoce
            // como válida en todas las pantallas (estado de licencia, reactivación).
            localStorage.setItem('license_key', devLicenseKey);
        } catch (error) {
            console.error('Error al habilitar el acceso de pruebas:', error);
            errorMessage = 'No se pudo guardar el acceso de prueba en este equipo.';
            return;
        }

        closeModal();
        toast.success('Acceso de pruebas habilitado');
        emitEvent('license-updated', {});
        replace('/login');
    }
</script>

{#if isOpen}
    <dialog
        bind:this={dialogElement}
        class="fixed inset-0 m-auto w-[calc(100vw-2rem)] max-w-sm overflow-hidden rounded-xl border border-slate-700 bg-slate-900 p-0 text-left text-white shadow-2xl shadow-black/40"
        aria-labelledby="dev-activation-title"
        aria-describedby="dev-activation-description"
        oncancel={handleCancel}
        onclick={handleDialogClick}
    >
        <header class="border-b border-slate-800 px-5 py-4">
            <h2 id="dev-activation-title" class="text-lg font-semibold text-white">Acceso de pruebas</h2>
            <p id="dev-activation-description" class="mt-1 text-sm text-slate-400">
                Disponible únicamente en esta pantalla de activación.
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
{/if}

<style>
    dialog::backdrop {
        background: rgb(2 6 23 / 0.8);
        backdrop-filter: blur(4px);
    }
</style>
