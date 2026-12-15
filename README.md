# CrispMade PDF — Official API Examples

Zero-dependency runnable examples for the [CrispMade PDF API](https://pdf.crispmade.com) (`POST https://pdf.crispmade.com/v1/pdf`).

Convert structured templates (`invoice`, `receipt`, `report`, `certificate`), Markdown, or HTML/CSS into print-ready PDFs with flat pay-as-you-go credits that never expire.

## Quick Start

1. Get a free API key (50 non-expiring test credits, no credit card) at [pdf.crispmade.com/#signup](https://pdf.crispmade.com/#signup).
2. Export your key:

```bash
export CRISPMADE_PDF_KEY="cm_pdf_your_key_here"
```

3. Run any example below:

| Language | Command | Mode |
| --- | --- | --- |
| cURL | `bash curl/invoice.sh` | Structured Invoice Template |
| Node.js 18+ | `node node/markdown-report.mjs` | Markdown to Print PDF |
| Python 3 | `python3 python/invoice.py` | Structured Invoice Template |
| Go 1.20+ | `go run go/main.go` | HTML/CSS with `@page` Pagination |

## Links

- Live Playground (no signup): https://pdf.crispmade.com/#playground
- API Documentation: https://pdf.crispmade.com/docs
- Live System Status: https://pdf.crispmade.com/status
- Support: support@crispmade.com
