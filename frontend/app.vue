<template>
  <DialogProvider>
    <ClientOnly>
      <Toaster class="pointer-events-auto" />
    </ClientOnly>

    <NuxtLayout>
      <Html :lang="locale" :data-theme="theme || 'homebox'" />
      <Link rel="icon" :href="avatar || '/favicon.svg'" />
      <Link rel="apple-touch-icon" href="/api/v1/branding/icon-192.png" />
      <Meta name="theme-color" content="#5b7f67" />
      <Link rel="manifest" href="/manifest.webmanifest" />
      <NuxtPage />
      <button
        v-if="installPrompt && !installed"
        type="button"
        class="fixed bottom-4 right-4 z-40 rounded-lg bg-primary px-4 py-3 text-sm font-medium text-primary-foreground shadow-lg"
        @click="installPwa"
      >
        Installer l’application
      </button>
    </NuxtLayout>
  </DialogProvider>
</template>

<script lang="ts" setup>
  import { useI18n } from "vue-i18n";
  import { DialogProvider } from "@/components/ui/dialog-provider";
  import { Toaster } from "@/components/ui/sonner";

  const { theme } = useTheme();

  const { locale } = useI18n();

  const { avatar, title, load } = useAdminBranding();
  useHead(() => {
    const appTitle = title.value;
    return { titleTemplate: (pageTitle?: string) => (pageTitle ? `${appTitle} | ${pageTitle}` : appTitle) };
  });
  onMounted(() => void load());

  type InstallPrompt = Event & {
    prompt: () => Promise<unknown>;
    userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
  };

  const promptWindow = window as Window & { __homeboxInstallPrompt?: InstallPrompt | null };
  const installPrompt = shallowRef<InstallPrompt | null>(promptWindow.__homeboxInstallPrompt ?? null);
  const displayMode = window.matchMedia("(display-mode: standalone)");
  const installed = ref(displayMode.matches);
  const syncDisplayMode = () => {
    installed.value = displayMode.matches;
  };
  const captureInstallPrompt = (event: Event) => {
    event.preventDefault();
    installPrompt.value = event as InstallPrompt;
  };
  const onAppInstalled = () => {
    installed.value = true;
    installPrompt.value = null;
  };
  window.addEventListener("beforeinstallprompt", captureInstallPrompt);
  window.addEventListener("appinstalled", onAppInstalled);
  displayMode.addEventListener("change", syncDisplayMode);
  onUnmounted(() => {
    window.removeEventListener("beforeinstallprompt", captureInstallPrompt);
    window.removeEventListener("appinstalled", onAppInstalled);
    displayMode.removeEventListener("change", syncDisplayMode);
  });

  async function installPwa() {
    const event = installPrompt.value;
    if (!event) return;
    installPrompt.value = null;
    promptWindow.__homeboxInstallPrompt = null;
    try {
      await event.prompt();
      await event.userChoice;
    } catch (error) {
      console.warn("PWA installation prompt unavailable", error);
    }
  }

  useViewPreferencesSync();
</script>
