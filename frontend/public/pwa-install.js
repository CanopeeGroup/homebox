// Capture the native prompt before Nuxt initializes.
window.addEventListener("beforeinstallprompt", function (event) {
  event.preventDefault();
  window.__homeboxInstallPrompt = event;
});
window.addEventListener("appinstalled", function () {
  window.__homeboxInstallPrompt = null;
});
