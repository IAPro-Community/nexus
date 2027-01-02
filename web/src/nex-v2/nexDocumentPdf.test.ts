import { describe, expect, it } from 'vitest';
import { NEX_DOCUMENT_LIMITS as limits, readNexDocument } from './nexDocument';

const simple = 'BT /F1 12 Tf 40 700 Td (Proposal) Tj ET';

async function pdfFile(
  contents: string[],
  options: {
    filter?: string;
    compress?: boolean;
    font?: string;
    catalog?: string;
    trailer?: string;
    kids?: string;
  } = {},
) {
  const pages = contents.map((_, i) => 4 + i * 2);
  const kids = options.kids ?? pages.map((id) => id + ' 0 R').join(' ');
  const bodies = [
    '<< /Type /Catalog /Pages 2 0 R ' + (options.catalog ?? '') + ' >>',
    `<< /Type /Pages /Kids [${kids}] /Count ${pages.length} /Resources << /Font << /F1 3 0 R >> >> >>`,
    options.font ??
      '<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>',
  ];
  for (const [i, content] of contents.entries()) {
    bodies.push(
      `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents ${pages[i] + 1} 0 R >>`,
    );
    let stream = content;
    let filter = options.filter ?? '';
    if (options.compress) {
      const compressed = new Blob([content]).stream().pipeThrough(new CompressionStream('deflate'));
      stream = String.fromCharCode(...new Uint8Array(await new Response(compressed).arrayBuffer()));
      filter = '/Filter /FlateDecode';
    }
    bodies.push(`<< /Length ${stream.length} ${filter} >>\nstream\n${stream}\nendstream`);
  }
  let pdf = '%PDF-1.4\n';
  const offsets = ['0000000000 65535 f '];
  bodies.forEach((body, i) => {
    offsets.push(String(pdf.length).padStart(10, '0') + ' 00000 n ');
    pdf += `${i + 1} 0 obj\n${body}\nendobj\n`;
  });
  const xref = pdf.length;
  pdf += `xref\n0 ${offsets.length}\n${offsets.join('\n')}\ntrailer\n<< /Root 1 0 R /Size ${offsets.length} ${options.trailer ?? ''} >>\nstartxref\n${xref}\n%%EOF\n`;
  return new File([Uint8Array.from(pdf, (c) => c.charCodeAt(0))], 'demo.pdf', {
    type: 'application/pdf',
  });
}

describe('restricted local PDF text extraction', () => {
  it('uses page tree order, captions only from actual text operators and flags scans inline', async () => {
    const pdf = await pdfFile([simple, '/Im1 Do', 'BT /F1 12 Tf [(Page) -200 <31>] TJ ET'], {
      kids: '8 0 R 6 0 R 4 0 R',
    });
    const result = await readNexDocument(pdf);
    expect(result.entries).toEqual([
      { ref: '1', text: 'Page 1', unreadable: false },
      { ref: '2', text: '', unreadable: true },
      { ref: '3', text: 'Proposal', unreadable: false },
    ]);
  });

  it('reads bounded Flate streams with octal escapes and nested parentheses', async () => {
    const source = 'BT /F1 14 Tf (Pre\\347o (local)) Tj T* (1,23) Tj ET';
    const result = await readNexDocument(await pdfFile([source], { compress: true }));
    expect(result.entries[0].text).toBe('Preço (local)\n1,23');
  });

  it.each([
    [simple + ' /Im1 Do', {}],
    [simple + ' BT (unterminated', {}],
    ['BT /F1 12 Tf 3 Tr (invisible) Tj ET', {}],
    ['% ' + simple, {}],
    [simple, { font: '<< /Type /Font /Subtype /Type0 /BaseFont /Helvetica >>' }],
    [simple, { filter: '/Filter /DCTDecode' }],
    [simple, { filter: '/Filter /FlateDecode' }],
    [simple, { filter: '/F (https://example.invalid/script)' }],
  ] as const)(
    'marks an unsupported page unreadable without returning fragments %#',
    async (content, options) => {
      const result = await readNexDocument(await pdfFile([content], options));
      expect(result.entries).toEqual([{ ref: '1', text: '', unreadable: true }]);
    },
  );

  it.each([
    { trailer: '/Encrypt 3 0 R' },
    { trailer: '/Prev 1' },
    { catalog: '/OpenAction << /S /JavaScript /JS (execute) >>' },
    { catalog: '/AcroForm 3 0 R' },
    { kids: '2 0 R' },
    { kids: '4 0 R 4 0 R' },
  ])('refuses ambiguous or active structures %#', async (options) => {
    await expect(readNexDocument(await pdfFile([simple], options))).rejects.toMatchObject({
      code: 'unsupported',
    });
  });

  it('rejects data disguised as a PDF and never scans arbitrary bytes for text', async () => {
    await expect(readNexDocument(new File([simple], 'file.pdf'))).rejects.toMatchObject({
      code: 'invalid',
    });
    await expect(
      readNexDocument(new File(['%PDF-1.4\n' + simple], 'file.pdf')),
    ).rejects.toMatchObject({ code: 'invalid' });
  });

  it('enforces the cumulative page, extracted character and inflated byte budgets', async () => {
    for (const file of [
      await pdfFile(Array(limits.pages + 1).fill(simple)),
      await pdfFile([simple.replace('Proposal', 'x'.repeat(limits.characters)), simple]),
      await pdfFile([' '.repeat(300000) + simple], { compress: true }),
    ])
      await expect(readNexDocument(file)).rejects.toMatchObject({ code: 'limit' });
  });
});
