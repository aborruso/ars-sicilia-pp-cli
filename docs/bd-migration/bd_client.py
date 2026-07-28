#!/usr/bin/env python3
"""Client di esempio per il backend /bd/ del portale ARS (dati.ars.sicilia.it).

Reverse-engineered: vedi API_DOCUMENTATION.md. Solo stdlib.

Uso:
    python3 bd_client.py sommari 18 2026
    python3 bd_client.py resoconti 18 2026
    python3 bd_client.py convocazioni 18 2026
"""
import html
import http.cookiejar
import json
import re
import sys
import urllib.parse
import urllib.request

BASE = "https://dati.ars.sicilia.it"

# Campi POST per archivio (i più utili; vedi API_DOCUMENTATION.md per l'elenco completo).
# Mappa: nome logico -> nome campo POST.
FIELDS = {
    "sommari": {"legisl": "$Ilegislatura", "anno": "anno", "numero": "$Iseduta_numero",
                "commissione_id": "$Icommissione_id", "testo": "$TTEXT"},
    "resoconti": {"legisl": "$Ilegislatura", "anno": "anno", "numero": "$Inrosed",
                  "oratori": "$Ispeakers", "testo": "$TTEXT"},
    "convocazioni": {"legisl": "$Ilegislatura", "anno": "anno", "commissione_id": "$Iidcomm",
                     "testo": "$TTEXT"},
}

_LI = re.compile(r"<li>(.*?)</li>", re.S)
_FIELD = re.compile(
    r'<span class="simobile">([^<]*)</span>\s*</strong>'
    r'(?:\s*<h3>\s*<a[^>]*>(.*?)</a>\s*</h3>)?\s*<p>\s*(.*?)\s*</p>', re.S)
_PAGES = re.compile(r"Pagina\s+\d+\s+di\s+(\d+)")
_COUNT = re.compile(r"Trovati\s+([0-9]+)\s+risultati", re.I)
_TAG = re.compile(r"<[^>]+>")
_WS = re.compile(r"\s+")


def _clean(s):
    return _WS.sub(" ", _TAG.sub("", html.unescape(s or ""))).strip()


class BdClient:
    def __init__(self):
        cj = http.cookiejar.CookieJar()
        self.op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))

    def _post(self, archive, page, extra):
        url = f"{BASE}/bd/{archive}"
        form = {"page": str(page), "$S$TTEXT": "all"}
        form.update(extra)
        data = urllib.parse.urlencode(form).encode()
        req = urllib.request.Request(url, data=data, headers={
            "Content-Type": "application/x-www-form-urlencoded",
            "Origin": BASE, "Referer": url})
        return self.op.open(req, timeout=30).read().decode("utf-8", "replace")

    def search(self, archive, max_pages=None, **filters):
        """Cerca su /bd/<archive>. filters: legisl, anno, numero, commissione_id, oratori, testo."""
        fmap = FIELDS[archive]
        extra = {fmap[k]: str(v) for k, v in filters.items() if v is not None and k in fmap}
        self.op.open(f"{BASE}/bd/{archive}", timeout=30).read()  # sessione
        h = self._post(archive, 1, extra)
        total = int(m.group(1)) if (m := _PAGES.search(h)) else 1
        count = int(m.group(1)) if (m := _COUNT.search(h)) else None
        rows = self._parse(h)
        pages = total if max_pages is None else min(total, max_pages)
        for p in range(2, pages + 1):
            rows.extend(self._parse(self._post(archive, p, extra)))
        return {"count": count, "pages": total, "records": rows}

    @staticmethod
    def _parse(h):
        out = []
        for li in _LI.findall(h):
            rec = {}
            for label, link, val in _FIELD.findall(li):
                label = label.strip()
                if link:
                    rec["denominazione"] = _clean(link)
                    rec["argomento"] = _clean(val)
                else:
                    rec[label.rstrip(".").lower().replace(" ", "_").replace(".", "")] = _clean(val)
            if any(rec.values()):
                out.append(rec)
        return out


if __name__ == "__main__":
    archive = sys.argv[1] if len(sys.argv) > 1 else "sommari"
    legisl = sys.argv[2] if len(sys.argv) > 2 else "18"
    anno = sys.argv[3] if len(sys.argv) > 3 else None
    res = BdClient().search(archive, legisl=legisl, anno=anno)
    print(f"archivio={archive} legisl={legisl} anno={anno} | "
          f"count={res['count']} pagine={res['pages']} scaricati={len(res['records'])}",
          file=sys.stderr)
    print(json.dumps(res["records"][:3], ensure_ascii=False, indent=2))
