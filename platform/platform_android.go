//go:build android && cgo

package platform

/*
#include <jni.h>
#include <stdlib.h>
#include <android/log.h>

static inline void remlink_logcat(int prio, const char *msg) {
	__android_log_write(prio, "RemLink", msg);
}

static inline jstring remlink_create_string(JNIEnv *env, const char *str) {
	return (*env)->NewStringUTF(env, str);
}

static inline const char *remlink_string_chars(JNIEnv *env, jobject s) {
	return (*env)->GetStringUTFChars(env, (jstring)s, NULL);
}

static inline void remlink_release_string_chars(JNIEnv *env, jobject s, const char *chars) {
	(*env)->ReleaseStringUTFChars(env, (jstring)s, chars);
}

static inline void remlink_delete_local_ref(JNIEnv *env, jobject obj) {
	(*env)->DeleteLocalRef(env, obj);
}

static inline void remlink_get_jvm(JNIEnv *env, JavaVM **jvm) {
	(*env)->GetJavaVM(env, jvm);
}

static inline jstring remlink_static_string(JNIEnv *env, jobject cls, const char *name) {
	jmethodID mid = (*env)->GetStaticMethodID(env, (jclass)cls, name, "()Ljava/lang/String;");
	if (!mid) {
		(*env)->ExceptionClear(env);
		return NULL;
	}
	jstring s = (jstring)(*env)->CallStaticObjectMethod(env, (jclass)cls, mid);
	if ((*env)->ExceptionCheck(env)) (*env)->ExceptionClear(env);
	return s;
}

static inline jobject remlink_find_bridge_class(JNIEnv *env) {
	jclass cls = (*env)->FindClass(env, "com/remlink/client/RemLinkBridge");
	if (!cls) return NULL;
	return (*env)->NewGlobalRef(env, cls);
}

static inline JNIEnv *remlink_attach(JavaVM *jvm, int *attached) {
	JNIEnv *env = NULL;
	*attached = 0;
	if (!jvm) return NULL;
	if ((*jvm)->GetEnv(jvm, (void **)&env, JNI_VERSION_1_6) == JNI_OK) {
		return env;
	}
	if ((*jvm)->AttachCurrentThread(jvm, &env, NULL) != JNI_OK) {
		return NULL;
	}
	*attached = 1;
	return env;
}

static inline void remlink_detach(JavaVM *jvm, int attached) {
	if (attached && jvm) {
		(*jvm)->DetachCurrentThread(jvm);
	}
}

static inline int remlink_establish_vpn(JNIEnv *env, jobject cls, const char *config_json) {
	jmethodID mid = (*env)->GetStaticMethodID(env, (jclass)cls, "establishVpn", "(Ljava/lang/String;)I");
	if (!mid) return -1;
	jstring arg = (*env)->NewStringUTF(env, config_json);
	int fd = (*env)->CallStaticIntMethod(env, (jclass)cls, mid, arg);
	(*env)->DeleteLocalRef(env, arg);
	return fd;
}

static inline void remlink_stop_vpn(JNIEnv *env, jobject cls) {
	jmethodID mid = (*env)->GetStaticMethodID(env, (jclass)cls, "stopVpn", "()V");
	if (!mid) return;
	(*env)->CallStaticVoidMethod(env, (jclass)cls, mid);
}

static inline void remlink_open_sso(JNIEnv *env, jobject cls, const char *url) {
	jmethodID mid = (*env)->GetStaticMethodID(env, (jclass)cls, "openSsoLogin", "(Ljava/lang/String;)V");
	if (!mid) return;
	jstring arg = (*env)->NewStringUTF(env, url);
	(*env)->CallStaticVoidMethod(env, (jclass)cls, mid, arg);
	(*env)->DeleteLocalRef(env, arg);
}

static inline void remlink_open_webvpn(JNIEnv *env, jobject cls, const char *url, const char *fingerprint) {
	jmethodID mid = (*env)->GetStaticMethodID(env, (jclass)cls, "openWebVpn", "(Ljava/lang/String;Ljava/lang/String;)V");
	if (!mid) return;
	jstring jurl = (*env)->NewStringUTF(env, url);
	jstring jfp = (*env)->NewStringUTF(env, fingerprint);
	(*env)->CallStaticVoidMethod(env, (jclass)cls, mid, jurl, jfp);
	(*env)->DeleteLocalRef(env, jurl);
	(*env)->DeleteLocalRef(env, jfp);
}

static inline jobject remlink_save_cert(JNIEnv *env, jobject cls, const void *data, int len, const char *name) {
	jmethodID mid = (*env)->GetStaticMethodID(env, (jclass)cls, "saveCertFile", "([BLjava/lang/String;)Ljava/lang/String;");
	if (!mid) return NULL;
	jbyteArray jdata = (*env)->NewByteArray(env, len);
	if (!jdata) return NULL;
	(*env)->SetByteArrayRegion(env, jdata, 0, len, (const jbyte *)data);
	jstring jname = (*env)->NewStringUTF(env, name);
	jstring result = (jstring)(*env)->CallStaticObjectMethod(env, (jclass)cls, mid, jdata, jname);
	(*env)->DeleteLocalRef(env, jdata);
	(*env)->DeleteLocalRef(env, jname);
	return result;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"io"
	"sync"
	"unsafe"
)

var (
	ssoMu       sync.RWMutex
	ssoCallback func(string)
	jvm         *C.JavaVM
	bridgeClass C.jobject

	startupErrMu sync.RWMutex
	startupErr   string
)

type logcatWriter struct{}

func (logcatWriter) Write(p []byte) (int, error) {
	msg := C.CString(string(p))
	defer C.free(unsafe.Pointer(msg))
	C.remlink_logcat(4, msg)
	return len(p), nil
}

func LogcatWriter() io.Writer { return logcatWriter{} }

func ReportStartupError(v ...any) {
	msg := fmt.Sprint(v...)
	startupErrMu.Lock()
	startupErr = msg
	startupErrMu.Unlock()
	cmsg := C.CString(msg)
	defer C.free(unsafe.Pointer(cmsg))
	C.remlink_logcat(6, cmsg)
}

func StartupError() string {
	startupErrMu.RLock()
	defer startupErrMu.RUnlock()
	return startupErr
}

//export Java_com_remlink_client_RemLinkBridge_nativeStartupError
func Java_com_remlink_client_RemLinkBridge_nativeStartupError(env *C.JNIEnv, clazz C.jclass) C.jstring {
	cmsg := C.CString(StartupError())
	defer C.free(unsafe.Pointer(cmsg))
	return C.remlink_create_string(env, cmsg)
}

//export Java_com_remlink_client_RemLinkBridge_nativeInit
func Java_com_remlink_client_RemLinkBridge_nativeInit(env *C.JNIEnv, clazz C.jclass, activity C.jobject) {
	C.remlink_get_jvm(env, &jvm)
	bridgeClass = C.remlink_find_bridge_class(env)
}

//export Java_com_remlink_client_RemLinkBridge_nativeSubmitSsoToken
func Java_com_remlink_client_RemLinkBridge_nativeSubmitSsoToken(env *C.JNIEnv, clazz C.jclass, token C.jstring) {
	ssoMu.RLock()
	fn := ssoCallback
	ssoMu.RUnlock()
	if fn == nil {
		return
	}
	// jstring 是对象引用，必须经 GetStringUTFChars 取 UTF-8，直接按 C 字符串解引用得到的是对象内存
	chars := C.remlink_string_chars(env, C.jobject(token))
	if chars == nil {
		return
	}
	value := C.GoString(chars)
	C.remlink_release_string_chars(env, C.jobject(token), chars)
	fn(value)
}

func SetSSOHandler(fn func(string)) {
	ssoMu.Lock()
	ssoCallback = fn
	ssoMu.Unlock()
}

func attach() (*C.JNIEnv, C.int) {
	if jvm == nil || bridgeClass == 0 {
		return nil, 0
	}
	var attached C.int
	env := C.remlink_attach(jvm, &attached)
	return env, attached
}

func OpenVPN(configJSON string) (int, error) {
	env, attached := attach()
	if env == nil {
		return -1, errors.New("Android JNI 未就绪")
	}
	defer C.remlink_detach(jvm, attached)
	cJSON := C.CString(configJSON)
	defer C.free(unsafe.Pointer(cJSON))
	fd := int(C.remlink_establish_vpn(env, bridgeClass, cJSON))
	if fd >= 0 {
		return fd, nil
	}
	switch fd {
	case -2:
		return -1, errors.New("VPN 连接授权被拒绝，请回到应用重新连接并允许建立 VPN")
	case -4:
		return -1, errors.New("Android VpnService 绑定超时")
	case -5:
		return -1, errors.New("Android 拒绝建立 TUN（未授权 VPN 或已被其他 VPN 占用）")
	}
	return -1, errors.New("Android VpnService 建立 TUN 失败")
}

// 调用 RemLinkBridge 的静态 String 方法
func bridgeString(method string) string {
	env, attached := attach()
	if env == nil {
		return ""
	}
	defer C.remlink_detach(jvm, attached)
	cMethod := C.CString(method)
	defer C.free(unsafe.Pointer(cMethod))
	js := C.remlink_static_string(env, bridgeClass, cMethod)
	if js == 0 {
		return ""
	}
	defer C.remlink_delete_local_ref(env, C.jobject(js))
	chars := C.remlink_string_chars(env, C.jobject(js))
	if chars == nil {
		return ""
	}
	defer C.remlink_release_string_chars(env, C.jobject(js), chars)
	return C.GoString(chars)
}

func DeviceModel() string  { return bridgeString("deviceModel") }
func OsVersion() string    { return bridgeString("osVersion") }
func AppSignature() string { return bridgeString("appSignature") }
func AppPackage() string   { return bridgeString("appPackage") }

// NetInfo 返回本机网络信息 JSON（local_ip/gateway/interfaces）
// Android 10+ 应用禁读 /proc/net 且 netlink 受限，改走 Java 桥采集
func NetInfo() string { return bridgeString("netInfo") }

// CloseVPN 停止 VpnService 并解绑残留连接，断开/终态收尾时调用
func CloseVPN() {
	env, attached := attach()
	if env == nil {
		return
	}
	defer C.remlink_detach(jvm, attached)
	C.remlink_stop_vpn(env, bridgeClass)
}

func OpenSSO(url string) {
	env, attached := attach()
	if env == nil {
		return
	}
	defer C.remlink_detach(jvm, attached)
	cURL := C.CString(url)
	defer C.free(unsafe.Pointer(cURL))
	C.remlink_open_sso(env, bridgeClass, cURL)
}

func OpenWebVpn(url, fingerprint string) error {
	env, attached := attach()
	if env == nil {
		return errors.New("Android JNI 未就绪")
	}
	defer C.remlink_detach(jvm, attached)
	cURL := C.CString(url)
	defer C.free(unsafe.Pointer(cURL))
	cFP := C.CString(fingerprint)
	defer C.free(unsafe.Pointer(cFP))
	C.remlink_open_webvpn(env, bridgeClass, cURL, cFP)
	return nil
}

func SaveCertFile(data []byte, name string) (string, error) {
	env, attached := attach()
	if env == nil {
		return "", errors.New("Android JNI 未就绪")
	}
	defer C.remlink_detach(jvm, attached)
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	var ptr unsafe.Pointer
	if len(data) > 0 {
		ptr = unsafe.Pointer(&data[0])
	}
	jret := C.remlink_save_cert(env, bridgeClass, ptr, C.int(len(data)), cName)
	if jret == 0 {
		return "", errors.New("Android 保存客户端证书失败")
	}
	defer C.remlink_delete_local_ref(env, jret)
	cpath := C.remlink_string_chars(env, jret)
	defer C.remlink_release_string_chars(env, jret, cpath)
	return C.GoString(cpath), nil
}
