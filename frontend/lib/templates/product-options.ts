import type { EntityTemplateSummary } from "~~/lib/api/types/data-contracts";

export type ProductOption = EntityTemplateSummary & { closedArticle?: boolean; closedLabel?: string };
export type ClosedProduct = { templateId?: string; name: string; modelNumber: string };

function productKey(reference: string, name: string) {
  return reference.trim() ? `ref:${reference.trim().toLowerCase()}` : `name:${name.trim().toLowerCase()}`;
}

export function mergeProductOptions(templates: EntityTemplateSummary[], closed: ClosedProduct[]): ProductOption[] {
  const templateIds = new Set(templates.map(template => template.id));
  const keys = new Set(templates.map(template => productKey(template.defaultModelNumber ?? "", template.name)));
  const closedKeys = new Set(closed.map(product => productKey(product.modelNumber, product.name)));
  const closedIds = new Set(closed.map(product => product.templateId).filter(Boolean));
  const options: ProductOption[] = templates.map(template =>
    closedIds.has(template.id) || closedKeys.has(productKey(template.defaultModelNumber ?? "", template.name))
      ? { ...template, closedLabel: "Produit Fermé" }
      : template
  );
  for (const product of closed) {
    const key = productKey(product.modelNumber, product.name);
    if (keys.has(key) || (product.templateId && templateIds.has(product.templateId))) continue;
    keys.add(key);
    options.push({
      id: `closed:${key}`,
      name: product.name,
      defaultModelNumber: product.modelNumber,
      description: "",
      createdAt: "",
      updatedAt: "",
      closedArticle: true,
      closedLabel: "Produit Fermé",
    });
  }
  return options;
}
