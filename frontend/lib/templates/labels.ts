export interface Label {
  code: string;
  name: string;
}

// Office Open XML packages use ZIP. Store UTF-8 parts without compression.
function zip(parts: Record<string, string>, type: string) {
  const encoder = new TextEncoder();
  const files: BlobPart[] = [];
  const directory: BlobPart[] = [];
  let offset = 0;
  let directorySize = 0;
  for (const [path, xml] of Object.entries(parts)) {
    const name = encoder.encode(path);
    const data = encoder.encode('<?xml version="1.0" encoding="UTF-8"?>' + xml);
    let crc = -1;
    for (const byte of data) {
      crc ^= byte;
      for (let bit = 0; bit < 8; bit++) crc = (crc >>> 1) ^ (crc & 1 ? 0xedb88320 : 0);
    }
    const header = new DataView(new ArrayBuffer(30));
    header.setUint32(0, 0x04034b50, true);
    header.setUint16(4, 20, true);
    header.setUint16(12, 33, true);
    header.setUint32(14, ~crc, true);
    header.setUint32(18, data.length, true);
    header.setUint32(22, data.length, true);
    header.setUint16(26, name.length, true);
    const entry = new DataView(new ArrayBuffer(46));
    entry.setUint32(0, 0x02014b50, true);
    entry.setUint16(4, 20, true);
    new Uint8Array(entry.buffer).set(new Uint8Array(header.buffer, 4, 26), 6);
    entry.setUint32(42, offset, true);
    files.push(header.buffer, name, data);
    directory.push(entry.buffer, name);
    offset += 30 + name.length + data.length;
    directorySize += 46 + name.length;
  }
  const end = new DataView(new ArrayBuffer(22));
  end.setUint32(0, 0x06054b50, true);
  const count = Object.keys(parts).length;
  end.setUint16(8, count, true);
  end.setUint16(10, count, true);
  end.setUint32(12, directorySize, true);
  end.setUint32(16, offset, true);
  return new Blob([...files, ...directory, end.buffer], {
    type: "application/vnd.openxmlformats-officedocument." + type,
  });
}

const rel = "http://schemas.openxmlformats.org/officeDocument/2006/relationships";
const sheetNS = "http://schemas.openxmlformats.org/spreadsheetml/2006/main";
function relationship(kind: string, target: string) {
  return `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="${rel}/${kind}" Target="${target}"/></Relationships>`;
}
function office(parts: Record<string, string>, main: string, type: string) {
  const overrides = Object.keys(parts)
    .filter(path => path.endsWith(".xml"))
    .map(
      path =>
        `<Override PartName="/${path}" ContentType="application/vnd.openxmlformats-officedocument.${path === main ? type + ".main" : "spreadsheetml.worksheet"}+xml"/>`
    )
    .join("");
  return zip(
    {
      "[Content_Types].xml": `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>${overrides}</Types>`,
      "_rels/.rels": relationship("officeDocument", main),
      ...parts,
    },
    type
  );
}
function escapeXml(value: string) {
  return value
    .replace(/[^\t\n\r\u0020-\uD7FF\uE000-\uFFFD\u{10000}-\u{10FFFF}]/gu, "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;");
}
export function excel(labels: Label[]) {
  const rows = [{ code: "CODE ARTICLE", name: "RÉFÉRENCE DU PRODUIT" }, ...labels].map(({ code, name }, i) => {
    const cell = (column: string, value: string) =>
      `<c r="${column}${i + 1}" t="inlineStr"><is><t xml:space="preserve">${escapeXml(value).replace(/_x[\da-f]{4}_/gi, m => "_x005F_" + m.slice(1))}</t></is></c>`;
    return `<row r="${i + 1}">${cell("A", code)}${cell("B", name)}</row>`;
  });
  return office(
    {
      "xl/workbook.xml": `<workbook xmlns="${sheetNS}" xmlns:r="${rel}"><sheets><sheet name="Étiquettes" sheetId="1" r:id="rId1"/></sheets></workbook>`,
      "xl/_rels/workbook.xml.rels": relationship("worksheet", "worksheets/sheet1.xml"),
      "xl/worksheets/sheet1.xml": `<worksheet xmlns="${sheetNS}"><cols><col min="1" max="1" width="25" customWidth="1"/><col min="2" max="2" width="75" customWidth="1"/></cols><sheetData>${rows.join("")}</sheetData></worksheet>`,
    },
    "xl/workbook.xml",
    "spreadsheetml.sheet"
  );
}

export function fontSize(value: string) {
  return value.length > 120 ? 7 : value.length > 65 ? 9 : value.length > 24 ? 10 : 12;
}
function paragraph(value: string, after: number) {
  return `<w:p><w:pPr><w:spacing w:before="0" w:after="${after}" w:line="240" w:lineRule="auto"/><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:rFonts w:ascii="Arial" w:hAnsi="Arial"/><w:sz w:val="${fontSize(value) * 2}"/></w:rPr><w:t>${escapeXml(value)}</w:t></w:r></w:p>`;
}
export function word(labels: Label[]) {
  // Twips: 63.5 mm labels separated by 2.5 mm gutters, 46.6 mm row pitch.
  const widths = [3600, 142, 3600, 142, 3600];
  const grid = widths.map(width => `<w:gridCol w:w="${width}"/>`).join("");
  const rows = [];
  for (let i = 0; i < labels.length; i += 3) {
    const cells = widths
      .map((width, j) => {
        const label = j % 2 ? undefined : labels[i + j / 2];
        return `<w:tc><w:tcPr><w:tcW w:w="${width}" w:type="dxa"/><w:vAlign w:val="center"/></w:tcPr>${label ? paragraph(label.code, 360) + paragraph(label.name, 0) : "<w:p/>"}</w:tc>`;
      })
      .join("");
    rows.push(`<w:tr><w:trPr><w:cantSplit/><w:trHeight w:val="2642" w:hRule="exact"/></w:trPr>${cells}</w:tr>`);
  }
  const doc = `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
 <w:tbl><w:tblPr><w:tblW w:w="11084" w:type="dxa"/><w:jc w:val="center"/><w:tblLayout w:type="fixed"/></w:tblPr>
 <w:tblGrid>${grid}</w:tblGrid>${rows.join("")}</w:tbl>
 <w:p><w:pPr><w:spacing w:before="0" w:after="0" w:line="20" w:lineRule="exact"/></w:pPr></w:p>
 <w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="493" w:right="411" w:bottom="425" w:left="411" w:header="0" w:footer="0" w:gutter="0"/></w:sectPr>
 </w:body></w:document>`;
  return office({ "word/document.xml": doc }, "word/document.xml", "wordprocessingml.document");
}
