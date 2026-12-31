package com.wails.app;

import android.util.Log;
import android.webkit.WebResourceResponse;

import androidx.annotation.NonNull;
import androidx.annotation.Nullable;
import androidx.webkit.WebViewAssetLoader;

import com.remlink.client.RemLinkBridge;

import java.io.ByteArrayInputStream;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.util.HashMap;
import java.util.Map;

public class WailsPathHandler implements WebViewAssetLoader.PathHandler {
    private static final String TAG = "WailsPathHandler";
    private static final boolean DEBUG = BuildConfig.DEBUG;

    private final WailsBridge bridge;

    public WailsPathHandler(WailsBridge bridge) {
        this.bridge = bridge;
    }

    @Nullable
    @Override
    public WebResourceResponse handle(@NonNull String path) {
        if (DEBUG) Log.d(TAG, "Handling path: " + path);
        if (path.isEmpty() || path.equals("/")) path = "/index.html";

        byte[] data = bridge.serveAsset(path, "GET", "{}");
        if (data == null || data.length == 0) {
            String reason = RemLinkBridge.startupError();
            Log.e(TAG, "Asset failed: " + path + " startupError=" + reason);
            if ("/index.html".equals(path)) {
                String body = "<!doctype html><meta charset='utf-8'>"
                        + "<style>body{font-family:sans-serif;background:#1b2138;color:#e2e8f0;padding:32px}"
                        + "pre{white-space:pre-wrap;background:#0f172a;padding:16px;border-radius:8px}</style>"
                        + "<h2>RemLink 启动失败</h2><p>Go 资产服务未就绪。</p><pre>"
                        + reason.replace("&", "&amp;").replace("<", "&lt;")
                        + "</pre>";
                return new WebResourceResponse("text/html", "UTF-8", 500, "Internal Server Error",
                        new HashMap<>(), new ByteArrayInputStream(body.getBytes(StandardCharsets.UTF_8)));
            }
            return null;
        }

        String mimeType = bridge.getAssetMimeType(path);
        if (DEBUG) Log.d(TAG, "Serving " + path + " with type " + mimeType + " (" + data.length + " bytes)");
        InputStream in = new ByteArrayInputStream(data);
        Map<String, String> headers = new HashMap<>();
        headers.put("Access-Control-Allow-Origin", "*");
        headers.put("Cache-Control", "no-cache");
        return new WebResourceResponse(mimeType, "UTF-8", 200, "OK", headers, in);
    }
}
