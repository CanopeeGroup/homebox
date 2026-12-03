import { BitArray, Code128Reader } from "@zxing/library";
import { describe, expect, it } from "vitest";
import { encodeModelBarcode } from "./model-barcode";

describe("encodeModelBarcode", () => {
  it.each(["ANN66NI", "P 2420 VB (BIS)", "001234", "Model-a/2"])(
    "round-trips %s through a Code 128 decoder",
    reference => {
      const barcode = encodeModelBarcode(reference)!;
      const row = new BitArray(barcode.width * 2);
      for (const { x, width } of barcode.bars) {
        row.setRange(x * 2, (x + width) * 2);
      }
      expect(new Code128Reader().decodeRow(0, row, null).getText()).toBe(reference);
    }
  );

  it.each(["", "   ", "Référence"])("omits unencodable references (%j)", reference => {
    expect(encodeModelBarcode(reference)).toBeNull();
  });
});
