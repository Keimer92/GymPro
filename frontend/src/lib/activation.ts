import { Call } from '@wailsio/runtime';

// Resultado del Worker de activaciones tal como lo devuelve LicenseService.
// Se llama por nombre para no depender de bindings generados antes del build.
export interface ActivationResult {
    status: 'pending' | 'approved' | 'revoked' | string;
    token?: string;
    hwid: string;
    message?: string;
}

export function syncActivation(): Promise<ActivationResult> {
    return Call.ByName('gympro.LicenseService.SyncActivation') as Promise<ActivationResult>;
}
