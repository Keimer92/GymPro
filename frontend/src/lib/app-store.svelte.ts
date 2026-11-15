import type { DateText } from "./types";
import { SettingsService } from '../../bindings/gympro';
import { onEvent } from './events';

export type Theme = "system" | "light" | "dark";
export type LogoEffect = "sheen" | "gradient" | "ring" | "float" | "none" | "nudge";
export type NavigationMode = "sidebar" | "tabs";
export type SensorMode = "attendance" | "enrollment" | "identification";
/** Estado real del lector de huellas, publicado por el escaneo de fondo. */
export type SensorState = "starting" | "connected" | "disconnected" | "unavailable";
export type WhatsappStatus = "disconnected" | "connecting" | "connected" | "qr";

export interface SessionUser {
    id: string;
    username: string;
    full_name: string;
    role: string;
    photo_url?: string;
    permissions: string[];
}

export interface ReceiptSettings {
    gymName: string;
    address: string;
    phone: string;
    headerText: string;
    footerText: string;
}

export interface Notification {
    id: string;
    title: string;
    message: string;
    type: "warning" | "error" | "success" | "info";
    timestamp: string;
    read: boolean;
}

/** Espejo de services.CloudStatus: la credencial vive en la BD, nunca aquí. */
export interface CloudStatus {
    configured: boolean;
    realtimeConnected: boolean;
    workerUrl: string;
    deviceId: string;
    lastSync: string | null;
    lastPushSync: string | null;
    pendingRows: number;
    pendingDeletes: number;
    brake: string;
    tables: string[];
}

export const emptyCloudStatus = (): CloudStatus => ({
    configured: false,
    realtimeConnected: false,
    workerUrl: "",
    deviceId: "",
    lastSync: null,
    lastPushSync: null,
    pendingRows: 0,
    pendingDeletes: 0,
    brake: "",
    tables: [],
});

export interface WhatsAppLog {
    id: string;
    type: "payment" | "reminder" | "test" | "other";
    recipientName: string;
    phoneNumber: string;
    status: "success" | "error";
    errorMessage?: string;
    messageText?: string;
    timestamp: string;
}

const STORAGE_KEY = "app-storage";

// Plantilla anterior: tenía una frase en inglés ("sigue enjoying your progress").
// Se conserva solo para poder migrar los mensajes ya guardados.
const legacyReminderMessage =
    "¡Hola {memberName}! 👋\n\nTu membresía *{planName}* está por vencer {daysText} 📅\n\n📆 Fecha: *{expiryDate}*\n\n💪 ¡No pares tu rutina! Renueva pronto y sigue enjoying your progress.\n\n¡Te esperamos en el gimnasio! 🏋️";

const defaultReminderMessage =
    "¡Hola {memberName}! 👋\n\nTu membresía *{planName}* está por vencer {daysText} 📅\n\n📆 Fecha: *{expiryDate}*\n\n💪 ¡No pares tu rutina! Renueva pronto y sigue con tu progreso.\n\n¡Te esperamos en el gimnasio! 🏋️";

// Actualiza únicamente el texto por defecto antiguo; los mensajes
// personalizados por el usuario se respetan tal cual.
const normalizeReminderMessage = (message?: string) =>
    message === legacyReminderMessage ? defaultReminderMessage : message;

const clamp255 = (v: number) => Math.max(0, Math.min(255, Math.round(v)));

const parseHex = (h: string) => {
    const c = h.replace("#", "");
    const n = c.length === 3 ? c.split("").map((x) => x + x).join("") : c;
    return {
        r: parseInt(n.substring(0, 2), 16),
        g: parseInt(n.substring(2, 4), 16),
        b: parseInt(n.substring(4, 6), 16),
    };
};

const toHex = (r: number, g: number, b: number) =>
    "#" +
    clamp255(r).toString(16).padStart(2, "0") +
    clamp255(g).toString(16).padStart(2, "0") +
    clamp255(b).toString(16).padStart(2, "0");

const adjust = (v: number, amt: number) => clamp255(v + amt);

