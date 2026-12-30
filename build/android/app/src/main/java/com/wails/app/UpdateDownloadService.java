package com.wails.app;

import android.app.Notification;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.os.Build;
import android.os.IBinder;

import androidx.core.app.NotificationCompat;
import androidx.core.app.ServiceCompat;
import androidx.core.content.ContextCompat;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.net.HttpURLConnection;
import java.net.URL;
import java.security.MessageDigest;
import java.util.concurrent.CancellationException;

/**
 * Servicio en primer plano que descarga el APK de actualización mostrando el
 * progreso en la barra de notificaciones (icono de la app, barra y botón
 * Cancelar). Al terminar lanza la instalación automáticamente, igual que el
 * actualizador de ELA Academy.
 */
public class UpdateDownloadService extends Service {
    public static final String ACTION_START =
            "com.wails.app.GYMPRO_START_UPDATE_DOWNLOAD";
    public static final String ACTION_CANCEL =
            "com.wails.app.GYMPRO_CANCEL_UPDATE_DOWNLOAD";
    public static final String EXTRA_URL = "url";
    public static final String EXTRA_FILE_NAME = "fileName";
    public static final String EXTRA_SHA256 = "sha256";
    public static final String EXTRA_LABEL = "label";

    private static volatile boolean cancelRequested = false;
    private static volatile HttpURLConnection activeConnection = null;
    private static volatile boolean running = false;

    public static void start(
            Context context, String url, String fileName, String sha256, String label) {
        cancelRequested = false;
        Intent intent = new Intent(context, UpdateDownloadService.class);
        intent.setAction(ACTION_START);
        intent.putExtra(EXTRA_URL, url);
        intent.putExtra(EXTRA_FILE_NAME, fileName);
        intent.putExtra(EXTRA_SHA256, sha256);
        intent.putExtra(EXTRA_LABEL, label);
        ContextCompat.startForegroundService(context, intent);
    }

    public static void cancel(Context context) {
        cancelRequested = true;
        try {
            HttpURLConnection conn = activeConnection;
            if (conn != null) conn.disconnect();
        } catch (Exception ignored) {
        }
        if (!running) {
            UpdateNotifications.manager(context).cancel(UpdateNotifications.NOTIF_ID);
        } else {
            try {
                context.startService(
                        new Intent(context, UpdateDownloadService.class)
                                .setAction(ACTION_CANCEL));
            } catch (Exception ignored) {
            }
        }
    }

    private Thread worker;
    private String versionLabel = "";

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    @Override
    public void onCreate() {
        super.onCreate();
        UpdateNotifications.ensureChannel(this);
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        if (intent != null && ACTION_CANCEL.equals(intent.getAction())) {
            cancelRequested = true;
            try {
                HttpURLConnection conn = activeConnection;
                if (conn != null) conn.disconnect();
            } catch (Exception ignored) {
            }
            return START_NOT_STICKY;
        }
        if (intent == null || !ACTION_START.equals(intent.getAction()) || running) {
            if (!running) stopSelf();
            return START_NOT_STICKY;
        }
        final String url = intent.getStringExtra(EXTRA_URL) == null
                ? "" : intent.getStringExtra(EXTRA_URL);
        final String fileName = intent.getStringExtra(EXTRA_FILE_NAME) == null
                ? "" : intent.getStringExtra(EXTRA_FILE_NAME);
        final String sha256 = intent.getStringExtra(EXTRA_SHA256) == null
                ? "" : intent.getStringExtra(EXTRA_SHA256);
        versionLabel = intent.getStringExtra(EXTRA_LABEL) == null
                ? "" : intent.getStringExtra(EXTRA_LABEL);
        if (url.isEmpty() || fileName.isEmpty()) {
            stopSelf();
            return START_NOT_STICKY;
        }
        cancelRequested = false;
        running = true;
        startForegroundCompat(buildNotification("Preparando descarga…", null, true));
        worker = new Thread(() -> runDownload(url, fileName, sha256), "st-update-download");
        worker.start();
        return START_NOT_STICKY;
    }

    @Override
    public void onDestroy() {
        try {
            HttpURLConnection conn = activeConnection;
            if (conn != null) conn.disconnect();
        } catch (Exception ignored) {
        }
        running = false;
        super.onDestroy();
    }

