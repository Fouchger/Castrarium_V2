// Applied before first paint to avoid a flash of the wrong theme; kept in
// sync with src/lib/theme.ts's storage key/values. Lives in its own file
// (not inline in index.html) so the Content-Security-Policy can forbid
// inline scripts.
(function () {
  var stored = localStorage.getItem('castrarium:theme');
  if (stored === 'light' || stored === 'dark') {
    document.documentElement.setAttribute('data-theme', stored);
  }
})();
