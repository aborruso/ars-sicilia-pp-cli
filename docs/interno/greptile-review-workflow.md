# Ciclo di review Greptile su una PR verso printing-press-library

Come si lavorano i rilievi di Greptile su una PR aperta verso `mvanhorn/printing-press-library`, tenendo questo repo (`aborruso/ars-sicilia-pp-cli`) come sorgente unica.

Il punto delicato è il passo finale: la PR **non** vive qui, vive su un branch del fork del publish repo. Portare i fix senza aprire per sbaglio una seconda PR richiede un percorso preciso.

Questo file sta in `docs/interno/` perché è processo, non prodotto: non va copiato nel publish repo (vedi [README](README.md) della cartella).

## I tre repository in gioco

| Ruolo | Path / URL | A cosa serve |
|---|---|---|
| Sorgente (A) | `/home/aborruso/printing-press/library/ars-sicilia` → `aborruso/ars-sicilia-pp-cli` | Dove si scrive e si testa il codice. Module path `ars-sicilia-pp-cli/...` |
| Managed clone | `/home/aborruso/printing-press/.publish-repo-ars-sicilia-<hash>` | Clone del fork già posizionato sul branch della PR. Module path `github.com/mvanhorn/printing-press-library/library/other/ars-sicilia/...` |
| Upstream | `mvanhorn/printing-press-library` | Dove si apre la PR e gira la CI |

La configurazione del managed clone sta in `/home/aborruso/printing-press/.publish-config-ars-sicilia-<hash>.json` (campi utili: `clone_path`, `module_path_base`, `access: fork`, `gh_user`).

## Leggere i rilievi

Greptile lascia **due cose diverse**, e servono entrambe:

- un *issue comment* con sommario, confidence score ed elenco degli issue;
- un *review comment inline* per ogni singolo rilievo, ancorato a file e riga.

```bash
# il sommario
gh api repos/mvanhorn/printing-press-library/issues/comments/<comment-id> --jq '.body'

# i rilievi inline, con id e thread di appartenenza
gh api repos/mvanhorn/printing-press-library/pulls/<PR>/comments \
  --jq '.[] | {id, user: .user.login, path, line, in_reply_to: .in_reply_to_id, body: (.body[0:200])}'
```

Il testo integrale dei rilievi è anche dentro gli URL dei badge "Fix All in ..." in fondo al sommario, URL-encoded: utile quando il corpo visibile è troncato.

Lo stesso vale per i commenti di Copilot, che usa la stessa meccanica inline.

## Correggere in A

I fix si scrivono **sempre qui**, mai direttamente nel managed clone: A è la sorgente e va tenuto avanti rispetto al pubblicato.

Prima di dichiarare chiuso un rilievo vale la pena controllare due cose che i fix ovvi mancano:

- **Effetti collaterali sui flag di troncamento.** Se il rilievo dice "il risultato può essere riportato come non troncato", un fix che aggiunge solo record e lascia intatto il calcolo di `Truncated` si prende lo stesso commento al giro dopo.
- **Fixture e comandi campionati.** Un nuovo hard error può far fallire un comando presente in `dogfood-results.json`, `tools-manifest.json` o nel report di verify. Si controlla prima:

  ```bash
  grep -o '"[^"]*<flag>[^"]*"' dogfood-results.json tools-manifest.json workflow-verify-report.json
  ```

Poi il giro consueto, più una verifica dal vivo del comportamento corretto (non solo dei test):

```bash
gofmt -l internal/ cmd/
go build ./... && go vet ./... && go test ./...
```

Se il fix tocca un comportamento coperto da un patch ledger, si aggiorna la entry corrispondente in `.printing-press-patches/` (campi `summary`, `files`, `validated_outcome`) e i bullet di `README.md` sotto **Known Gaps**. `CHANGELOG.md` no: lo gestisce l'automazione delle release.

Commit e push su `origin` (questo repo). Da qui in poi si parla col publish repo.

## Portare i fix sulla PR

**Non usare la skill `printing-press-publish` per aggiornare una PR il cui branch non si chiama `feat/<api-slug>`.** La skill cerca le PR aperte così:

```bash
gh pr list --repo mvanhorn/printing-press-library --head "aborruso:feat/ars-sicilia" --state open --author @me
```

