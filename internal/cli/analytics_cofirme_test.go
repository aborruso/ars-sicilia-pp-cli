package cli

import "testing"

// L'espressione è il cuore della funzione: se cambia, la classifica cambia senza
// che nulla fallisca. Questa è la forma pubblicata dal sito istituzionale dietro
// i propri contatori, e verificata contro di essi (Cracolici 302, Catanzaro 306).
func TestCofirmaExpr(t *testing.T) {
	got := cofirmaExpr(18, "Cracolici Antonino")
	want := "(18.LEGISL E ((Cracolici Antonino.FIRMAT) NOT (1 ADJ Cracolici Antonino).FIRMAT))"
	if got != want {
		t.Errorf("cofirmaExpr:\n  ottenuto %s\n  atteso   %s", got, want)
	}
	// La legislatura entra nell'espressione: una classifica della XVII che
	// interrogasse la XVIII sarebbe sbagliata senza dare errore.
	if e := cofirmaExpr(17, "Tizio Caio"); e[1:3] != "17" {
		t.Errorf("la legislatura non finisce nell'espressione: %s", e)
	}
}
