import { BaseAPI, route } from "../base";
import type { ActionAmountResult } from "../types/data-contracts";

export class ActionsAPI extends BaseAPI {
  ensureAssetIDs() {
    return this.http.post<void, ActionAmountResult>({
      url: route("/actions/ensure-asset-ids"),
    });
  }

  resetItemDateTimes() {
    return this.http.post<void, ActionAmountResult>({
      url: route("/actions/zero-item-time-fields"),
    });
  }

  ensureImportRefs() {
    return this.http.post<void, ActionAmountResult>({
      url: route("/actions/ensure-import-refs"),
    });
  }

  setPrimaryPhotos() {
    return this.http.post<void, ActionAmountResult>({
      url: route("/actions/set-primary-photos"),
    });
  }

  createMissingThumbnails() {
    return this.http.post<void, ActionAmountResult>({
      url: route("/actions/create-missing-thumbnails"),
    });
  }

  clearSelectedLocationItems(locationIds: string[]) {
    return this.http.post<{ locationIds: string[] }, ActionAmountResult>({
      url: route("/actions/clear-selected-location-items"),
      body: { locationIds },
    });
  }

  clearSubLocationItems() {
    return this.http.post<void, ActionAmountResult>({
      url: route("/actions/clear-sub-location-items"),
    });
  }

  resetProductQuantities() {
    return this.http.post<void, ActionAmountResult>({
      url: route("/actions/reset-product-quantities"),
    });
  }

  wipeInventory() {
    return this.http.post<void, ActionAmountResult>({
      url: route("/actions/wipe-inventory"),
    });
  }
}
