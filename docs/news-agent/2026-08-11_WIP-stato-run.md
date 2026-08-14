# WIP 2026-08-11 — ars-news-gap-analyzer (run sospesa a metà)

Run interrotto su richiesta dell'utente il 2026-08-11, dopo la **fase 2 (test CLI)** quasi completata. La nota finale (struttura standard) **non è ancora stata scritta**: questo file è il punto di ripartenza di domani, non un report. CLI: `ars-sicilia-pp-cli 2026.7.2`, porta `https://dati.ars.sicilia.it` raggiungibile; ultimo commit su `internal/cli/`: 2026-08-07 `4da48df`.

## Notizie selezionate (6) — già testate

**Attuali (leg. XVIII)**
- **C1** — Ddl 1030 "stralcio IV" approvato in aula il 29/07/2026 (seduta 268). Live Sicilia, 2026-07-29/30: https://livesicilia.it/ars-approva-ddl-stralcio-ok-sblocco-assunzioni-seus-e-ast/ . Domanda: quale ddl, il suo iter, la seduta, la legge prodotta.
- **C2** — Rottamazione bolli regionali approvata (articolo: 02/08/2026). EventiPress: https://www.eventipress.com/2026/08/02/nuova-rottamazione-dei-bolli-regionali-approvata-dallars/ . Domanda: in quale provvedimento sta la norma, c'era seduta il 02/08?

**2024 (leg. XVIII)**
- **X1** — Legge di stabilità 2025-27 e bilancio, approvati notte 27-28/12/2024 = L.R. 1/2025 (pubblicata 09/01/2025). webmarte.tv, 2024-12-28: https://www.webmarte.tv/sicilia-lassemblea-regionale-siciliana-ha-approvato-il-bilancio-e-la-legge-di-stabilita-2025-2027/ . Domanda: ddl d'origine, iter, seduta del voto finale, testo legge.
- **X2** — Legge "anti-crack" approvata 27/09/2024 (articolo) = L.R. 26/2024 "Sistema integrato e diffuso di prevenzione, cura, riduzione del danno…". ilsicilia.it: https://ilsicilia.it/approvata-allars-la-legge-anti-crack-fondi-e-strutture-per-una-lotta-senza-tregua-alle-dipendenze/ . Domanda: ddl d'origine, iter, seduta, numero legge.

**2019-2020 (leg. XVII)**
- **V1** — Ddl 199 legge-voto insularità approvato 19/02/2020. Articolo in-bucket: dirittiregionali.it 2020-03-28 "Insularità e Costituzione": https://www.dirittiregionali.it/2020/03/28/insularita-e-costituzione/ . Domanda: titolo pieno, iter, seduta del voto.
- **V2** — Legge di semplificazione (L.R. 13/2020, "pieni poteri" in emergenza sanitaria), approvata 17/06/2020 secondo Il Fatto. https://www.ilfattoquotidiano.it/2020/07/08/sicilia-in-commissione-allars-primo-si-a-mini-sanatoria-con-il-voto-dei-renziani-pd-m5s-e-legambiente-attaccano-pagina-pietosa/5860448/ . Domanda: iter, seduta, testo legge.

## Esiti verificati (comando → output osservato)

