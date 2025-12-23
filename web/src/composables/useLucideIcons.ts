import { ref, onMounted, onBeforeUnmount } from 'vue';

/**
 * Composable for safely initializing Lucide icons.
 * Uses MutationObserver instead of onUpdated to avoid crashes during navigation.
 */
export function useLucideIcons() {
    const isUnmounting = ref(false);
    let observer: MutationObserver | null = null;
    let debounceTimer: ReturnType<typeof setTimeout> | null = null;

    const initIcons = () => {
        if (isUnmounting.value) return;

        try {
            if ((window as any).lucide) {
                (window as any).lucide.createIcons();
            }
        } catch (e) {
            // Silently ignore errors during transitions
        }
    };

    const debouncedInitIcons = () => {
        if (isUnmounting.value) return;

        if (debounceTimer) {
            clearTimeout(debounceTimer);
        }

        debounceTimer = setTimeout(() => {
            if (!isUnmounting.value) {
                initIcons();
            }
        }, 50);
    };

    onMounted(() => {
        // Initial icon setup
        initIcons();

        // Use MutationObserver to detect new icon elements
        observer = new MutationObserver((mutations) => {
            if (isUnmounting.value) return;

            // Check if any mutations added new elements with data-lucide
            const hasNewIcons = mutations.some(mutation => {
                return Array.from(mutation.addedNodes).some(node => {
                    if (node.nodeType === Node.ELEMENT_NODE) {
                        const element = node as Element;
                        return element.hasAttribute?.('data-lucide') ||
                            element.querySelector?.('[data-lucide]');
                    }
                    return false;
                });
            });

            if (hasNewIcons) {
                debouncedInitIcons();
            }
        });

        // Observe the component's root element
        const root = document.querySelector('#app');
        if (root) {
            observer.observe(root, {
                childList: true,
                subtree: true
            });
        }
    });

    onBeforeUnmount(() => {
        isUnmounting.value = true;

        // Clean up observer
        if (observer) {
            observer.disconnect();
            observer = null;
        }

        // Clean up timer
        if (debounceTimer) {
            clearTimeout(debounceTimer);
            debounceTimer = null;
        }
    });

    return { initIcons };
}
