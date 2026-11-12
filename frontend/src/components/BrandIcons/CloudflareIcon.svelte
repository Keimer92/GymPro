<script lang="ts">
    interface BrandIconProps {
        size?: number;
        class?: string;
        mono?: boolean;
    }

    let { size = 20, class: className = '', mono = false }: BrandIconProps = $props();

    // Marca oficial de Cloudflare (nube naranja). En modo `mono` usa currentColor.
    const fill = $derived(mono ? 'currentColor' : '#F38020');
</script>

<svg
    viewBox="0 0 24 24"
    width={size}
    height={size}
    class={className}
    preserveAspectRatio="xMidYMid meet"
    aria-hidden="true"
>
    <path
        fill={fill}
        d="M20.31 3.21a9.95 9.95 0 0 0-8.23-1.4A10.18 10.18 0 0 0 2.7 9.66a9.62 9.62 0 0 0 1.44 7.35A9.78 9.78 0 0 0 11.4 19.8a9.82 9.82 0 0 0 8.06-4.79l.13-.21-1.15-1.76-2.13-1.23-2.14-1.24-1.5-2.6a2.34 2.34 0 0 0-.59-.67 2.4 2.4 0 0 0-2.06-.42 2.36 2.36 0 0 0-1.62 1.13 2.32 2.32 0 0 0-.28 1.81l.66 2.3 1.15 4.15.33 1.2a2.36 2.36 0 0 0 .58.84 2.4 2.4 0 0 0 2.05.44 2.37 2.37 0 0 0 1.15-.57l.09-.09 4.43-5.74a.43.43 0 0 0 .13-.22.45.45 0 0 0-.08-.38.46.46 0 0 0-.34-.2h-2.13l-2.63-.91-2.63-.91a.45.45 0 0 1-.2-.76 2.36 2.36 0 0 1 1.46-.51h6.68a2.36 2.36 0 0 0 2.36-2.36V5.57a2.36 2.36 0 0 0-2.36-2.36z"
    />
</svg>
