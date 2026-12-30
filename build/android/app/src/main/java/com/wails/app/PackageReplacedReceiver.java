package com.wails.app;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/** Al reemplazarse el APK, la app se reinicia automáticamente. */
public class PackageReplacedReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context context, Intent intent) {
        if (intent != null && Intent.ACTION_MY_PACKAGE_REPLACED.equals(intent.getAction())) {
            UpdateInstallHelper.relaunch(context);
        }
    }
}
