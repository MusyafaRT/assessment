/**
 * Returns a debounced version of `fn` that delays invoking until `delayMs`
 * milliseconds have elapsed since the last call.
 */
export function debounce(fn, delayMs = 200) {
    let timer;
    return (...args) => {
        if (timer !== undefined)
            clearTimeout(timer);
        timer = setTimeout(() => {
            fn(...args);
        }, delayMs);
    };
}
