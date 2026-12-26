package com.rtcvpn;

import android.app.Activity;
import android.content.Intent;
import android.net.VpnService;
import android.os.Bundle;
import android.webkit.JavascriptInterface;
import android.webkit.WebView;
import android.webkit.WebViewClient;

public class MainActivity extends Activity {
    private WebView webView;
    private boolean connected = false;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        webView = new WebView(this);
        webView.getSettings().setJavaScriptEnabled(true);
        webView.getSettings().setDomStorageEnabled(true);
        webView.addJavascriptInterface(new AndroidBridge(), "AndroidBridge");
        webView.setWebViewClient(new WebViewClient());
        // Carga el HTML bonito que está en assets/index.html
        webView.loadUrl("file:///android_asset/index.html");
        setContentView(webView);
    }

    public class AndroidBridge {
        @JavascriptInterface
        public void connect() {
            runOnUiThread(() -> {
                if (!connected) {
                    Intent intent = VpnService.prepare(MainActivity.this);
                    if (intent != null) {
                        startActivityForResult(intent, 1);
                    } else {
                        startVpn();
                    }
                }
            });
        }

        @JavascriptInterface
        public void disconnect() {
            runOnUiThread(() -> stopVpn());
        }

        @JavascriptInterface
        public String getServerName() {
            // AQUÍ ESTÁ EL NOMBRE DEL SERVIDOR QUE SALE EN EL HTML
            return "RTCVPN - Servidor Principal";
        }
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
        connected = true;
        // Le avisa al HTML: "ya conectó, muestra el nombre del servidor"
        webView.post(() -> webView.evaluateJavascript("onConnected()", null));
    }

    private void stopVpn() {
        Intent intent = new Intent(this, VpnService.class);
        intent.setAction("STOP");
        startService(intent);
        connected = false;
        webView.post(() -> webView.evaluateJavascript("onDisconnected()", null));
    }
}
