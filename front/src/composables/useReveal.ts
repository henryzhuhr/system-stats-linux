import { onBeforeUnmount, ref, watch } from "vue";

// Reveal chart data from the oldest sample to the newest sample.
export function useReveal(
  ready: () => boolean,
  duration = 1100,
  restart: () => unknown = () => null,
) {
  const progress = ref(0);
  let frame = 0;

  function cancel(): void {
    if (frame) {
      cancelAnimationFrame(frame);
      frame = 0;
    }
  }

  function start(): void {
    cancel();
    if (window.matchMedia?.("(prefers-reduced-motion: reduce)")?.matches) {
      progress.value = 1;
      return;
    }
    progress.value = 0;
    const started = performance.now();
    const tick = (now: number): void => {
      const elapsed = Math.min(1, (now - started) / duration);
      // Ease out slightly so the final samples settle softly.
      progress.value = 1 - (1 - elapsed) ** 3;
      if (elapsed < 1) frame = requestAnimationFrame(tick);
      else frame = 0;
    };
    frame = requestAnimationFrame(tick);
  }

  watch(
    [ready, restart],
    ([value]) => {
      if (value) start();
      else {
        cancel();
        progress.value = 0;
      }
    },
    { immediate: true },
  );
  onBeforeUnmount(cancel);
  return progress;
}