Se la PR sta su un branch tematico (es. `feat/ars-sicilia-bd-backend`) la query torna vuota: la skill non riconosce una "own PR", vede che `library/other/ars-sicilia` è già merged e finisce nel ramo collisione, dove il percorso "Replace" imposta esplicitamente `EXISTING_PR_NUMBER=""` — cioè **apre una seconda PR** e lascia orfana quella in review.

Verifica preliminare, sempre:

```bash
gh pr view <PR> --repo mvanhorn/printing-press-library --json headRefName,headRepositoryOwner,headRefOid
gh pr list --repo mvanhorn/printing-press-library --head "<gh_user>:feat/<api-slug>" --state open --json number
```

Se il branch della PR non coincide con `feat/<api-slug>`, si aggiorna a mano.

### Aggiornamento manuale del branch

1. **Controllare il clone.** Deve essere sul branch della PR e allineato al remoto:

   ```bash
   cd /home/aborruso/printing-press/.publish-repo-ars-sicilia-<hash>
   git branch --show-current
   git ls-remote origin "refs/heads/<branch>"   # deve combaciare con HEAD locale
   git status --short
   ```

   Il clone è spesso **sporco**: tipicamente un `registry.json` rigenerato da un run precedente della skill. Va scartato (`git checkout -- registry.json`), non deve mai finire nel commit di fix: registry e `cli-skills/pp-*/SKILL.md` li rigenera la CI dopo il merge.

2. **Verificare che il publish tree sia allineato ad A pre-fix.** Se qualche file diverge già prima della copia, copiarci sopra significherebbe cancellare una modifica fatta solo lì:

   ```bash
   diff <(sed 's|github.com/mvanhorn/printing-press-library/library/other/ars-sicilia/|ars-sicilia-pp-cli/|g' "$P/$f") \
        <(git -C "$A" show <commit-pre-fix>:"$f")
   ```

   **Il controllo va rifatto a ogni giro, sui file di quel giro.** Non è un passo d'apertura della sessione: se in una stessa giornata si fanno tre push, i file del terzo giro non sono stati verificati dal primo. È il modo in cui la deriva passa inosservata.

   **La divergenza pericolosa è quella opposta a quella che ti aspetti.** Il caso ovvio — il publish più avanti di A per un hand-edit fatto in review — è raro. Quello che capita davvero è **A più avanti del branch**, perché un commit fatto qui non è mai stato portato: il file diverge di centinaia di righe e copiarlo trascina nel commit lavoro che il messaggio non menziona. Il sintomo si legge in una riga, e va guardato *prima* di committare:

   ```bash
   git -C "$P" diff --stat library/other/ars-sicilia/<file>
   ```

   Se il conteggio non somiglia a ciò che hai scritto tu, fermati: hai un commit non portato sotto le mani. Per capire quale:

   ```bash
   git -C "$A" log --oneline -- <file>            # cosa è successo qui
   git -C "$P" log --oneline -- library/other/ars-sicilia/<file>   # cosa è arrivato là
   ```

   Non si risolve rinunciando: A è la sorgente unica e quel lavoro va pubblicato comunque. Si risolve **separando i commit** — prima il backport, ricostruito dalla versione di A a quel commit, poi il tuo:

   ```bash
   git -C "$A" show <commit-arretrato>:<file> | sed 's|ars-sicilia-pp-cli/internal/|github.com/…/internal/|g' > "$P/<file>"
   # commit 1: il backport, con nota che è prerequisito del successivo
   # poi si ricopia la versione corrente di A e si fa il commit 2, il proprio
   ```

   Vale anche per il **patch ledger**: un commit non portato ha lasciato indietro anche il suo `.json`, che va nello stesso commit di backport. E attenzione quando la propria modifica vive **dentro** il codice arretrato (una riga aggiunta a una funzione che sul branch non esiste ancora): lì i due commit non sono separabili per scelta, lo sono per necessità.

3. **Copiare i file toccati riscrivendo gli import** al module path pubblicato:

   ```bash
   sed 's|ars-sicilia-pp-cli/internal/|github.com/mvanhorn/printing-press-library/library/other/ars-sicilia/internal/|g' \
     "$A/$f" > "$P/$f"
   ```

   File non-Go (README, patch ledger) si copiano tal quali. `internal/cli/root.go` non si tocca: la `var version` resta al valore di upstream, la stampiglia l'automazione post-merge.

   **La normalizzazione vale solo per i `.go`.** `README.md`, `SKILL.md` e `.goreleaser.yaml` contengono il module path pubblicato come **URL d'installazione** (`go install github.com/mvanhorn/…/cmd/ars-sicilia-pp-cli@latest`), che è corretto e identico nei due alberi: applicarci il `sed` di confronto li fa risultare `DIVERSO` quando sono identici. Vale sia al passo 2 sia nel controllo di deriva più sotto. Se un file non-Go compare come divergente, ricontrollalo **senza** normalizzazione prima di concludere alcunché.