**C1** — Tutto coperto, con una sorpresa utile:
- `ddl stralci 18 1030` → base "Legge di stabilità regionale per il triennio 2026/2028" + 9 stralci (3030, 4030, 8030, 5030, 6030, 7030, 3031, 7031, 6031).
- `ddl get 18 6030 --select stralcio` → etichetta **"Stralcio IV"**; `ddl get 18 4030` → "Stralcio II"; 3030=I, 5030=III, 8030="Stralcio VI Comm". **Le etichette del portale non coincidono con la numerazione giornalistica** — la CLI dà il valore autorevole.
- `ddl iter 18 6030` → **aula 29/07/2026 ×2 + iter 04/08/2026** (aggiornato); `ddl iter 18 4030` → **fermo a commissione 25/02/2026** (il ddl approvato era il 6030, non il 4030: l'iter non è incompleto, era il ddl sbagliato).
- `resoconti cerca --legisl 18 --data 2026-07-29` → seduta **268** del 29/07/2026.
- Leggi 2026 (14 righe, `troncato: false`): ferme a **L.R. 14 del 22.07.2026** (= ddl 5030); legge dello stralcio IV non ancora pubblicata → latenza fonte attesa, misurata.
- PDF seduta 268 (da pagina /bd, non via CLI): "FASCICOLO ddl 1030 stralcio IV_A".

**C2** — Coperta:
- `resoconti cerca --legisl 18 --data 2026-08-02` → **[] nessuna seduta** (l'articolo data l'approvazione di domenica; sedute reali: 268=29/07, 269=04/08, 270=05/08).
- `leggi cerca --legisl 18 --anno 2026 --testo rottamazione` → [] (termine non nel lessico); retry con sinonimi: `ddl get 18 4030 --select body` → body contiene **sanatoria, tribut, bollo, accertamento, tassa autotrazione** → la norma sta nel ddl 4030.
- `leggi cerca ... --testo bollo` → solo L.R. 4/2026 (enti locali), non pertinente.

**X1** — Coperta in pieno:
- `legge cronologia 18 1 --anno 2025` → ddl originario **832**, aula 28/12/2024, promulgazione legge 09/01/2025. `ddl iter 18 832` → aula 18/12 + 28/12/2024, legge 09/01/2025. **`--anno` funziona** (esistono L.R. 1/2024 e 1/2025; il legame ddl 638 è della 1/2024, 832 della 1/2025).
- Riscontro: `resoconti cerca --legisl 18 --anno 2024` (59 righe, non troncato) → **ultima seduta 2024 = n. 147 del 18/12/2024**; range 2024-12-27:2024-12-28 e data singola 2024-12-28 → **[]: il resoconto del voto finale (27-28/12) manca dall'archivio /bd/** → limite della fonte, non gap CLI.

**X2** — Coperta con discrepanza data:
- `ddl cerca --legisl 18 --frase "dipendenze patologiche"` → ddl **551** "Dalla dipendenza all'interdipendenza…"; `ddl iter 18 551` → **aula 24/09 + 25/09/2024, legge 07/10/2024** (niente 27/09).
- `leggi cerca --legisl 18 --anno 2024 --testo dipendenze` → **L.R. 26 del 7.10.2024** "Sistema integrato e diffuso…".
- `resoconti cerca --data 2024-09-23:2024-09-26` → solo **seduta 132 del 24/09/2024** (niente 25-27/09 in archivio). L'articolo dice "27 settembre" → non combacia con archivio né iter.

**V1** — Coperta, storico OK:
- `ddl get 17 199 --select title` → titolo pieno (senza taglio 256 char della lista).
- `ddl iter 17 199` → aula 04/02/2020 + 19/02/2020 ×2, con hint sedute conflittuali (comportamento documentato, non bug).
- `resoconti cerca --legisl 17 --data 2020-02-19` → **seduta 178** del 19/02/2020.
- **La copertura storica XVII regge** (ddl get/iter + resoconti per data).

**V2** — Coperta con discrepanza data:
- `legge cronologia 17 13 --anno 2020` → aula 03/06, 09/06, 10/06, 16/06 (×2), promulgazione **07/07/2020** (L.R. 13/2020). Niente 17/06.
- `resoconti cerca --legisl 17 --data 2020-06-16` → **seduta 197** del 16/06/2020. L'articolo dice "17 giugno" → non combacia.

## Trovati da riportare nella nota finale

**Punti di debolezza / nuovi (non nei registri):**
1. **`commissioni sommari` giù oggi**: `Error: ricerca sommari: bd session (sommari): stream error: stream ID …; INTERNAL_ERROR` su leg 18 e 17, >4 tentativi in ~20 min. `convocazioni` (stesso backend /bd/) funziona. La misura A-bis su sommari è oggi impossibile.
2. **`resoconti get` fallisce per sedute > 232**: `get 18 233/240/260/263/268` → `Error: nessun documento trovato per legisl=18 numero=N in resoconti`, mentre 231/232 → JSON ok. Il fallback `pdf_url` documentato per le sedute recenti non scatta in modalità auto. **MA**: `resoconti get 18 268 --data-source local` → restituisce record con chiavi `data, fonte: bd, legisl, nota, numero, pdf_url, titolo, url` → il record c'è, la risoluzione auto è rotta.
3. **Stream error intermittenti su /bd/ resoconti** (range e `--anno`): `bd session (resoconti): stream error … INTERNAL_ERROR` a intermittenza; riprovando funziona. Da non confondere con risultati vuoti.
4. **`analytics --type resoconti --group-by oratore` NON TESTATO per errore upstream** (INTERNAL_ERROR su leg 17 al primo tentativo; retry rimasti sospesi dallo stop). Registro dice che leg 18 funziona — da riprovare domani e marcare `già noto/risolto` se ok.

**Limiti della fonte (misurati, una riga ciascuno — NON gap CLI):**
- Resoconti fine 2024: archivio /bd/ termina a seduta 147 (18/12/2024); manca il resoconto del voto finale stabilità (27-28/12/2024) pur essendo confermato da iter e legge.
- Settembre 2024: nessuna seduta 25-27/09 in archivio (solo 130=17/09, 131=18/09, 132=24/09) mentre `ddl iter 551` dichiara aula 25/09 — seduta non rintracciabile in /bd/.
- Latenza pubblicazione leggi: ferme a L.R. 14 del 22/07/2026 (stralcio IV in attesa) — misurata, attesa.
- Leggi "attuali": `leggi cerca --anno 2026` → 14 righe, fermo a 22/07.

**Gap già tracciati — confermati aperti (etichettare `già noto`):**
- `analytics --group-by cofirmatari` → `[]` + hint (serve `sync --resources ddl --deep`).
- `ddl drift --json` → `mossi: [], nuovi: []` + nota (niente snapshot iter nello store).

**Punti di forza confermati:**
- `ddl stralci` + `ddl get --select stralcio` → etichette autorevoli (stralcio IV = 6030) e famiglia completa.
- `legge cronologia --anno` → disambiguazione L.R. 1/2024 vs 1/2025 funzionante.
- `--frase` su ddl → precisione (dipendenze patologiche → ddl 551 subito).
- Copertura storica XVII regge (ddl get/iter 17, resoconti per data 2020).
- `--envelope` + `troncato` leggibili (leggi 2026: troncato false, 14 righe).
- `deputato profilo "Daidone Letterio Dario" --legisl 18` → 64 atti (firmatario del ddl 4030).

## Da completare domani (in ordine)
1. Retry `analytics --type resoconti --group-by oratore --legisl 17 --limit 3` e `--legisl 18 --limit 3` (decidere se errore persistente o blip; leg 17 vs leg 18).
2. Ricontrollare `resoconti get 18 268 --data-source local --select pdf_url,data,numero` → output vuoto con --select (da capire: hint su stderr?).
3. Un ultimo retry `commissioni sommari` (potrebbe essersi ripreso); in ogni caso registrare esito.
4. Scrivere la nota finale `docs/news-agent/2026-08-11_HH-MM.md` (formato standard: Notizie analizzate / Punti di forza / Punti di debolezza / Suggerimenti implementativi / Comandi eseguiti — log fedele; ogni bullet di debolezza con comando + output).
5. Suggerimento implementativo da valutare: **`resoconti get` in modalità auto non risolve le sedute recenti dal backend /bd/** (il record esiste: lo si vede con `--data-source local`) → candidato fix root-cause.
6. Feedback (local-only): `feedback "sommari: stream error INTERNAL_ERROR persistente su /bd/"`; `feedback "resoconti get: sedute >232 in modalità auto -> nessun documento trovato, ma --data-source local restituisce pdf_url"`.

## Note operative per il proseguimento
- **Mai `2>&1 | jq`**: le hint su stderr rompono il parse di jq ("Error: failed to parse: value expected") — è un falso errore di piping, non un bug CLI (già verificato).
- Lo store locale è stale (25d, ddl 16d) — irrilevante per i test live (cerca/get/iter/cronologia); serve `sync` solo per analytics/drift.
- Le discrepanze di data articolo-vs-archivio (C2 02/08, X2 27/09, V2 17/06) sono il valore giornalistico del run: la CLI smentisce le date degli articoli con sedute reali.