export function setAccentCSSVars(hex: string) {
    if (typeof document === "undefined" || !hex) return;
    const { r, g, b } = parseHex(hex);
    const root = document.documentElement;
    root.style.setProperty("--accent-400", toHex(adjust(r, 24), adjust(g, 24), adjust(b, 24)));
    root.style.setProperty("--accent-500", hex);
    root.style.setProperty("--accent-600", toHex(adjust(r, -26), adjust(g, -26), adjust(b, -26)));
}

const getInitialTheme = (): Theme => {
    if (typeof window !== "undefined") {
        const storedTheme = localStorage.getItem("gympro-theme-preference");
        if (storedTheme === "system" || storedTheme === "light" || storedTheme === "dark") return storedTheme;
    }
    return "system";
};

function applyTheme(theme: Theme) {
    if (typeof document === "undefined") return;
    const prefersDark = typeof window !== "undefined" && window.matchMedia("(prefers-color-scheme: dark)").matches;
    document.documentElement.classList.toggle("dark", theme === "dark" || (theme === "system" && prefersDark));
}

/** Espejo de useAppStore (zustand+persist): mismos campos, misma clave y mismo partialize. */
class AppStore {
    hasHydrated = $state(false);

    // El sidebar arranca siempre colapsado para dejar más espacio de trabajo.
    isSidebarOpen = $state(false);
    sidebarWidth = $state(280);
    appName = $state("Malpaisillo Gym");
    title = $state("Resumen");

    theme = $state<Theme>(getInitialTheme());
    logo = $state<string | null>(null);
    logoEffect = $state<LogoEffect>("none");
    accentColor = $state("#007aff");
    receiptSettings = $state<ReceiptSettings>({
        gymName: "MALPAISILLO GYM",
        address: "Ferreteria Narvaez 2C. al Oeste.",
        phone: "Tel.: 8624 - 2306",
        headerText: "Recibo",
        footerText: "¡Gracias por tu Preferencia!",
    });

    user = $state<SessionUser | null>(null);
    refreshTrigger = $state(0);

    isSyncing = $state(false);
    syncPaused = $state(false);

    sensorMode = $state<SensorMode>("attendance");
    /** El indicador "Sensor activo" solo debe mostrarse cuando el backend
     *  confirma un lector abierto; arranca en "starting" hasta la primera sonda. */
    sensorState = $state<SensorState>("starting");
    sensorMessage = $state("");
    sensorReaders = $state(0);
    defaultPrinter = $state<string | null>(null);
    notifications = $state<Notification[]>([]);

    /** Estado de la nube leído del backend (`CloudService.GetStatus`). */
    cloudStatus = $state<CloudStatus>(emptyCloudStatus());
    /** Pausa las sincronizaciones automáticas, no la conexión WebSocket. */
    cloudEnabled = $state(true);

    /** Respaldo con Google Drive. Desactivado por defecto: la sincronización
     *  principal es Cloudflare D1. Al activarlo reaparece la tarjeta de Drive
     *  en la barra superior y se habilitan los respaldos automáticos. */
    googleDriveEnabled = $state(false);

    navigationMode = $state<NavigationMode>("sidebar");

    whatsappEnabled = $state(true);
    whatsappConfig = $state({ apiUrl: "", instance: "GymPro", token: "" });
    whatsappStatus = $state<WhatsappStatus>("disconnected");
    whatsappMessage = $state("");
    whatsappQr = $state<string | null>(null);
    whatsappClientInfo = $state<string | null>(null);
    whatsappDisplayName = $state("");
    // Aviso de sesión corrupta (Bad MAC / fallo de descifrado). El motor puede
    // seguir "connected" pero inservible para enviar: esto lo hace visible.
    whatsappSessionError = $state<string | null>(null);
    sendPaymentConfirmation = $state(true);
    sendExpirationReminder = $state(true);
    reminderMessage = $state(defaultReminderMessage);
    lastReminderCheckDate = $state<string | null>(null);
    whatsappHistory = $state<WhatsAppLog[]>([]);

    fingerprintSteps = $state(4);

    toggleSidebar() {
        this.isSidebarOpen = !this.isSidebarOpen;
    }

    setSidebarWidth(width: number) {
        this.sidebarWidth = width;
        this.persist();
    }

    setAppName(name: string) {
        this.appName = name;
    }

    setTitle(title: string) {
        this.title = title;
    }