4. **Ricompilare e ritestare dentro il publish tree.** Un build verde in A non dice nulla sul module path riscritto:

   ```bash
   cd "$P" && go build ./... && go vet ./... && go test ./...
   ```

   `gofmt -l` può segnalare dei file anche qui, ma **quasi nessuno è farina del tuo sacco**: i file copiati da A arrivano già formattati, quindi ciò che `gofmt -l` elenca era già fuori formato sul branch — tipicamente i generati che l'upstream spedisce così. Non riformattarli. La regola robusta, invece di fidarsi di una lista fissa (che deriva nel tempo), è riformattare **solo** i file che compaiono nel tuo diff:

   ```bash
   # da (ri)formattare = intersezione tra ciò che gofmt segnala e ciò che hai toccato
   comm -12 <(gofmt -l internal/ cmd/ | sort) \
            <(git diff --name-only | sed 's|^library/other/ars-sicilia/||' | sort)
   ```

   **L'intersezione però dà un falso positivo su un caso ricorrente.** La riscrittura del module path cambia l'ordine alfabetico degli import (`ars-sicilia-pp-cli/…` e `github.com/mvanhorn/…` non ordinano allo stesso modo), quindi un file può essere gofmt-pulito in A e fuori formato nel publish tree **senza che tu l'abbia toccato male** — succede su `internal/mcp/tools.go`. Prima di riformattare, controlla se la non-conformità preesisteva:

   ```bash
   git -C "$P" show HEAD:library/other/ars-sicilia/<file> > /tmp/prima.go && gofmt -l /tmp/prima.go
   ```

   Se era già fuori formato, **lascialo**: riformattarlo aggiunge al diff un riordino di import che non c'entra con il fix e che la review deve leggersi.

5. **Commit e push sul branch della PR.** Commit message in inglese, come tutto ciò che va verso quel repo:

   ```bash
   git add library/other/ars-sicilia
   git commit -m "fix(ars-sicilia): ..."
   git push origin <branch>
   ```

