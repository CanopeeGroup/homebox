import { describe, expect, it } from "vitest";
import { mergeProductOptions } from "./product-options";

describe("mergeProductOptions", () => {
  it("uses the model for matching closed references and includes closed articles without a model", () => {
    const template = {
      id: "model", name: "Modèle", defaultModelNumber: " REF ", description: "", createdAt: "", updatedAt: "",
    };
    const products = mergeProductOptions([template], [
      { name: "Article correspondant", modelNumber: "ref" },
      { name: "Article seul", modelNumber: "REF-2" },
      { name: "Doublon", modelNumber: "ref-2" },
      { name: "Article sans référence", modelNumber: "" },
    ]);
    expect(products.map(({ id, closedArticle, closedLabel }) => [id, closedArticle, closedLabel])).toEqual([
      ["model", undefined, "Produit Fermé"],
      ["closed:ref:ref-2", true, "Produit Fermé"],
      ["closed:name:article sans référence", true, "Produit Fermé"],
    ]);
  });
});
