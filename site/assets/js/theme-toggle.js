(function() {
  'use strict';

  var STORAGE_KEY = 'theme';
  var root = document.documentElement;
  var button = document.getElementById('theme-toggle');
  var media = window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null;

  function storedTheme() {
    try {
      var theme = localStorage.getItem(STORAGE_KEY);
      return (theme === 'dark' || theme === 'light') ? theme : null;
    } catch (e) {
      // localStorage can be unavailable (e.g. private browsing modes)
      return null;
    }
  }

  function osTheme() {
    return (media && media.matches) ? 'dark' : 'light';
  }

  function currentTheme() {
    return storedTheme() || osTheme();
  }

  function apply(theme) {
    root.setAttribute('data-theme', theme);
    if (button) {
      button.setAttribute('aria-pressed', String(theme === 'dark'));
    }
  }

  apply(currentTheme());

  if (button) {
    button.addEventListener('click', function() {
      // read the current attribute rather than re-deriving the theme, so
      // the toggle keeps working when storage is unavailable
      var theme = root.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
      try {
        // matching the OS preference clears the stored choice, so the
        // site goes back to following the system setting
        if (theme === osTheme()) {
          localStorage.removeItem(STORAGE_KEY);
        } else {
          localStorage.setItem(STORAGE_KEY, theme);
        }
      } catch (e) {}
      apply(theme);
    });
  }

  // follow OS preference changes while the user hasn't chosen explicitly
  if (media && media.addEventListener) {
    media.addEventListener('change', function(e) {
      if (!storedTheme()) apply(e.matches ? 'dark' : 'light');
    });
  }

  // follow a choice made in another tab
  window.addEventListener('storage', function(e) {
    if (e.key === STORAGE_KEY) apply(currentTheme());
  });
})();
