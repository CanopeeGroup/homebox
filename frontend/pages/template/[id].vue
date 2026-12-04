<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import MdiPencil from "~icons/mdi/pencil";
  import MdiDelete from "~icons/mdi/delete";
  import MdiPlus from "~icons/mdi/plus";
  import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
  import { useDialog } from "@/components/ui/dialog-provider";
  import { Card } from "@/components/ui/card";
  import { Button } from "@/components/ui/button";
  import { Separator } from "@/components/ui/separator";
  import { DialogID } from "~/components/ui/dialog-provider/utils";
  import ModelBarcode from "~/components/Template/ModelBarcode.vue";
  import FormTextField from "~/components/Form/TextField.vue";
  import BaseContainer from "@/components/Base/Container.vue";
  import DateTime from "~/components/global/DateTime.vue";
  import Markdown from "~/components/global/Markdown.vue";
  import type { EntityOut } from "~~/lib/api/types/data-contracts";

  definePageMeta({
    middleware: ["auth"],
  });

  const { openDialog, closeDialog } = useDialog();
  const route = useRoute();
  const auth = useAuthContext();
  const api = useUserApi();
  const confirm = useConfirm();

  const templateId = computed<string>(() => route.params.id as string);

  const { t } = useI18n();

  const { data: template, refresh } = useAsyncData(templateId.value, async () => {
    const { data, error } = await api.templates.get(templateId.value);
    if (error) {
      toast.error(t("components.template.toast.load_failed"));
      navigateTo("/templates");
      return;
    }
    return data;
  });

  async function confirmDelete() {
    if (!auth.user?.isSuperuser) return;
    const { isCanceled } = await confirm.open(t("components.template.confirm_delete"));
    if (isCanceled) return;

    const { error } = await api.templates.delete(templateId.value);
    if (error) {
      toast.error(t("components.template.toast.delete_failed"));
      return;
    }
    toast.success(t("components.template.toast.deleted"));
    navigateTo("/templates");
  }

  const updating = ref(false);
  const closedProduct = ref(false);
  const closedFieldName = "Produit Fermé";
  const family = ref("");
  const familyOptions = ref<string[]>([]);
  const familiesLoading = ref(false);
  const updateData = reactive({
    id: "",
    name: "",
    description: "",
    notes: "",
    defaultName: "",
    defaultDescription: "",
    defaultQuantity: 0,
    defaultInsured: false,
    defaultManufacturer: "",
    defaultModelNumber: "",
    defaultLifetimeWarranty: false,
    defaultWarrantyDetails: "",
    defaultLocation: null as EntityOut | null,
    defaultTagIds: [] as string[],
    includeWarrantyFields: false,
    includePurchaseFields: false,
    includeSoldFields: false,
    fields: [] as Array<{ id: string; name: string; type: "text"; textValue: string }>,
  });

  async function openUpdate() {
    if (!template.value) return;
    closedProduct.value = template.value.fields.some(field => field.name === closedFieldName && field.textValue === "Oui");
    family.value = template.value["HB.family"]?.trim() ?? "";
    familyOptions.value = family.value ? [family.value] : [];
    Object.assign(updateData, {
      id: template.value.id,
      name: template.value.name,
      description: template.value.description,
      notes: template.value.notes,
      defaultName: template.value.defaultName ?? "",
      defaultDescription: template.value.defaultDescription ?? "",
      defaultQuantity: template.value.defaultQuantity,
      defaultInsured: template.value.defaultInsured,
      defaultManufacturer: template.value.defaultManufacturer,
      defaultModelNumber: template.value.defaultModelNumber ?? "",
      defaultLifetimeWarranty: template.value.defaultLifetimeWarranty,
      defaultWarrantyDetails: template.value.defaultWarrantyDetails,
      defaultLocation: template.value.defaultLocation ?? null,
      defaultTagIds: [],
      includeWarrantyFields: template.value.includeWarrantyFields,
      includePurchaseFields: template.value.includePurchaseFields,
      includeSoldFields: template.value.includeSoldFields,
      fields: template.value.fields.filter(field => field.name !== closedFieldName).map(f => ({
        id: f.id,
        name: f.name,
        type: "text" as const,
        textValue: f.textValue,
      })),
    });
    openDialog(DialogID.UpdateTemplate);
    if (!auth.user?.isSuperuser) return;

    familiesLoading.value = true;
    try {
      const { data, error } = await api.templates.getAll();
      if (error) throw new Error("Unable to load model families");
      const families = data.map(model => model["HB.family"]?.trim() ?? "").filter(Boolean);
      familyOptions.value = [...new Set([...familyOptions.value, ...families])].sort((a, b) =>
        a.localeCompare(b, "fr", { numeric: true })
      );
    } catch {
      toast.error("Impossible de charger les familles.");
    } finally {
      familiesLoading.value = false;
    }
  }

  async function update() {
    if (updating.value) return;
    updating.value = true;

    // Prepare the data with proper format for API
    const payload = {
      ...updateData,
      fields: [
        ...updateData.fields.filter(field => field.name !== closedFieldName),
        ...(closedProduct.value ? [{
          id: template.value?.fields.find(field => field.name === closedFieldName)?.id ?? NIL_UUID,
          name: closedFieldName,
          type: "text" as const,
          textValue: "Oui",
        }] : []),
      ],
      ...(auth.user?.isSuperuser && family.value.trim() !== (template.value?.["HB.family"] ?? "")
        ? { "HB.family": family.value.trim() }
        : {}),
      defaultLocationId: updateData.defaultLocation?.id ?? null,
    };

    try {
      const { error, data, status } = await api.templates.update(templateId.value, payload);
      if (error) {
        if (status === 404) {
          toast.error("Ce modèle ou son emplacement par défaut est introuvable dans la collection active. Vérifie la collection du modèle.");
        } else if (status === 403) {
          toast.error("Tes droits ne permettent pas cette modification.");
        } else if (status === 400 || status === 422) {
          toast.error("Enregistrement refusé. Vérifie le nom, la référence et les autres champs du modèle.");
        } else {
          toast.error(`${t("components.template.toast.update_failed")} (HTTP ${status})`);
        }
        return;
      }
      toast.success(t("components.template.toast.updated"));
      template.value = data;
      closeDialog(DialogID.UpdateTemplate);
      refresh();
    } catch {
      toast.error(t("components.template.toast.update_failed"));
    } finally {
      updating.value = false;
    }
  }

  const NIL_UUID = "00000000-0000-0000-0000-000000000000";
