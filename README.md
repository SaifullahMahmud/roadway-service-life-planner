# Roadway Service Life Planner

**Predict when Interstate and NHS pavements reach FHWA Poor condition and when lane lines stop meeting a retroreflectivity target, then find the least-cost schedule of pavement treatments and restriping that keeps both in service.**

**Use it now:** https://saifullahmahmud.github.io/roadway-service-life-planner/

It runs in any modern browser on a computer or phone. Nothing to install.

> Status: research prototype, v1.0.0. All deterioration rates and unit costs are uncalibrated defaults. Calibrate them with your agency's data before using results for programming decisions.

---

## Why this exists

State DOTs report pavement condition on the Interstate System and the non-Interstate National Highway System under 23 CFR Part 490. Interstate pavement in Poor condition may not exceed 5.0% of lane-miles (23 CFR 490.315). Separately, MUTCD 11th Edition Section 3A.05 requires agencies to have a method for keeping longitudinal pavement markings at or above 50 mcd/m²/lx on roads with speed limits of 35 mph or more, and recommends 100 mcd/m²/lx at 70 mph or more. Automated vehicles that rely on camera-based lane keeping may need lines brighter than these minimums.

Agencies usually plan pavement work and restriping separately. This tool plans them together. Surface treatments that cover the lines restripe them in the same contract, so the two schedules share costs instead of duplicating them.

## Features

- **Section analysis**
  - Rates IRI, cracking, and rutting (asphalt) or faulting (JPCP) on the FHWA Good / Fair / Poor scale.
  - Applies the federal overall-rating rule. CRCP uses IRI and cracking only.
  - Shows the years until the section turns Poor with no work, and which metric drives it.
  - Shows the years until lane-line retroreflectivity (R<sub>L</sub>) falls below the target.
  - Produces an optimized year-by-year schedule with the reason for each action and its cost.
  - Shows a year-by-year rating strip, with no work and with the plan.
  - Compares against a reactive schedule: rehab just before Poor, restripe only when lines fail.
- **Network analysis**
  - Paste a CSV of sections.
  - Sections are ranked by time to failure.
  - Reports lane-mile percent Good and Poor for Interstate and non-Interstate NHS at years 0, 2 and 4, with and without the plan.
  - Checks Interstate Poor lane-miles against the 5% minimum.
  - Copies results as CSV.
- **Editable treatment library** for asphalt and concrete: IRI window, maximum cracking, effect, and cost per lane-mile.
- **Runs in the browser.** No account, and no data leaves the device.

## Using it

1. Choose the system (Interstate or non-Interstate NHS) and the surface type.
2. Enter traffic (AADT, % trucks), lanes, length, speed limit, freeze-thaw exposure and drainage.
3. Enter current condition: IRI (in/mi), cracking (%), rutting or faulting (in), marking material and current R<sub>L</sub>.
4. Set the AV target R<sub>L</sub>. The tool uses whichever is higher, your target or the MUTCD value for the speed limit.
5. Read the schedule, the rating strip and the comparison with the reactive schedule.
6. For a network, paste rows in the format below and choose **Run network**.

### Network CSV format

One section per line, with a header row:

```
id,system,length_mi,lanes,aadt,truck_pct,surface,climate,drainage,speed,iri,cracking_pct,rut_or_fault_in,marking,current_RL
```

| Column | Values |
|---|---|
| system | `int` (Interstate) or `nhs` (non-Interstate NHS) |
| surface | `hma`, `comp`, `jpcp`, `crcp` |
| climate | `mild`, `mod`, `sev` (freeze-thaw exposure) |
| drainage | `good`, `fair`, `poor` |
| rut_or_fault_in | rutting for asphalt, faulting for JPCP, ignored for CRCP |
| marking | `paint`, `thermo`, `epoxy`, `tape` |
| current_RL | mcd/m²/lx |

A sample file is in [`data/sample_network.csv`](data/sample_network.csv). It is made-up data, not real routes.

## How it works

Full details are in [`docs/METHOD.md`](docs/METHOD.md). In short:

- **Pavement deterioration.**
  - IRI grows exponentially with effective age.
  - Cracking follows a first-order growth model.
  - Rutting and faulting grow linearly.
  - Rates scale with trucks per lane, freeze-thaw, drainage and surface type.
- **Treatments.**
  - Preservation treatments (crack sealing, micro-surfacing, joint resealing, diamond grinding, dowel bar retrofit) roll back effective age. Each is allowed only inside its condition window, and repeats lose effect.
  - Rehabilitation (overlays, reconstruction) starts a new surface with its own deterioration rate.
- **Markings.** Retroreflectivity decays exponentially, with a rate set by material, traffic per lane and snowplow exposure.
- **Optimization.**
  - A dynamic program runs over surface generation, effective age, preservation count and R<sub>L</sub>.
  - It minimizes present-value cost while keeping the section out of Poor and the lines above target every year.
  - Life-cycle cost includes a charge for service life used up by the end of the horizon, so a plan cannot look cheap by leaving a worn-out road behind.

## Calibration

Replace the defaults before relying on results:

| Parameter | Suggested source |
|---|---|
| IRI, cracking, rutting and faulting rates | FHWA LTPP InfoPave; your state's HPMS submittal and pavement management data |
| Marking decay by material | NTPEP pavement marking test decks; your mobile retroreflectometer data |
| Treatment effects and windows | State pavement preservation guidance and before/after condition data |
| Unit costs | Your DOT's recent bid tabulations |

Treatment costs and effects can be edited in the page. Deterioration and marking coefficients are in the `model()` and `LIB` / `MAT` objects near the top of the script in `web/index.html`.

## Repository layout

```
web/index.html          The whole app: HTML, CSS and JavaScript, no build step
data/                   Sample network CSV
docs/METHOD.md          Model equations, assumptions and limits
.github/workflows/      Publishes web/ to GitHub Pages on every push to main
```

To run it locally, open `web/index.html` in a browser. Every push to `main` updates the live site.

## Roadmap

- Fit default rates to LTPP and NTPEP data and ship calibrated presets by climate region.
- Budget-constrained network optimization: best use of a fixed annual budget across sections.
- Bridge deck and joint condition alongside pavement.
- Import of HPMS-format files.

## Citing

If you use this tool in research, cite it using [`CITATION.cff`](CITATION.cff). GitHub shows a **Cite this repository** button for it.

## Disclaimer

This is a planning aid for research and screening. It is not a design tool and does not replace engineering judgment, agency pavement design procedures or the MUTCD. Default values are illustrative.

## License

[MIT](LICENSE) © 2026 Saifullah Mahmud