    private void startForegroundCompat(Notification notification) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            startForeground(
                    UpdateNotifications.NOTIF_ID,
                    notification,
                    ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC
            );
        } else {
            startForeground(UpdateNotifications.NOTIF_ID, notification);
        }
    }

    private Notification buildNotification(
            String text, Integer progress, boolean showCancel) {
        NotificationCompat.Builder builder = UpdateNotifications
                .baseBuilder(this, "Actualizando GymPro", text)
                .setOngoing(true)
                .setOnlyAlertOnce(true)
                .setPriority(NotificationCompat.PRIORITY_LOW)
                .setCategory(NotificationCompat.CATEGORY_PROGRESS)
                .setContentIntent(UpdateNotifications.openAppIntent(this));
        if (progress == null) {
            builder.setProgress(0, 0, true);
        } else {
            builder.setProgress(100, Math.max(0, Math.min(100, progress)), false);
        }
        if (showCancel) {
            PendingIntent cancelIntent = PendingIntent.getBroadcast(
                    this,
                    1,
                    new Intent(this, UpdateActionReceiver.class).setAction(ACTION_CANCEL),
                    PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE
            );
            builder.addAction(0, "Cancelar", cancelIntent);
        }
        return builder.build();
    }

    private void updateNotification(String text, Integer progress, boolean showCancel) {
        UpdateNotifications.manager(this)
                .notify(UpdateNotifications.NOTIF_ID,
                        buildNotification(text, progress, showCancel));
    }

    private void runDownload(String url, String fileName, String sha256) {
        File dir = new File(getFilesDir(), "updates");
        if (!dir.exists()) dir.mkdirs();
        File target = new File(dir, fileName);
        File partial = new File(dir, fileName + ".part");
        try {
            if (target.exists() && target.length() > 0
                    && (sha256.isEmpty()
                    || sha256.equalsIgnoreCase(sha256Of(target)))) {
                finishDownload(target);
                return;
            }
            HttpURLConnection connection =
                    (HttpURLConnection) new URL(url).openConnection();
            connection.setConnectTimeout(20000);
            connection.setReadTimeout(30000);
            connection.setInstanceFollowRedirects(true);
            connection.setRequestProperty("User-Agent", "GymPro-Updater");
            activeConnection = connection;
            if (cancelRequested) throw new CancellationException("cancelada");
            int code = connection.getResponseCode();
            if (code < 200 || code >= 300) {
                throw new IOException("La descarga falló (" + code + ").");
            }
            long total = connection.getContentLengthLong();
            if (partial.exists()) partial.delete();
            long received = 0;
            int lastPercent = -1;
            long lastUpdate = 0;
            try (java.io.InputStream input = connection.getInputStream();
                 FileOutputStream output = new FileOutputStream(partial)) {
                byte[] buffer = new byte[64 * 1024];
                while (true) {
                    if (cancelRequested) throw new CancellationException("cancelada");
                    int read = input.read(buffer);
                    if (read <= 0) break;
                    output.write(buffer, 0, read);
                    received += read;
                    if (total > 0) {
                        int percent = (int) Math.max(0, Math.min(100,
                                (received * 100) / total));
                        long now = System.currentTimeMillis();
                        if (percent != lastPercent
                                && (now - lastUpdate >= 200 || percent == 100)) {
                            lastPercent = percent;
                            lastUpdate = now;
                            updateNotification(
                                    "Descargando versión " + versionLabel
                                            + "… " + percent + "%",
                                    percent,
                                    true
                            );
                        }
                    }
                }
            }
            if (cancelRequested) throw new CancellationException("cancelada");
            if (total > 0 && received != total) {
                throw new IOException("La descarga quedó incompleta.");
            }
            if (!sha256.isEmpty()
                    && !sha256.equalsIgnoreCase(sha256Of(partial))) {
                throw new IOException(
                        "El archivo descargado está dañado (hash no coincide).");
            }
            if (target.exists()) target.delete();
            if (!partial.renameTo(target)) {
                throw new IOException("No se pudo guardar el APK descargado.");
            }
            finishDownload(target);
        } catch (CancellationException e) {
            partial.delete();
            cleanupCancelled();
        } catch (Exception e) {
            partial.delete();
            if (cancelRequested) {
                cleanupCancelled();
            } else {
                failDownload(e.getMessage() == null
                        ? "Error desconocido" : e.getMessage());
            }
        } finally {
            activeConnection = null;
        }
    }

    private void finishDownload(File file) {
        updateNotification("Instalando actualización…", null, false);
        running = false;
        UpdateInstallHelper.install(this, file);
        ServiceCompat.stopForeground(this, ServiceCompat.STOP_FOREGROUND_REMOVE);
        stopSelf();
    }

    private void cleanupCancelled() {
        running = false;
        UpdateNotifications.manager(this).cancel(UpdateNotifications.NOTIF_ID);
        ServiceCompat.stopForeground(this, ServiceCompat.STOP_FOREGROUND_REMOVE);
        stopSelf();
    }

    private void failDownload(String message) {
        running = false;
        ServiceCompat.stopForeground(this, ServiceCompat.STOP_FOREGROUND_REMOVE);
        UpdateInstallHelper.notifyError(this, message);
        stopSelf();
    }

    private static String sha256Of(File file) throws Exception {
        MessageDigest digest = MessageDigest.getInstance("SHA-256");
        try (java.io.InputStream input = new java.io.FileInputStream(file)) {
            byte[] buffer = new byte[64 * 1024];
            while (true) {
                int read = input.read(buffer);
                if (read <= 0) break;
                digest.update(buffer, 0, read);
            }
        }
        StringBuilder sb = new StringBuilder();
        for (byte b : digest.digest()) sb.append(String.format(java.util.Locale.US, "%02x", b));
        return sb.toString();
    }
}
