package com.wails.app;

import android.app.Activity;
import android.app.PendingIntent;
import android.content.ClipData;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageInstaller;
import android.net.Uri;
import android.os.Build;
import android.provider.Settings;

import androidx.core.app.NotificationCompat;
import androidx.core.content.FileProvider;

import java.io.File;

/**
 * Instalación del APK descargado por el servicio en segundo plano: intenta la
 * instalación silenciosa con PackageInstaller, cae al instalador clásico y
 * gestiona el permiso de "instalar apps desconocidas" con una notificación
 * cuando la app no está en primer plano. Mismo flujo que ELA Academy.
 */
public final class UpdateInstallHelper {
    private static final String PREFS = "gympro_updater";
    private static final String KEY_PENDING = "pending_apk";
    private static final String KEY_CLASSIC_TRIED = "classic_tried";
    public static final String EXTRA_PENDING_APK = "update_pending_apk";

    /** Evita relanzar la app dos veces tras instalar la actualización. */
    private static volatile boolean relaunched = false;

    private UpdateInstallHelper() {
    }

    private static SharedPreferences prefs(Context context) {
        return context.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    public static boolean canInstall(Context context) {
        return Build.VERSION.SDK_INT < Build.VERSION_CODES.O
                || context.getPackageManager().canRequestPackageInstalls();
    }

    /** Instala el APK: silencioso si el sistema lo permite, clásico si no. */
    public static void install(Context context, File file) {
        if (!file.exists()) {
            notifyError(context, "No se encontró el archivo de actualización.");
            return;
        }
        prefs(context).edit().putBoolean(KEY_CLASSIC_TRIED, false).apply();
        if (!canInstall(context)) {
            requestPermission(context, file);
            return;
        }
        boolean started = trySilentInstall(context, file);
        if (!started) {
            launchClassic(context, file);
        }
    }

    private static void requestPermission(Context context, File file) {
        prefs(context).edit().putString(KEY_PENDING, file.getAbsolutePath()).apply();
        UpdateNotifications.manager(context).cancel(UpdateNotifications.NOTIF_ID);
        Intent intent = new Intent(context, MainActivity.class);
        intent.addFlags(
                Intent.FLAG_ACTIVITY_NEW_TASK
                        | Intent.FLAG_ACTIVITY_CLEAR_TOP
                        | Intent.FLAG_ACTIVITY_SINGLE_TOP
        );
        intent.putExtra(EXTRA_PENDING_APK, file.getAbsolutePath());
        PendingIntent pi = PendingIntent.getActivity(
                context,
                3,
                intent,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE
        );
        NotificationCompat.Builder builder = UpdateNotifications
                .baseBuilder(
                        context,
                        "Permiso requerido para actualizar",
                        "Toca para habilitar «Instalar apps desconocidas» y continuar con la actualización."
                )
                .setOngoing(false)
                .setAutoCancel(true)
                .setContentIntent(pi);
        UpdateNotifications.manager(context)
                .notify(UpdateNotifications.RESULT_NOTIF_ID, builder.build());
    }

    private static boolean trySilentInstall(Context context, File file) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.LOLLIPOP) return false;
        try {
            PackageInstaller installer = context.getPackageManager().getPackageInstaller();
            PackageInstaller.SessionParams params =
                    new PackageInstaller.SessionParams(
                            PackageInstaller.SessionParams.MODE_FULL_INSTALL);
            params.setSize(file.length());
            try {
                params.setRequireUserAction(
                        PackageInstaller.SessionParams.USER_ACTION_NOT_REQUIRED);
            } catch (Throwable ignored) {
            }
            int sessionId = installer.createSession(params);
            prefs(context).edit().putString(KEY_PENDING, file.getAbsolutePath()).apply();
            try (PackageInstaller.Session session = installer.openSession(sessionId)) {
                try (java.io.OutputStream out =
                             session.openWrite("base.apk", 0, file.length())) {
                    try (java.io.InputStream input =
                                 new java.io.FileInputStream(file)) {
                        byte[] buf = new byte[64 * 1024];
                        int r;
                        while ((r = input.read(buf)) > 0) {
                            out.write(buf, 0, r);
                        }
                    }
                    session.fsync(out);
                }
                Intent resultIntent = new Intent(context, InstallResultReceiver.class);
                resultIntent.setAction(InstallResultReceiver.ACTION_INSTALL_RESULT);
                resultIntent.putExtra(InstallResultReceiver.EXTRA_SESSION_ID, sessionId);
                int flags = PendingIntent.FLAG_UPDATE_CURRENT
                        | (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S
                        ? PendingIntent.FLAG_MUTABLE : 0);
                PendingIntent pi = PendingIntent.getBroadcast(
                        context, sessionId, resultIntent, flags);
                session.commit(pi.getIntentSender());
            }
            return true;
        } catch (Throwable t) {
            return false;
        }
    }

    public static void launchClassic(Context context, File file) {
        try {
            Uri uri = FileProvider.getUriForFile(
                    context,
                    context.getPackageName() + ".fileprovider",
                    file
            );
            Intent intent = new Intent(Intent.ACTION_VIEW);
            intent.setDataAndType(uri, "application/vnd.android.package-archive");
            intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            intent.setClipData(ClipData.newRawUri("apk", uri));
            context.startActivity(intent);
        } catch (Exception e) {
            notifyError(context, "No se pudo abrir el instalador: " + e.getMessage());
        }
    }

    /**
     * Procesa el extra de la notificación de permiso: si falta el permiso abre
     * los Ajustes; si ya está concedido instala directamente.
     */
    public static void handleIntent(Activity activity, Intent intent) {
        if (activity == null || intent == null) return;
        String path = intent.getStringExtra(EXTRA_PENDING_APK);
        if (path == null || path.isEmpty()) return;
        intent.removeExtra(EXTRA_PENDING_APK);
        File file = new File(path);
        if (!file.exists()) return;
        prefs(activity).edit().putString(KEY_PENDING, path).apply();
        if (!canInstall(activity)) {
            try {
                Intent settings = new Intent(
                        Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                        Uri.parse("package:" + activity.getPackageName())
                );
                settings.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
                activity.startActivity(settings);
            } catch (Exception ignored) {
            }
            return;
        }
        UpdateInstallHelper.launchClassic(activity, file);
    }

    /** Al volver a la app, si ya hay permiso, instala el APK pendiente. */
    public static void onResume(Activity activity) {
        if (activity == null) return;
        UpdateNotifications.manager(activity).cancel(UpdateNotifications.RESULT_NOTIF_ID);
        String path = prefs(activity).getString(KEY_PENDING, null);
        if (path == null || path.isEmpty()) return;
        if (!canInstall(activity)) return;
        File file = new File(path);
        if (!file.exists()) {
            prefs(activity).edit().remove(KEY_PENDING).apply();
            return;
        }
        prefs(activity).edit().remove(KEY_PENDING).apply();
        launchClassic(activity, file);
    }

    /** Reinicia la app después de instalar (y deja notificación de respaldo). */
    public static void relaunch(Context context) {
        if (relaunched) return;
        relaunched = true;
        UpdateNotifications.cancelAll(context);
        UpdateNotifications.ensureChannel(context);
        NotificationCompat.Builder builder = UpdateNotifications
                .baseBuilder(context, "Actualización instalada",
                        "Toca para abrir GymPro.")
                .setOngoing(false)
                .setAutoCancel(true)
                .setContentIntent(UpdateNotifications.openAppIntent(context));
        UpdateNotifications.manager(context)
                .notify(UpdateNotifications.RESULT_NOTIF_ID, builder.build());
        try {
            Intent intent = new Intent(context, MainActivity.class);
            intent.addFlags(
                    Intent.FLAG_ACTIVITY_NEW_TASK
                            | Intent.FLAG_ACTIVITY_CLEAR_TOP
                            | Intent.FLAG_ACTIVITY_SINGLE_TOP
            );
            context.startActivity(intent);
        } catch (Exception ignored) {
        }
    }

    public static void notifyError(Context context, String message) {
        UpdateNotifications.manager(context).cancel(UpdateNotifications.NOTIF_ID);
        NotificationCompat.Builder builder = UpdateNotifications
                .baseBuilder(context, "No se pudo actualizar", message)
                .setOngoing(false)
                .setAutoCancel(true)
                .setContentIntent(UpdateNotifications.openAppIntent(context));
        UpdateNotifications.manager(context)
                .notify(UpdateNotifications.RESULT_NOTIF_ID, builder.build());
    }
}
