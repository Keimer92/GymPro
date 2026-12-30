package com.wails.app;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageInstaller;
import android.os.Build;

import java.io.File;

/** Resultado de la sesión de PackageInstaller (instalación silenciosa o confirmación). */
public class InstallResultReceiver extends BroadcastReceiver {
    public static final String ACTION_INSTALL_RESULT =
            "com.wails.app.GYMPRO_INSTALL_RESULT";
    public static final String EXTRA_SESSION_ID = "session_id";

    @Override
    public void onReceive(Context context, Intent intent) {
        UpdateNotifications.manager(context).cancel(UpdateNotifications.NOTIF_ID);
        int status = intent.getIntExtra(
                PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE);
        String message = intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE);
        if (status == PackageInstaller.STATUS_PENDING_USER_ACTION) {
            Intent confirm = null;
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
                confirm = intent.getParcelableExtra(Intent.EXTRA_INTENT, Intent.class);
            } else {
                //noinspection deprecation
                confirm = intent.getParcelableExtra(Intent.EXTRA_INTENT);
            }
            if (confirm != null) {
                confirm.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
                try {
                    context.startActivity(confirm);
                } catch (Exception ignored) {
                }
            }
        } else if (status == PackageInstaller.STATUS_SUCCESS) {
            UpdateInstallHelper.relaunch(context);
        } else {
            SharedPreferences prefs =
                    context.getSharedPreferences("gympro_updater", Context.MODE_PRIVATE);
            String path = prefs.getString("pending_apk", null);
            boolean tried = prefs.getBoolean("classic_tried", false);
            if (path != null && !path.isEmpty() && !tried && new File(path).exists()) {
                prefs.edit().putBoolean("classic_tried", true).apply();
                UpdateInstallHelper.launchClassic(context, new File(path));
            } else {
                UpdateInstallHelper.notifyError(
                        context,
                        message == null ? "No se pudo instalar la actualización." : message
                );
            }
        }
    }
}
