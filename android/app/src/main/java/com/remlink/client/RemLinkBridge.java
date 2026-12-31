package com.remlink.client;

import android.app.Activity;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.content.pm.Signature;
import android.content.pm.SigningInfo;
import android.net.Uri;
import android.net.VpnService;
import android.os.Build;
import android.util.Log;
import android.widget.Toast;

import com.tencent.wework.api.IWWAPI;
import com.wails.app.BuildConfig;
import com.tencent.wework.api.WWAPIFactory;
import com.tencent.wework.api.model.WWAuthMessage;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.ByteArrayOutputStream;
import java.lang.reflect.Method;
import java.security.MessageDigest;
import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.DatagramSocket;
import java.net.HttpURLConnection;
import java.net.InetAddress;
import java.net.NetworkInterface;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.Enumeration;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

public class RemLinkBridge {
    private static final String TAG = "RemLinkBridge";
    private static final int REQUEST_VPN_PREPARE = 29787;

    static {
        System.loadLibrary("wails");
    }

    private static volatile Context context;
    private static volatile Activity activity;
    private static volatile CountDownLatch prepareLatch;
    private static volatile boolean prepareGranted;

    public static native void nativeInit(Activity activity);
    public static native void nativeSubmitSsoToken(String token);
    public static native String nativeStartupError();

    public static String startupError() {
        try {
            String s = nativeStartupError();
            return s != null ? s : "";
        } catch (Throwable ignored) {
            return "";
        }
    }

    public static void attach(Activity a) {
        activity = a;
        context = a.getApplicationContext();
        nativeInit(a);
    }

    public static Context context() { return context; }

    // VPN 授权弹窗只能在 Activity 前台时弹出，后台期间挂起到 onResume 再发
    private static volatile boolean resumed;
    private static volatile Runnable pendingPrepare;

    public static void onResume() {
        resumed = true;
        Runnable r = pendingPrepare;
        pendingPrepare = null;
        if (r != null) r.run();
    }

    public static void onPause() { resumed = false; }

    // 机型：厂商 marketed 名称优先（小米等放在 ro.product.marketname），退回 Build.MODEL
    public static String deviceModel() {
        for (String key : new String[]{"ro.product.marketname", "ro.product.vendor.marketname", "ro.product.odm.marketname"}) {
            String v = systemProp(key);
            if (v != null && !v.isEmpty()) return v;
        }
        return Build.MODEL == null ? "" : Build.MODEL;
    }

    public static String osVersion() {
        return Build.VERSION.RELEASE == null ? "" : Build.VERSION.RELEASE;
    }

    // 本机网络信息：Android 10+ 应用禁读 /proc/net 且 netlink 受限，走 Java API 采集
    public static String netInfo() {
        try {
            JSONObject out = new JSONObject();

            String localIp = "";
            try (DatagramSocket s = new DatagramSocket()) {
                s.connect(InetAddress.getByName("8.8.8.8"), 80);
                InetAddress a = s.getLocalAddress();
                if (a != null && !a.isAnyLocalAddress() && !a.isLoopbackAddress()) localIp = a.getHostAddress();
            } catch (Throwable ignored) {
            }
            out.put("local_ip", localIp);

            String gw = "";
            try {
                Process p = Runtime.getRuntime().exec(new String[]{"ip", "route", "show"});
                BufferedReader br = new BufferedReader(new InputStreamReader(p.getInputStream()));
                String line;
                while ((line = br.readLine()) != null) {
                    if (!line.startsWith("default")) continue;
                    String[] parts = line.split("\\s+");
                    for (int i = 0; i < parts.length - 1; i++) {
                        if ("via".equals(parts[i])) { gw = parts[i + 1]; break; }
                    }
                    break;
                }
                br.close();
            } catch (Throwable ignored) {
            }
            out.put("gateway", gw);

            JSONArray list = new JSONArray();
            Enumeration<NetworkInterface> nis = NetworkInterface.getNetworkInterfaces();
            while (nis != null && nis.hasMoreElements()) {
                NetworkInterface ni = nis.nextElement();
                if (!ni.isUp() || ni.isLoopback()) continue;
                JSONArray ips = new JSONArray();
                Enumeration<InetAddress> addrs = ni.getInetAddresses();
                while (addrs.hasMoreElements()) {
                    InetAddress a = addrs.nextElement();
                    if (!a.isLoopbackAddress()) ips.put(a.getHostAddress());
                }
                if (ips.length() > 0) {
                    JSONObject o = new JSONObject();
                    o.put("name", ni.getName());
                    o.put("mac", "");
                    o.put("ips", ips);
                    list.put(o);
                }
            }
            out.put("interfaces", list);
            return out.toString();
        } catch (Throwable ignored) {
            return "";
        }
    }

