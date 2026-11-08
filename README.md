# Heat Button

Lite Windows-program som ligger i systemkurven og snakker med en Prusa MK4S over PrusaLink. Det viser status, temperatur og fremdrift, og kan starte forvarming, slå av varmen, pause eller avbryte en jobb.

PrusaLink har ikke et kall for å sette temperatur. Forvarming og avslåing skjer ved å laste opp en kort gcode og starte den. En USB-pinne må sitte i skriveren.

## Kom i gang

1. Kopier `settings.example.ini` til `settings.ini` ved siden av `preheat.exe`.
2. Fyll inn passordet fra skriveren: Innstillinger → Nettverk → PrusaLink. Brukernavnet er vanligvis `maker`.
3. Start `preheat.exe`.

`settings.ini` inneholder passord og er ikke med i git.

## Bruk

Klikk ikonet ved klokken.

| Farge | Betydning |
| --- | --- |
| Grønn | Klar |
| Oransje | Varmer |
| Rød | Holder temperatur |
| Blå | Printer, med fremdriftsring |
| Gul | Pause |
| Lys blå | Avkjøling |
| Grå | Ingen kontakt |

Menyen har forvarming, avslåing av varme, pause, fortsett, avbryt jobb og en lenke til PrusaLink-siden. Forvarming og avslåing er bare tilgjengelig når skriveren er ledig. Hold musepekeren over ikonet for å se status.

Temperaturene for forvarming står i `settings.ini` (`nozzle` og `bed`). `timer_minutes` er hvor lenge varmen blir stående på.

## Bygg lokalt

[Go](https://go.dev/dl/) må være installert.

```bat
build.bat
```

Det lager `preheat.exe` i rotmappa, uten konsollvindu. Tester:

```bat
go test ./...
```

## GitHub Actions

`.github/workflows/windows.yml` kjører testene og bygger `preheat.exe` på `windows-latest` ved push, pull request og manuell kjøring. Den ferdige fila lastes opp som artefakten `preheat-windows`.

## Mapper

| Mappe | Innhold |
| --- | --- |
| `cmd/preheat` | Oppstart |
| `internal/config` | Lesing av `settings.ini` |
| `internal/prusalink` | PrusaLink: digest-innlogging, status, jobb og gcode |
| `internal/tray` | Systemkurv, ikon og meny |
