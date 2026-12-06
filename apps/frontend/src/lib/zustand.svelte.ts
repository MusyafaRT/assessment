import type { StoreApi } from 'zustand/vanilla';

export function createSvelteStore<T extends object>(store: StoreApi<T>): T {
  let state = $state.raw<T>(store.getState());
  store.subscribe((next) => {
    state = next;
  });

  return new Proxy({} as T, {
    get(_target, prop) {
      return state[prop as keyof T];
    },
    has(_target, prop) {
      return prop in state;
    },
    ownKeys() {
      return Reflect.ownKeys(state);
    },
    getOwnPropertyDescriptor(_target, prop) {
      return Reflect.getOwnPropertyDescriptor(state, prop);
    },
  });
}
