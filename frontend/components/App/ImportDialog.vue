<template>
  <Dialog :dialog-id="DialogID.Import">
    <DialogContent
      class="max-h-[90dvh] overflow-y-auto"
      :class="issues.length ? 'sm:max-w-4xl' : ''"
      :disable-close="importLoading"
      @escape-key-down="preventClose"
      @interact-outside="preventClose"
    >
      <DialogHeader>
        <DialogTitle>{{ issues.length ? "Corriger les articles à importer" : $t("components.app.import_dialog.title") }}</DialogTitle>
        <DialogDescription>
          {{ issues.length
            ? "Aucune ligne n’a été enregistrée. Choisis un modèle du catalogue ou saisis le numéro de modèle pour chaque ligne signalée."
            : $t("components.app.import_dialog.description") }}
        </DialogDescription>
      </DialogHeader>

      <div v-if="!issues.length" class="flex gap-2 rounded bg-destructive p-2 text-destructive-foreground shadow-lg">
        <svg
          xmlns="http://www.w3.org/2000/svg"
          class="mb-auto size-6 shrink-0 stroke-current"
          fill="none"
          viewBox="0 0 24 24"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
          />
        </svg>
        <span class="text-sm">
          {{ $t("components.app.import_dialog.change_warning") }}
        </span>
      </div>

      <p v-if="!issues.length" class="text-sm text-muted-foreground">
        Emplacements : Subfolder-level1 à Subfolder-level4. Les colonnes de niveaux doivent être continues.
        Une ligne avec HB.name ou HB.model_number importe l’article dans le dernier niveau renseigné. Les chemins existants
        sont réutilisés et les fichiers Homebox habituels restent acceptés.
      </p>

      <form class="flex flex-col gap-4" @submit.prevent="submitCsvFile">
        <Input v-if="!issues.length" type="file" accept=".csv,.tsv" :disabled="importLoading" @change="setFile" />
        <template v-else>
          <p v-if="!models.length" class="text-sm">
            Aucun modèle avec une référence n’est disponible. Tu peux saisir le numéro de modèle manuellement.
          </p>
          <template v-else>
            <Input v-model="modelSearch" placeholder="Filtrer les modèles par nom ou référence" aria-label="Filtrer les modèles" />
            <p v-if="matchingModels.length > modelLimit" class="text-sm text-muted-foreground">
              {{ modelLimit }} modèles affichés sur {{ matchingModels.length }}. Affine le filtre pour retrouver la référence.
            </p>
          </template>
          <div class="max-h-[45dvh] space-y-3 overflow-y-auto">
            <div v-for="issue in visibleIssues" :key="issue.row" class="space-y-1 rounded border p-2">
              <label :for="`import-model-${issue.row}`" class="block font-medium">
                Ligne {{ issue.row }} · {{ issue.name || issue.reference || "Article sans nom" }}
              </label>
              <p class="text-sm text-muted-foreground">
                {{ issue.location }} · {{ reasons[issue.reason] }}<span v-if="issue.reference"> ({{ issue.reference }})</span>
              </p>
              <label class="flex items-center gap-2 text-sm font-medium">
                <input v-model="ignoredProducts[issue.row]" type="checkbox" :disabled="importLoading" />
                Ignorer ce produit
              </label>
              <fieldset v-if="ignoredProducts[issue.row] && issue.location" :disabled="importLoading" class="space-y-1 py-2 text-sm">
                <legend class="font-medium">Voulez-vous créer l’emplacement de ce produit sans le produit ?</legend>
                <div class="flex flex-wrap gap-4">
                  <label class="flex items-center gap-2">
                    <input v-model="keepLocations[issue.row]" type="radio" :name="`keep-location-${issue.row}`" :value="true" />
                    Oui
                  </label>
                  <label class="flex items-center gap-2">
                    <input v-model="keepLocations[issue.row]" type="radio" :name="`keep-location-${issue.row}`" :value="false" />
                    Non
                  </label>
                </div>
              </fieldset>
              <p v-else-if="ignoredProducts[issue.row]" class="text-sm text-muted-foreground">
                Cette ligne ne contient aucun emplacement.
              </p>
              <select
                :id="`import-model-${issue.row}`"
                v-model="corrections[issue.row]"
                :disabled="importLoading || ignoredProducts[issue.row] || !models.length || !!manualReferences[issue.row]?.trim()"
                class="w-full rounded border bg-background p-2"
              >
                <option value="">Choisir un modèle</option>
                <option
                  v-for="model in filteredModels(corrections[issue.row])"
                  :key="model.id"
                  :value="model.id"
                >{{ model.defaultModelNumber }} · {{ model.name }}</option>
              </select>
              <label class="block text-sm">
                Numéro de modèle manuel
                <Input v-model="manualReferences[issue.row]" maxlength="255" :disabled="importLoading || ignoredProducts[issue.row]" />
              </label>
              <label v-if="issue.reference" class="flex items-center gap-2 text-sm">
                <input
                  type="checkbox"
                  :checked="manualReferences[issue.row] === issue.reference"
                  :disabled="importLoading || ignoredProducts[issue.row] || referenceTooLong(issue.reference)"
                  @change="toggleOriginalReference(issue, $event)"
                />
                Reprendre le code article du CSV
              </label>
              <label class="block text-sm">
                Famille
                <select
                  :value="selectedFamilies[issue.row] ?? ''"
                  @change="setIssueFamily(issue.row, $event)"
                  :disabled="importLoading || ignoredProducts[issue.row]"
                  class="w-full rounded border bg-background p-2"
                >
                  <option value="">Famille du CSV ou du modèle</option>
                  <option v-for="family in familyOptions" :key="family" :value="family">{{ family }}</option>
                </select>
              </label>
              <label class="flex items-center gap-2 text-sm">
                <input v-model="closedProducts[issue.row]" type="checkbox" :disabled="importLoading || ignoredProducts[issue.row]" />
                Produit Fermé
              </label>
            </div>
          </div>
          <div class="flex flex-wrap items-center justify-between gap-2 text-sm">
            <span>{{ remaining }} ligne(s) à corriger</span>
            <div v-if="pageCount > 1" class="flex items-center gap-2">
              <Button type="button" variant="outline" :disabled="page <= 1" @click="page--">Précédent</Button>
              <span>{{ page }} / {{ pageCount }}</span>
              <Button type="button" variant="outline" :disabled="page >= pageCount" @click="page++">Suivant</Button>
            </div>
          </div>
        </template>
        <div v-if="importLoading" class="space-y-1" role="status">
          <p class="text-sm">{{ total ? `${processed} / ${total} lignes traitées` : "Envoi et analyse du fichier…" }}</p>
          <progress class="w-full" :value="total ? processed : undefined" :max="total || 1" aria-label="Progression de l’import" />
        </div>
        <p v-if="importError" class="text-sm text-destructive" role="alert">{{ importError }}</p>

        <DialogFooter>
          <Button type="submit" :disabled="!importCsv || importLoading || remaining > 0"> {{ issues.length ? "Importer les articles corrigés" : "Analyser et importer" }} </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { DialogID, useDialog } from "@/components/ui/dialog-provider/utils";
  import { toast } from "@/components/ui/sonner";
  import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
  } from "@/components/ui/dialog";
  import { Button } from "@/components/ui/button";
  import { Input } from "@/components/ui/input";
  import type { CSVModelIssue } from "@/lib/api/classes/items";
  import type { EntityTemplateSummary } from "@/lib/api/types/data-contracts";

  const { t } = useI18n();
  const { activeDialog, closeDialog } = useDialog();
  const { refreshInventoryData } = useInventoryRefresh();
  const prefs = useViewPreferences();

  const importCsv = ref<File>();
  const importLoading = ref(false);
  const importError = ref("");
  const processed = ref(0);
  const total = ref(0);
  const issues = ref<CSVModelIssue[]>([]);
  const corrections = ref<Record<number, string>>({});
  const manualReferences = ref<Record<number, string>>({});
  const closedProducts = ref<Record<number, boolean>>({});
  const ignoredProducts = ref<Record<number, boolean>>({});
  const keepLocations = ref<Partial<Record<number, boolean>>>({});
  const selectedFamilies = ref<Record<number, string>>({});
  const familyOptions = ref<string[]>([]);
  const models = ref<EntityTemplateSummary[]>([]);
  const modelSearch = ref("");
  const page = ref(1);
  const pageSize = 20;
  const modelLimit = 100;
  const pageCount = computed(() => Math.ceil(issues.value.length / pageSize));
  const visibleIssues = computed(() => issues.value.slice((page.value - 1) * pageSize, page.value * pageSize));
  const remaining = computed(() => issues.value.filter(issue => ignoredProducts.value[issue.row]
    ? Boolean(issue.location) && keepLocations.value[issue.row] === undefined
    : !corrections.value[issue.row] && !manualReferences.value[issue.row]?.trim()).length);
  let collection: string | null | undefined;
  const reasons: Record<CSVModelIssue["reason"], string> = {
    missing: "Référence manquante",
    unknown: "Référence inconnue",
    ambiguous: "Plusieurs modèles portent cette référence",
    invalid_family: "La famille sélectionnée est indisponible",
    invalid_reference: "Numéro de modèle trop long",
    unavailable: "Le modèle sélectionné est indisponible",
  };

  watch(activeDialog, id => {
    if (id === DialogID.Import) {
      importCsv.value = undefined;
      importError.value = "";
      issues.value = [];
      corrections.value = {};
      manualReferences.value = {};
      closedProducts.value = {};
      ignoredProducts.value = {};
      keepLocations.value = {};
      selectedFamilies.value = {};
      familyOptions.value = [];
      models.value = [];
      modelSearch.value = "";
      page.value = 1;
      collection = prefs.value.collectionId;
    }
  });

  const matchingModels = computed(() => {
    const query = modelSearch.value.trim().toLowerCase();
    return models.value.filter(model => `${model.defaultModelNumber} ${model.name}`.toLowerCase().includes(query));
  });

  function setIssueFamily(row: number, event: Event) {
    selectedFamilies.value[row] = (event.target as HTMLSelectElement).value;
  }

  const referenceTooLong = (reference: string) => new TextEncoder().encode(reference).length > 255;

  function toggleOriginalReference(issue: CSVModelIssue, event: Event) {
    const checked = (event.target as HTMLInputElement).checked;
    manualReferences.value[issue.row] = checked ? issue.reference : "";
  }

  function filteredModels(selected?: string) {
    const options = matchingModels.value.slice(0, modelLimit);
    if (!selected || options.some(model => model.id === selected)) return options;
    return models.value.filter(model => model.id === selected).concat(options);
  }

  function preventClose(event: Event) {
    if (importLoading.value) event.preventDefault();
  }

  function setFile(event: Event) {
    importCsv.value = (event.target as HTMLInputElement).files?.[0];
    importError.value = "";
  }

  async function submitCsvFile() {
    if (importLoading.value || !importCsv.value || remaining.value) return;
    if (collection !== prefs.value.collectionId) {
      importError.value = "La collection active a changé. Ferme cette fenêtre et relance l’import.";
      return;
    }

    importLoading.value = true;
    importError.value = "";
    processed.value = 0;
    total.value = 0;
    const api = useUserApi();
    try {
      const rows = new Set([...Object.keys(manualReferences.value), ...Object.keys(closedProducts.value), ...Object.keys(selectedFamilies.value), ...Object.keys(ignoredProducts.value)]);
      const productCorrections = Object.fromEntries([...rows].map(key => {
        const row = Number(key);
        return [row, { modelNumber: manualReferences.value[row]?.trim(), closed: closedProducts.value[row], family: selectedFamilies.value[row], skip: ignoredProducts.value[row], keepLocation: keepLocations.value[row] }];
      }));
      const result = await api.items.importWithProgress(importCsv.value, corrections.value, (done, rows) => {
        processed.value = done;
        total.value = rows;
      }, productCorrections);

      if (result.type === "corrections") {
        issues.value = result.issues;
        page.value = 1;
        for (const issue of result.issues) {
          if (issue.reason === "invalid_family") selectedFamilies.value[issue.row] = "";
          else corrections.value[issue.row] = "";
        }
        const { data, error } = await api.templates.getAll();
        if (error) {
          importError.value = "Le catalogue de modèles n’a pas pu être chargé. Rouvre la fenêtre pour réessayer.";
          return;
        }
        models.value = data.filter(model => model.defaultModelNumber?.trim());
        const families = data.map(model => model["HB.family"]?.trim() ?? "");
        familyOptions.value = [...new Set(families.filter(family => family && family !== "Produit Fermé"))]
          .sort((a, b) => a.localeCompare(b, "fr", { numeric: true }));
        return;
      }

      if (result.type === "error") {
        importError.value = result.message;
        return;
      }

      processed.value = total.value;
      await refreshInventoryData();
      closeDialog(DialogID.Import);
      toast.success(t("components.app.import_dialog.toast.import_success"));
    } catch {
      importError.value = "L’import a été interrompu. Vérifie l’inventaire avant de relancer le fichier.";
    } finally {
      importLoading.value = false;
    }
  }
</script>
