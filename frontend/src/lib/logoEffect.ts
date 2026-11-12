import type { LogoEffect } from "./app-store.svelte.js";

export const LOGO_EFFECT_OPTIONS: { value: LogoEffect; label: string }[] = [
    { value: "sheen", label: "Barrido de luz" },
    { value: "gradient", label: "Gradiente animado" },
    { value: "ring", label: "Anillo de neón" },
    { value: "float", label: "Flotar con glow" },
    { value: "none", label: "Estático (limpio)" },
    { value: "nudge", label: "Bamboleo periódico" },
];

export const logoEffectClass = (effect: LogoEffect): string => `logo-effect-${effect}`;
