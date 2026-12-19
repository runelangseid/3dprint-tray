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

Pushover er valgfritt. Fyll inn `pushover_user` og `pushover_token` for varsel når en print er ferdig, og et høyere prioritert varsel når skriveren trenger deg, har feil, eller pauser med en melding. Forvarming og avslåing varsler ikke. En tilstand som allerede gjelder når programmet starter, sendes ikke på nytt, men en print som blir ferdig etterpå gjør det. Menyen har «Test Pushover» når nøklene er satt. Brukernøkkelen står på [pushover.net](https://pushover.net/), og app-nøkkelen lages under Your Applications.

Home Assistant er valgfritt. Fyll inn `ha_url`, `ha_token` og `ha_switch` for å slå strømmen av og på fra menyen. Nøkkelen lages i Home Assistant under profilen, Sikkerhet, Langlevde tilgangsnøkler. `ha_switch` er entity-id for strømbryteren. «Slå på printer» vises når skriveren ikke svarer, og programmet venter til PrusaLink er oppe. «Slå av printer» kutter strømmen med en gang når skriveren er på. Valget er utilgjengelig når skriveren er av, og mens en jobb pågår.

## Installer

Dobbeltklikk `install.bat`. Den bygger programmet, kopierer `preheat.exe` til `C:\Program Files\Heat Button` og legger en snarvei i oppstarten. Windows ber om administrator for kopieringen. Selve appen starter uten administrator.

Innstillingene kopieres til `%APPDATA%\Heat Button\settings.ini`. Kjør `install.bat` på nytt etter at du har endret `settings.ini` i denne mappa. `install.bat -Uninstall` fjerner programmet og snarveiene, og lar innstillingene ligge.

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
| `internal/alert` | Når et Pushover-varsel skal sendes |
| `internal/pushover` | Kall mot Pushover |
| `internal/homeassistant` | Slår strømbryteren i Home Assistant av og på |
| `internal/tray` | Systemkurv, ikon og meny |
