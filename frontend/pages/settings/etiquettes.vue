<script setup lang="ts">
  import { useStorage } from "@vueuse/core";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import { Button } from "@/components/ui/button";
  import { excel, word, fontSize, type Label } from "@/lib/templates/labels";

  definePageMeta({ middleware: ["auth"] });
  const printFormat = ref("avery");
  const thermal = computed(() => printFormat.value === "tsc");
  useHead(() => ({
    title: "Étiquettes",
    style: [
      {
        textContent: thermal.value
          ? "@page { size: 100mm 100mm; margin: 0; }"
          : "@page { size: A4 portrait; margin: 8.7mm 0 8mm; }",
      },
    ],
  }));
  const api = useUserApi();
  const models = ref<(Label & { id: string })[]>([]);
  const loading = ref(true);
  const failed = ref(false);
  const offset = useStorage("homebox-tsc-100-offset", { x: 0, y: 0 });
  function millimeters(value: number) {
    return Math.max(-15, Math.min(15, Number(value) || 0)) + "mm";
  }
  const query = ref("");
  function normalizeQuery(value: string) {
    return value.replace(/[\s;]+/g, ";").replace(/^;/, "");
  }
  function updateQuery(event: Event) {
    const input = event.target as HTMLInputElement;
    const raw = input.value;
    const caret = input.selectionStart ?? raw.length;
    query.value = normalizeQuery(raw);
    if (raw !== query.value) {
      input.value = query.value;
      const position = normalizeQuery(raw.slice(0, caret)).length;
      input.setSelectionRange(position, position);
    }
  }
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
  const searchIndex = computed(() =>
    models.value.map(model => ({
      model,
      code: model.code.toLowerCase(),
      name: model.name.toLowerCase(),
    }))
  );
  const results = computed(() => {
    const terms = new Set(
      query.value
        .toLowerCase()
        .split(";")
        .map(term => term.trim())
        .filter(Boolean)
    );
    if (!terms.size) return models.value;
    const matches = new Set<(typeof models.value)[number]>();
    for (const term of terms) {
      // Prefer exact codes in pasted lists so A216OR does not also select A216OR2.
      const exact = query.value.includes(";") ? searchIndex.value.filter(entry => entry.code === term) : [];
      const entries = exact.length
        ? exact
        : searchIndex.value.filter(entry => entry.code.includes(term) || entry.name.includes(term));
      for (const entry of entries) matches.add(entry.model);
    }
    return Array.from(matches);
  });
  const modelsById = computed(() => new Map(models.value.map(model => [model.id, model])));
  // Set iteration preserves selection order independently of the filtered list.
  const labels = computed(() =>
    Array.from(selected.value, id => modelsById.value.get(id)).filter(model => model !== undefined)
  );
  const sheets = computed(() => {
    const count = thermal.value ? 1 : 18;
    return Array.from({ length: Math.ceil(labels.value.length / count) }, (_, i) =>
      labels.value.slice(i * count, (i + 1) * count)
    );
  });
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
    link.download = (thermal.value ? "Etiquettes-TSC-100x100." : "Etiquettes-L7161.") + format;
    link.click();
    setTimeout(() => URL.revokeObjectURL(link.href), 30000);
  }
  function labelName(name: string) {
    if (!thermal.value) return name;
    // Keep the finish together on a centered line, including any adjacent punctuation.
    return name.replace(/\s*\b(vieux)\s+(bronze)\b([.,)]*)\s*/gi, "\n$1\u00a0$2$3\n").trim();
  }
  function labelSize(value: string, code = false) {
    if (!thermal.value) return fontSize(value) / 12 + "em";
    // The preview and print use the same proportions, with 26 pt as the print base.
    const length = value.length;
    const points =
      code && length <= 10
        ? 32
        : length <= 30
          ? 26
          : length <= 60
            ? 22
            : length <= 95
              ? 18
              : length <= 150
                ? 15
                : length <= 200
                  ? 12
                  : 10;
    return points / 26 + "em";
  }
  function printLabels() {
    window.print();
  }
</script>

