<script setup lang="ts">
  import { onServerEvent, ServerEvent } from "~/composables/use-server-events";
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import MdiPlus from "~icons/mdi/plus";
  import MdiDownload from "~icons/mdi/download";
  import MdiUpload from "~icons/mdi/upload";
  import MdiDelete from "~icons/mdi/delete";
  import MdiChevronLeft from "~icons/mdi/chevron-left";
  import MdiChevronRight from "~icons/mdi/chevron-right";
  import { Button } from "@/components/ui/button";
  import { Checkbox } from "@/components/ui/checkbox";
  import { useDialog } from "@/components/ui/dialog-provider";
  import { DialogID } from "~/components/ui/dialog-provider/utils";
  import type { EntityTemplateSummary } from "~~/lib/api/types/data-contracts";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import TemplateCard from "~/components/Template/Card.vue";
  import TemplateCreateModal from "~/components/Template/CreateModal.vue";
  import {
    createTemplateCsv,
    parseTemplateCsv,
    toTemplateCreate,
    type PortableTemplate,
  } from "~/lib/templates/import-export";

  definePageMeta({
    middleware: ["auth"],
  });

  const { t } = useI18n();

  useHead(() => ({ title: t("pages.templates.title") }));

  const auth = useAuthContext();
  const api = useUserApi();
  const { openDialog } = useDialog();
  const confirm = useConfirm();

  const templates = ref<EntityTemplateSummary[]>([]);
  const templatesLoading = ref(false);

  const refresh = async () => {
    if (templatesLoading.value) return;
    templatesLoading.value = true;
    try {
      const { data, error } = await api.templates.getAll();
      if (error) {
        if (!templates.value.length) toast.error(t("components.template.toast.load_failed"));
        return;
      }
      templates.value = data;
      void writePersistentCache(persistentCacheKey("templates"), data);
    } finally {
      templatesLoading.value = false;
    }
  };

  onMounted(async () => {
    const cached = await readPersistentCache<EntityTemplateSummary[]>(
      persistentCacheKey("templates"),
      24 * 60 * 60 * 1000
    );
    if (cached) templates.value = cached;
    await refresh();
  });

  // Wrapper functions to match event signatures
  const handleRefresh = () => Promise.all([refresh(), refreshClosedProducts()]);
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  const handleDuplicated = (_id: string) => handleRefresh();

  const csvImportInput = ref<HTMLInputElement>();
  const importing = ref(false);
  const importProgress = ref<{ processed: number; total: number } | null>(null);
  const exporting = ref(false);
  const selectedTemplateIds = ref<string[]>([]);
  const route = useRoute();
  const closedProductLink = resolveComponent("NuxtLink");
  const closedView = computed(() => route.query.closed === "1");
  const closedPage = ref(1);
  const prefs = useViewPreferences();
  const { data: closedProducts, error: closedProductsError, status: closedProductsStatus, refresh: refreshClosedProducts } = useAsyncData(
    "closed-products",
    async () => {
      const { data, error } = await useUserApi().items.getClosedProducts(closedPage.value, !closedView.value);
      if (error) throw new Error("Impossible de charger les produits fermés.");
      return data;
    },
    { watch: [closedView, closedPage, () => prefs.value.collectionId] }
  );

  const refreshClosedProductCount = useDebounceFn(() => refreshClosedProducts(), 250, { maxWait: 1000 });
  onServerEvent(ServerEvent.EntityMutation, refreshClosedProductCount);
  onServerEvent(ServerEvent.InventoryMutation, refreshClosedProductCount);

  const closedRows = computed(() => {
    const byId = new Map(templates.value.map(template => [template.id, template]));
    const byReference = new Map(
      templates.value
        .filter(template => template.defaultModelNumber?.trim())
        .map(template => [template.defaultModelNumber?.trim().toLowerCase(), template])
    );
    const byNameWithoutReference = new Map(
      templates.value.filter(template => !template.defaultModelNumber?.trim())
        .map(template => [template.name.trim().toLowerCase(), template])
    );
    return (closedProducts.value?.items ?? []).map(product => ({
      product,
      template: (product.templateId ? byId.get(product.templateId) : undefined) ??
        (product.modelNumber
          ? byReference.get(product.modelNumber.trim().toLowerCase())
          : byNameWithoutReference.get(product.name.trim().toLowerCase())),
    }));
  });

  const activeFamily = computed(() => typeof route.query.family === "string" ? route.query.family : null);
  const familyLabel = (family: string) => family || "Sans famille";
  const families = computed(() => {
    const groups = new Map<string, EntityTemplateSummary[]>();
    for (const template of templates.value) {
      const family = template["HB.family"]?.trim() ?? "";
      const members = groups.get(family);
      if (members) members.push(template);
      else groups.set(family, [template]);
    }
    return groups;
  });
  const familyCards = computed(() => [...families.value.entries()].sort(([a], [b]) =>
    a && b ? a.localeCompare(b, "fr", { numeric: true }) : Number(!a) - Number(!b)
  ));
  const familyTemplates = computed(() => families.value.get(activeFamily.value ?? "") ?? []);

  watch([activeFamily, closedView, closedPage], () => {
    currentPage.value = 1;
    selectedTemplateIds.value = [];
  });

  const pageSize = 100;
  const currentPage = ref(1);
  const totalPages = computed(() => Math.max(1, Math.ceil(familyTemplates.value.length / pageSize)));
  const paginatedTemplates = computed(() => {
    const start = (currentPage.value - 1) * pageSize;
    return familyTemplates.value.slice(start, start + pageSize);
  });

  watch(totalPages, pageCount => {
    if (currentPage.value > pageCount) currentPage.value = pageCount;
  });
  const selectedTemplateIdSet = computed(() => new Set(selectedTemplateIds.value));
  const selectableTemplates = computed(() =>
    closedView.value ? closedRows.value.flatMap(({ template }) => template ? [template] : []) : familyTemplates.value
  );
  const allTemplatesSelected = computed(
    () => selectableTemplates.value.length > 0 && selectableTemplates.value.every(template => selectedTemplateIdSet.value.has(template.id))
  );

  const setTemplateSelected = (id: string, selected: boolean) => {
    selectedTemplateIds.value = selected
      ? [...new Set([...selectedTemplateIds.value, id])]
      : selectedTemplateIds.value.filter(selectedId => selectedId !== id);
  };

  const toggleAllTemplates = () => {
    selectedTemplateIds.value = allTemplatesSelected.value ? [] : selectableTemplates.value.map(template => template.id);
  };

  const editingFamily = ref(false);
  const targetFamily = ref<string | null>(null);
  const updatingFamily = ref(false);

  watch([activeFamily, closedView, closedPage], () => {
    editingFamily.value = false;
    targetFamily.value = null;
  });

  async function updateSelectedFamily() {
    if (!auth.user?.isSuperuser || updatingFamily.value || targetFamily.value === null) return;
    const ids = [...selectedTemplateIds.value];
    if (!ids.length) return;

    updatingFamily.value = true;
    try {
      const { error, data } = await api.templates.updateFamily(ids, targetFamily.value);
      if (error) {
        toast.error("Changement impossible. Vérifie que les modèles sélectionnés appartiennent à la collection active.");
        return;
      }
      selectedTemplateIds.value = [];
      editingFamily.value = false;
      targetFamily.value = null;
      await refresh();
      toast.success(`Famille mise à jour pour ${data.completed} modèle(s).`);
    } catch {
      toast.error("Impossible de confirmer le changement de famille.");
    } finally {
      updatingFamily.value = false;
    }
  }

  const selectedFamilies = ref<string[]>([]);
  const deletingTemplates = ref(false);
  const deletionProgress = ref<{ processed: number; total: number } | null>(null);
  const selectedFamilyModels = computed(() =>
    selectedFamilies.value.flatMap(family => families.value.get(family) ?? [])
  );

  function setFamilySelected(family: string, selected: boolean) {
    selectedFamilies.value = selected
      ? [...new Set([...selectedFamilies.value, family])]
      : selectedFamilies.value.filter(value => value !== family);
  }

  const deleteSelectedTemplates = async (fromFamilies = false) => {
    const ids = fromFamilies ? selectedFamilyModels.value.map(model => model.id) : [...selectedTemplateIds.value];
    if (!auth.user?.isSuperuser || !ids.length || deletingTemplates.value) return;
    deletingTemplates.value = true;
    try {
      const { isCanceled } = await confirm.open(
        fromFamilies
          ? `Supprimer définitivement les ${ids.length} modèles des familles sélectionnées ?`
          : t("components.template.confirm_delete_selected", { count: ids.length })
      );
      if (isCanceled) return;

      const progress = reactive({ processed: 0, total: ids.length });
      deletionProgress.value = progress;
      let deleted = 0;
      const failedIds: string[] = [];
      for (const id of ids) {
        try {
          const { error } = await api.templates.delete(id);
          if (error) failedIds.push(id);
          else deleted++;
        } catch {
          failedIds.push(id);
        } finally {
          progress.processed++;
        }
      }
      if (!fromFamilies) selectedTemplateIds.value = failedIds;
      await handleRefresh();
      if (fromFamilies) selectedFamilies.value = selectedFamilies.value.filter(family => families.value.has(family));
      if (failedIds.length) {
        toast.error(t("components.template.toast.delete_selected_failed", { deleted, failed: failedIds.length }));
      } else {
        toast.success(t("components.template.toast.deleted_selected", { count: deleted }));
      }
    } finally {
      deletionProgress.value = null;
      deletingTemplates.value = false;
    }
  };

  const getFullTemplates = async () => {
    if (!templates.value?.length) {
      toast.error(t("components.template.toast.export_empty"));
      return null;
    }

    const results = await Promise.all(templates.value.map(template => api.templates.get(template.id)));
    if (results.some(result => result.error)) throw new Error("Could not load templates for export");
    return results.map(result => result.data);
  };

  const download = (content: string) => {
    const blob = new Blob([content], { type: "text/csv;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const link = window.document.createElement("a");
    link.href = url;
    link.download = `homebox-templates-${new Date().toISOString().slice(0, 10)}.csv`;
    link.click();
    URL.revokeObjectURL(url);
  };

  const downloadTemplates = async () => {
    exporting.value = true;
    try {
      const fullTemplates = await getFullTemplates();
      if (!fullTemplates) return;
      download(createTemplateCsv(fullTemplates));
      toast.success(
        t("components.template.toast.exported", {
          count: fullTemplates.length,
        })
      );
    } catch {
      toast.error(t("components.template.toast.export_failed"));
    } finally {
      exporting.value = false;
    }
  };

  const createImportedTemplates = async (portableTemplates: PortableTemplate[]) => {
    const progress = reactive({ processed: 0, total: portableTemplates.length });
    importProgress.value = progress;
    const existingNames = new Set((templates.value ?? []).map(template => template.name.trim().toLocaleLowerCase()));
    let imported = 0;
    let skipped = 0;
    const failures: string[] = [];

    // Import sequentially to avoid flooding the API with large catalogs
    // (the exported catalog can contain well over a thousand templates).
    for (const template of portableTemplates) {
      try {
        const normalized = template.name.trim().toLocaleLowerCase();
        if (!normalized || existingNames.has(normalized)) {
          skipped++;
          continue;
        }

        const result = await api.templates.create(toTemplateCreate(template, [], []));
        if (result.error) {
          failures.push(template.name);
          console.error("Template CSV import failed", template.name, result.error);
          continue;
        }

        existingNames.add(normalized);
        imported++;
      } finally {
        progress.processed++;
      }
    }

    await refresh();

    if (failures.length) {
      throw new Error(
        `Imported ${imported}, skipped ${skipped}, failed ${failures.length}: ${failures.slice(0, 5).join(", ")}`
      );
    }
    toast.success(t("components.template.toast.imported", { imported, skipped }));
  };

  const importTemplates = async (event: Event) => {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = "";
    if (!file || importing.value) return;

    importing.value = true;
    try {
      const contents = await file.text();
      await createImportedTemplates(parseTemplateCsv(contents));
    } catch {
      toast.error(t("components.template.toast.import_failed"));
    } finally {
      importProgress.value = null;
      importing.value = false;
    }
  };
</script>
<template>
  <BaseContainer>
    <div class="mb-4 flex flex-wrap justify-between gap-2">
      <div>
        <NuxtLink v-if="closedView || activeFamily !== null" to="/templates" class="mb-2 inline-flex items-center gap-1 text-sm text-primary hover:underline">
          <MdiChevronLeft /> Toutes les familles
        </NuxtLink>
        <BaseSectionHeader>{{ closedView ? "Produit Fermé" : activeFamily === null ? $t("pages.templates.title") : familyLabel(activeFamily) }}</BaseSectionHeader>
      </div>
      <div class="flex flex-wrap justify-end gap-2">
        <input
          ref="csvImportInput"
          class="hidden"
          type="file"
          accept="text/csv,.csv"
          @change="importTemplates"
        />
        <Button variant="outline" :disabled="importing" @click="csvImportInput?.click()">
          <MdiUpload class="mr-2" />
          {{ $t("components.template.import_csv") }}
        </Button>
        <Button variant="outline" :disabled="exporting || !templates?.length" @click="downloadTemplates()">
          <MdiDownload class="mr-2" />
          {{ $t("components.template.export_csv") }}
        </Button>
        <Button @click="openDialog(DialogID.CreateTemplate)">
          <MdiPlus class="mr-2" />
          {{ $t("global.create") }}
        </Button>
      </div>
    </div>

    <TemplateCreateModal @created="handleRefresh" />

    <div v-if="importing" class="mb-3 space-y-2 rounded-md border p-3">
      <p class="text-sm font-medium" role="status">
        <template v-if="importProgress">
          Import des modèles · {{ importProgress.processed }} / {{ importProgress.total }} traités
        </template>
        <template v-else>Lecture du fichier CSV…</template>
      </p>
      <progress
        class="block h-2 w-full accent-primary"
        :value="importProgress?.processed"
        :max="importProgress?.total || 1"
        aria-label="Progression de l’import des modèles"
      />
    </div>

    <div v-if="deletionProgress" class="mb-3 space-y-2 rounded-md border p-3">
      <p class="text-sm font-medium" role="status">
        Suppression des modèles · {{ deletionProgress.processed }} / {{ deletionProgress.total }} traités
      </p>
      <progress
        class="block h-2 w-full accent-primary"
        :value="deletionProgress.processed"
        :max="deletionProgress.total"
        aria-label="Progression de la suppression des modèles"
      />
    </div>

    <div v-if="!closedView && activeFamily === null">
      <div v-if="auth.user?.isSuperuser && selectedFamilyModels.length" class="mb-3 flex flex-wrap items-center gap-3">
        <span class="text-sm text-muted-foreground">{{ selectedFamilyModels.length }} modèle(s) sélectionné(s)</span>
        <Button size="sm" variant="destructive" :disabled="deletingTemplates" @click="deleteSelectedTemplates(true)">
          <MdiDelete class="mr-2" />
          Supprimer la sélection
        </Button>
      </div>
      <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        <NuxtLink
          v-if="closedProductsStatus === 'success' && closedProducts?.total"
          :to="{ path: '/templates', query: { closed: '1' } }"
          class="flex min-w-0 items-center justify-between gap-3 rounded-lg border bg-card p-4 text-card-foreground shadow-sm hover:border-primary focus-visible:ring-2 focus-visible:ring-ring"
        >
          <span class="break-words font-medium">Produit Fermé</span>
          <span class="shrink-0 text-sm text-muted-foreground">{{ closedProducts.total }} {{ closedProducts.total > 1 ? "modèles" : "modèle" }}</span>
        </NuxtLink>
        <div
          v-for="[family, members] in familyCards"
          :key="family"
          class="flex min-w-0 items-center rounded-lg border bg-card text-card-foreground shadow-sm hover:border-primary"
        >
          <Checkbox
            v-if="auth.user?.isSuperuser && members.length"
            class="ml-4"
            :model-value="selectedFamilies.includes(family)"
            :disabled="deletingTemplates"
            :aria-label="`Sélectionner la famille ${familyLabel(family)}`"
            @update:model-value="setFamilySelected(family, $event === true)"
          />
          <NuxtLink
            :to="{ path: '/templates', query: { family } }"
            class="flex min-w-0 flex-1 items-center justify-between gap-3 rounded-lg p-4 focus-visible:ring-2 focus-visible:ring-ring"
          >
            <span class="break-words font-medium">{{ familyLabel(family) }}</span>
            <span class="shrink-0 text-sm text-muted-foreground">{{ members.length }} {{ members.length > 1 ? "modèles" : "modèle" }}</span>
          </NuxtLink>
        </div>
      </div>
    </div>

    <div v-if="(closedView || activeFamily !== null) && auth.user?.isSuperuser && selectableTemplates.length" class="mb-3 flex flex-wrap items-center gap-3 rounded-md border px-3 py-2">
      <Checkbox
        :model-value="allTemplatesSelected ? true : selectedTemplateIds.length ? 'indeterminate' : false"
        :aria-label="$t('components.template.select_all')"
        @update:model-value="toggleAllTemplates"
      />
      <Button size="sm" variant="ghost" @click="toggleAllTemplates">
        {{ allTemplatesSelected ? $t("components.template.deselect_all") : $t("components.template.select_all") }}
      </Button>
      <span class="text-sm text-muted-foreground">
        {{ $t("components.template.selected_count", { count: selectedTemplateIds.length }) }}
      </span>
      <div class="grow" />
      <Button size="sm" variant="outline" :disabled="!selectedTemplateIds.length || updatingFamily" @click="editingFamily = !editingFamily">
        Modifier la famille
      </Button>
      <Button size="sm" variant="destructive" :disabled="!selectedTemplateIds.length || updatingFamily || deletingTemplates" @click="deleteSelectedTemplates()">
        <MdiDelete class="mr-2" />
        {{ $t("components.template.delete_selected") }}
      </Button>
    </div>

    <form
      v-if="editingFamily && auth.user?.isSuperuser && selectedTemplateIds.length"
      class="mb-3 flex flex-wrap items-end gap-3 rounded-md border p-3"
      @submit.prevent="updateSelectedFamily"
    >
      <label class="grid gap-1 text-sm font-medium">
        Famille de destination
        <select v-model="targetFamily" :disabled="updatingFamily" class="rounded-md border bg-background p-2">
          <option :value="null" disabled>Choisir une famille</option>
          <option value="">Sans famille</option>
          <option v-for="[family] in familyCards.filter(([name, members]) => name && members.length)" :key="family" :value="family">{{ family }}</option>
        </select>
      </label>
      <Button type="submit" size="sm" :disabled="targetFamily === null || updatingFamily">Appliquer à la sélection</Button>
    </form>

    <section v-if="closedView" aria-label="Produits fermés">
      <p v-if="closedProductsStatus === 'pending'" role="status">Chargement…</p>
      <p v-else-if="closedProductsError" role="alert">Impossible de charger les produits fermés.</p>
      <p v-else-if="!closedProducts?.items.length" class="text-muted-foreground">Aucun produit fermé.</p>
      <div v-else class="grid gap-2">
        <template
          v-for="{ product, template } in closedRows"
          :key="product.modelNumber ? `ref:${product.modelNumber}` : `name:${product.name}`"
        >
          <TemplateCard
            v-if="template"
            class="template-row"
            :template="template"
            compact
            :selectable="auth.user?.isSuperuser"
            :selected="selectedTemplateIdSet.has(template.id)"
            @update:selected="setTemplateSelected(template.id, $event)"
            @deleted="handleRefresh"
            @duplicated="handleDuplicated"
          />
          <div v-else class="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-card px-3 py-2 shadow">
            <component
              :is="product.templateId || product.id ? closedProductLink : 'div'"
              :to="product.templateId ? `/template/${product.templateId}` : product.id ? `/item/${product.id}` : undefined"
              class="flex min-w-0 items-baseline gap-2"
            >
              <span class="min-w-0 truncate font-semibold">{{ product.name }}</span>
              <span class="shrink-0 text-xs text-muted-foreground">{{ product.modelNumber }}</span>
            </component>
            <Button
              v-if="!product.templateId && !templatesLoading"
              size="sm"
              variant="outline"
              @click="openDialog(DialogID.CreateTemplate, { params: { closedProduct: product } })"
            >
              Créer le modèle
            </Button>
          </div>
        </template>
        <div v-if="closedPage > 1 || closedProducts.hasMore" class="flex items-center justify-center gap-3">
          <Button size="sm" variant="outline" aria-label="Page précédente" :disabled="closedPage <= 1" @click="closedPage--">
            <MdiChevronLeft />
          </Button>
          <span>Page {{ closedPage }}</span>
          <Button size="sm" variant="outline" aria-label="Page suivante" :disabled="!closedProducts.hasMore" @click="closedPage++">
            <MdiChevronRight />
          </Button>
        </div>
      </div>
    </section>

    <div v-if="activeFamily !== null && familyTemplates.length" class="flex flex-col gap-1">
      <TemplateCard
        v-for="tpl in paginatedTemplates"
        class="template-row"
        :key="tpl.id"
        :template="tpl"
        compact
        :selectable="auth.user?.isSuperuser"
        :selected="selectedTemplateIdSet.has(tpl.id)"
        @update:selected="setTemplateSelected(tpl.id, $event)"
        @deleted="handleRefresh"
        @duplicated="handleDuplicated"
      />
    </div>

    <div v-if="activeFamily !== null && familyTemplates.length" class="mt-4 flex items-center justify-center gap-3">
      <Button
        size="icon"
        variant="outline"
        :disabled="currentPage === 1"
        aria-label="Page précédente"
        @click="currentPage--"
      >
        <MdiChevronLeft />
      </Button>
      <span class="min-w-24 text-center text-sm text-muted-foreground">
        {{ currentPage }} / {{ totalPages }}
      </span>
      <Button
        size="icon"
        variant="outline"
        :disabled="currentPage === totalPages"
        aria-label="Page suivante"
        @click="currentPage++"
      >
        <MdiChevronRight />
      </Button>
    </div>

    <div v-if="!closedView && !templatesLoading && (activeFamily === null ? !familyCards.length : !familyTemplates.length)" class="flex flex-col items-center justify-center py-12 text-center">
      <p class="mb-4 text-muted-foreground">
        {{ $t("pages.templates.no_templates") }}
      </p>
    </div>
  </BaseContainer>
</template>

<style scoped>
  .template-row {
    content-visibility: auto;
    contain-intrinsic-size: 64px;
  }
</style>
