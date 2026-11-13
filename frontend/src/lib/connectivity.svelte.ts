import { ConnectivityService } from '../../bindings/gympro';

/**
 * Estado de conexión a internet del equipo. Los servicios que dependen de la
 * red (WhatsApp, Google Drive y la nube D1) lo usan para decir "sin conexión"
 * en lugar de mostrar un error técnico de red.
 *
 * Se combina el evento `online`/`offline` del navegador (instantáneo, pero sólo
 * mira el adaptador) con una comprobación real en Go cada 30 s.
 */
const POLL_MS = 30_000;

class ConnectivityStore {
    online = $state(true);
    checked = $state(false);

    private timer: ReturnType<typeof setInterval> | null = null;
    private checking = false;

    start() {
        if (typeof window === 'undefined' || this.timer) return;
        window.addEventListener('offline', this.handleOffline);
        window.addEventListener('online', this.handleOnline);
        void this.check();
        this.timer = setInterval(() => void this.check(), POLL_MS);
    }

    private handleOffline = () => {
        this.online = false;
        this.checked = true;
    };

    private handleOnline = () => {
        void this.check();
    };

    async check() {
        if (this.checking) return;
        this.checking = true;
        try {
            const status = await ConnectivityService.Check();
            if (status) {
                this.online = status.online;
                this.checked = true;
            }
        } catch (error) {
            // Un fallo del puente no significa que no haya internet.
            console.warn('No se pudo comprobar la conexión:', error);
        } finally {
            this.checking = false;
        }
    }
}

export const connectivity = new ConnectivityStore();
