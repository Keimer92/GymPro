export const activationBypassStorageKey = 'gympro_dev_activation_bypass';

// Clave de licencia de prueba que deja el programa "full activado" cuando se
// usa el acceso de desarrollo (usuario/contraseña). NO es un token firmado por
// el Activator: la UI la reconoce como activación plena de pruebas y, al igual
// que el bypass, no sustituye a una licencia real emitida por el Activator.
export const devLicenseKey = 'GYMPRO_DEV_ACTIVATION_KEY';

const activationBypassUsername = 'Keimer';
const activationBypassPassword = 'Keimer92';

export function hasActivationBypass(): boolean {
    return localStorage.getItem(activationBypassStorageKey) === 'true';
}

export function isDevActivationLicense(key: string): boolean {
    return key === devLicenseKey;
}

// Acceso de pruebas activo: bypass guardado O licencia de prueba presente.
export function isDevActivationActive(): boolean {
    return hasActivationBypass() || isDevActivationLicense(localStorage.getItem('license_key') ?? '');
}

export function matchesActivationBypassCredentials(username: string, password: string): boolean {
    return username === activationBypassUsername && password === activationBypassPassword;
}
