# Contributing

Issues and pull requests are welcome, especially:

- Calibrated deterioration rates (IRI, cracking, rutting, faulting) from LTPP, HPMS or state DOT data, with the data source.
- Marking decay rates by material from NTPEP test decks.
- State unit costs for treatments and restriping.

## How the code is laid out

All of the logic lives in `web/index.html`, which is plain HTML, CSS and JavaScript with no build step. The Windows and Android apps package that same file, so change it there only.

Please keep pull requests small and describe how you checked the change, for example the section inputs you used and the schedule you got before and after.
