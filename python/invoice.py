import json
import os
import sys
import urllib.request

api_key = os.environ.get("CRISPMADE_PDF_KEY")
if not api_key:
    sys.exit("Missing CRISPMADE_PDF_KEY environment variable")

payload = {
    "template": "invoice",
    "params": {
        "invoiceNumber": "INV-2026-2001",
        "issueDate": "2026-12-15",
        "dueDate": "2027-01-14",
        "fromName": "Acme Cloud Services",
        "toName": "Northwind Labs Inc.",
        "currency": "$",
        "taxRate": 10,
        "items": [
            {"description": "CrispMade PDF Growth Pack (12,000 credits)", "quantity": 1, "unitPrice": 25},
        ],
    },
}

req = urllib.request.Request(
    "https://pdf.crispmade.com/v1/pdf",
    data=json.dumps(payload).encode("utf-8"),
    headers={
        "Authorization": f"Bearer {api_key}",
        "Content-Type": "application/json",
    },
    method="POST",
)

with urllib.request.urlopen(req, timeout=30) as resp:
    pdf_bytes = resp.read()
    with open("invoice.pdf", "wb") as f:
        f.write(pdf_bytes)
    print(f"Saved invoice.pdf ({len(pdf_bytes)} bytes, remaining={resp.headers.get('x-credits-remaining')})")
