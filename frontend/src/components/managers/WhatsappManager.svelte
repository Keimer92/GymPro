<script lang="ts">
    import { onMount } from 'svelte';
    import QRCode from 'qrcode';
    import { WhatsappService } from '../../../bindings/gympro';
    import { app, type WhatsappStatus as StoreWhatsappStatus } from '../../lib/app-store.svelte';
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

        // AUTO-INICIO de WhatsApp al arranque: si hay sesión guardada se conecta solo.
        (async () => {
            try {
                console.log('WA_TRACE: Solicitando inicio automático del motor...');
                await WhatsappService.StartWhatsApp(null);
            } catch (error) {
                console.error('Error en el auto-inicio de WhatsApp:', error);
            }

            // Estado inicial para mostrar en la UI
            try {
                const initialStatus = await WhatsappService.GetWhatsAppStatus();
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

        return () => {
            disposed = true;
            off();
        };
    });
</script>
