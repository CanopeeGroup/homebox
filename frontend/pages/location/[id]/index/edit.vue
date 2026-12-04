<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import { Button } from "@/components/ui/button";
  import BaseCard from "@/components/Base/Card.vue";
  import type { EntityOut, EntitySummary, EntityUpdate } from "~~/lib/api/types/data-contracts";
  import MdiLoading from "~icons/mdi/loading";
  import MdiContentSaveOutline from "~icons/mdi/content-save-outline";
  import FormTextField from "~/components/Form/TextField.vue";
  import LocationSelector from "~/components/Location/Selector.vue";

  const { t } = useI18n();

  definePageMeta({
    middleware: ["auth"],
  });

  const route = useRoute();
  const api = useUserApi();
  const preferences = useViewPreferences();

  const locationId = computed<string>(() => route.params.id as string);

  const parent = ref<EntitySummary | null>(null);

  const {
    data: nullableItem,
    refresh,
    pending: requestPending,
  } = useAsyncData(async () => {
    const { data, error } = await api.items.get(locationId.value);
    if (error) {
      toast.error(t("locations.toast.failed_load_location"));
      navigateTo("/locations");
      return;
    }

    parent.value = data.parent ?? null;

    return data;
  });

  const item = ref<(EntityOut & { tagIds: string[] }) | null>(null);

  watchEffect(() => {
    if (nullableItem.value) {
      item.value = {
        ...nullableItem.value,
        tagIds: nullableItem.value.tags?.map(l => l.id) ?? [],
      };
    }
  });

  onMounted(() => {
    refresh();
  });

  const saving = ref(false);

  async function saveLocation(redirect: boolean) {
    if (saving.value || requestPending.value || !item.value?.entityType || !item.value.name.trim()) return;
    saving.value = true;

    const payload: EntityUpdate = {
      ...item.value,
      parentId: parent.value?.id || null,
      tagIds: item.value.tagIds,
      assetId: item.value.assetId,
      purchasePrice: item.value.purchasePrice || 0,
      soldPrice: item.value.soldPrice || 0,
      // Date-only fields stay as YYYY-MM-DD strings via the spread above.
      syncChildEntityLocations: item.value.syncChildEntityLocations,
      entityTypeId: item.value.entityType.id,
    };

    const { error } = await api.items.update(locationId.value, payload);

    saving.value = false;

    if (error) {
      toast.error(t("locations.toast.failed_update_location"));
      return;
    }

    toast.success(t("locations.toast.location_updated"));
    if (redirect) {
      navigateTo("/location/" + locationId.value);
    }
  }

  async function keyboardSave(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key === "s") {
      e.preventDefault();
      await saveLocation(!e.shiftKey);
    }
  }

  onMounted(() => {
    window.addEventListener("keydown", keyboardSave);
  });

  onUnmounted(() => {
    window.removeEventListener("keydown", keyboardSave);
  });
</script>

<template>
  <form v-if="item" class="relative pb-8" @submit.prevent="saveLocation(true)">
    <div
      class="sticky z-10 my-4 flex justify-end"
      :class="{
        'top-[calc(var(--header-height-mobile)+0.25rem)] sm:top-[calc(var(--header-height)+0.25rem)]':
          !preferences.displayLegacyHeader,
        'top-1': preferences.displayLegacyHeader,
      }"
    >
      <Button type="submit" size="sm" :disabled="saving || requestPending">
        <MdiLoading v-if="saving" class="animate-spin" />
        <MdiContentSaveOutline v-else />
        {{ $t("global.save") }}
      </Button>
    </div>

    <BaseCard v-if="!requestPending" class="overflow-visible">
      <template #title>{{ $t("locations.update_location") }}</template>
      <div class="grid items-start gap-4 border-t px-5 py-5 md:grid-cols-2">
        <LocationSelector v-model="parent" class="min-w-0 !gap-1.5" :current-location="item" />
        <FormTextField
          v-model="item.name"
          class="min-w-0"
          :label="$t('items.name')"
          :max-length="255"
          :min-length="1"
          required
        />
      </div>
    </BaseCard>
  </form>
</template>
