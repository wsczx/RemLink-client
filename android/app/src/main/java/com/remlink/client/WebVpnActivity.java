package com.remlink.client;

import android.app.Activity;
import android.app.AlertDialog;
import android.graphics.Color;
import android.net.Uri;
import android.os.Bundle;
import android.util.Log;
import android.view.Gravity;
import android.view.ViewGroup;
import android.webkit.SslErrorHandler;
import android.webkit.WebChromeClient;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.net.http.SslError;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.TextView;

import java.security.MessageDigest;
import java.security.cert.X509Certificate;
import java.util.HashSet;
import java.util.Set;

public class WebVpnActivity extends Activity {
    private static final String TAG = "RemLinkWebVpn";
    private WebView webView;
    private TextView errorView;
    private String trustedFingerprint;
    private final Set<String> sessionTrusted = new HashSet<>();

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        String url = getIntent().getStringExtra("url");
        trustedFingerprint = getIntent().getStringExtra("fingerprint");
        if (url == null || url.isEmpty()) {
            finish();
            return;
        }

        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setBackgroundColor(Color.parseColor("#0d1117"));

        LinearLayout header = new LinearLayout(this);
        header.setOrientation(LinearLayout.HORIZONTAL);
        header.setGravity(Gravity.CENTER_VERTICAL);
        header.setBackgroundColor(Color.parseColor("#16233e"));
        header.setPadding(12, 18, 12, 18);
        Button back = new Button(this);
        back.setText("‹ 返回");
        back.setTextColor(Color.WHITE);
        back.setBackgroundColor(Color.TRANSPARENT);
        back.setOnClickListener(v -> finish());
        TextView title = new TextView(this);
        title.setText("WebVPN 应用");
        title.setTextColor(Color.WHITE);
        title.setTextSize(16);
        title.setPadding(12, 0, 0, 0);
        header.addView(back, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT,
                ViewGroup.LayoutParams.WRAP_CONTENT));
        header.addView(title, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        root.addView(header, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.WRAP_CONTENT));

        errorView = new TextView(this);
        errorView.setTextColor(Color.parseColor("#ff9c9c"));
        errorView.setTextSize(13);
        errorView.setPadding(20, 16, 20, 16);
        errorView.setVisibility(android.view.View.GONE);
        root.addView(errorView, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.WRAP_CONTENT));

        webView = new WebView(this);
        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setDatabaseEnabled(true);
        settings.setAllowFileAccess(false);
        settings.setCacheMode(WebSettings.LOAD_DEFAULT);
        settings.setUserAgentString(settings.getUserAgentString() + " remlink-client Android");
        webView.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, String target) {
                if (target.startsWith("http://") || target.startsWith("https://")) {
                    view.loadUrl(target);
                    return true;
                }
                return true;
            }

            @Override
            public void onReceivedSslError(WebView view, SslErrorHandler handler, SslError error) {
                String fp = "";
                String host = "";
                try {
                    X509Certificate cert = error.getCertificate().getX509Certificate();
                    if (cert != null) fp = sha1Hex(cert);
                    host = Uri.parse(error.getUrl() == null ? "" : error.getUrl()).getHost();
                } catch (Exception ignored) {
                }
                if (trustedFingerprint != null && !trustedFingerprint.isEmpty()
                        && trustedFingerprint.equalsIgnoreCase(fp)) {
                    handler.proceed();
                    return;
                }
                if (sessionTrusted.contains(fp)) {
                    handler.proceed();
                    return;
                }
                Log.w(TAG, "站点证书与网关不一致 host=" + host + " fp=" + fp);
                handler.cancel();
                final String fpShown = fp;
                final String hostShown = host == null || host.isEmpty() ? "该站点" : host;
                new AlertDialog.Builder(WebVpnActivity.this)
                        .setTitle("证书与网关不一致")
                        .setMessage(hostShown + " 的证书指纹\n" + fpShown
                                + "\n与当前网关证书不同。WebVPN 子域可能使用独立证书，是否信任并继续？")
                        .setPositiveButton("信任并继续", (d, w) -> {
                            sessionTrusted.add(fpShown);
                            view.reload();
                        })
                        .setNegativeButton("取消", null)
                        .show();
            }

            @Override
            public void onReceivedError(WebView view, int errorCode, String description, String failingUrl) {
                showError("加载应用失败: " + description + "\n" + failingUrl);
            }
        });
        webView.setWebChromeClient(new WebChromeClient());
        root.addView(webView, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));

        setContentView(root);
        webView.loadUrl(url);
    }

    private void showError(String text) {
        errorView.setText(text);
        errorView.setVisibility(android.view.View.VISIBLE);
    }

    private static String sha1Hex(X509Certificate cert) throws Exception {
        byte[] digest = MessageDigest.getInstance("SHA-1").digest(cert.getEncoded());
        StringBuilder sb = new StringBuilder(digest.length * 2);
        for (byte b : digest) sb.append(String.format("%02X", b));
        return sb.toString();
    }

    @Override
    public void onBackPressed() {
        if (webView != null && webView.canGoBack()) webView.goBack();
        else finish();
    }

    @Override
    protected void onDestroy() {
        if (webView != null) webView.destroy();
        super.onDestroy();
    }
}