    setTheme(theme: Theme) {
        this.theme = theme;
        if (typeof window !== "undefined") {
            localStorage.setItem("gympro-theme-preference", theme);
        }
        applyTheme(theme);
        this.persist();
    }

    toggleTheme() {
        this.setTheme(this.theme === "dark" ? "light" : "dark");
    }

    setLogo(logo: string | null) {
        this.logo = logo;
        this.persist();
    }

    setLogoEffect(effect: LogoEffect) {
        this.logoEffect = effect;
        this.persist();
    }

    setAccentColor(hex: string) {
        this.accentColor = hex;
        setAccentCSSVars(hex);
        this.persist();
    }

    setReceiptSettings(settings: ReceiptSettings) {
        this.receiptSettings = settings;
        this.persist();
    }

    login(user: SessionUser) {
        this.user = user;
    }

    logout() {
        this.user = null;
    }

    localDbChangeTrigger = $state(0);

    // Petición explícita de sincronizar (activación, inicio de sesión, vuelta
    // de la conexión). BackgroundSync la escucha y dispara el sync de inmediato
    // en vez de esperar al ciclo periódico.
    syncRequestTrigger = $state(0);

    triggerRefresh(localDatabaseChanged = true) {
        this.refreshTrigger = Date.now();
        if (localDatabaseChanged) this.localDbChangeTrigger += 1;
    }

    requestSync() {
        this.syncRequestTrigger += 1;
    }

    setIsSyncing(isSyncing: boolean) {
        this.isSyncing = isSyncing;
    }

    setSyncPaused(paused: boolean) {
        this.syncPaused = paused;
    }

    setSensorMode(mode: SensorMode) {
        this.sensorMode = mode;
    }

    setSensorStatus(state: string, message = "", readers = 0) {
        const valid: SensorState[] = ["starting", "connected", "disconnected", "unavailable"];
        this.sensorState = valid.includes(state as SensorState) ? (state as SensorState) : "unavailable";
        this.sensorMessage = message;
        this.sensorReaders = readers;
    }

    setDefaultPrinter(printer: string | null) {
        this.defaultPrinter = printer;
        this.persist();
    }

    addNotification(notification: Omit<Notification, "id" | "read" | "timestamp">) {
        this.notifications = [
            {
                ...notification,
                id: Math.random().toString(36).substring(7),
                read: false,
                timestamp: new Date().toISOString(),
            },
            ...this.notifications,
        ].slice(0, 50);
        this.persist();
    }

    markAsRead(id: string) {
        this.notifications = this.notifications.map((n) => (n.id === id ? { ...n, read: true } : n));
        this.persist();
    }

    clearNotifications() {
        this.notifications = [];
        this.persist();
    }

    setCloudStatus(status: CloudStatus) {
        this.cloudStatus = status;
    }

    setCloudEnabled(enabled: boolean) {
        this.cloudEnabled = enabled;
        this.persist();
    }

    setNavigationMode(mode: NavigationMode) {
        this.navigationMode = mode;
        if (typeof window !== "undefined") {
            localStorage.setItem("gympro-navigation-mode", mode);
        }
        this.persist();
    }

    setWhatsappEnabled(enabled: boolean) {
        this.whatsappEnabled = enabled;
        this.persist();
    }

    setWhatsappConfig(config: Partial<{ apiUrl: string; instance: string; token: string }>) {
        this.whatsappConfig = { ...this.whatsappConfig, ...config };
        this.persist();
    }

    setWhatsappStatus(status: WhatsappStatus) {
        this.whatsappStatus = status;
    }

    setWhatsappMessage(message: string) {
        this.whatsappMessage = message;
    }

    setWhatsappQr(qr: string | null) {
        this.whatsappQr = qr;
        this.persist();
    }

    setWhatsappClientInfo(info: string | null) {
        this.whatsappClientInfo = info;
        this.persist();
    }

    setWhatsappSessionError(message: string | null) {
        this.whatsappSessionError = message;
    }

    setWhatsappDisplayName(name: string) {
        this.whatsappDisplayName = name;
        this.persist();
    }

    setSendPaymentConfirmation(enabled: boolean) {
        this.sendPaymentConfirmation = enabled;
        this.persist();
    }

