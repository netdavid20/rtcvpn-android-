package com.rtcvpn;
import android.content.Intent;
import android.os.ParcelFileDescriptor;
import java.io.FileInputStream;
import java.io.FileOutputStream;

public class VpnService extends android.net.VpnService {
    private ParcelFileDescriptor tun;
    private Thread thread;
    private volatile boolean running = false;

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

    private void startTunnel() {
        if (running) return;
        try {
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
                            // Aquí luego conectamos el motor Go (mobile.aar)
                            // Por ahora hacemos eco para probar el túnel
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
        stopSelf();
    }

    @Override
    public void onDestroy() {
        stopTunnel();
        super.onDestroy();
    }
}
