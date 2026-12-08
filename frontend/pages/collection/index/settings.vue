<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import { Button } from "@/components/ui/button";
  import MdiLoading from "~icons/mdi/loading";
  import FormTextField from "~/components/Form/TextField.vue";
  import type { Group } from "~~/lib/api/types/data-contracts";

  definePageMeta({
    middleware: ["auth"],
  });

  const { t } = useI18n();

  useHead({ title: `${t("collection.tabs.settings")}` });

  const api = useUserApi();
  const auth = useAuthContext();
  const confirm = useConfirm();
  const { collections, selectedCollection, clear, load: reloadCollections } = useCollections();

  const loading = ref(true);
  const saving = ref(false);
  const deleting = ref(false);
  const ownedCollectionId = ref<string | null>(null);
  const error = ref<string | null>(null);

  const journalCollections = ref<CollectionSummary[]>([]);
  const journalCollectionId = ref("");
  const loadingJournalCollections = ref(false);
  const journalCollectionsError = ref(false);
  const clearingJournal = ref(false);

  async function loadJournalCollections() {
    loadingJournalCollections.value = true;
    journalCollectionsError.value = false;
    try {
      const result = await api.user.listAdminCollections();
      if (result.error) {
        journalCollectionsError.value = true;
        return;
      }
      journalCollections.value = result.data;
      if (!journalCollections.value.some(collection => collection.id === journalCollectionId.value)) {
        journalCollectionId.value = "";
      }
    } catch {
      journalCollectionsError.value = true;
    } finally {
      loadingJournalCollections.value = false;
    }
  }

  watch(() => auth.user?.isSuperuser, isAdmin => {
    if (isAdmin) void loadJournalCollections();
  }, { immediate: true });

  async function clearJournal() {
    const collection = journalCollections.value.find(entry => entry.id === journalCollectionId.value);
    if (!collection || !auth.user?.isSuperuser || clearingJournal.value) return;

    clearingJournal.value = true;
    try {
      const { isCanceled } = await confirm.open(`Vider définitivement le journal d’activité de la collection « ${collection.name} » ?`);
      if (isCanceled) return;
      const result = await api.auditLogs.clearCollection(collection.id);
      if (result.error) {
        toast.error("Impossible de vider le journal d’activité.");
        return;
      }
      toast.success(`Journal de « ${collection.name} » vidé. Entrées supprimées : ${result.data.completed}.`);
    } catch {
      toast.error("Impossible de vider le journal d’activité.");
    } finally {
      clearingJournal.value = false;
    }
  }

  const group = ref<Group | null>(null);
  const name = ref("");

  const loadSettings = async () => {
    ownedCollectionId.value = null;
    const collectionId = selectedCollection.value?.id;
    if (!collectionId) {
      loading.value = false;
      return;
    }

    loading.value = true;
    error.value = null;

    try {
      const [res, access] = await Promise.all([
        api.group.get(collectionId),
        auth.user?.isSuperuser ? api.group.getAccess() : null,
      ]);
      if (selectedCollection.value?.id !== collectionId) return;
      if (access && !access.error && access.data?.isOwner) ownedCollectionId.value = collectionId;
      if (res.error || !res.data) {
        const msg = t("errors.api_failure") + String(res.error ?? "");
        error.value = msg;
        toast.error(msg);
        return;
      }

      group.value = res.data;
      name.value = res.data.name;
    } catch (e) {
      const msg = (e as Error).message ?? String(e);
      error.value = msg;
      toast.error(msg);
    } finally {
      if (selectedCollection.value?.id === collectionId) loading.value = false;
    }
  };

  watch(
    () => selectedCollection.value?.id,
    () => {
      void loadSettings();
    },
    { immediate: true }
  );

  const save = async () => {
    if (!selectedCollection.value) return;

    saving.value = true;
    error.value = null;

    try {
      const res = await api.group.update(
        {
          name: name.value,
          // Currency is intentionally not configurable in this fork. Preserve
          // the collection's existing value for API compatibility.
          currency: group.value?.currency || selectedCollection.value.currency,
        },
        selectedCollection.value.id
      );

      if (res.error || !res.data) {
        const msg = t("profile.toast.failed_update_group");
        error.value = msg;
        toast.error(msg);
        return;
      }

      group.value = res.data;
      toast.success(t("profile.toast.group_updated"));

      await reloadCollections();
    } catch (e) {
      const msg = (e as Error).message ?? String(e);
      error.value = msg;
      toast.error(msg);
    } finally {
      saving.value = false;
    }
  };

  const deleteCollection = async () => {
    const collection = selectedCollection.value;
    if (!collection || !auth.user?.isSuperuser || ownedCollectionId.value !== collection.id ||
        deleting.value || saving.value || collections.value.length <= 1) return;

    deleting.value = true;
    try {
      const { isCanceled } = await confirm.open(`${collection.name} — ${t("collection.delete_confirm")}`);
      if (isCanceled || selectedCollection.value?.id !== collection.id) return;
      const result = await api.group.delete(collection.id);
      if (result.error) {
        toast.error(t("errors.api_failure"));
        return;
      }

      clear();
      await reloadCollections();
      toast.success(t("collection.deleted_collection"));
      window.location.assign("/locations");
    } catch {
      toast.error(t("errors.api_failure"));
    } finally {
      deleting.value = false;
    }
  };
