import { BaseAPI, route } from "../base";

export class ReportsAPI extends BaseAPI {
  billOfMaterialsURL(tenant?: string): string {
    if (tenant) {
      return route("/reporting/bill-of-materials", { tenant });
    }

    return route("/reporting/bill-of-materials");
  }

  inventoryPivotURL(tenant?: string, families: string[] = []) {
    return route("/reporting/inventory-pivot", { ...(tenant ? { tenant } : {}), family: families });
  }
}
