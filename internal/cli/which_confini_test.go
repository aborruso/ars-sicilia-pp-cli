package cli

import "testing"

func TestWhichNonAggancaInMezzoAllaParola(t *testing.T) {
	// `which "chi"` prendeva 2 punti da «ri*chi*esti» nella descrizione di
	// `commissione dossier` e 1 da «cross-ar*chi*vio» nel gruppo, e usciva un
	// comando a score 3 — presentato con la stessa confidenza dei match veri.
	if got := rankWhich(whichIndex, "chi", 3); len(got) != 0 {
		t.Errorf("«chi» aggancia ancora %d voci: %v", len(got), primiComandi(got))
	}
	for _, q := range []string{"chi era assente alla seduta", "chi ha parlato di rifiuti in aula", "novità degli ultimi sette giorni"} {
		if got := rankWhich(whichIndex, q, 3); len(got) != 0 {
			t.Errorf("%q aggancia %v: la CLI non ha questa capacità, un match qui è un falso positivo", q, primiComandi(got))
		}
	}
}

func TestWhichReggeLaMorfologiaItaliana(t *testing.T) {
	// Il match resta per prefisso: l'indice scrive «disegno di legge» e
	// «commissione», le domande arrivano al plurale. Sotto le quattro lettere
	// serve invece la parola intera.
	if !contieneParole("cronologia completa di un disegno di legge", "disegni di legge") {
		t.Error("«disegni di legge» non aggancia più «disegno di legge»")
	}
	if !contienePrefissoDiParola("lavori di commissione", "commissioni") {
		t.Error("«commissioni» non aggancia più «commissione»")
	}
	if contieneParole("cronologia completa di un disegno di legge", "disegni di regolamento") {
		t.Error("una sequenza che nel testo non c'è viene agganciata lo stesso")
	}
	// E le domande vere continuano a risolvere.
	casi := map[string]string{
		"iter di un disegno di legge":                    "ddl iter",
		"vista completa su una commissione":              "commissione dossier",
		"atti firmati o pronunciati da un deputato":      "deputato profilo",
		"disegni di legge che si sono mossi nel periodo": "ddl drift",
	}
	for q, want := range casi {
		got := rankWhich(whichIndex, q, 3)
		trovato := false
		for _, m := range got {
			if m.Entry.Command == want {
				trovato = true
			}
		}
		if !trovato {
			t.Errorf("%q non aggancia %q (tutti: %v)", q, want, primiComandi(got))
		}
	}
}

func TestWhichTokenCortiSoloParolaIntera(t *testing.T) {
	// Un token sotto le quattro lettere deve corrispondere a una parola
	// intera: «un», «in», «chi» aggancerebbero mezzo indice per prefisso.
	if contienePrefissoDiParola("cross-archivio", "chi") {
		t.Error("«chi» aggancia «archivio»")
	}
	if !contienePrefissoDiParola("stato e monitoraggio", "stato") {
		t.Error("«stato» non aggancia più «stato»")
	}
	if !contienePrefissoDiParola("disegni di legge presentati", "disegn") {
		t.Error("il match per prefisso non funziona più")
	}
}

func primiComandi(m []whichMatch) []string {
	out := make([]string, 0, len(m))
	for _, x := range m {
		out = append(out, x.Entry.Command)
	}
	return out
}
