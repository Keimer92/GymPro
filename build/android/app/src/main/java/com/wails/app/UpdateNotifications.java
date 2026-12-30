package com.wails.app;

import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.os.Build;

import androidx.core.app.NotificationCompat;

/**
 * Utilidades compartidas por el actualizador de Android: notificaciones con
 * el icono de la app. El canal y los ids son propios de GymPro.
 */
public final class UpdateNotifications {
    public static final String CHANNEL_ID = "gympro_updates";
    public static final int NOTIF_ID = 7501;
    public static final int RESULT_NOTIF_ID = 7502;
    private static final String APP_NAME = "GymPro";

    private UpdateNotifications() {
    }

    public static NotificationManager manager(Context context) {
        return (NotificationManager) context.getSystemService(Context.NOTIFICATION_SERVICE);
    }

    public static void ensureChannel(Context context) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return;
        NotificationManager manager = manager(context);
        if (manager.getNotificationChannel(CHANNEL_ID) != null) return;
        NotificationChannel channel = new NotificationChannel(
                CHANNEL_ID,
                "Actualizaciones",
                NotificationManager.IMPORTANCE_LOW
        );
        channel.setDescription("Descarga e instalación de actualizaciones de " + APP_NAME);
        channel.setShowBadge(false);
        manager.createNotificationChannel(channel);
    }

    /** Icono real de la app como bitmap para la notificación. */
    public static Bitmap appIconBitmap(Context context, int size) {
        try {
            android.graphics.drawable.Drawable drawable =
                    context.getApplicationInfo().loadIcon(context.getPackageManager());
            Bitmap bitmap = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888);
            Canvas canvas = new Canvas(bitmap);
            drawable.setBounds(0, 0, size, size);
            drawable.draw(canvas);
            return bitmap;
        } catch (Exception e) {
            return null;
        }
    }

    public static PendingIntent openAppIntent(Context context) {
        Intent intent = new Intent(context, MainActivity.class);
        intent.addFlags(
                Intent.FLAG_ACTIVITY_NEW_TASK
                        | Intent.FLAG_ACTIVITY_CLEAR_TOP
                        | Intent.FLAG_ACTIVITY_SINGLE_TOP
        );
        return PendingIntent.getActivity(
                context,
                0,
                intent,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE
        );
    }

    public static NotificationCompat.Builder baseBuilder(
            Context context, String title, String text) {
        ensureChannel(context);
        NotificationCompat.Builder builder =
                new NotificationCompat.Builder(context, CHANNEL_ID)
                        .setSmallIcon(R.mipmap.ic_launcher)
                        .setContentTitle(title)
                        .setContentText(text)
                        .setStyle(new NotificationCompat.BigTextStyle().bigText(text));
        Bitmap icon = appIconBitmap(context, 192);
        if (icon != null) builder.setLargeIcon(icon);
        return builder;
    }

    public static void cancelAll(Context context) {
        NotificationManager manager = manager(context);
        manager.cancel(NOTIF_ID);
        manager.cancel(RESULT_NOTIF_ID);
    }
}