</script>

<template>
  <Dialog :dialog-id="DialogID.UpdateTemplate">
    <DialogContent class="max-h-[90vh] overflow-y-auto">
      <DialogHeader>
        <DialogTitle>{{ $t("components.template.edit_modal.title") }}</DialogTitle>
      </DialogHeader>

      <form v-if="template" class="flex flex-col gap-2" @submit.prevent="update">
        <FormTextField
          v-model="updateData.name"
          :autofocus="true"
          :label="$t('components.template.form.template_name')"
          :max-length="255"
        />
        <Separator class="my-2" />
        <h3 class="text-sm font-medium">{{ $t("components.template.form.default_item_values") }}</h3>
        <div class="grid gap-2">
          <FormTextField
            v-model="updateData.defaultName"
            :label="$t('components.template.form.item_name')"
            :max-length="255"
          />
          <FormTextField
            v-model="updateData.defaultModelNumber"
            :label="$t('components.template.form.model_number')"
            :max-length="255"
          />
          <label class="flex items-center gap-2 text-sm">
            <input v-model="closedProduct" type="checkbox" class="accent-primary" :disabled="updating" />
            Produit Fermé
          </label>
          <label v-if="auth.user?.isSuperuser" class="grid gap-1 text-sm font-medium">
            Famille
            <select v-model="family" :disabled="familiesLoading || updating" class="w-full rounded-md border bg-background p-2">
              <option value="">Sans famille</option>
              <option v-for="option in familyOptions" :key="option" :value="option">{{ option }}</option>
            </select>
          </label>
        </div>

        <Separator class="my-2" />
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-medium">{{ $t("components.template.form.custom_fields") }}</h3>
          <Button
            type="button"
            size="sm"
            variant="outline"
            @click="updateData.fields.push({ id: NIL_UUID, name: '', type: 'text', textValue: '' })"
          >
            <MdiPlus class="mr-1 size-4" />
            {{ $t("global.add") }}
          </Button>
        </div>
        <div v-if="updateData.fields.length > 0" class="flex flex-col gap-2">
          <div v-for="(field, idx) in updateData.fields" :key="idx" class="flex items-end gap-2">
            <FormTextField
              v-model="field.name"
              :label="$t('components.template.form.field_name')"
              :max-length="255"
              class="flex-1"
            />
            <FormTextField
              v-model="field.textValue"
              :label="$t('components.template.form.default_value')"
              class="flex-1"
            />
            <Button type="button" size="icon" variant="ghost" @click="updateData.fields.splice(idx, 1)">
              <MdiDelete class="size-4" />
            </Button>
          </div>
        </div>

        <DialogFooter>
          <Button type="submit" :loading="updating">{{ $t("global.update") }}</Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>

  <BaseContainer v-if="template">
    <Title>{{ template.name }}</Title>

    <Card class="p-3">
      <header :class="{ 'mb-2': template.description }">
        <div class="flex flex-wrap items-end gap-2">
          <div>
            <h1 class="pb-1 text-2xl">{{ template.name }}</h1>
            <div class="flex flex-wrap gap-1 text-xs text-muted-foreground">
              <span>{{ $t("global.created") }} <DateTime :date="template.createdAt" /></span>
              <span>•</span>
              <span>{{ $t("components.template.detail.updated") }} <DateTime :date="template.updatedAt" /></span>
            </div>
          </div>
          <div class="ml-auto flex gap-2">
            <Button @click="openUpdate">
              <MdiPencil class="mr-1" />
              {{ $t("global.edit") }}
            </Button>
            <Button v-if="auth.user?.isSuperuser" variant="destructive" @click="confirmDelete">
              <MdiDelete class="mr-1" />
              {{ $t("global.delete") }}
            </Button>
          </div>
        </div>
      </header>

      <Separator v-if="template.description" class="my-3" />
      <Markdown v-if="template.description" :source="template.description" />

      <Separator class="my-3" />
      <div class="grid gap-4 text-sm md:grid-cols-2">
        <div class="min-w-0">
          <h3 class="mb-2 font-medium">{{ $t("components.template.detail.default_values") }}</h3>
          <dl class="flex flex-col gap-1">
            <div v-if="template.defaultName" class="flex justify-between">
              <dt class="text-muted-foreground">{{ $t("components.template.form.item_name") }}</dt>
              <dd>{{ template.defaultName }}</dd>
            </div>
            <div v-if="template.defaultDescription" class="flex justify-between">
              <dt class="text-muted-foreground">{{ $t("components.template.form.item_description") }}</dt>
              <dd class="max-w-[200px] truncate">{{ template.defaultDescription }}</dd>
            </div>
            <div v-if="template['HB.family']" class="flex justify-between">
              <dt>Famille</dt>
              <dd>{{ template["HB.family"] }}</dd>
            </div>
            <div v-if="template.defaultModelNumber" class="flex justify-between">
              <dt class="text-muted-foreground">{{ $t("components.template.form.model_number") }}</dt>
              <dd>{{ template.defaultModelNumber }}</dd>
            </div>
            <div v-if="template.defaultModelNumber" class="flex items-center justify-between gap-3">
              <dt class="shrink-0 text-muted-foreground">Code Barre</dt>
              <dd class="min-w-0 text-right">
                <ModelBarcode :reference="template.defaultModelNumber" detail />
              </dd>
            </div>
            <div v-if="template.defaultManufacturer" class="flex justify-between">
              <dt class="text-muted-foreground">{{ $t("components.template.form.manufacturer") }}</dt>
              <dd>{{ template.defaultManufacturer }}</dd>
            </div>
            <div v-if="template.defaultLocation" class="flex justify-between">
              <dt class="text-muted-foreground">{{ $t("components.template.form.location") }}</dt>
              <dd>{{ template.defaultLocation.name }}</dd>
            </div>
          </dl>
        </div>
        <div v-if="template.fields.length > 0">
          <h3 class="mb-2 font-medium">{{ $t("components.template.form.custom_fields") }}</h3>
          <dl class="flex flex-col gap-1">
            <div v-for="field in template.fields" :key="field.id" class="flex justify-between">
              <dt class="text-muted-foreground">{{ field.name }}</dt>
              <dd>{{ field.textValue || "—" }}</dd>
            </div>
          </dl>
        </div>
      </div>
    </Card>
  </BaseContainer>
</template>