    setSendExpirationReminder(enabled: boolean) {
        this.sendExpirationReminder = enabled;
        this.persist();
    }

    setReminderMessage(message: string) {
        this.reminderMessage = message;
        this.persist();
    }

    setLastReminderCheckDate(date: string) {
        this.lastReminderCheckDate = date;
        this.persist();
    }

    addWhatsappLog(log: Omit<WhatsAppLog, "id" | "timestamp">) {
        this.whatsappHistory = [
            {
                ...log,
                id: Math.random().toString(36).substring(7),
                timestamp: new Date().toISOString(),
            },
            ...this.whatsappHistory,
        ].slice(0, 100);
        this.persist();
    }

    clearWhatsappHistory() {
        this.whatsappHistory = [];
        this.persist();
    }

    setFingerprintSteps(steps: number) {
        this.fingerprintSteps = steps;
        this.persist();
    }

    setGoogleDriveEnabled(enabled: boolean) {
        this.googleDriveEnabled = enabled;
        this.persist();
    }

    persist() {
        if (typeof window === "undefined") return;
        const state = {
            theme: this.theme,
            user: this.user,
            logo: this.logo,
            logoEffect: this.logoEffect || "none",
            receiptSettings: this.receiptSettings,
            accentColor: this.accentColor,
            defaultPrinter: this.defaultPrinter,
            sidebarWidth: this.sidebarWidth,
            notifications: this.notifications,
            cloudEnabled: this.cloudEnabled,
            googleDriveEnabled: this.googleDriveEnabled,
            navigationMode: this.navigationMode || "sidebar",
            whatsappEnabled: this.whatsappEnabled,
            whatsappConfig: this.whatsappConfig,
            whatsappQr: this.whatsappQr,
            whatsappClientInfo: this.whatsappClientInfo,
            whatsappDisplayName: this.whatsappDisplayName,
            sendPaymentConfirmation: this.sendPaymentConfirmation,
            sendExpirationReminder: this.sendExpirationReminder,
            reminderMessage: this.reminderMessage,
            lastReminderCheckDate: this.lastReminderCheckDate,
            whatsappHistory: this.whatsappHistory,
            fingerprintSteps: this.fingerprintSteps || 4,
        };
        localStorage.setItem(STORAGE_KEY, JSON.stringify({ state, version: 0 }));
        this.pushSettingsToBackend();
    }

    // ── Configuración global sincronizada ──────────────────────────────────
    // Campos de la app que viajan con el sync (tabla app_settings en la nube).
    // Lo demás es local al dispositivo: sesión, notificaciones, historial de
    // WhatsApp, estado de la nube, etc.
    private syncedSettingsKeys = [
        'theme', 'accentColor', 'logo', 'logoEffect', 'appName', 'receiptSettings',
        'navigationMode', 'sidebarWidth', 'defaultPrinter', 'cloudEnabled',
        'whatsappEnabled', 'whatsappConfig', 'sendPaymentConfirmation',
        'sendExpirationReminder', 'reminderMessage', 'fingerprintSteps',
    ] as const;

    private settingsSyncTimer: ReturnType<typeof setTimeout> | null = null;

    private buildSyncedSettings(): Record<string, unknown> {
        const out: Record<string, unknown> = {};
        for (const key of this.syncedSettingsKeys) {
            out[key] = (this as never as Record<string, unknown>)[key];
        }
        return out;
    }

    /** Empuja la configuración global a la BD (y de ahí al sync) de forma debounced. */
    private pushSettingsToBackend() {
        if (this.settingsSyncTimer) clearTimeout(this.settingsSyncTimer);
        this.settingsSyncTimer = setTimeout(() => {
            this.settingsSyncTimer = null;
            const payload = JSON.stringify(this.buildSyncedSettings());
            SettingsService.SaveAppSettings(payload).catch((error) => {
                console.warn('No se pudo guardar la configuración en la nube:', error);
            });
        }, 600);
    }

