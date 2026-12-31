
/*
 * Initialize Bootstrap tooltips on icon-only controls and anything marked for a tooltip.
 */
const initTooltips = () => {
    document.querySelectorAll('[data-bs-toggle="tooltip"], [data-bs-title]').forEach((element) => {
        bootstrap.Tooltip.getOrCreateInstance(element);
    });
};

/*
 * A dialog marked data-show-on-load opens with the page (Bootstrap's Modal API), for
 * example the Enshrine form after a validation error, and focuses the invalid field.
 */
const showDialogsOnLoad = () => {
    document.querySelectorAll('.modal[data-show-on-load]').forEach((dialog) => {
        dialog.addEventListener('shown.bs.modal', () => dialog.querySelector('.is-invalid')?.focus(), { once: true });
        bootstrap.Modal.getOrCreateInstance(dialog).show();
    });
};

const onReady = () => {
    initTooltips();
    showDialogsOnLoad();
};

if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', onReady);
} else {
    onReady();
}

/*
 * Color mode toggler from Bootstrap's docs (https://getbootstrap.com/docs/5.3/customize/color-modes/).
 * The Light / Dark / Auto choices are a button group in the navigation drawer instead of
 * the docs' navbar dropdown, so the part of showActiveTheme that updated the dropdown's
 * toggle button (icon, aria-label, focus) is gone (spec 05, decision 3).
 *
 * Copyright 2011-2026 The Bootstrap Authors
 * Licensed under the Creative Commons Attribution 3.0 Unported License.
 */
(() => {
    'use strict';

    const getStoredTheme = () => localStorage.getItem('theme');
    const setStoredTheme = (theme) => localStorage.setItem('theme', theme);

    const getPreferredTheme = () => {
        const storedTheme = getStoredTheme();
        if (storedTheme) {
            return storedTheme;
        }

        return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
    };

    const setTheme = (theme) => {
        if (theme === 'auto') {
            document.documentElement.setAttribute(
                'data-bs-theme',
                window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light',
            );
        } else {
            document.documentElement.setAttribute('data-bs-theme', theme);
        }
    };

    setTheme(getPreferredTheme());

    const showActiveTheme = (theme) => {
        const btnToActive = document.querySelector(`[data-bs-theme-value="${theme}"]`);

        if (!btnToActive) {
            return;
        }

        document.querySelectorAll('[data-bs-theme-value]').forEach((element) => {
            element.classList.remove('active');
            element.setAttribute('aria-pressed', 'false');
        });

        btnToActive.classList.add('active');
        btnToActive.setAttribute('aria-pressed', 'true');
    };

    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
        const storedTheme = getStoredTheme();
        if (storedTheme !== 'light' && storedTheme !== 'dark') {
            setTheme(getPreferredTheme());
        }
    });

    window.addEventListener('DOMContentLoaded', () => {
        showActiveTheme(getStoredTheme() || 'auto');

        document.querySelectorAll('[data-bs-theme-value]').forEach((toggle) => {
            toggle.addEventListener('click', () => {
                const theme = toggle.getAttribute('data-bs-theme-value');
                setStoredTheme(theme);
                setTheme(theme);
                showActiveTheme(theme);
            });
        });
    });
})();
