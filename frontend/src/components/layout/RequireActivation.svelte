<script lang="ts">
    import type { Snippet } from 'svelte';

    let { children }: { children?: Snippet } = $props();

    // Activación desactivada temporalmente por motivos de pruebas: la app entra
    // directo al login sin verificar licencia. Para reactivarla, restaurar la
    // comprobación con LicenseService / hasActivationBypass y la redirección a
    // /activation (ver historial de git).
</script>

{@render children?.()}
