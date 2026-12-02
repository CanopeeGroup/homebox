<template>
  <div>
    <AppImportDialog />
    <DialogRoot v-model:open="locationCleanupOpen">
      <DialogContent
        :disable-close="locationCleanupRunning"
        @escape-key-down="guardLocationCleanupClose"
        @interact-outside="guardLocationCleanupClose"
      >
        <DialogHeader>
          <DialogTitle>
            {{
              deletingLocations
                ? "Supprimer des emplacements spécifiques"
                : "Vider les articles des emplacements spécifiques"
            }}
          </DialogTitle>
          <DialogDescription>Chaque emplacement coché inclut tous ses sous-emplacements.</DialogDescription>
        </DialogHeader>
        <p v-if="locationCleanupLoading" role="status">Chargement des emplacements…</p>
        <p v-else-if="locationCleanupError" role="alert">{{ locationCleanupError }}</p>
        <p v-else-if="!cleanupLocations.length" class="text-sm text-muted-foreground">Aucun emplacement.</p>
        <div v-if="cleanupLocations.length" class="max-h-[45vh] space-y-1 overflow-auto">
          <div
            v-for="location in visibleCleanupLocations"
            :key="location.id"
            class="flex items-center gap-2 py-1 text-sm"
            :style="{ paddingInlineStart: `${location.parents.length}rem` }"
          >
            <button
              v-if="location.hasChildren"
              type="button"
              class="size-6 shrink-0 rounded hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
              :aria-expanded="expandedCleanupLocations.has(location.id)"
              :aria-label="`${expandedCleanupLocations.has(location.id) ? 'Replier' : 'Déplier'} ${location.name}`"
              @click="toggleCleanupBranch(location.id)"
            >
              <span aria-hidden="true">{{ expandedCleanupLocations.has(location.id) ? "▾" : "▸" }}</span>
            </button>
            <span v-else class="size-6 shrink-0" aria-hidden="true" />
            <label class="flex min-w-0 items-center gap-2">
              <input
                type="checkbox"
                class="shrink-0 accent-primary"
                :checked="
                  selectedCleanupLocations.includes(location.id) ||
                  location.parents.some(id => selectedCleanupLocations.includes(id))
                "
                :disabled="locationCleanupRunning || location.parents.some(id => selectedCleanupLocations.includes(id))"
                @change="toggleCleanupLocation(location.id, $event)"
              />
              <span>{{ location.name }}</span>
            </label>
          </div>
        </div>
        <div v-if="locationCleanupRunning" role="status" class="space-y-1 text-sm">
          {{ deletingLocations ? "Suppression des emplacements en cours…" : "Suppression des articles en cours…" }}
          <progress
            class="block h-2 w-full accent-primary"
            aria-label="Progression de la suppression"
            :value="locationDeletionProgress?.completed"
            :max="locationDeletionProgress?.total"
          />
        </div>
        <DialogFooter>
          <Button variant="outline" :disabled="locationCleanupRunning" @click="locationCleanupOpen = false"
            >Annuler</Button
          >
          <Button
            variant="destructive"
            :disabled="locationCleanupRunning || !selectedCleanupLocations.length"
            @click="applyLocationSelection"
          >
            {{ deletingLocations ? "Supprimer les emplacements" : "Supprimer les articles" }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </DialogRoot>
    <DialogRoot v-model:open="inventoryExportOpen">
      <DialogContent class="w-[calc(100%-2rem)] sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Exporter l’inventaire {{ inventoryExportFormat === "xlsx" ? "Excel" : "CSV" }}</DialogTitle>
          <DialogDescription>Choisis les familles de produits à inclure dans l’export.</DialogDescription>
        </DialogHeader>
        <p v-if="exportFamiliesLoading" role="status">Chargement des familles…</p>
        <p v-else-if="exportFamiliesError" role="alert" class="text-sm text-destructive">
          Impossible de charger les familles. L’export intégral reste disponible.
        </p>
        <label class="flex items-center gap-2 font-medium">
          <input v-model="exportAllFamilies" type="checkbox" class="accent-primary" />
          Toutes les familles
        </label>
        <div v-if="!exportFamiliesLoading && !exportFamiliesError" class="grid max-h-[45vh] grid-cols-2 gap-x-4 gap-y-2 overflow-y-auto sm:grid-cols-4">
          <label v-for="family in exportFamilyOptions" :key="family" class="flex min-w-0 items-center gap-2">
            <input
              type="checkbox"
              class="shrink-0 accent-primary"
              :checked="exportAllFamilies || selectedExportFamilies.includes(family)"
              @change="toggleExportFamily(family)"
            />
            <span class="min-w-0 break-words">{{ family || "Sans famille" }}</span>
          </label>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="inventoryExportOpen = false">Annuler</Button>
          <Button :disabled="!exportAllFamilies && !selectedExportFamilies.length" @click="exportInventory">Exporter</Button>
        </DialogFooter>
      </DialogContent>
    </DialogRoot>
    <BaseContainer class="m-0 flex flex-col gap-4 px-0">
      <BaseCard>
        <template #title>
          <BaseSectionHeader>
            <MdiFileChart class="mr-2" />
            <span> {{ $t("tools.reports") }} </span>
            <template #description> {{ $t("tools.reports_sub") }} </template>
          </BaseSectionHeader>
        </template>
        <div class="divide-y border-t px-6 pb-3">
          <DetailAction @action="openInventoryExport('xlsx')">
            <template #title>{{ $t("tools.reports_set.inventory_pivot") }}</template>
            {{ $t("tools.reports_set.inventory_pivot_sub") }}
            <template #button> {{ $t("tools.reports_set.inventory_pivot_button") }} </template>
          </DetailAction>
        </div>
      </BaseCard>
      <BaseCard>
        <template #title>
          <BaseSectionHeader>
            <MdiDatabase class="mr-2" />
            <span> {{ $t("tools.import_export") }} </span>
            <template #description>
              {{ $t("tools.import_export_sub") }}
            </template>
          </BaseSectionHeader>
        </template>
        <div class="divide-y border-t px-6 pb-3">
          <DetailAction @action="openDialog(DialogID.Import)">
            <template #title> {{ $t("tools.import_export_set.import") }} </template>
            <!-- eslint-disable-next-line vue/no-v-html -->
            <div v-html="DOMPurify.sanitize($t('tools.import_export_set.import_sub'))" />
            <template #button> {{ $t("tools.import_export_set.import_button") }} </template>
          </DetailAction>
          <DetailAction @action="openInventoryExport('csv')">
            <template #title>{{ $t("tools.import_export_set.export") }}</template>
            {{ $t("tools.import_export_set.export_sub") }}
            <template #button> {{ $t("tools.import_export_set.export_button") }} </template>
          </DetailAction>
        </div>
      </BaseCard>
      <BaseCard>
        <template #title>
          <BaseSectionHeader>
            <MdiPackageVariant class="mr-2" />
            <span> {{ $t("tools.backups") }} </span>
            <template #description> {{ $t("tools.backups_sub") }} </template>
          </BaseSectionHeader>
        </template>
        <div class="divide-y border-t px-6 pb-3">
          <DetailAction v-if="auth.user?.isSuperuser">
            <template #title>Sauvegarde complète de l'application</template>
            Sauvegarde toutes les collections, les utilisateurs et leurs paramètres, le nom et l'avatar de
            l'application, les modèles, emplacements, objets, journaux de maintenance et pièces jointes.
            <template #button>
              <a
                :href="api.backups.instanceDownloadURL()"
                class="rounded bg-primary px-3 py-1 text-primary-foreground"
                download
              >
                Télécharger la sauvegarde complète
              </a>
            </template>
          </DetailAction>
          <DetailAction v-if="auth.user?.isSuperuser">
            <template #title>Restaurer l'application complète</template>
            Remplace l'ensemble des données persistantes de l'application par le contenu de la sauvegarde. Les sessions
            sont invalidées après restauration.
            <template #button>
              <input
                ref="instanceRestoreInput"
                type="file"
                accept=".zip"
                class="hidden"
                @change="onInstanceRestoreFile"
              />
              <button
                class="rounded bg-destructive px-3 py-1 text-destructive-foreground"
                @click="instanceRestoreInput?.click()"
              >
                Restaurer la sauvegarde complète
              </button>
            </template>
          </DetailAction>
          <DetailAction @action="startBackup">
            <template #title>{{ $t("tools.backups_set.create") }}</template>
            {{ $t("tools.backups_set.create_sub") }}
            <template #button> {{ $t("tools.backups_set.create_button") }} </template>
          </DetailAction>
          <div class="py-3">
            <table v-if="backups.length > 0" class="w-full text-sm">
              <thead>
                <tr class="text-left text-muted-foreground">
                  <th class="py-1">{{ $t("tools.backups_set.table.created") }}</th>
                  <th class="py-1">{{ $t("tools.backups_set.table.status") }}</th>
                  <th class="py-1">{{ $t("tools.backups_set.table.size") }}</th>
                  <th class="py-1 text-right">{{ $t("tools.backups_set.table.actions") }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="b in backups" :key="b.id" class="border-t">
                  <td class="py-2">{{ formatCreated(b.createdAt) }}</td>
                  <td class="py-2">
                    <span>{{ b.status }}</span>
                    <span v-if="b.status === 'running'"> ({{ b.progress }}%)</span>
                    <span
                      v-if="b.status === 'failed' && b.error"
                      class="block text-xs text-destructive"
                      :title="b.error"
                    >
                      {{ $t("tools.backups_set.failed") }}
                    </span>
                  </td>
                  <td class="py-2">{{ b.status === "completed" ? formatBytes(b.sizeBytes) : "—" }}</td>
                  <td class="space-x-2 py-2 text-right">
                    <a
                      v-if="b.status === 'completed'"
                      :href="downloadUrl(b.id)"
                      class="text-primary underline"
                      :download="`homebox-export-${b.id}.zip`"
                    >
                      {{ $t("tools.backups_set.download") }}
                    </a>
                    <button class="text-destructive underline" @click="deleteBackup(b.id)">
                      {{ $t("global.delete") }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
            <p v-else class="text-sm text-muted-foreground">
              {{ $t("tools.backups_set.list_empty") }}
            </p>
          </div>
          <DetailAction>
            <template #title>{{ $t("tools.backups_set.restore") }}</template>
            {{ $t("tools.backups_set.restore_sub") }}
            <template #button>
              <input ref="restoreInput" type="file" accept=".zip" class="hidden" @change="onRestoreFile" />
              <button class="rounded bg-primary px-3 py-1 text-primary-foreground" @click="restoreInput?.click()">
                {{ $t("tools.backups_set.restore_button") }}
              </button>
            </template>
          </DetailAction>
        </div>
      </BaseCard>
      <BaseCard>
        <template #title>
          <BaseSectionHeader>
            <MdiAlert class="mr-2" />
            <span> {{ $t("tools.actions") }} </span>
            <template #description>
              <!-- eslint-disable-next-line vue/no-v-html -->
              <div v-html="DOMPurify.sanitize($t('tools.actions_sub'))" />
            </template>
          </BaseSectionHeader>
        </template>
        <div class="divide-y border-t px-6 pb-3">
          <DetailAction v-if="auth.user?.isSuperuser" @action="resetProductQuantities">
            <template #title>Quantité des produits à zéro</template>
            Remet à zéro les quantités des produits de la collection active, dans tous les emplacements.
            <template #button>{{ resettingQuantities ? "Remise à zéro en cours…" : "Remettre à zéro" }}</template>
          </DetailAction>
          <div
            v-if="auth.user?.isSuperuser && (quantityResetInProgress || resetQuantityCount !== null)"
            class="space-y-2 py-3"
          >
            <p class="text-sm font-medium" role="status">
              <template v-if="resetQuantityCount !== null">{{ resetQuantityCount }} produit(s) mis à jour.</template>
              <template v-else>Remise à zéro des quantités en cours…</template>
            </p>
            <progress
              class="block h-2 w-full accent-primary"
              :value="resetQuantityCount === null ? undefined : 1"
              :max="1"
              aria-label="Progression de la remise à zéro des quantités"
            />
          </div>
          <DetailAction v-if="auth.user?.isSuperuser" @action="openLocationCleanup('items')">
            <template #title>Vider les articles des emplacements spécifiques</template>
            Choisis les emplacements et sous-emplacements dont tu veux supprimer les articles.
            <template #button>Choisir les emplacements</template>
          </DetailAction>
          <DetailAction v-if="auth.user?.isSuperuser" @action="openLocationCleanup('locations')">
            <template #title>Supprimer des emplacements spécifiques</template>
            Choisis les emplacements à supprimer avec leurs sous-emplacements et leurs articles.
            <template #button>Choisir les emplacements</template>
          </DetailAction>
          <DetailAction v-if="auth.user?.isSuperuser" @action="clearSubLocationItems">
            <template #title>{{ $t("tools.actions_set.clear_sub_location_items") }}</template>
            <template #default>{{ $t("tools.actions_set.clear_sub_location_items_sub") }}</template>
            <template #button>{{ $t("tools.actions_set.clear_sub_location_items_button") }}</template>
          </DetailAction>
          <div
            v-if="auth.user?.isSuperuser && (clearingArticlesProgress || clearedArticles !== null)"
            class="space-y-2 py-3"
          >
            <p class="text-sm font-medium" role="status">
              <template v-if="clearedArticles !== null">
                {{ $t("tools.actions_set.clear_sub_location_items_success", { count: clearedArticles }) }}
              </template>
              <template v-else>Suppression des articles en cours…</template>
            </p>
            <progress
              class="block h-2 w-full accent-primary"
              :value="clearedArticles === null ? undefined : 1"
              :max="1"
              aria-label="Progression de la suppression des articles"
            />
          </div>
          <DetailAction v-if="auth.user?.isSuperuser" @action="wipeInventory">
            <template #title> {{ $t("tools.actions_set.wipe_inventory") }} </template>
            <!-- eslint-disable-next-line vue/no-v-html -->
            <div v-html="DOMPurify.sanitize($t('tools.actions_set.wipe_inventory_sub'))" />
            <template #button> {{ $t("tools.actions_set.wipe_inventory_button") }} </template>
          </DetailAction>
          <div v-if="auth.user?.isSuperuser && (wipingInventory || wipedInventoryCount !== null)" class="space-y-2 py-3">
            <p class="text-sm font-medium" role="status">
              <template v-if="wipedInventoryCount !== null">
                {{ $t("tools.toast.wipe_inventory_success", { results: wipedInventoryCount }) }}
              </template>
              <template v-else>Effacement de l’inventaire en cours…</template>
            </p>
            <progress
              class="block h-2 w-full accent-primary"
              :value="wipedInventoryCount === null ? undefined : 1"
              :max="1"
              aria-label="Progression de l’effacement de l’inventaire"
            />
          </div>
        </div>
      </BaseCard>
    </BaseContainer>
  </div>
</template>

<script setup lang="ts">
  import DOMPurify from "dompurify";
  import { DialogRoot } from "reka-ui";
  import { Button } from "@/components/ui/button";
  import { DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import MdiFileChart from "~icons/mdi/file-chart";
  import MdiDatabase from "~icons/mdi/database";
  import MdiAlert from "~icons/mdi/alert";
  import MdiPackageVariant from "~icons/mdi/package-variant";
  import { ServerEvent, onServerEvent } from "@/composables/use-server-events";
  import type { CollectionExport } from "@/lib/api/classes/backups";
  import { useDialog } from "~/components/ui/dialog-provider";
  import { DialogID } from "~/components/ui/dialog-provider/utils";
  import AppImportDialog from "@/components/App/ImportDialog.vue";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseCard from "@/components/Base/Card.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import DetailAction from "@/components/DetailAction.vue";

  const { t } = useI18n();
  const prefs = useViewPreferences();
  const auth = useAuthContext();

  definePageMeta({
    middleware: ["auth"],
  });
  useHead({
    title: t("collection.tabs.tools"),
  });

  const { openDialog } = useDialog();

  const api = useUserApi();
  const { clearInventoryData, refreshInventoryData, trackImportJob } = useInventoryRefresh();
  const confirm = useConfirm();
  const pubApi = usePublicApi();
  const { data: status } = useAsyncData(async () => {
    const { data } = await pubApi.status();
    return data;
  });

  const inventoryExportOpen = ref(false);
  const inventoryExportFormat = ref<"csv" | "xlsx">("csv");
  const exportFamiliesLoading = ref(false);
  const exportFamiliesError = ref(false);
  const exportFamilyOptions = ref<string[]>([]);
  const exportAllFamilies = ref(true);
  const selectedExportFamilies = ref<string[]>([]);

  async function openInventoryExport(format: "csv" | "xlsx") {
    inventoryExportFormat.value = format;
    exportAllFamilies.value = true;
    selectedExportFamilies.value = [];
    inventoryExportOpen.value = true;
    if (exportFamiliesLoading.value) return;
    exportFamiliesLoading.value = true;
    exportFamiliesError.value = false;
    try {
      const { data, error } = await api.templates.getAll();
      if (error) throw new Error("Unable to load model families");
      const families = data.map(model => model["HB.family"]?.trim() ?? "").filter(Boolean);
      exportFamilyOptions.value = [...new Set([...families, "Produit Fermé"])].sort((a, b) => a.localeCompare(b, "fr", { numeric: true }));
      exportFamilyOptions.value.push("");
    } catch {
      exportFamiliesError.value = true;
    } finally {
      exportFamiliesLoading.value = false;
    }
  }

  watch(exportAllFamilies, all => {
    if (!all) return;
    selectedExportFamilies.value = [];
  });

  function toggleExportFamily(family: string) {
    if (exportAllFamilies.value) {
      selectedExportFamilies.value = exportFamilyOptions.value.filter(option => option !== family);
      exportAllFamilies.value = false;
    } else if (selectedExportFamilies.value.includes(family)) {
      selectedExportFamilies.value = selectedExportFamilies.value.filter(option => option !== family);
    } else {
      selectedExportFamilies.value = [...selectedExportFamilies.value, family];
    }
  }

  function exportInventory() {
    if (!exportAllFamilies.value && !selectedExportFamilies.value.length) return;
    const tenant = prefs.value.collectionId ?? undefined;
    const families = exportAllFamilies.value ? [] : selectedExportFamilies.value;
    const url = inventoryExportFormat.value === "xlsx"
      ? api.reports.inventoryPivotURL(tenant, families)
      : api.items.exportURL(tenant, families);
    window.open(url, "_blank");
    inventoryExportOpen.value = false;
  }

  // ---------------------------------------------------------------------------
  // Backup & Restore
  // ---------------------------------------------------------------------------

  const backups = ref<CollectionExport[]>([]);
  const restoreInput = ref<HTMLInputElement | null>(null);
  const instanceRestoreInput = ref<HTMLInputElement | null>(null);

  async function refreshBackups() {
    const { data, error } = await api.backups.list();
    if (error || !data) {
      return;
    }
    backups.value = data.items ?? [];
  }

  // Initial fetch + live refresh on export/import lifecycle events.
  refreshBackups();
  onServerEvent(ServerEvent.ExportMutation, refreshBackups);
  onServerEvent(ServerEvent.ImportMutation, refreshBackups);

  function downloadUrl(id: string): string {
    return api.backups.downloadURL(id);
  }

  function formatBytes(n: number): string {
    if (!n) return "0 B";
    const units = ["B", "KB", "MB", "GB"];
    let i = 0;
    let v = n;
    while (v >= 1024 && i < units.length - 1) {
      v /= 1024;
      i++;
    }
    return `${v.toFixed(v >= 10 || i === 0 ? 0 : 1)} ${units[i]}`;
  }

  function formatCreated(iso: string): string {
    return new Date(iso).toLocaleString();
  }

  async function startBackup() {
    const { error } = await api.backups.startExport();
    if (error) {
      toast.error(t("tools.toast.backup_start_failed"));
      return;
    }
    toast.success(t("tools.toast.backup_started"));
    await refreshBackups();
  }

  async function deleteBackup(id: string) {
    const { isCanceled } = await confirm.open(t("tools.backups_set.delete_confirm"));
    if (isCanceled) {
      return;
    }
    const { error } = await api.backups.delete(id);
    if (error) {
      toast.error(t("tools.toast.backup_delete_failed"));
      return;
    }
    await refreshBackups();
  }

  async function onRestoreFile(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    // Reset so the user can re-pick the same file later if needed.
    input.value = "";
    if (!file) {
      return;
    }
    const { data, error, status } = await api.backups.importZip(file);
    if (error) {
      // 409 = empty-group precondition failed.
      if (status === 409) {
        toast.error(t("tools.toast.restore_requires_empty"));
      } else {
        toast.error(t("tools.toast.restore_failed"));
      }
      return;
    }
    if (data?.id) trackImportJob(data.id);
    toast.success(t("tools.toast.restore_started"));
  }

  async function onInstanceRestoreFile(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = "";
    if (!file) return;

    const { isCanceled } = await confirm.open(
      "Cette restauration remplace toutes les collections, utilisateurs, paramètres et données de l'application. Continuer ?"
    );
    if (isCanceled) return;

    const { error } = await api.backups.restoreInstance(file);
    if (error) {
      toast.error("La restauration complète a échoué.");
      return;
    }
    // The instance restore invalidates sessions and may reuse the same
    // collection IDs for different contents. Clear all IndexedDB/Nuxt caches
    // before reloading so the first screen after reconnect is authoritative.
    await clearInventoryData(true);
    toast.success("Restauration terminée. Reconnectez-vous avec un compte présent dans la sauvegarde.");
    // The login form is the root page; /login does not exist in this fork.
    window.location.href = "/";
  }

  const resettingQuantities = ref(false);
  const quantityResetInProgress = ref(false);
  const resetQuantityCount = ref<number | null>(null);

  async function resetProductQuantities() {
    if (!auth.user?.isSuperuser || resettingQuantities.value) return;
    if (status.value?.demo) {
      await confirm.open("La remise à zéro des quantités est indisponible en mode démonstration.");
      return;
    }

    resettingQuantities.value = true;
    try {
      const { isCanceled } = await confirm.open(
        "Remettre à zéro les quantités de tous les produits de la collection active ?"
      );
      if (isCanceled) return;

      resetQuantityCount.value = null;
      quantityResetInProgress.value = true;
      const result = await api.actions.resetProductQuantities();
      if (result.error) {
        toast.error("Impossible de remettre les quantités à zéro.");
        return;
      }

      resetQuantityCount.value = result.data.completed;
      toast.success(`Quantité remise à zéro pour ${result.data.completed} produit(s).`);
      await refreshInventoryData().catch(() => {
        toast.error("Les quantités ont été mises à jour. Impossible d’actualiser l’affichage.");
      });
    } catch {
      toast.error("Impossible de confirmer la remise à zéro des quantités.");
    } finally {
      quantityResetInProgress.value = false;
      resettingQuantities.value = false;
    }
  }

  const locationCleanupOpen = ref(false);
  const deletingLocations = ref(false);
  const locationDeletionProgress = ref<{ completed: number; total: number }>();
  const locationCleanupLoading = ref(false);
  const locationCleanupRunning = ref(false);
  const locationCleanupError = ref("");
  const cleanupLocations = ref<Array<{ id: string; name: string; parents: string[]; hasChildren: boolean }>>([]);
  const selectedCleanupLocations = ref<string[]>([]);
  const expandedCleanupLocations = ref(new Set<string>());
  const visibleCleanupLocations = computed(() =>
    cleanupLocations.value.filter(location => location.parents.every(id => expandedCleanupLocations.value.has(id)))
  );

  function toggleCleanupBranch(id: string) {
    if (expandedCleanupLocations.value.has(id)) expandedCleanupLocations.value.delete(id);
    else expandedCleanupLocations.value.add(id);
  }
  let cleanupCollectionId: string | null | undefined;

  function guardLocationCleanupClose(event: Event) {
    if (locationCleanupRunning.value) event.preventDefault();
  }

  function toggleCleanupLocation(id: string, event: Event) {
    const checked = (event.target as HTMLInputElement).checked;
    selectedCleanupLocations.value = checked
      ? [...selectedCleanupLocations.value, id]
      : selectedCleanupLocations.value.filter(selected => selected !== id);
  }

  async function openLocationCleanup(mode: "items" | "locations") {
    if (!auth.user?.isSuperuser || locationCleanupLoading.value || locationCleanupRunning.value) return;
    if (status.value?.demo) {
      await confirm.open(t("tools.demo_mode_error.wipe_inventory"));
      return;
    }
    deletingLocations.value = mode === "locations";
    locationDeletionProgress.value = undefined;
    cleanupCollectionId = prefs.value.collectionId;
    selectedCleanupLocations.value = [];
    cleanupLocations.value = [];
    expandedCleanupLocations.value.clear();
    locationCleanupError.value = "";
    locationCleanupOpen.value = true;
    locationCleanupLoading.value = true;
    try {
      const { data, error } = await useUserApi().items.getTree({ withItems: false });
      if (error) throw new Error("Unable to load locations");
      const flatten = (nodes: typeof data, parents: string[] = []) => {
        for (const node of nodes) {
          cleanupLocations.value.push({ id: node.id, name: node.name, parents, hasChildren: !!node.children?.length });
          flatten(node.children ?? [], [...parents, node.id]);
        }
      };
      flatten(data);
    } catch {
      locationCleanupError.value = "Impossible de charger les emplacements.";
    } finally {
      locationCleanupLoading.value = false;
    }
  }

  async function applyLocationSelection() {
    if (!auth.user?.isSuperuser || locationCleanupRunning.value || !selectedCleanupLocations.value.length) return;
    const ids = [...selectedCleanupLocations.value];
    const deleteLocations = deletingLocations.value;
    const { isCanceled } = await confirm.open(
      deleteLocations
        ? "Supprimer définitivement les emplacements sélectionnés, tous leurs sous-emplacements et les articles qu’ils contiennent ?"
        : "Supprimer définitivement les articles des emplacements sélectionnés et de tous leurs sous-emplacements ?"
    );
    if (isCanceled || locationCleanupRunning.value) return;
    if (cleanupCollectionId !== prefs.value.collectionId) {
      locationCleanupError.value = "La collection active a changé. Rouvre la fenêtre pour actualiser les emplacements.";
      return;
    }

    locationCleanupRunning.value = true;
    locationCleanupError.value = "";
    try {
      if (deleteLocations) {
        await deleteSelectedLocationBranches(ids);
        return;
      }

      const result = await useUserApi().actions.clearSelectedLocationItems(ids);
      if (result.error) {
        locationCleanupError.value = "Impossible de vider les emplacements sélectionnés.";
        return;
      }
      locationCleanupOpen.value = false;
      toast.success(t("tools.actions_set.clear_sub_location_items_success", { count: result.data.completed }));
      await refreshInventoryData().catch(() => {
        toast.error("Les articles ont été supprimés. Impossible d’actualiser l’inventaire.");
      });
    } catch {
      locationCleanupError.value = deleteLocations
        ? "Impossible de terminer la suppression des emplacements."
        : "Impossible de confirmer la suppression des articles.";
    } finally {
      locationCleanupRunning.value = false;
    }
  }

  async function deleteSelectedLocationBranches(ids: string[]) {
    const selected = new Set(ids);
    const roots = cleanupLocations.value.filter(
      location => selected.has(location.id) && !location.parents.some(id => selected.has(id))
    );
    locationDeletionProgress.value = { completed: 0, total: roots.length };
    try {
      for (const root of roots) {
        if (cleanupCollectionId !== prefs.value.collectionId || !auth.user?.isSuperuser) {
          throw new Error("La collection ou les droits ont changé.");
        }
        const { error } = await api.items.deleteLocation(root.id);
        if (error) throw new Error(`Impossible de supprimer « ${root.name} ».`);

        locationDeletionProgress.value.completed++;
        const removed = new Set(
          cleanupLocations.value
            .filter(location => location.id === root.id || location.parents.includes(root.id))
            .map(location => location.id)
        );
        cleanupLocations.value = cleanupLocations.value.filter(location => !removed.has(location.id));
        selectedCleanupLocations.value = selectedCleanupLocations.value.filter(id => !removed.has(id));
      }

      locationCleanupOpen.value = false;
      toast.success("Les emplacements sélectionnés ont été supprimés.");
    } catch (error) {
      const completed = locationDeletionProgress.value.completed;
      const message = error instanceof Error ? error.message : "Impossible de supprimer les emplacements.";
      locationCleanupError.value = `${message} Branches supprimées : ${completed}/${roots.length}.`;
    } finally {
      await refreshInventoryData().catch(() => {
        toast.error("Impossible d’actualiser l’inventaire.");
      });
    }
  }

  const clearingSubLocationItems = ref(false);
  const clearingArticlesProgress = ref(false);
  const clearedArticles = ref<number | null>(null);

  const clearSubLocationItems = async () => {
    if (!auth.user?.isSuperuser || clearingSubLocationItems.value) return;
    if (status.value?.demo) {
      await confirm.open(t("tools.demo_mode_error.wipe_inventory"));
      return;
    }

    clearingSubLocationItems.value = true;
    try {
      const { isCanceled } = await confirm.open(t("tools.actions_set.clear_sub_location_items_confirm"));
      if (isCanceled) return;

      clearedArticles.value = null;
      clearingArticlesProgress.value = true;
      const result = await api.actions.clearSubLocationItems();
      if (result.error) {
        toast.error(t("tools.actions_set.clear_sub_location_items_error"));
        return;
      }

      clearedArticles.value = result.data.completed;
      toast.success(t("tools.actions_set.clear_sub_location_items_success", { count: result.data.completed }));
      await refreshInventoryData();
    } catch {
      if (clearedArticles.value === null) {
        toast.error(t("tools.actions_set.clear_sub_location_items_error"));
      } else {
        toast.error("Les articles ont été supprimés. Impossible d’actualiser l’inventaire.");
      }
    } finally {
      clearingArticlesProgress.value = false;
      clearingSubLocationItems.value = false;
    }
  };

  const wipingInventory = ref(false);
  const wipedInventoryCount = ref<number | null>(null);

  const wipeInventory = async () => {
    if (!auth.user?.isSuperuser || wipingInventory.value) return;
    if (status.value?.demo) {
      await confirm.open(t("tools.demo_mode_error.wipe_inventory"));
      return;
    }

    openDialog(DialogID.WipeInventory, {
      onClose: async result => {
        if (!result || wipingInventory.value) return;

        wipedInventoryCount.value = null;
        wipingInventory.value = true;
        try {
          const apiResult = await api.actions.wipeInventory();
          if (apiResult.error) {
            toast.error(t("tools.toast.failed_wipe_inventory"));
            return;
          }

          wipedInventoryCount.value = apiResult.data.completed;
          toast.success(t("tools.toast.wipe_inventory_success", { results: apiResult.data.completed }));
          await refreshInventoryData();
        } catch {
          toast.error(wipedInventoryCount.value === null
            ? t("tools.toast.failed_wipe_inventory")
            : "L’inventaire a été effacé. Impossible d’actualiser l’affichage.");
        } finally {
          wipingInventory.value = false;
        }
      },
    });
  };
</script>
