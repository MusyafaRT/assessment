/**
 * Returns a debounced version of `fn` that delays invoking until `delayMs`
 * milliseconds have elapsed since the last call.
 */
export function debounce<T extends (...args: never[]) => void>(
  fn: T,
  delayMs = 200
): (...args: Parameters<T>) => void {
  let timer: ReturnType<typeof setTimeout> | undefined;
  return (...args: Parameters<T>) => {
    if (timer !== undefined) clearTimeout(timer);
    timer = setTimeout(() => {
      fn(...args);
    }, delayMs);
  };
}
