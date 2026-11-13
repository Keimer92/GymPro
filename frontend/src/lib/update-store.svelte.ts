import { UpdateService } from '../../bindings/gympro';
import type { UpdateInfo } from '../../bindings/gympro/internal/services/models';
import { errMessage } from './errors';

/**
 * Estado de actualizaciones compartido por el aviso automático (UpdateManager)
 * y la pestaña Info del Sistema. El backend consulta el manifiesto del Worker
 * y, si hay una versión nueva, expone el instalador para descargarlo.
 */
class UpdateStore {
    info = $state<UpdateInfo | null>(null);
    checking = $state(false);
    downloading = $state(false);
    installing = $state(false);
    progress = $state(0);
    error = $state('');
    dismissed = $state(false);
    loaded = $state(false);

    get current(): string {
        return this.info?.current ?? '';
    }

    get available(): boolean {
        return this.info?.available === true && !this.dismissed;
    }

    async loadInfo() {
        if (this.loaded) return;
        try {
            this.info = await UpdateService.Info();
            this.loaded = true;
        } catch {
            // Sin bridge (web) o error puntual: la UI muestra la versión vacía.
        }
    }

    /**
     * Consulta el manifiesto. En modo automático (al abrir la app) los errores
     * se ignoran; en modo manual se propagan para mostrar un toast.
     */
    async check(manual = false): Promise<UpdateInfo | null> {
        if (this.checking || this.downloading || this.installing) return null;
        this.checking = true;
        this.error = '';
        try {
            const result = await UpdateService.Check();
            this.info = result;
            this.loaded = true;
            if (result?.available) this.dismissed = false;
            return result;
        } catch (err) {
            if (manual) this.error = errMessage(err);
            return null;
        } finally {
            this.checking = false;
        }
    }

    async install() {
        if (this.downloading || this.installing) return;
        this.downloading = true;
        this.progress = 0;
        this.error = '';
        try {
            await UpdateService.DownloadAndInstall();
            // El backend lanza el instalador y cierra la app: esta vista queda
            // en "Reiniciando…" hasta que el proceso termina.
            this.installing = true;
        } catch (err) {
            this.error = errMessage(err);
        } finally {
            this.downloading = false;
        }
    }

    setProgress(percent: number) {
        this.progress = Math.max(0, Math.min(100, percent));
    }

    dismiss() {
        this.dismissed = true;
    }
}

export const update = new UpdateStore();
