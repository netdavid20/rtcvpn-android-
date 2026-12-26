package com.rtcvpn;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Intent;
import android.os.Build;
import android.os.ParcelFileDescriptor;
import java.io.FileInputStream;
import java.io.FileOutputStream;

public class VpnService extends android.net.VpnService {
    private ParcelFileDescriptor tun;
    private Thread thread;
    private volatile boolean running = false;
    private static final String CHANNEL_ID = "rtcvpn_channel";

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        if (intent == null) return START_STICKY;
        if ("START".equals(intent.getAction())) {
            startTunnel();
        } else if ("STOP".equals(intent.getAction())) {
            stopTunnel();
        }
        return START_STICKY;
    }

    private void mostrarNotificacion() {
        // Canal para Android 8+
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            NotificationChannel channel = new NotificationChannel(
                CHANNEL_ID,
                "RTCVPN",
                NotificationManager.IMPORTANCE_LOW
            );
            channel.setDescription("VPN en segundo plano");
            NotificationManager nm = getSystemService(NotificationManager.class);
            if (nm != null) nm.createNotificationChannel(channel);
        }

        // Al tocar la notificación, vuelve a abrir la app
        Intent openIntent = new Intent(this, MainActivity.class);
        PendingIntent pi = PendingIntent.getActivity(this, 0, openIntent,
            PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);

        Notification notif = new Notification.Builder(this, CHANNEL_ID)
            .setContentTitle("RTCVPN - Conectado ✅")
            .setContentText("En segundo plano • Servidor: RTCVPN - Servidor Principal")
            .setSmallIcon(android.R.drawable.ic_lock_lock)
            .setContentIntent(pi)
            .setOngoing(true)
            .build();

        // Esto es lo que hace que no se muera en segundo plano
        startForeground(1, notif);
    }

    private void startTunnel() {
        if (running) return;
        try {
            // 1. PRIMERO muestra la notificación
            mostrarNotificacion();

            android.net.VpnService.Builder builder = new android.net.VpnService.Builder();
            builder.setSession("RTCVPN");
            builder.addAddress("10.0.0.2", 24);
            builder.addRoute("0.0.0.0", 0);
            builder.addDnsServer("1.1.1.1");
            tun = builder.establish();
            running = true;

            thread = new Thread(() -> {
                try {
                    FileInputStream in = new FileInputStream(tun.getFileDescriptor());
                    FileOutputStream out = new FileOutputStream(tun.getFileDescriptor());
                    byte[] buffer = new byte[32767];
                    while (running) {
                        int len = in.read(buffer);
                        if (len > 0) {
                            out.write(buffer, 0, len);
                        }
                    }
                } catch (Exception e) {
                    e.printStackTrace();
                }
            });
            thread.start();
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    private void stopTunnel() {
        running = false;
        try {
            if (tun != null) tun.close();
        } catch (Exception e) {}
        // Quita la notificación cuando desconectas
        stopForeground(true);
        stopSelf();
    }

    @Override
    public void onDestroy() {
        stopTunnel();
        super.onDestroy();
    }
}