    // 当前 APK 签名证书 MD5（小写无冒号），与企业微信管理后台登记格式一致
    public static String appSignature() {
        try {
            Context c = context;
            if (c == null) return "";
            PackageManager pm = c.getPackageManager();
            Signature[] sigs;
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
                PackageInfo pi = pm.getPackageInfo(c.getPackageName(), PackageManager.GET_SIGNING_CERTIFICATES);
                SigningInfo si = pi.signingInfo;
                sigs = si.hasMultipleSigners() ? si.getApkContentsSigners() : si.getSigningCertificateHistory();
            } else {
                sigs = pm.getPackageInfo(c.getPackageName(), PackageManager.GET_SIGNATURES).signatures;
            }
            if (sigs == null || sigs.length == 0) return "";
            byte[] d = MessageDigest.getInstance("MD5").digest(sigs[0].toByteArray());
            StringBuilder sb = new StringBuilder(d.length * 2);
            for (byte b : d) sb.append(String.format("%02x", b & 0xff));
            return sb.toString();
        } catch (Throwable t) {
            Log.w(TAG, "appSignature failed", t);
            return "";
        }
    }

    public static String appPackage() {
        Context c = context;
        return c == null ? "" : c.getPackageName();
    }

    // 断开后解绑并停掉 VpnService，清除前台通知与残留绑定
    public static void stopVpn() {
        RemLinkVpnService.stopVpn();
    }

    private static String systemProp(String key) {
        try {
            Class<?> cls = Class.forName("android.os.SystemProperties");
            Method get = cls.getMethod("get", String.class);
            Object v = get.invoke(null, key);
            return v == null ? null : v.toString().trim();
        } catch (Throwable t) {
            return null;
        }
    }

    public static void onActivityResult(int requestCode, int resultCode) {
        if (requestCode != REQUEST_VPN_PREPARE) return;
        prepareGranted = resultCode == Activity.RESULT_OK;
        CountDownLatch latch = prepareLatch;
        if (latch != null) latch.countDown();
    }

    // 返回 TUN fd；负值为错误码：-1 未知，-2 用户拒绝 VPN 授权，-4 服务绑定超时，-5 系统拒绝建立 TUN
    public static int establishVpn(String configJson) {
        Activity a = activity;
        if (a == null) return -1;
        final CountDownLatch latch = new CountDownLatch(1);
        prepareLatch = latch;
        prepareGranted = false;
        Runnable askPrepare = () -> {
            try {
                Intent prepare = VpnService.prepare(a);
                if (prepare == null) {
                    prepareGranted = true;
                    latch.countDown();
                } else if (!resumed) {
                    pendingPrepare = () -> {
                        try {
                            a.startActivityForResult(prepare, REQUEST_VPN_PREPARE);
                        } catch (Exception e) {
                            Log.e(TAG, "VpnService.prepare failed", e);
                            latch.countDown();
                        }
                    };
                } else {
                    a.startActivityForResult(prepare, REQUEST_VPN_PREPARE);
                }
            } catch (Exception e) {
                Log.e(TAG, "VpnService.prepare failed", e);
                latch.countDown();
            }
        };
        if (resumed) a.runOnUiThread(askPrepare); else askPrepare.run();
        try {
            latch.await(3, TimeUnit.MINUTES);
        } catch (InterruptedException e) {
            return -1;
        }
        prepareLatch = null;
        pendingPrepare = null;
        if (!prepareGranted) return -2;
        return RemLinkVpnService.establish(configJson);
    }

    public static void openWebVpn(String url, String fingerprint) {
        Activity a = activity;
        if (a == null || url == null || url.isEmpty()) return;
        a.runOnUiThread(() -> {
            try {
                Intent intent = new Intent(a, WebVpnActivity.class);
                intent.putExtra("url", url);
                intent.putExtra("fingerprint", fingerprint != null ? fingerprint : "");
                a.startActivity(intent);
            } catch (Exception e) {
                Log.e(TAG, "open WebVpnActivity failed", e);
            }
        });
    }

    public static String saveCertFile(byte[] data, String name) {
        Context c = context;
        if (c == null || data == null || data.length == 0) return "";
        final String fileName = (name == null || name.isEmpty()) ? "remlink-client.p12" : name;
        if (android.os.Build.VERSION.SDK_INT >= 29) {
            String saved = saveCertToDownloads(c, data, fileName);
            if (!saved.isEmpty()) return saved;
        }
        return shareCertFile(c, data, fileName);
    }

    // Android 10+ 免权限直接写入公共下载目录，不再调起系统分享
    private static String saveCertToDownloads(Context c, byte[] data, String fileName) {
        try {
            android.content.ContentValues cv = new android.content.ContentValues();
            cv.put(android.provider.MediaStore.MediaColumns.DISPLAY_NAME, fileName);
            cv.put(android.provider.MediaStore.MediaColumns.MIME_TYPE, "application/x-pkcs12");
            cv.put(android.provider.MediaStore.MediaColumns.RELATIVE_PATH,
                    android.os.Environment.DIRECTORY_DOWNLOADS);
            Uri uri = c.getContentResolver().insert(
                    android.provider.MediaStore.Downloads.EXTERNAL_CONTENT_URI, cv);
            if (uri == null) return "";
            try (OutputStream out = c.getContentResolver().openOutputStream(uri)) {
                if (out == null) return "";
                out.write(data);
            }
            Activity a = activity;
            if (a != null) {
                a.runOnUiThread(() -> Toast.makeText(c,
                        "已保存到下载目录：" + fileName, Toast.LENGTH_LONG).show());
            }
            return android.os.Environment.DIRECTORY_DOWNLOADS + "/" + fileName;
        } catch (Exception e) {
            Log.e(TAG, "save cert to Downloads failed", e);
            return "";
        }
    }

    private static String shareCertFile(Context c, byte[] data, String fileName) {
        Activity a = activity;
        File dir = new File(c.getFilesDir(), "certs");
        if (!dir.exists() && !dir.mkdirs()) return "";
        File file = new File(dir, fileName);
        try (FileOutputStream out = new FileOutputStream(file)) {
            out.write(data);
        } catch (Exception e) {
            Log.e(TAG, "save cert failed", e);
            return "";
        }
        if (a != null) {
            a.runOnUiThread(() -> {
                try {
                    Uri uri = androidx.core.content.FileProvider.getUriForFile(c,
                            c.getPackageName() + ".fileprovider", file);
                    Intent share = new Intent(Intent.ACTION_SEND);
                    share.setType("application/x-pkcs12");
                    share.putExtra(Intent.EXTRA_STREAM, uri);
                    share.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
                    a.startActivity(Intent.createChooser(share, "保存客户端证书"));
                } catch (Exception e) {
                    Log.e(TAG, "share cert failed", e);
                }
            });
        }
        return file.getAbsolutePath();
    }

    public static void openSsoLogin(String url) {
        Activity a = activity;
        if (a == null || url == null || url.isEmpty()) return;
        if (url.startsWith("remlink-sso://wxwork?")) {
            Log.d(TAG, "launch WeCom native auth");
            startWxWorkAuth(Uri.parse(url));
            return;
        }
        a.runOnUiThread(() -> {
            try {
                a.startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url)));
            } catch (Exception e) {
                Log.e(TAG, "open SSO url failed", e);
            }
        });
    }

    private static void startWxWorkAuth(Uri uri) {
        Activity a = activity;
        if (a == null) return;
        String appId = uri.getQueryParameter("appid");
        String agentId = uri.getQueryParameter("agentid");
        String sch = uri.getQueryParameter("sch");
        String state = uri.getQueryParameter("state");
        String webState = uri.getQueryParameter("web_state");
        String callback = uri.getQueryParameter("callback");
        if (appId == null || agentId == null || sch == null || state == null ||
                webState == null || callback == null) {
            Log.e(TAG, "WeCom auth missing parameters");
            return;
        }
        a.runOnUiThread(() -> {
            try {
                boolean installed;
                try {
                    a.getPackageManager().getPackageInfo("com.tencent.wework", 0);
                    installed = true;
                } catch (Exception e) {
                    installed = false;
                }
                if (!installed) {
                    toastOnUiThread(a, "未检测到企业微信，请先安装并登录企业微信");
                    return;
                }
                IWWAPI api = WWAPIFactory.createWWAPI(a);
                api.registerApp(sch);
                WWAuthMessage.Req req = new WWAuthMessage.Req();
                req.sch = sch;
                req.schema = sch;
                req.appId = appId;
                req.agentId = agentId;
                req.state = state;
                boolean sent = api.sendMessage(req, resp -> {
                    if (resp instanceof WWAuthMessage.Resp) {
                        WWAuthMessage.Resp rsp = (WWAuthMessage.Resp) resp;
                        if (rsp.errCode == WWAuthMessage.ERR_OK && rsp.code != null) {
                            postWxWorkCode(callback, state, webState, rsp.code);
                        } else {
                            Log.w(TAG, "WeCom auth failed errCode=" + rsp.errCode + " " + rsp.errMsg);
                            // errCode=5 为 no_priveleges：多为管理后台未登记本 APK 的包名/签名，或企微登录企业与 appid 所属企业不一致
                            if (rsp.errCode == 5) {
                                toastOnUiThread(a, "企业微信无权限(5)：请在企微管理后台核对应用的包名与签名，且使用同企业账号登录");
                            } else {
                                toastOnUiThread(a, "企业微信认证失败(" + rsp.errCode + ")：" + rsp.errMsg);
                            }
                        }
                    }
                });
                if (!sent) {
                    Log.e(TAG, "WeCom sendMessage failed");
                    toastOnUiThread(a, "调起企业微信失败，请确认企业微信为最新版本");
                }
            } catch (Throwable t) {
                Log.e(TAG, "startWxWorkAuth failed", t);
                toastOnUiThread(a, "企业微信认证异常: " + t.getMessage());
            }
        });
    }

    private static void toastOnUiThread(Activity a, String msg) {
        a.runOnUiThread(() -> Toast.makeText(a, msg, Toast.LENGTH_LONG).show());
    }

    // 响应体可能内嵌含 token 的 remlink:// 深链，落 logcat 前抹掉并截断
    private static String redactReply(String reply) {
        String s = reply.replaceAll("remlink://[^\\s\"']*", "remlink://[redacted]");
        return s.length() > 200 ? s.substring(0, 200) + "…" : s;
    }

    private static void postWxWorkCode(String callback, String state, String webState, String code) {
        new Thread(() -> {
            HttpURLConnection conn = null;
            try {
                JSONObject body = new JSONObject();
                body.put("state", state);
                body.put("web_state", webState);
                body.put("code", code);
                byte[] payload = body.toString().getBytes(StandardCharsets.UTF_8);
                conn = (HttpURLConnection) new URL(callback).openConnection();
                conn.setRequestMethod("POST");
                conn.setConnectTimeout(10000);
                conn.setReadTimeout(15000);
                conn.setDoOutput(true);
                conn.setRequestProperty("Content-Type", "application/json; charset=utf-8");
                // 服务端按 UA 识别 RemLink 手机端，才会回 remlink:// 深链
                conn.setRequestProperty("User-Agent", "remlink-client/" + BuildConfig.VERSION_NAME + " (android)");
                try (OutputStream out = conn.getOutputStream()) {
                    out.write(payload);
                }
                int status = conn.getResponseCode();
                InputStream in = status >= 400 ? conn.getErrorStream() : conn.getInputStream();
                String reply = "";
                if (in != null) {
                    ByteArrayOutputStream buf = new ByteArrayOutputStream();
                    byte[] chunk = new byte[4096];
                    int n;
                    while ((n = in.read(chunk)) > 0) buf.write(chunk, 0, n);
                    reply = buf.toString("UTF-8");
                }
                if (status != 200) {
                    Log.e(TAG, "WeCom code callback status=" + status + " reply=" + redactReply(reply));
                    return;
                }
                String redirect = new JSONObject(reply).optString("redirect", "");
                Activity a = activity;
                if (a != null && redirect.startsWith("remlink:")) {
                    a.runOnUiThread(() -> {
                        try {
                            a.startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(redirect)));
                        } catch (Exception e) {
                            Log.e(TAG, "open WeCom redirect failed", e);
                        }
                    });
                } else {
                    Log.e(TAG, "WeCom callback without deep link: " + redactReply(reply));
                    toastOnUiThread(a, "企业微信登录结果异常，请重试");
                }
            } catch (Throwable t) {
                Log.e(TAG, "postWxWorkCode failed", t);
            } finally {
                if (conn != null) conn.disconnect();
            }
        }, "remlink-wxwork-code").start();
    }
}