<template>
  <BaseContainer>
    <BaseSectionHeader>Étiquettes</BaseSectionHeader>
    <label class="mb-2 flex flex-wrap items-center gap-3 font-medium">
      Format d’impression
      <select v-model="printFormat" class="rounded-md border bg-background p-2">
        <option value="avery">Avery L7161 · A4</option>
        <option value="tsc">TSC · 100 × 100 mm</option>
      </select>
    </label>
    <p v-if="thermal" class="mb-5 text-sm text-muted-foreground">
      Une étiquette par modèle. Sélectionnez l’imprimante TSC et le papier 100 × 100 mm dans le pilote. Imprimez à 100 %
      sans marges, en-têtes ni pieds de page.
    </p>
    <details v-if="thermal" class="mb-4 text-sm">
      <summary class="cursor-pointer font-medium">Ajuster le centrage TSC (mm)</summary>
      <p class="my-2">
        Valeurs positives vers la droite et le bas, négatives vers la gauche et le haut. Réglages mémorisés dans ce
        navigateur pour l’impression uniquement.
      </p>
      <div class="flex flex-wrap items-center gap-3">
        <label
          >Horizontal
          <input
            v-model.number="offset.x"
            type="number"
            min="-15"
            max="15"
            step="0.5"
            class="w-20 rounded border bg-background p-2"
        /></label>
        <label
          >Vertical
          <input
            v-model.number="offset.y"
            type="number"
            min="-15"
            max="15"
            step="0.5"
            class="w-20 rounded border bg-background p-2"
        /></label>
        <Button variant="outline" @click="offset = { x: 0, y: 0 }">Réinitialiser</Button>
      </div>
    </details>
    <p v-else class="mb-5 text-sm text-muted-foreground">
      Avery L7161 · A4 · 18 étiquettes par feuille · 63,5 × 46,6 mm. Imprimez à 100 % sans en-têtes ni pieds de page.
    </p>
    <div class="mb-5 flex flex-wrap items-center gap-3">
      <Button :disabled="!labels.length" @click="printLabels">Imprimer</Button>
      <Button v-if="!thermal" variant="outline" :disabled="!labels.length" @click="download('docx')"
        >Word (.docx)</Button
      >
      <Button variant="outline" :disabled="!labels.length" @click="download('xlsx')">Excel (.xlsx)</Button>
      <span aria-live="polite"
        >{{ labels.length }} étiquette(s)<template v-if="!thermal"> · {{ sheets.length }} feuille(s)</template></span
      >
      <Button v-if="labels.length" variant="ghost" @click="selected.clear()">Tout désélectionner</Button>
    </div>
    <p v-if="loading">Chargement des modèles…</p>
    <div v-else-if="failed">Impossible de charger les modèles. <Button @click="loadModels">Réessayer</Button></div>
    <div v-else class="grid gap-5 lg:grid-cols-[1fr_18rem]">
      <div class="min-w-0 rounded-lg border bg-card p-4">
        <input
          :value="query"
          type="search"
          aria-label="Rechercher un ou plusieurs modèles"
          placeholder="MSEL3006;A216OR — Espace insère un point-virgule"
          class="w-full rounded-md border bg-background p-3"
          @input="updateQuery"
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
        <div data-product-label :data-thermal="thermal" class="rounded border">
          <span :style="{ fontSize: labelSize(labels[0]?.code ?? '', true) }">{{
            labels[0]?.code ?? "CODE ARTICLE"
          }}</span>
          <span :style="{ fontSize: labelSize(labels[0]?.name ?? '') }">{{
            labelName(labels[0]?.name ?? "RÉFÉRENCE DU PRODUIT")
          }}</span>
        </div>
        <p v-if="labels.some(label => !label.code)" class="mt-3 text-sm">
          Certains modèles n’ont pas de code article. La première ligne restera vide.
        </p>
      </aside>
    </div>
  </BaseContainer>
  <Teleport to="body">
    <div
      v-if="labels.length"
      id="label-print"
      :data-thermal="thermal"
      :style="{ '--tsc-x': millimeters(offset.x), '--tsc-y': millimeters(offset.y) }"
    >
      <section v-for="(sheet, index) in sheets" :key="index">
        <div v-for="label in sheet" :key="label.id" data-product-label :data-thermal="thermal">
          <span :style="{ fontSize: labelSize(label.code, true) }">{{ label.code }}</span>
          <span :style="{ fontSize: labelSize(label.name) }">{{ labelName(label.name) }}</span>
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
  [data-product-label][data-thermal="true"] {
    height: 63.5mm;
    padding: 3.175mm;
    font-size: 16.51pt;
    gap: 5.08mm;
    align-items: center;
    line-height: 1.1;
  }
  [data-product-label][data-thermal="true"] span {
    width: 100%;
    text-align: center;
    text-wrap: balance;
  }
  [data-product-label][data-thermal="true"] span:last-child {
    white-space: pre-line;
    text-wrap: balance;
  }
  [data-product-label][data-thermal="true"] span:first-child {
    font-weight: 700;
  }
  [data-product-label][data-thermal="true"] span:empty {
    display: none;
  }
  #label-print {
    display: none;
  }
  @media print {
    :global(body:has(> #label-print) > :not(#label-print)) {
      display: none !important;
    }
    :global(body:has(> #label-print)) {
      margin: 0 !important;
      padding: 0 !important;
      overflow: visible !important;
    }
    #label-print {
      display: block;
    }
    #label-print section + section {
      break-before: page;
    }
    #label-print[data-thermal="true"] section {
      position: relative;
      width: 100mm;
      height: 100mm;
      overflow: hidden;
      break-inside: avoid;
      margin: 0;
      padding: 0;
    }
    #label-print[data-thermal="true"] [data-product-label] {
      position: absolute;
      left: var(--tsc-x, 0mm);
      top: var(--tsc-y, 0mm);
      width: 100mm;
      height: 100mm;
      margin: 0;
      padding: 5mm;
      font-size: 26pt;
      gap: 8mm;
    }
    #label-print[data-thermal="false"] section {
      display: grid;
      grid-template-columns: repeat(3, 63.5mm);
      column-gap: 2.5mm;
      margin: 0 auto;
      width: 195.5mm;
    }
  }
</style>
