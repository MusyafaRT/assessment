class ThemeState {
    isDark = $state(typeof document !== 'undefined' &&
        document.documentElement.classList.contains('dark'));
    toggle() {
        this.isDark = !this.isDark;
        if (typeof document !== 'undefined') {
            document.documentElement.classList.toggle('dark', this.isDark);
        }
        if (typeof localStorage !== 'undefined') {
            localStorage.setItem('asesmen-theme', this.isDark ? 'dark' : 'light');
        }
    }
}
export const theme = new ThemeState();
