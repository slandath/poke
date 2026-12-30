
/*
 * Initialize Bootstrap tooltips on icon-only controls and anything marked for a tooltip.
 * The theme toggle's tooltip sits on its dropdown wrapper (Bootstrap allows one component
 * per element) and reads the button's aria-label, which the color-mode script below keeps
 * current ("Toggle theme (dark)"), so the tooltip always matches the accessible name.
 */
const initTooltips = () => {
    const themeToggle = document.querySelector('.theme-toggle');
    if (themeToggle) {
        const themeLabel = () => themeToggle.querySelector('#bd-theme').getAttribute('aria-label');
        const themeTooltip = bootstrap.Tooltip.getOrCreateInstance(themeToggle, {
            title: themeLabel,
            customClass: 'theme-tooltip',
        });
        // A tooltip still showing when the mode changes keeps its old text, so
        // refresh it once the menu closes (Tooltip's documented setContent).
        themeToggle.addEventListener('hidden.bs.dropdown', () => {
            themeTooltip.setContent({ '.tooltip-inner': themeLabel() });
        });
    }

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
 * Color mode toggler from Bootstrap's docs (https://getbootstrap.com/docs/5.3/customize/color-modes/),
 * adapted to swap Bootstrap Icons font classes instead of SVG sprite references.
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

    const showActiveTheme = (theme, focus = false) => {
        const themeSwitcher = document.querySelector('#bd-theme');

        if (!themeSwitcher) {
            return;
        }

        const themeSwitcherText = document.querySelector('#bd-theme-text');
        const activeThemeIcon = document.querySelector('.theme-icon-active');
        const btnToActive = document.querySelector(`[data-bs-theme-value="${theme}"]`);
        const iconOfActiveBtn = btnToActive.querySelector('i.bi').dataset.icon;

        document.querySelectorAll('[data-bs-theme-value]').forEach((element) => {
            element.classList.remove('active');
            element.setAttribute('aria-pressed', 'false');
        });

        btnToActive.classList.add('active');
        btnToActive.setAttribute('aria-pressed', 'true');
        activeThemeIcon.classList.remove('bi-circle-half', 'bi-sun-fill', 'bi-moon-stars-fill');
        activeThemeIcon.classList.add(iconOfActiveBtn);
        const themeSwitcherLabel = `${themeSwitcherText.textContent} (${btnToActive.dataset.bsThemeValue})`;
        themeSwitcher.setAttribute('aria-label', themeSwitcherLabel);

        if (focus) {
            themeSwitcher.focus();
        }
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
                showActiveTheme(theme, true);
            });
        });
    });
})();
