#!/usr/bin/env bash
set -euo pipefail

: "${CRISPMADE_PDF_KEY:?Set CRISPMADE_PDF_KEY first}"

curl -fsSL -X POST "https://pdf.crispmade.com/v1/pdf" \
  -H "Authorization: Bearer ${CRISPMADE_PDF_KEY}" \
  -H "Content-Type: application/json" \
  -d '{
    "template": "invoice",
    "params": {
      "invoiceNumber": "INV-2026-1042",
      "issueDate": "2026-12-15",
      "dueDate": "2027-01-14",
      "fromName": "Acme Cloud Services",
      "fromDetails": "billing@acme.dev · San Francisco, CA",
      "toName": "Northwind Labs Inc.",
      "toDetails": "ap@northwind.example · Austin, TX",
      "currency": "$",
      "taxRate": 8.5,
      "items": [
        { "description": "API Infrastructure — Growth Tier", "quantity": 1, "unitPrice": 240 },
        { "description": "Onboarding Engineering Support (hrs)", "quantity": 3, "unitPrice": 150 }
      ],
      "notes": "Payment due within 30 days. Thank you for your business."
    }
  }' \
  -o invoice.pdf

echo "Saved invoice.pdf ($(wc -c < invoice.pdf) bytes)"
