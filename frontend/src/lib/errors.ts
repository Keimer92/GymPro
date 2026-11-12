/**
 * Tauri rechazaba `invoke` con un string plano; Wails lo envuelve en un Error
 * (RuntimeError) cuyo `.message` es ese mismo string. Este helper normaliza el
 * mensaje para que los toasts digan exactamente lo mismo que en la app vieja.
 */
export function errMessage(error: unknown): string {
    if (error instanceof Error) return error.message;
    if (typeof error === "string") return error;
    return String(error);
}
