# Method

This document describes the models in `web/index.html`, version 1.0.0. Symbols match the code.

## 1. Condition ratings

Section ratings follow 23 CFR 490.313.

| Metric | Good | Fair | Poor |
|---|---|---|---|
| IRI (in/mi), all surfaces | < 95 | 95 to 170 | > 170 |
| Cracking (%), asphalt and composite | < 5 | 5 to 20 | > 20 |
| Cracking (%), JPCP | < 5 | 5 to 15 | > 15 |
| Cracking (%), CRCP | < 5 | 5 to 10 | > 10 |
| Rutting (in), asphalt | < 0.20 | 0.20 to 0.40 | > 0.40 |
| Faulting (in), JPCP | < 0.10 | 0.10 to 0.15 | > 0.15 |

Overall rating:

- **Asphalt and JPCP:** Good when IRI, cracking and rutting or faulting are all Good. Poor when two or more are Poor. Fair otherwise.
- **CRCP:** Good when IRI and cracking are both Good. Poor when both are Poor. Fair otherwise.

The user chooses the service limit: "FHWA overall Poor", or the stricter "any metric Poor".

Network measures are lane-mile weighted (length × through lanes), reported separately for the Interstate and the non-Interstate NHS. The Interstate check compares Poor lane-miles with the 5.0% minimum in 23 CFR 490.315.

## 2. Pavement deterioration

Let A be effective age in years. Trucks per lane: `T = AADT × %trucks / lanes`.

Traffic factor: `f_T = 0.7 + 0.3 log10(1 + T/20)`

Environment factor: `f_E = f_climate × f_drainage`, with:

- climate: mild 0.85, moderate 1.0, severe 1.2
- drainage: good 0.9, fair 1.0, poor 1.25

| Rate | Formula | Default surface factors |
|---|---|---|
| IRI growth r | `0.045 f_T s_r f_E` | s_r: HMA 1.0, composite 0.9, JPCP 0.7, CRCP 0.6 |
| Cracking growth r_c | `0.10 f_T s_c f_E` | s_c: HMA 1.0, composite 1.15, JPCP 0.5, CRCP 0.35 |
| Cracking initiation g₀ (%/yr) | 0.4 asphalt, 0.15 concrete | |
| Rutting g_r (in/yr) | `0.012 f_T` | |
| Faulting g_f (in/yr) | `0.004 f_T f_drainage` | |

The condition of generation g (existing surface or a rehab type) at age A:

```
IRI(A) = IRI₀ · exp(r · m · A)
C(A)   = (C₀ + g₀/r_c') · exp(r_c' · A) − g₀/r_c'     where r_c' = r_c · m
X(A)   = X₀ + g · m · A                               (rutting or faulting)
```

m is the rate multiplier of the generation: 1.0 for the existing surface, and set per rehab type. For example, a thin overlay is 1.25 because of reflective cracking.

## 3. Treatments

| Type | Effect |
|---|---|
| Preservation ("rolls back") | `A ← A − v · 0.6ⁿ`, where n is the number of preservation treatments since the last rehab (at most 3). |
| Rehabilitation ("new surface") | Switches to a new generation at A = 0, with IRI₀ = v, C₀ = 0 and X₀ = 0.05 in (rut) or 0.02 in (fault). |

Preservation treatments must be at least two years apart. Each treatment is allowed only when IRI is inside its window and cracking is at or below its limit. Treatments marked as covering the lines include a full restripe in the same contract.

## 4. Pavement markings

```
R_L(t) = R₀ · exp(−k t)
k = k_material · (0.7 + 0.25 log10(1 + AADT/lanes/500)) · f_snow
```

f_snow: mild 1.0, moderate 1.1, severe 1.3.

| Material | R₀ (mcd/m²/lx) | k_material (/yr) | Default cost ($/lane-mi) |
|---|---|---|---|
| Waterborne paint | 275 | 0.45 | 1,500 |
| Thermoplastic | 400 | 0.18 | 6,000 |
| Epoxy | 320 | 0.15 | 5,500 |
| Preformed tape | 500 | 0.12 | 14,000 |

The target used is `max(AV target, MUTCD value)`. The MUTCD value is 100 at 70 mph and above, 50 at 35 mph and above, and none below that (MUTCD 11th Edition, Section 3A.05).

## 5. Optimization

State: (generation g, effective age A on a 0.5-year grid from −10 to 40, preservation count n, years since the last preservation treatment, R_L on a 10-unit grid).

Each year the program picks one pavement action (none or one eligible treatment) and, if that action does not cover the lines, whether to restripe. Then one year of deterioration is applied. A transition is infeasible if the section reaches the service limit or R_L falls below target at year end.

Backward recursion:

```
V_t(s) = min over actions [ cost(s, a) + δ · V_{t+1}(s') ],     δ = 1 / (1 + discount rate)
V_H(s) = 0.6 · C_rehab · lane-miles · φ(s) + C_stripe · lane-miles · ψ(s)
```

- φ is the share of pavement service life used up: the largest of the IRI, cracking and rutting or faulting ratios between new-surface and Poor values.
- ψ is the share of marking life used up.

The terminal charge means neither the optimized plan nor the baseline gains by leaving a worn section at the end of the horizon.

The reactive baseline does the main rehab (mill and overlay, or unbonded overlay for concrete) in the year before the section would turn Poor, and restripes only when the lines would fall below target.

## 6. Limits

- Every coefficient above is an illustrative default, not a calibrated value.
- Deterioration is deterministic. There is no variability or uncertainty band.
- Preservation acts on a single effective age, so it slows all distresses together.
- Network results are a sum of independent section optima with no budget constraint.
- Bridges, shoulders and ramps are not modeled.
