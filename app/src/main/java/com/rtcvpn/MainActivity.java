package com.rtcvpn;

import android.app.Activity;
import android.content.Intent;
import android.net.VpnService;
import android.os.Bundle;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.TextView;

public class MainActivity extends Activity {
    private TextView status;
    private boolean connected = false;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        LinearLayout layout = new LinearLayout(this);
        layout.setOrientation(LinearLayout.VERTICAL);
        layout.setPadding(60, 100, 60, 60);

        status = new TextView(this);
        status.setText("RTCVPN - Desconectado");
        status.setTextSize(20);

        Button btn = new Button(this);
        btn.setText("CONECTAR");

        btn.setOnClickListener(v -> {
            if (!connected) {
                Intent intent = VpnService.prepare(this);
                if (intent != null) {
                    startActivityForResult(intent, 1);
                } else {
                    startVpn();
                }
            } else {
                stopVpn();
            }
        });

        layout.addView(status);
        layout.addView(btn);
        setContentView(layout);
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == 1 && resultCode == RESULT_OK) {
            startVpn();
        }
    }

    private void startVpn() {
        Intent intent = new Intent(this, VpnService.class);
        intent.setAction("START");
        startService(intent);
        status.setText("RTCVPN - Conectado");
        connected = true;
    }

    private void stopVpn() {
        Intent intent = new Intent(this, VpnService.class);
        intent.setAction("STOP");
        startService(intent);
        status.setText("RTCVPN - Desconectado");
        connected = false;
    }
}
