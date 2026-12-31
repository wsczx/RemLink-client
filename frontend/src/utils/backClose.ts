import { onMounted, onUnmounted, watch, type Ref } from "vue";

type Closer = () => void;
const stack: Closer[] = [];

// 供 Java 返回事件裁决：有可关闭的弹层返回 "1"，否则 "0"（走默认返回行为）
export function installAndroidBack() {
  (window as unknown as Record<string, unknown>).__rlBack = () =>
    closeTopBackLayer() ? "1" : "0";
}

export function closeTopBackLayer(): boolean {
  const close = stack[stack.length - 1];
  if (!close) return false;
  stack.pop();
  close();
  return true;
}

// 弹层/二级页接入系统返回手势：返回事件先关闭最上层弹层，而不是退出应用
export function useBackClose(visible: Ref<boolean>, close: () => void) {
  function detach() {
    const i = stack.indexOf(close);
    if (i >= 0) stack.splice(i, 1);
  }
  watch(visible, (v) => {
    if (v && stack.indexOf(close) < 0) stack.push(close);
    if (!v) detach();
  });
  onMounted(() => {
    if (visible.value && stack.indexOf(close) < 0) stack.push(close);
  });
  onUnmounted(detach);
}
