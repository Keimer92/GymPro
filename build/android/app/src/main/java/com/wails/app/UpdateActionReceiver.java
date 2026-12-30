package com.wails.app;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/** Acción "Cancelar" de la notificación de descarga. */
public class UpdateActionReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context context, Intent intent) {
        if (intent != null && UpdateDownloadService.ACTION_CANCEL.equals(intent.getAction())) {
            UpdateDownloadService.cancel(context);
        }
    }
}
