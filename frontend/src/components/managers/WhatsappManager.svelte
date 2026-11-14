<script lang="ts">
    import { onMount } from 'svelte';
    import QRCode from 'qrcode';
    import { toast } from 'svelte-sonner';
    import { WhatsappService } from '../../../bindings/gympro';
    import { app, type WhatsappStatus as StoreWhatsappStatus } from '../../lib/app-store.svelte';
    import { connectivity } from '../../lib/connectivity.svelte';
    import { onEvent } from '../../lib/events';

    interface WhatsappStatusPayload {
        status: string;
        qr: string | null;
        message: string | null;
        client_info: string | null;
    }

    onMount(() => {
        let disposed = false;

        const off = onEvent<WhatsappStatusPayload>('whatsapp-status', (payload) => {
            if (disposed) return;
            const { status, qr, message, client_info } = payload;

            // Una conexión limpia descarta cualquier aviso de sesión corrupta.
            if (status === 'connected') {
                app.setWhatsappSessionError(null);
            }

            app.setWhatsappStatus(status as StoreWhatsappStatus);
            if (message) {
                console.log('WA_TRACE: Status message:', message);
                app.setWhatsappMessage(message);
            }

            if (client_info !== undefined) {
                app.setWhatsappClientInfo(client_info);
            }

            if (qr && qr.length > 0) {
                console.log('WA_TRACE: QR recibido, longitud:', qr.length);
                QRCode.toDataURL(qr, {
                    width: 400,
                    margin: 2,
                    color: { dark: '#0f172a', light: '#ffffff' },
                })
                    .then((url) => {
                        console.log('WA_TRACE: QR convertido exitosamente, URL length:', url.length);
                        app.setWhatsappQr(url);
                    })
                    .catch((err) => {
                        console.error('QR Generate error in manager:', err);
                        app.setWhatsappQr(null);
                    });
            } else if (status === 'qr') {
                // Keep QR code if already set, don't clear it
                console.log('WA_TRACE: Status is qr, ensuring QR code is visible');
            } else if (status === 'connected') {
                console.log('WA_TRACE: Status connected, clearing QR');
                app.setWhatsappQr(null);
            } else if (status === 'disconnected') {
                console.log('WA_TRACE: Status disconnected, clearing client info');
                app.setWhatsappClientInfo(null);
            }
        });

        // Estado inicial para mostrar en la UI (local, no necesita red).
        (async () => {
            try {
                const initialStatus = await WhatsappService.GetWhatsAppStatus();
                if (disposed) return;
                if (initialStatus) {
                    app.setWhatsappStatus(initialStatus.status as StoreWhatsappStatus);
                    if (initialStatus.message) app.setWhatsappMessage(initialStatus.message);
                    if (initialStatus.client_info !== undefined) {
                        app.setWhatsappClientInfo(initialStatus.client_info);
                    }
                }
            } catch (error) {
                console.warn('Could not fetch initial WhatsApp status:', error);
            }
        })();

        // Aviso de sesión corrupta (Bad MAC / fallo de descifrado Signal).
        const offSessionErr = onEvent<{ message?: string }>('whatsapp-session-error', (payload) => {
            if (disposed) return;
            console.warn('WA_SESSION_ERROR:', payload?.message);
            app.setWhatsappSessionError(payload?.message || 'Sesión de WhatsApp inválida. Vuelve a escanear el QR.');
            // Sin este aviso el usuario solo veía el punto rojo en la barra
            // superior y los recibos fallaban sin explicación.
            toast.warning('Sesión de WhatsApp inválida. Vuelve a vincular en Configuración → WhatsApp.', {
                id: 'wa-session-error',
                duration: 15000,
            });
        });

        return () => {
            disposed = true;
            off();
            offSessionErr();
        };
    });

    // AUTO-INICIO del motor: sólo con internet. Si la app arrancó sin red (por
    // ejemplo con el inicio automático de Windows), se intenta al reconectar.
    // Se espera a la primera comprobación real (`checked`) para no arrancar el
    // motor en un equipo que acaba de encenderse sin red.
    let engineStarted = false;
    $effect(() => {
        if (!connectivity.checked || !connectivity.online || engineStarted) return;
        engineStarted = true;
        console.log('WA_TRACE: Solicitando inicio automático del motor...');
        WhatsappService.StartWhatsApp(null).catch((error) => {
            console.error('Error en el auto-inicio de WhatsApp:', error);
        });
    });
</script>