6. **Confermare che la PR punti al nuovo commit** (l'API può servire per qualche secondo il valore vecchio):

   ```bash
   gh pr view <PR> --repo mvanhorn/printing-press-library --json headRefOid,state
   gh pr checks <PR> --repo mvanhorn/printing-press-library
   ```

## Rispondere a Greptile

**Regola: si risponde a ogni singolo commento, nel suo thread.** Non un commento riassuntivo in fondo alla PR: ogni rilievo inline riceve la sua reply, ancorata al file e alla riga a cui si riferisce. È così che il thread si chiude e che chi rilegge la PR vede la risposta accanto al codice discusso.

```bash
gh api --method POST \
  "repos/mvanhorn/printing-press-library/pulls/<PR>/comments/<comment-id>/replies" \
  -F "body=@risposta.md"
```

`-F body=@file` evita di dover fare l'escape di markdown, backtick e output multi-riga sulla riga di comando. La risposta pubblicata riporta `in_reply_to_id` uguale all'id del rilievo: è la conferma che è finita nel thread giusto e non come commento nuovo.

Un commento riassuntivo separato si aggiunge solo se serve una vista d'insieme (`gh pr comment <PR> --body-file ...`), **in aggiunta** alle reply, mai al posto loro.

Tempi e contenuto:

- **Dopo il push**, sempre: altrimenti le frasi "fixed in \<sha\>" puntano a un branch che non li ha ancora.
- In **inglese**, come tutto ciò che va verso quel repo.
- Per ogni rilievo accolto: lo sha del fix, cosa è cambiato e la **prova** — output reale prima/dopo, non la descrizione del fix. Vale la pena dire anche cosa NON si è fatto e perché, quando la scelta ovvia era sbagliata (es. non riempire `Record.DocID` con l'id `/bd/`, che `GetDoc` userebbe per pescare il documento sbagliato).
- Per ogni rilievo respinto: **evidenza, non opinione**. Sul rilievo "un solo patch ledger per PR", per esempio, la storia dei merge dice il contrario:

  ```bash
  git log --diff-filter=A --format='COMMIT|%h|%s' --name-only -- 'library/*/*/.printing-press-patches/*.json'
  ```

  Le PR di feature ne aggiungono regolarmente 5, 7, 9, 15: il pattern reale è una entry per *patch*, non per PR. Un dissenso motivato così si chiude offrendo comunque la modifica se un maintainer la preferisce.

## Controllo di deriva, in entrambe le direzioni

Il flusso normale è A → publish repo, ma capita che un hand-edit venga fatto direttamente nel publish repo (durante una review, per chiudere un rilievo in fretta) e non torni mai indietro. Da quel momento A non è più la sorgente unica, e il prossimo reprint riporta a galla la versione vecchia.

Confronto normalizzato di tutto l'albero, che ignora la differenza di module path:

```bash
A=/home/aborruso/printing-press/library/ars-sicilia
P=/home/aborruso/printing-press/.publish-repo-ars-sicilia-<hash>/library/other/ars-sicilia
cd "$A"
git ls-files | grep -v "^docs/interno/" | while read -r f; do
  [ -f "$P/$f" ] || { echo "SOLO IN A: $f"; continue; }
  diff -q <(sed 's|github.com/mvanhorn/printing-press-library/library/other/ars-sicilia/|ars-sicilia-pp-cli/|g' "$P/$f") "$A/$f" >/dev/null 2>&1 \
    || echo "DIVERSO: $f"
done
```

Il ciclo sopra normalizza **tutti** i file, quindi i non-Go che citano l'URL d'installazione escono come falsi positivi: `README.md`, `SKILL.md` e `.goreleaser.yaml` vanno riconfrontati senza `sed` prima di dargli peso (vedi il passo 3). Da evitare anche `$(cat …)` / `$(sed …)` con `printf` al posto della process substitution: la command substitution mangia la newline finale e fa risultare divergente **ogni** file dell'albero.

Come si leggono i risultati:

- `go.mod` diverso è **atteso** (module path).
- File `SOLO IN A` sotto `docs/news-agent/`, `docs/interno/`, `.claude/`, `.pi/` e i materiali grezzi di `docs/bd-migration/` sono lavoro interno, non prodotto: giusto che non siano pubblicati.
- Ogni altro file diverso va guardato: **in che direzione** diverge? Se è il publish a essere più ricco, va riportato in A prima che un reprint lo cancelli.
- `.manuscripts/.../proofs/phase5-acceptance.json` diverge di suo a ogni dogfood: si rigenera, non si allinea a mano.

Il caso peggiore è `.manuscripts/<run>/research.json`, che è il file da cui il printing-press rigenera README e SKILL.md: una correzione fatta solo nel publish repo, lì dentro, viene silenziosamente annullata al reprint successivo. Vale la pena confrontarlo anche con il SOURCE `~/printing-press/manuscripts/<api-slug>/<run>/research.json`, che è la copia autorevole:

```bash
diff <(jq -S . ~/printing-press/manuscripts/<api-slug>/<run>/research.json) \
     <(jq -S . "$A/.manuscripts/<run>/research.json")
```

## Errori da non ripetere

- Lanciare `printing-press-publish` per aggiornare una PR su branch tematico → seconda PR.
- Copiare un file senza guardare `git diff --stat` prima di committare → ci si porta dentro un commit mai pubblicato, sotto un messaggio che parla d'altro. Successo il 2026-08-02 con `internal/mcp/tools.go`: il diff era di 191 righe invece di 9, perché il commit del giorno prima non era mai arrivato sul branch.
- Rifare la verifica di deriva solo all'inizio della sessione → i file toccati nei giri successivi non sono coperti.
- Riformattare un file che `gofmt -l` segnala nel publish tree senza controllare se lo era già: sui generati l'ordine degli import cambia con il module path, e il riordino finisce nel diff del fix.
- Committare `registry.json` o `cli-skills/pp-*/SKILL.md` insieme ai fix → li rigenera la CI.
- Copiare i file Go senza riscrivere gli import, o senza ricompilare nel publish tree.
- Rispondere con un solo commento riassuntivo invece che thread per thread.
- Rispondere prima del push, con "fixed in \<sha\>" che punta a un commit non ancora sul branch.
- Correggere qualcosa direttamente nel publish repo senza riportarlo in A: al reprint successivo la correzione sparisce.
- Scrivere in italiano verso `printing-press-library`: commit, PR, issue e commenti lì vanno in inglese (l'output della CLI e i suoi messaggi d'errore restano in italiano).
