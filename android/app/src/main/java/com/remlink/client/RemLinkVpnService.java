package com.remlink.client;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.content.Context;
import android.content.Intent;
import android.net.VpnService;
import android.os.Build;
import android.os.IBinder;
import android.os.ParcelFileDescriptor;
import android.util.Log;

import androidx.core.app.NotificationCompat;

import org.json.JSONArray;
import org.json.JSONObject;

import java.net.InetAddress;

public class RemLinkVpnService extends VpnService {
    private static final String TAG = "RemLinkVpn";
    private static final String CHANNEL_ID = "remlink_vpn";
    private static final int NOTIFICATION_ID = 29786;

    private static volatile RemLinkVpnService bound;
    private static final Object bindLock = new Object();
    private static volatile android.content.ServiceConnection activeConn;

    public class LocalBinder extends android.os.Binder {
        public RemLinkVpnService service() { return RemLinkVpnService.this; }
    }

    private final IBinder binder = new LocalBinder();

    @Override
    public IBinder onBind(Intent intent) {
        if (VpnService.SERVICE_INTERFACE.equals(intent.getAction())) {
            return super.onBind(intent);
        }
        bound = this;
        synchronized (bindLock) { bindLock.notifyAll(); }
        return binder;
    }

    @Override
    public boolean onUnbind(Intent intent) {
        if (bound == this) bound = null;
        return false;
    }

    @Override
    public void onDestroy() {
        if (bound == this) bound = null;
        super.onDestroy();
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        startForegroundNotification();
        return START_STICKY;
    }

    private void startForegroundNotification() {
        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm != null && Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            NotificationChannel ch = new NotificationChannel(CHANNEL_ID, "RemLink VPN", NotificationManager.IMPORTANCE_LOW);
            nm.createNotificationChannel(ch);
        }
        Notification notification = new NotificationCompat.Builder(this, CHANNEL_ID)
                .setContentTitle("RemLink")
                .setContentText("VPN 连接运行中")
                .setSmallIcon(android.R.drawable.ic_dialog_info)
                .setOngoing(true)
                .build();
        startForeground(NOTIFICATION_ID, notification);
    }

    public static synchronized int establish(String configJson) {
        try {
            JSONObject cfg = new JSONObject(configJson);
            Context ctx = RemLinkBridge.context();
            if (ctx == null) {
                Log.e(TAG, "no app context");
                return -1;
            }
            Intent intent = new Intent(ctx, RemLinkVpnService.class);
            // 上次断开后残留的 BIND_AUTO_CREATE 绑定会保活旧服务实例，
            // 不解绑会导致后续 establish 复用坏实例而失败（等同清后台的效果）
            if (activeConn != null) {
                try { ctx.unbindService(activeConn); } catch (Exception ignored) { }
                activeConn = null;
                bound = null;
                try { ctx.stopService(intent); } catch (Exception ignored) { }
            }
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                ctx.startForegroundService(intent);
            } else {
                ctx.startService(intent);
            }
            android.content.ServiceConnection conn = new android.content.ServiceConnection() {
                @Override public void onServiceConnected(android.content.ComponentName name, IBinder service) {
                    // 复用未销毁的服务实例时 onBind 不会再触发，必须在这里取回实例
                    if (service instanceof LocalBinder) {
                        bound = ((LocalBinder) service).service();
                    }
                    synchronized (bindLock) { bindLock.notifyAll(); }
                }
                @Override public void onServiceDisconnected(android.content.ComponentName name) {
                    bound = null;
                }
            };
            activeConn = conn;
            ctx.bindService(intent, conn, Context.BIND_AUTO_CREATE);

            RemLinkVpnService svc = null;
            synchronized (bindLock) {
                long deadline = System.currentTimeMillis() + 15000;
                while (bound == null && System.currentTimeMillis() < deadline) {
                    bindLock.wait(200);
                }
                svc = bound;
            }
            if (svc == null) {
                Log.e(TAG, "vpn service bind timeout");
                return -4;
            }
            ParcelFileDescriptor pfd = svc.doEstablish(cfg);
            if (pfd == null) {
                Log.e(TAG, "VpnService.establish returned null (VPN 未授权或被其他 VPN 占用)");
                return -5;
            }
            return pfd.detachFd();
        } catch (Exception e) {
            Log.e(TAG, "establish failed", e);
            return -1;
        }
    }

    public static void stopVpn() {
        Context ctx = RemLinkBridge.context();
        if (ctx == null) return;
        android.content.ServiceConnection conn = activeConn;
        activeConn = null;
        if (conn != null) {
            try { ctx.unbindService(conn); } catch (Exception ignored) { }
        }
        bound = null;
        ctx.stopService(new Intent(ctx, RemLinkVpnService.class));
    }

    private ParcelFileDescriptor doEstablish(JSONObject cfg) throws Exception {
        Builder b = new Builder();
        b.setSession("RemLink");
        int mtu = cfg.optInt("mtu", 1399);
        if (mtu > 0) b.setMtu(mtu);

        String address = cfg.optString("address", "");
        String mask = cfg.optString("mask", "255.255.255.255");
        int prefix = maskToPrefix(mask);
        if (!address.isEmpty()) b.addAddress(address, prefix);

        String address6 = cfg.optString("address6", "");
        if (!address6.isEmpty()) b.addAddress(address6, 128);

        JSONArray dns = cfg.optJSONArray("dns");
        if (dns != null) {
            for (int i = 0; i < dns.length(); i++) {
                String s = dns.getString(i);
                if (!s.isEmpty()) b.addDnsServer(s);
            }
        }
        JSONArray dns6 = cfg.optJSONArray("dns6");
        if (dns6 != null) {
            for (int i = 0; i < dns6.length(); i++) {
                String s = dns6.getString(i);
                if (!s.isEmpty()) b.addDnsServer(s);
            }
        }

        JSONArray routes = cfg.optJSONArray("routes");
        if (routes != null) {
            for (int i = 0; i < routes.length(); i++) {
                String[] parts = routes.getString(i).split("/");
                if (parts.length == 2) {
                    b.addRoute(parts[0], Integer.parseInt(parts[1]));
                }
            }
        }
        JSONArray excludes = cfg.optJSONArray("excludes");
        if (excludes != null && Build.VERSION.SDK_INT >= 34) {
            Class<?> prefixClass = Class.forName("android.net.IpPrefix");
            java.lang.reflect.Constructor<?> ctor = prefixClass.getConstructor(InetAddress.class, int.class);
            java.lang.reflect.Method excludeRoute = Builder.class.getMethod("excludeRoute", prefixClass);
            for (int i = 0; i < excludes.length(); i++) {
                String[] parts = excludes.getString(i).split("/");
                if (parts.length == 2) {
                    excludeRoute.invoke(b, ctor.newInstance(
                            InetAddress.getByName(parts[0]), Integer.parseInt(parts[1])));
                }
            }
        }

        b.addDisallowedApplication(getPackageName());
        b.setBlocking(true);
        return b.establish();
    }

    private static int maskToPrefix(String mask) {
        try {
            byte[] bytes = InetAddress.getByName(mask).getAddress();
            int prefix = 0;
            for (byte b : bytes) {
                int v = b & 0xff;
                while ((v & 0x80) != 0) { prefix++; v <<= 1; }
            }
            return prefix == 0 ? 32 : prefix;
        } catch (Exception e) {
            return 32;
        }
    }
}