    /**
     * Carga la configuración global desde la BD/la nube y la aplica. Con el
     * guard `igual` evita re-empujar lo mismo (así no entra en un ciclo de
     * re-sync de configuración en los distintos dispositivos).
     */
    async loadSettingsFromBackend() {
        try {
            const payload = await SettingsService.GetAppSettings();
            const data = JSON.parse(payload || '{}') as Record<string, unknown>;
            if (!data || Object.keys(data).length === 0) return;
            if (JSON.stringify(this.buildSyncedSettings()) === JSON.stringify(data)) return;

            for (const key of this.syncedSettingsKeys) {
                const value = data[key];
                if (value !== undefined && value !== null) {
                    (this as never as Record<string, unknown>)[key] = value;
                }
            }
            // La nube puede traer la plantilla antigua; se corrige al aplicarla.
            this.reminderMessage = normalizeReminderMessage(this.reminderMessage) ?? this.reminderMessage;
            if (typeof document !== 'undefined') {
                applyTheme(this.theme);
                if (this.accentColor) setAccentCSSVars(this.accentColor);
            }
            this.persist();
        } catch (error) {
            console.warn('No se pudo cargar la configuración desde la nube:', error);
        }
    }

    /** Equivalente a onRehydrateStorage: repara el interruptor de nube y aplica el accent. */
    hydrate() {
        const raw = typeof window !== "undefined" ? localStorage.getItem(STORAGE_KEY) : null;
        if (raw) {
            try {
                const parsed = JSON.parse(raw) as { state?: Record<string, unknown> };
                const s = parsed.state ?? {};
                const assign = <K extends keyof AppStore>(key: K, value?: unknown) => {
                    if (value !== undefined && value !== null) (this as any)[key] = value;
                };
                assign("user", s.user as SessionUser | undefined);
                assign("logo", s.logo as string | undefined);
                assign("logoEffect", (s.logoEffect as LogoEffect | undefined) ?? "none");
                assign("receiptSettings", s.receiptSettings as ReceiptSettings | undefined);
                assign("accentColor", s.accentColor as string | undefined);
                assign("defaultPrinter", s.defaultPrinter as string | undefined);
                assign("sidebarWidth", s.sidebarWidth as number | undefined);
                assign("notifications", s.notifications as Notification[] | undefined);
                assign("whatsappEnabled", s.whatsappEnabled as boolean | undefined);
                assign("whatsappConfig", s.whatsappConfig as AppStore["whatsappConfig"] | undefined);
                assign("whatsappQr", s.whatsappQr as string | undefined);
                assign("whatsappClientInfo", s.whatsappClientInfo as string | undefined);
                assign("whatsappDisplayName", s.whatsappDisplayName as string | undefined);
                assign("sendPaymentConfirmation", s.sendPaymentConfirmation as boolean | undefined);
                assign("sendExpirationReminder", s.sendExpirationReminder as boolean | undefined);
                assign("reminderMessage", normalizeReminderMessage(s.reminderMessage as string | undefined));
                assign("lastReminderCheckDate", s.lastReminderCheckDate as string | undefined);
                assign("whatsappHistory", s.whatsappHistory as WhatsAppLog[] | undefined);
                assign("fingerprintSteps", (s.fingerprintSteps as number | undefined) ?? 4);

                this.cloudEnabled = (s.cloudEnabled as boolean | undefined) ?? true;
                this.googleDriveEnabled = (s.googleDriveEnabled as boolean | undefined) ?? false;
            } catch (error) {
                console.warn("⚠️ AppStore: no se pudo hidratar el almacenamiento:", error);
            }
        }

        if (typeof document !== "undefined") {
            applyTheme(this.theme);
            if (this.accentColor) setAccentCSSVars(this.accentColor);
        }
        this.hasHydrated = true;
    }
}

export const app = new AppStore();
app.hydrate();
// La configuración global viaja con el sync: al arrancar y tras cada
// sincronización se trae desde la nube (el guard evita ciclos de re-empuje).
app.loadSettingsFromBackend();
if (typeof window !== "undefined") {
    onEvent('d1-sync-complete', () => {
        app.loadSettingsFromBackend();
    });
    // La limpieza de clientes inactivos corre en segundo plano al arrancar; si
    // borró algo, las listas visibles deben recargarse.
    onEvent('maintenance-cleanup', () => {
        app.triggerRefresh();
    });
    window.matchMedia("(prefers-color-scheme: dark)").addEventListener("change", () => {
        if (app.theme === "system") applyTheme("system");
    });
}

export type { DateText };
