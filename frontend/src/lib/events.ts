import { Events } from "@wailsio/runtime";

/**
 * Equivalente a `listen()` de Tauri: devuelve una función para cancelar la
 * suscripción. Los eventos backend→frontend conservan sus nombres originales:
 * fingerprint-scanned, whatsapp-status, whatsapp-outbound-message,
 * whatsapp-message-sent.
 */
export function onEvent<T = unknown>(name: string, handler: (payload: T) => void): () => void {
    return Events.On(name, (event: { data?: T }) => {
        handler((event?.data ?? (event as unknown as T)) as T);
    });
}

export const emitEvent = Events.Emit;
