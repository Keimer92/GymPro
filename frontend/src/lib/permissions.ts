import { app } from "./app-store.svelte.js";

/** Espejo de utils/permissions.ts: lee el usuario de la sesión en cada llamada. */
export function usePermissions() {
    const read = () => {
        const user = app.user;
        return { user, permissions: user?.permissions ?? [] };
    };

    const can = (permission: string): boolean => {
        const { user, permissions } = read();
        if (!user) return false;
        if (permissions.includes("*")) return true;
        return permissions.includes(permission);
    };

    const canAll = (perms: string[]): boolean => {
        const { user, permissions } = read();
        if (!user) return false;
        if (permissions.includes("*")) return true;
        return perms.every((p) => permissions.includes(p));
    };

    const canAny = (perms: string[]): boolean => {
        const { user, permissions } = read();
        if (!user) return false;
        if (permissions.includes("*")) return true;
        return perms.some((p) => permissions.includes(p));
    };

    const isAdminNow = (): boolean => {
        const { user, permissions } = read();
        return permissions.includes("*") || user?.role?.toLowerCase() === "admin";
    };

    // Getter: se evalúa dentro del effect de renderizado del componente, así
    // que reacciona cuando cambia el usuario de la sesión.
    return { can, canAll, canAny, get isAdmin() { return isAdminNow(); } };
}
