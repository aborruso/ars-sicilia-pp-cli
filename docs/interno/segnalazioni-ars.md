# Casi da segnalare all'ARS

Errori del portale dati.ars.sicilia.it trovati lavorando alla CLI. Per ognuno: cosa vede chi naviga, il link per riprodurlo, una controprova sana. Stato al 2027-01-01: niente ancora segnalato.

Indice: schede che non si aprono, date di presentazione discordanti, firme decadute nell'indice, ddl doppio, errori restituiti come risposta valida.

## Schede che non si aprono

Interrogazioni XVIII n. 1024, 1025, 1027, 1059, 1060. Dalla maschera di ricerca, dall'elenco e dal link diretto la pagina resta su «Caricamento in corso...». L'atto è nell'indice: la ricerca trova la 1060 anche per assessorato e per parole del testo. Nella stessa zona 109 schede su 114 si aprono; su altre 186 lette a campione nessuna in errore.

- In errore: https://dati.ars.sicilia.it/icaro/default.jsp?icaDB=233&icaQuery=%2818.LEGISL+E+1060.NUMORD%29
- Sana: https://dati.ars.sicilia.it/icaro/default.jsp?icaDB=233&icaQuery=%2818.LEGISL+E+1061.NUMORD%29
- Sotto: `doc233-1.jsp` rimanda (302) a `error.jsp`, «Si è verificato un errore durante l'esecuzione di un'operazione con il Server».

Richiesta: ripristinare le cinque schede e controllare se ce ne sono altre.

## Date di presentazione discordanti

La data nel campo e quella di «Presentazione» o «Deposito» nell'iter hanno giorno e mese uguali e anno diverso. Chi filtra per anno non trova gli atti con il campo sbagliato.

- Campo sbagliato, interrogazione XVIII n. 140 (campo 23.01.22, iter 23 gen 2023). Cercata nel 2023 non esiste: https://dati.ars.sicilia.it/icaro/default.jsp?icaDB=233&icaQuery=%2818.LEGISL+E+140.NUMORD+E+230101%2F231231.DATPRE%29 . Nel 2022 esce: https://dati.ars.sicilia.it/icaro/default.jsp?icaDB=233&icaQuery=%2818.LEGISL+E+140.NUMORD+E+220101%2F221231.DATPRE%29
- Iter sbagliato, interrogazione XVIII n. 813 (campo 17.01.24, iter 17 gen 2023, trasmessa al governo il 13 feb 2024).

Elenco completo: `segnalazioni-ars-date.csv`, 116 atti, ognuno con le due date, il passaggio successivo dell'iter e il link. Cercati gli atti con iter dal 2008 al 2026, schede aperte una per una il 2027-01-01.

| Archivio | Legislature | Atti |
|---|---|---|
| Interrogazioni | 15, 16, 17, 18 | 59 |
| Mozioni | 16, 17, 18 | 37 |
| Interpellanze | 16, 17, 18 | 15 |
| Ordini del giorno | 13, 15 | 3 |
| Risoluzioni | 18 | 2 |

In 114 casi giorno e mese coincidono. Dai passaggi successivi sembra sbagliato l'iter in 80 casi e il campo data in 34; in 2 non si può dire. È una deduzione, non una verifica sugli atti originali. I ddl restano fuori perché il loro iter non riporta la presentazione: sospetto il XVIII n. 283 (campo 13.02.22, primo passaggio 21 feb 2023). Il caso più vistoso è l'interrogazione XV n. 579, registrata al 24 aprile 2049.

Richiesta: correggere l'anno.

## Firme decadute nell'indice

Mozione XVII n. 45: l'elenco riporta ancora De Luca Cateno, la scheda no, e l'iter segna «06 nov 2018 Annuncio Aula decadenza firma». La ricerca per firmatario continua a trovarla.

- https://dati.ars.sicilia.it/icaro/default.jsp?icaDB=235&icaQuery=%28%28De+Luca+Cateno%29.FIRMAT+E+17.LEGISL%29

Richiesta: aggiornare l'indice dei firmatari, o dire nella guida che comprende le firme decadute. Può essere una scelta voluta.

## Ddl doppio

Ddl XVIII n. 1093: due schede con lo stesso testo (docno 9423 e 9434); solo la 9434 ha il parere assegnato alla Commissione QUARTA l'08/04/2026.

- https://dati.ars.sicilia.it/icaro/default.jsp?icaDB=221&icaQuery=%2818.LEGISL+E+1093.NUMDDL%29

Richiesta: togliere la scheda non aggiornata.

## Errori restituiti come risposta valida

`error.jsp` risponde con codice HTTP 200 invece di un codice d'errore, quindi un programma non distingue una scheda da un guasto. Chi naviga vede solo un caricamento che non finisce.

Richiesta: rispondere 500 e mostrare il messaggio nella pagina.
