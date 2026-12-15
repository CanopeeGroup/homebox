<script setup lang="ts">
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import { Button } from "@/components/ui/button";
  import { excel, word, fontSize, type Label } from "@/lib/templates/labels";

  definePageMeta({ middleware: ["auth"] });
  useHead({ title: "Étiquettes" });
  const api = useUserApi();
  const models = ref<(Label & { id: string })[]>([]);
  const loading = ref(true);
  const failed = ref(false);
  const query = ref("");
  const selected = ref(new Set<string>());
  async function loadModels() {
    loading.value = true;
    failed.value = false;
    try {
      const { data, error } = await api.templates.getAll();
      if (error || !data) throw new Error();
      models.value = data
        .map(model => ({ id: model.id, code: model.defaultModelNumber?.trim() || "", name: model.name }))
        .sort((a, b) => a.name.localeCompare(b.name, "fr"));
    } catch {
      failed.value = true;
    } finally {
      loading.value = false;
    }
  }
  onMounted(loadModels);
  const results = computed(() => {
    const term = query.value.trim().toLowerCase();
    return models.value.filter(
      model => model.code.toLowerCase().includes(term) || model.name.toLowerCase().includes(term)
    );
  });
  const modelsById = computed(() => new Map(models.value.map(model => [model.id, model])));
  // Set iteration preserves selection order independently of the filtered list.
  const labels = computed(() =>
    Array.from(selected.value, id => modelsById.value.get(id)).filter(model => model !== undefined)
  );
  const sheets = computed(() =>
    Array.from({ length: Math.ceil(labels.value.length / 18) }, (_, i) => labels.value.slice(i * 18, (i + 1) * 18))
  );
  const all = computed(() => results.value.length > 0 && results.value.every(model => selected.value.has(model.id)));
  function toggleResults() {
    const next = new Set(selected.value);
    const remove = all.value;
    for (const model of results.value) {
      if (remove) next.delete(model.id);
      else next.add(model.id);
    }
    selected.value = next;
  }
  function download(format: "docx" | "xlsx") {
    const link = document.createElement("a");
    link.href = URL.createObjectURL(format === "docx" ? word(labels.value) : excel(labels.value));
    link.download = "Etiquettes-L7161." + format;
    link.click();
    setTimeout(() => URL.revokeObjectURL(link.href), 30000);
  }
  function printLabels() {
    window.print();
  }
</script>

<template>
  <BaseContainer>
    <BaseSectionHeader>Étiquettes</BaseSectionHeader>
    <p class="mb-5 text-sm text-muted-foreground">
      Avery L7161 · A4 · 18 étiquettes par feuille · 63,5 × 46,6 mm. Imprimez à 100 % sans en-têtes ni pieds de page.
    </p>
    <div class="mb-5 flex flex-wrap items-center gap-3">
      <Button :disabled="!labels.length" @click="printLabels">Imprimer</Button>
      <Button variant="outline" :disabled="!labels.length" @click="download('docx')">Word (.docx)</Button>
      <Button variant="outline" :disabled="!labels.length" @click="download('xlsx')">Excel (.xlsx)</Button>
      <span aria-live="polite">{{ labels.length }} étiquette(s) · {{ sheets.length }} feuille(s)</span>
      <Button v-if="labels.length" variant="ghost" @click="selected.clear()">Tout désélectionner</Button>
    </div>
    <p v-if="loading">Chargement des modèles…</p>
    <div v-else-if="failed">Impossible de charger les modèles. <Button @click="loadModels">Réessayer</Button></div>
    <div v-else class="grid gap-5 lg:grid-cols-[1fr_18rem]">
      <div class="min-w-0 rounded-lg border bg-card p-4">
        <input
          v-model="query"
          type="search"
          aria-label="Rechercher un modèle"
          placeholder="Rechercher par code article ou par nom"
          class="w-full rounded-md border bg-background p-3"
        />
        <label class="flex items-center gap-3 py-3 font-medium"
          ><input type="checkbox" :checked="all" :disabled="!results.length" @change="toggleResults" />Tous les
          résultats ({{ results.length }})</label
        >
        <div class="max-h-[55vh] overflow-y-auto">
          <label
            v-for="model in results"
            :key="model.id"
            class="flex cursor-pointer items-center gap-3 border-t py-3 hover:bg-accent"
          >
            <input v-model="selected" type="checkbox" :value="model.id" />
            <span class="w-1/4 break-words text-sm text-muted-foreground">{{ model.code || "Sans code" }}</span>
            <span class="min-w-0 flex-1 break-words">{{ model.name }}</span>
          </label>
          <p v-if="!results.length">Aucun modèle trouvé.</p>
        </div>
      </div>
      <aside>
        <h2 class="mb-2 font-medium">Aperçu de la première étiquette</h2>
        <div data-product-label class="rounded border">
          <span :style="{ fontSize: fontSize(labels[0]?.code ?? '') + 'pt' }">{{
            labels[0]?.code ?? "CODE ARTICLE"
          }}</span>
          <span :style="{ fontSize: fontSize(labels[0]?.name ?? '') + 'pt' }">{{
            labels[0]?.name ?? "RÉFÉRENCE DU PRODUIT"
          }}</span>
        </div>
        <p v-if="labels.some(label => !label.code)" class="mt-3 text-sm">
          Certains modèles n’ont pas de code article. La première ligne restera vide.
        </p>
      </aside>
    </div>
  </BaseContainer>
  <Teleport to="body">
    <div v-if="labels.length" id="avery-print">
      <section v-for="(sheet, index) in sheets" :key="index">
        <div v-for="label in sheet" :key="label.id" data-product-label>
          <span :style="{ fontSize: fontSize(label.code) + 'pt' }">{{ label.code }}</span>
          <span :style="{ fontSize: fontSize(label.name) + 'pt' }">{{ label.name }}</span>
        </div>
      </section>
    </div>
  </Teleport>
</template>

<style scoped>
  [data-product-label] {
    box-sizing: border-box;
    width: 63.5mm;
    height: 46.6mm;
    padding: 1.9mm;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 18pt;
    background: white;
    color: black;
    font:
      12pt/1.15 Arial,
      sans-serif;
    text-align: center;
    overflow-wrap: anywhere;
    overflow: hidden;
    break-inside: avoid;
  }
  #avery-print {
    display: none;
  }
  @media print {
    @page {
      size: A4 portrait;
      margin: 8.7mm 0 8mm;
    }
    :global(body:has(> #avery-print) > :not(#avery-print)) {
      display: none !important;
    }
    :global(body:has(> #avery-print)) {
      margin: 0 !important;
      padding: 0 !important;
      overflow: visible !important;
    }
    #avery-print {
      display: block;
    }
    #avery-print section + section {
      break-before: page;
    }
    #avery-print section {
      display: grid;
      grid-template-columns: repeat(3, 63.5mm);
      column-gap: 2.5mm;
      margin: 0 auto;
      width: 195.5mm;
    }
  }
</style>