</script>

<template>
  <div class="space-y-4">
    <div v-if="loading" class="rounded-md border bg-card p-4 text-sm text-muted-foreground">
      {{ $t("global.loading") }}
    </div>

    <div v-else>
      <div v-if="!selectedCollection" class="rounded-md border bg-card p-4 text-sm text-muted-foreground">
        {{ $t("components.collection.selector.select_collection") }}
      </div>

      <div v-else class="space-y-4 rounded-md border bg-card p-4">
        <FormTextField v-model="name" :label="$t('global.name')" />

        <div class="mt-4">
          <Button variant="secondary" size="sm" :disabled="saving || deleting" @click="save">
            <MdiLoading v-if="saving" class="mr-2 inline-block animate-spin" />
            <span>{{ $t("profile.update_group") }}</span>
          </Button>
        </div>
      </div>

      <div v-if="auth.user?.isSuperuser" class="mt-4 space-y-3 rounded-md border bg-card p-4">
        <label for="journal-collection" class="block font-medium">Nettoyer journal d’activité</label>
        <div class="flex flex-wrap items-center gap-3">
          <select
            id="journal-collection"
            v-model="journalCollectionId"
            class="h-10 w-full rounded-md border bg-background px-3 text-sm sm:w-auto"
            :disabled="clearingJournal || loadingJournalCollections || journalCollectionsError"
          >
            <option value="" disabled>Choisir une collection</option>
            <option v-for="collection in journalCollections" :key="collection.id" :value="collection.id">
              {{ collection.name }}
            </option>
          </select>
          <Button
            variant="destructive"
            size="sm"
            :disabled="!journalCollectionId || clearingJournal || loadingJournalCollections || journalCollectionsError"
            @click="clearJournal"
          >
            <MdiLoading v-if="clearingJournal" class="mr-2 inline-block animate-spin" />
            Vider le journal
          </Button>
        </div>
        <p v-if="journalCollectionsError" role="alert" class="text-sm text-destructive">
          Impossible de charger la liste des collections.
        </p>
      </div>

      <div
        v-if="selectedCollection && auth.user?.isSuperuser && ownedCollectionId === selectedCollection.id"
        class="mt-4 space-y-3 rounded-md border bg-card p-4"
      >
        <h2 class="font-medium">{{ $t("collection.delete_collection") }}</h2>
        <p class="text-sm text-muted-foreground">
          {{ collections.length <= 1
            ? "Ta dernière collection doit être conservée."
            : "Supprime définitivement la collection active et son contenu." }}
        </p>
        <Button
          variant="destructive"
          size="sm"
          :disabled="deleting || saving || collections.length <= 1"
          @click="deleteCollection"
        >
          <MdiLoading v-if="deleting" class="mr-2 inline-block animate-spin" />
          {{ $t("collection.delete_collection") }}
        </Button>
      </div>
    </div>
  </div>
</template>
