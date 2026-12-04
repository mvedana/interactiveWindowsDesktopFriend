# Interactive Windows Desktop Friend

Due personaggi portatili per Windows x64, **DesktopCat** e **DesktopCompanion**. Usano lo stesso motore in `internal/pet` e vengono compilati in due eseguibili separati.

## Download per Windows x64

- [Scarica DesktopCat (.exe)](https://github.com/mvedana/interactiveWindowsDesktopFriend/releases/download/v1.0.0/DesktopCat-Windows-x64.exe) con gli sprite del gatto.
- [Scarica DesktopCompanion (.exe)](https://github.com/mvedana/interactiveWindowsDesktopFriend/releases/download/v1.0.0/DesktopCompanion-Windows-x64.exe) con il personaggio neutro, senza sprite privati.

Per avviarli basta un doppio clic, senza installazione. [Vedi la release v1.0.0 su GitHub](https://github.com/mvedana/interactiveWindowsDesktopFriend/releases/tag/v1.0.0).

### Sbloccare un eseguibile scaricato

Verifica di aver scaricato il file `.exe` dai link di questa pagina.

1. In Esplora file, fai clic destro sul file scaricato e scegli **Proprietà**.
2. Nella scheda **Generale**, in basso, seleziona **Annulla blocco** se la casella è presente.
3. Premi **Applica**, poi **OK**, e apri il file con un doppio clic.

Questo passaggio rimuove il blocco del singolo file. [Documentazione Microsoft sullo sblocco dei file](https://learn.microsoft.com/it-it/powershell/module/microsoft.powershell.utility/unblock-file#note).

Se all’avvio compare l’avviso di SmartScreen **Windows ha protetto il PC**, fai clic su **Ulteriori informazioni** e poi su **Esegui comunque**, se il pulsante è disponibile e hai verificato l’origine del file. Su un PC gestito da un’organizzazione l’opzione può essere disabilitata. [Documentazione Microsoft su SmartScreen](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation#what-to-expect-when-you-publish-a-new-app).

## DesktopCat in azione

Le due schermate sono ricostruzioni su un desktop fittizio, con gli sprite del gatto e i comandi del menu in italiano.

![DesktopCat cammina sul bordo superiore di una finestra di esempio.](docs/images/desktopcat-finestra.png)

*Trascina il gatto sul bordo superiore di una finestra per farlo camminare lì.*

![Menu di DesktopCat con pausa, dimensioni e opzioni di movimento.](docs/images/desktopcat-menu.png)

*Fai clic destro sul gatto o sulla sua icona vicino all’orologio per aprire il menu.*

## Scaricare e compilare

1. Su GitHub apri **Code → Download ZIP**, poi estrai il progetto. Se usi Git, puoi scaricarlo anche così:

   ```powershell
   git clone https://github.com/mvedana/interactiveWindowsDesktopFriend.git
   cd interactiveWindowsDesktopFriend
   ```

2. Installa [Go](https://go.dev/dl/) 1.23 o successivo e apri PowerShell nella cartella del progetto.
3. Esegui `.\build.ps1`. I file `DesktopCat-Windows-x64.exe` e `DesktopCompanion-Windows-x64.exe` vengono creati nella cartella `dist`.
4. Chiudi le versioni già aperte dal menu vicino all’orologio prima di avviare i nuovi file.

DesktopCat include i suoi sprite. DesktopCompanion usa un personaggio neutro disegnato dal programma e può essere compilato anche con sprite locali.

## Gli sprite del gatto

La tavola mostra i 32 fotogrammi organizzati in otto azioni. Ogni azione ha quattro PNG trasparenti da 224 × 224 pixel, numerati da `_0` a `_3`. La griglia serve a far vedere la trasparenza.

![I 32 sprite di DesktopCat per riposo, camminata, corsa, posa da seduto, sonno, salto, stiracchiamento e gioco.](docs/images/desktopcat-sprite.png)

[Apri i PNG originali nella cartella degli sprite](cmd/desktopcat/frames).

## Aggiungere gli sprite locali di DesktopCompanion

1. Crea la cartella `cmd/desktopcompanion/local-sprites`.
2. Copia nella cartella i **32 PNG con sfondo trasparente**. Se parti dallo ZIP dei sorgenti di DesktopCompanion, copia i file **dentro** la sua cartella `frames` direttamente in `local-sprites`.
3. Usa quattro fotogrammi (`_0`–`_3`) per ognuna delle azioni `idle`, `walk`, `run`, `sit`, `sleep`, `jump`, `stretch` e `play`. Per esempio `idle_0.png`, `idle_1.png`, `idle_2.png` e `idle_3.png`. Gli sprite originali di Companion sono quadrati da 256 × 256 pixel.
4. Esegui `.\build.ps1 -SpriteCompanionLocali`. Il file `dist/DesktopCompanion-Privato-Windows-x64.exe` incorpora le immagini e puoi spostarlo senza portare con te la cartella degli sprite.

Git ignora la cartella degli sprite locali e quella degli eseguibili. Se gli sprite raffigurano una persona, tieni in locale anche l’eseguibile privato, perché contiene le immagini.

Per sostituire gli sprite del gatto, usa gli stessi nomi in `cmd/desktopcat/frames`. Gli sprite inclusi sono da 224 × 224 pixel. I file in questa cartella fanno parte del repository.

## Comandi

Fai clic destro sul personaggio o sull’icona vicino all’orologio per aprire il menu in italiano. Puoi cambiare dimensione, mettere in pausa, seguire il puntatore e spostare il personaggio tra schermi. Trascinalo sul bordo superiore di una finestra per farlo camminare lì. Se la finestra si sposta, il personaggio cade verso una finestra sottostante o verso la barra.

Per eseguire i test su Windows, usa `go test ./...` dalla radice.
