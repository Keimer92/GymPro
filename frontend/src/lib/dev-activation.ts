export const devActivationTestEnabled =
    import.meta.env.MODE === 'development' &&
    import.meta.env.VITE_GYMPRO_DEV_ACTIVATION_TEST === 'true';

export const devActivationBypassStorageKey = 'gympro_dev_activation_bypass';

export function hasDevActivationBypass(): boolean {
    return devActivationTestEnabled && localStorage.getItem(devActivationBypassStorageKey) === 'true';
}

export function matchesDevActivationCredentials(username: string, password: string): boolean {
    const expectedUsername = import.meta.env.VITE_GYMPRO_DEV_ACTIVATION_USER;
    const expectedPassword = import.meta.env.VITE_GYMPRO_DEV_ACTIVATION_PASSWORD;

    return (
        devActivationTestEnabled &&
        Boolean(expectedUsername && expectedPassword) &&
        username === expectedUsername &&
        password === expectedPassword
    );
}
