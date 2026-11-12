export const activationBypassStorageKey = 'gympro_dev_activation_bypass';
const activationBypassUsername = 'Keimer';
const activationBypassPassword = 'Keimer92';

export function hasActivationBypass(): boolean {
    return localStorage.getItem(activationBypassStorageKey) === 'true';
}

export function matchesActivationBypassCredentials(username: string, password: string): boolean {
    return username === activationBypassUsername && password === activationBypassPassword;
}
