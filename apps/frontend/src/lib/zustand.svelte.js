export function createSvelteStore(store) {
    let state = $state.raw(store.getState());
    store.subscribe((next) => {
        state = next;
    });
    return new Proxy({}, {
        get(_target, prop) {
            return state[prop];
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
