import { writeFileSync } from 'node:fs';

const apiKey = process.env.CRISPMADE_PDF_KEY;
if (!apiKey) {
  console.error('Missing CRISPMADE_PDF_KEY environment variable');
  process.exit(1);
}

const res = await fetch('https://pdf.crispmade.com/v1/pdf', {
  method: 'POST',
  headers: {
    authorization: `Bearer ${apiKey}`,
    'content-type': 'application/json',
  },
  body: JSON.stringify({
    title: 'Q4 Reliability Brief',
    subtitle: 'Latency, availability, and rendering throughput summary',
    author: 'Platform Engineering · Dec 2026',
    theme: 'clean',
    pageSize: 'A4',
    markdown: `## Executive Summary

All production APIs exceeded the **99.98% uptime** target throughout Q4.

| Service | P95 Latency | Availability | Monthly Volume |
| --- | ---: | ---: | ---: |
| Billing Invoices | 184 ms | 99.99% | 48,200 |
| Customer Receipts | 142 ms | 99.99% | 112,900 |
| Compliance Reports | 310 ms | 99.98% | 9,450 |

> Pay-as-you-go credit packs removed recurring quota tracking across our worker fleets.
`,
  }),
});

if (!res.ok) {
  console.error(`HTTP ${res.status}:`, await res.text());
  process.exit(1);
}

const pdf = Buffer.from(await res.arrayBuffer());
writeFileSync('report.pdf', pdf);
console.log(
  `Saved report.pdf (${pdf.length} bytes, ${res.headers.get('x-page-count')} pages, ${res.headers.get('x-credits-remaining')} credits left)`,
);
