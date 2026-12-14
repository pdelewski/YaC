# Poland 1921 — Design & Implementation Plan

A turn-based, alternate-history grand strategy game. The player leads the Second
Polish Republic from 1921 and tests what the country *could* have done:
modernise the economy, invest in science (up to nuclear weapons), rearm, or
re-align — with France and Britain, with Germany against the USSR, or with the
USSR against Germany.

The game reuses the YaC engine (Go server, canvas renderer, save/load, UI
framework, pipelined orders) but has its own game model. The original
Civilization-like mode keeps working unchanged.

---

## 1. Design pillars

1. **Constraints are the game.** Poland in 1921 is poor, agrarian, stitched from
   three partitions (three legal systems, three railway systems), hit by
   hyperinflation, between two hostile powers. Every path is possible, every
   path costs something.
2. **Plausible, not scripted.** History provides the *baseline* (Locarno, the
   Great Depression, Hitler, Munich, fission in 1938). Player decisions bend it;
   other powers react rather than follow a script.
3. **Strategic first.** Economy, science and diplomacy are the core loop.
   War is where those decisions are tested, not a separate game.
4. **Explainable numbers.** Every figure on screen can be traced to a cause
   (tooltips / monthly report). No black boxes.
5. **Data-driven.** Nations, provinces, technologies, events and agreement
   templates live in data, so scenarios can be tuned without code changes.

## 2. Decisions taken (defaults, can be revisited)

| Question | Decision |
|---|---|
| Turn length | 1 month in peace (≈220 turns 1921→1939); war may switch to 1 week |
| Time span | Starts January 1921; open-ended — the game continues as long as Poland survives (no fixed end date; technology tree extends past 1950) |
| Map | **The whole world**, real geography. Europe at full detail (fronts are fought there); other continents at coarser resolution. Every major power is a full actor on the map |
| Depth | Between Civilization and Hearts of Iron: national budget + provinces, ~60–80 technologies (more as the timeline extends), divisions (not battalions) |
| Internal politics | **Full**: parties and government, elections and coups, minorities (Ukrainians, Jews, Belarusians, Germans — about a third of the population), regions from the three partitions, the army's political role, public opinion |
| Playable nation | Poland only (other nations AI) |
| Currency | All money in *mln zł at constant 1927 prices*; real-world inflation is modelled as a separate index |

## 3. Core systems

### 3.1 Time & turns
- Turn = month. Phases per turn: player decisions → resolve agreements & AI
  diplomacy → economy tick → research tick → events → monthly report.
- Year-end: annual summary, budget review, AI nations re-plan.

### 3.2 Economy (national level, v1)
Production function per nation:

```
GDP = A · K^0.35 · (L · H)^0.65 · tradeFactor · cycleFactor · inflationPenalty
```

- **K – capital stock** (industry, mines, power). Grows with domestic savings,
  state industrial investment, foreign loans/concessions; depreciates.
- **L – labour** (population · participation); population grows ~1.5%/yr.
- **H – human capital** (education index). Grows with education spending, slowly.
- **A – productivity**: technology, infrastructure (railways, ports, power grid),
  administrative integration of the partitions.
- **tradeFactor**: from trade agreements and market access (customs war with
  Germany hurts; Gdynia port helps).
- **cycleFactor**: world business cycle (boom of the late 1920s, the Depression).

**State budget** (monthly):
- Revenue = GDP · tax rate · collection efficiency (+ monopolies, customs).
- Spending lines set by the player as shares of the budget: Military,
  Industry (state investment, e.g. COP), Infrastructure, Education & Science,
  Administration & Social (has a floor; cutting it hurts stability).
- Debt service is paid first.
- Deficit → treasury → if empty, money printing (inflation ↑, stability ↓,
  credit rating ↓).
- **Currency reform** decision (Grabski-type): needs a reserve fund and
  stability; ends hyperinflation.

**Indicators:** GDP, GDP per capita, growth, inflation, unemployment (from
cycle), stability, debt/GDP, credit rating (AAA…D), foreign reserves.

**Calibration (December 2026 play test).** A passive Poland (default budget,
currency reform only when it comes by itself) reaches about 930 zł per head
in August 1939, as in history (≈ 950). A strong player (early reform, a
balanced budget at 15–17% tax, investment in railways, schools and industry)
reached 1,725 before the tuning, and the 1,300 zł "economic miracle" in 1935;
after it, about 1,450, crossing 1,300 in 1937 and 1,400 in 1939. The levers:
infrastructure and human capital grow by `share / current level` (each step
costs more than the last), technology productivity ×0.4 (was 0.6), the
industry line adds 0.55 of capital per złoty (was 0.8), and business
confidence stops rising above stability 69. The goal is now 1,400 zł.
Credit rating: after a currency reform, money printing (up to −20) and
creditors collecting from pledged revenue (−10) cost the rating at once;
inflation is capped at 1,000% a year (an occupied country printing against
almost no output showed millions of per cent).

### 3.3 Agreements (economic diplomacy) — first-class feature
The player negotiates with other nations; AI nations also make offers.

| Type | Terms | Effects |
|---|---|---|
| **Loan** | principal, annual interest, term, grace period, conditions | cash now; monthly amortised payments; default → rating crash, relations drop |
| **Trade agreement** | tariff reduction level, duration | GDP trade factor for both; with Germany it prevents/ends the customs war |
| **Concession** | sector (matches, tobacco, mining, electricity), duration, capital invested | foreign capital into K, a share of revenue goes abroad (real case: Swedish match monopoly 1930) |
| **Arms purchase** (phase 3) | equipment, credit | military equipment now, payment later |
| **Technology transfer** (phase 3) | tech, price | research progress / licence production |
| **Non-aggression / Alliance** (phase 4) | duration, obligations | security, relations, war entry |

**Loan conditions** (picked by the lender, accepted or negotiated away):
- *Arms purchases from lender* — part of military budget spent in the lender's
  industry.
- *Financial adviser* — tighter spending cap, stability −, rating +.
- *Collateral: state monopoly revenue* — a share of monopoly revenue pledged.
- *Political concession* (Germany: Danzig/corridor/minorities; USSR: eastern
  policy) — relations with others change, stability −.

**Negotiation:** the player proposes terms; the AI scores the proposal using
relations, the lender's free capital (dries up in the Depression), Poland's
credit rating, strategic interest (France wants a strong Poland vs Germany,
Germany wants revision, the USSR wants a weak buffer) and the offered rate
vs. its required rate. Response: *accept*, *reject* (with reason) or
*counter-offer* (higher rate, shorter term, added condition).

### 3.4 Science & technology
- Research points/month = science spending · human capital · universities.
- Tree in five branches: **Industry**, **Agriculture**, **Infrastructure**,
  **Military**, **Science** (physics, chemistry, cryptology).
- **World-knowledge gates**: some techs cannot be researched before the world
  knows they exist (e.g. nuclear fission — discovered December 1938). Being
  ahead in prerequisites shortens the delay after the gate opens.
- **Nuclear chain**: Modern Physics → Radiochemistry → Nuclear Fission (gate
  1938) → Uranium Enrichment (needs uranium source: trade/concession for
  Czechoslovak Jáchymov ore) → Reactor → Nuclear Weapon. Realistic earliest
  completion ≈1943–44 with all-in investment.
- **Cryptology branch**: Enigma breaking (real Polish strength) → intelligence
  bonuses in diplomacy and war.
- Tech transfer agreements and licences (Bofors, Vickers, Hispano-Suiza) speed
  research or unlock production.

### 3.5 World map & provinces (phase 2)
- Real geography of the whole world: elevation, rivers, coasts rasterised
  from public geodata (e.g. Natural Earth / SRTM) by an offline Go tool into
  the existing tile format. Variable resolution: Europe ~15–20 km per tile,
  the rest of the world coarser (~50–100 km); the renderer loads regions on
  demand (a world map at 15 km would be millions of tiles).
- 1921 political borders drawn as historical data (modern datasets have
  today's borders), with border changes applied by events and wars.
- Overlay of provinces: Polish voivodeships of 1921, regions of other nations
  (finer in Europe, coarser elsewhere).
- Province data: population, minorities, agriculture, industry, resources
  (Silesian coal, Borysław oil, Wieliczka salt), railway density, which
  partition it came from.
- Province-level investments: COP, Gdynia port, railway lines (e.g. the
  Silesia–Gdynia coal trunk line), power plants, fortifications.
- National economy aggregates provinces; losing provinces in war hurts.

### 3.6 Internal politics (phase 4)
- **Government & parties**: Sanation/BBWR, National Democracy (Endecja), PPS
  (socialists), Peasant Party (PSL/SL), Christian Democrats, communists
  (illegal), minority parties. Each has an agenda (budget priorities, land
  reform, minority policy, foreign alignment) and popular support by region.
- **Regime type** evolves: parliamentary democracy ⇄ authoritarian
  (after a coup) ⇄ dictatorship. Regime affects which decisions are possible
  (e.g. raising taxes without parliament) and stability/legitimacy.
- **Elections** (every 4–5 years under democracy): support shaped by economy,
  unemployment, land reform, minority policy, foreign successes/humiliations.
  The winning coalition constrains the budget.
- **Coups & unrest**: low stability + army loyalty → coup risk; strikes,
  peasant strikes (1937), nationalist and communist agitation.
- **Minorities**: loyalty per group, affected by language/school policy,
  land reform in the east, autonomy offers (e.g. Galician autonomy), and by
  outside powers (Germany courts the German minority, the USSR the
  Belarusians/Ukrainians). Low loyalty → unrest, partisans and a fifth column
  in war.
- **Partitions**: three regions with different law, administration and
  infrastructure; integration investments (already in v1 as a national
  index) become regional in phase 2.
- **Policies**: land reform pace, minority policy, education language,
  press freedom, labour law — each with economic and political effects.

### 3.7 Diplomacy & world (phase 5)
- Nations: Poland, Germany, USSR, Czechoslovakia, Lithuania, Latvia, Romania,
  Hungary, Free City of Danzig (+ off-map France, UK, USA, Italy, Sweden).
- Each AI nation has goals (Germany: revise eastern border, rearm; USSR:
  western expansion, industrialise; France: contain Germany), a baseline
  historical trajectory and reaction rules.
- Relations −100…+100, opinion modifiers with decay.
- Pacts, alliances, guarantees, mutual-defence obligations, war declarations.
- Alternative paths: Intermarium bloc, alliance with Germany (cost: Danzig,
  corridor, relations with France/UK), alliance with the USSR (cost:
  eastern territories, political influence, stability).

### 3.8 Events
- Date + condition triggered, with 1–3 choices and explicit effects.
- Baseline v1: Grabski reform window (1923–24), German customs war (1925, if
  no trade agreement), May Coup (1926, stability-based), Wall Street crash
  (Oct 1929), Hitler chancellor (Jan 1933), Munich (Sept 1938, can differ),
  fission (Dec 1938), Molotov–Ribbentrop (Aug 1939, if conditions hold).

### 3.9 Military & war (phases 3 & 6)
- Military budget → equipment stockpiles, trained reserves, officer corps,
  fortifications; doctrine choices.
- Divisions on the map, fronts, supply over the rail network, air superiority,
  river lines; orders via the existing pipelined-orders UI.
- War score focused on *survival time, territory held, losses inflicted,
  forces preserved*.

### 3.10 Victory & evaluation
No single win condition. End-of-game report vs. history: years of
independence kept, GDP per capita relative to 1938 actual, casualties, borders,
alliances, technologies achieved. Optional scenario goals (e.g. "Nuclear
deterrent by 1939", "Survive until 1945 without occupation").

## 4. Architecture

```
cmd/server/main.go           (existing; registers campaign routes too)
internal/campaign/           NEW – game model for Poland 1921
  state.go                   Campaign state, date, turn loop
  nation.go                  Nation, economy indicators
  economy.go                 Monthly economy tick, budget, inflation, rating
  agreements.go              Loans, trade, concessions; payments; defaults
  negotiation.go             AI evaluation, counter-offers, AI-initiated offers
  tech.go                    Tech tree, research, world-knowledge gates
  events.go                  Event engine
  data.go                    1921 scenario data (to be moved to JSON)
  api.go                     REST handlers (/api/campaign/...), mutex-guarded
  *_test.go                  Unit tests for economy, loans, negotiation
web/campaign/                NEW – campaign UI (separate page)
  index.html, campaign.css, campaign.js
docs/POLAND_1921_PLAN.md     this document
```

- REST + JSON for the campaign (turn-based, no need for push in v1); a single
  `sync.Mutex` guards the campaign state.
- Deterministic simulation from a seed (testable, replayable).
- Save/load = JSON of the campaign state.

## 5. Roadmap

| Phase | Content | Playable result |
|---|---|---|
| **1. Economic core** ✅ implemented | Campaign model, monthly turns, budget, inflation, credit rating, loans/trade/concessions with negotiation & AI offers, basic tech tree, baseline events, dashboard UI, tests | Play 1921→1939 as an economic/diplomatic sim; watch GDP, debt, stability, research |
| **2. World map & provinces** ✅ implemented | Geodata import tool (whole world, Europe detailed), 1921 borders, regions/voivodeships, province economy & investments (COP, Gdynia, railways), map view in the campaign UI, all major powers as map nations | Same game, on a real world map with regional decisions |
| **3. Military build-up** ✅ implemented | Equipment, reserves, fortifications, doctrines, arms-purchase & tech-transfer agreements, licence production | Visible "readiness for 1939" |
| **4. Internal politics** ✅ implemented | Parties, government, elections, coups, minorities, regional loyalty, policies | Domestic choices with real trade-offs |
| **5. Diplomacy & AI powers** ✅ implemented | Alliances, pacts, AI nation goals & reactions for every major power, alternative alignments, extended events | Branching history: France / Germany / USSR / Intermarium paths |
| **6. War** ✅ implemented | Divisions on the map, fronts, supply, air, weekly war turns, occupation, peace deals | The 1939 test (or a different war) |
| **7. Beyond 1939** ✅ implemented | Open-ended timeline: post-war order, Cold War-era technologies (jets, missiles, nuclear power), decolonisation events | Play as long as Poland survives |
| **8. Polish & balance** ✅ implemented (first pass) | Tuning vs. historical data, tutorial, end-game report, scenario goals | Release |

## 6. Phase 1 — detailed tasks

1. Campaign state, calendar, nations (Poland + 10 others) with 1921 baseline
   data.
2. Economy tick (production function, budget, deficit/printing, inflation,
   stability, credit rating) + currency-reform decision.
3. Agreements: loan (amortised payments, missed payments, default), trade
   agreement, concession; cancellation.
4. Negotiation: proposal scoring, accept/reject/counter, AI-initiated offers
   with realistic lenders (France, UK, USA, Sweden, Italy; Germany/USSR with
   political strings).
5. Tech tree v1 (~25 techs incl. the nuclear and cryptology chains) with
   world-knowledge gates.
6. Event engine + baseline events (customs war, Depression, Hitler, fission).
7. REST API: new / state / budget / propose / respond / cancel / research /
   decision / end-turn / save / load.
8. Campaign UI: top bar (date, treasury, stability, rating), economy panel
   with budget controls, agreements panel (active / offers / propose form),
   research panel, monthly report & event dialogs, GDP history chart.
9. Unit tests: amortisation maths, default flow, negotiation outcomes,
   deterministic 18-year run (GDP and debt stay in plausible ranges).

## 7. Calibration sources (to verify numbers in phase 8)
- Maddison Project (GDP per capita, Poland 1929 ≈ 1994 GK$).
- Mały Rocznik Statystyczny 1939 (population, budget, production).
- Landau & Tomaszewski, economic history of interwar Poland.
- Historical loans: Stabilisation Loan 1927 ($62M + £2M, US-led, adviser
  Charles Dewey), Swedish match loan 1930 ($32.4M for match monopoly),
  Rambouillet agreement 1936 (2 bn francs French military credit).

## 8. Implementation status (branch `poland-1921`)

### Phase 1

- `internal/campaign/`: model, monthly economy, agreements (loan / trade /
  concession) with conditions, negotiation with counter-offers and AI offers,
  default & collateral mechanics, 33-technology tree with world-knowledge
  gates and the uranium requirement, 20 historical events with choices,
  REST API, save/load (`saves/campaign_*.json`, path-safe).
- `web/campaign/`: dashboard UI — budget sliders, currency reform, offers,
  negotiation form, agreements table, capital-markets table, research tree,
  world table, charts, event dialogs. Linked from the classic start screen.
- Tests (`go test ./internal/campaign`): passive and reformist 1921→1940 runs,
  annuity maths, repayment, default, collateral, negotiation, per-turn talk
  limit, German trade pressure, customs war, fission gate, deterministic
  save/load.

Calibration notes: a passive game grows ~1.7× 1921→1929 (historically
≈1.4×, partly because 1921 output was depressed), loses ~22% in the
Depression and ends 1939 with Germany's military stock ≈8× Poland's. To tune
in phase 8.

### Phase 2 — world map
- `internal/worldmap` + `cmd/mapbuild`: whole-world 0.4°×0.25° grid built from
  public-domain Natural Earth (land, lakes, rivers, regions) and NOAA ETOPO1
  elevation; 1921 borders drawn by hand as overrides; Voronoi provinces;
  16 Polish voivodeships with 1921 census data; ~180 cities with 1921 names.
- Province investments (railway, industry, power, schools, land reform,
  fortifications, port) shown on the canvas map.

### Phase 3 — military
- Formations (infantry … submarines) with cost, upkeep, power and quality
  (technology, doctrine), production queue, reserves, spare equipment,
  doctrines with adaptation time, arms purchases on credit and licences.

### Phase 4 — internal politics
- `politics.go`: seven parties with drifting support (economy, unemployment,
  policies, alignment), elections every 4 years (5 under guided democracy),
  coalition choice after elections, coalition demands with a patience
  counter (broken demands → government falls → early election), regimes
  (democracy / guided democracy / dictatorship) with legitimacy and army
  loyalty, coup risk, province loyalty driven by minorities, literacy and
  minority policy; unrest reduces tax revenue. Policies: land reform,
  minority policy, labour law, press. The May Coup event installs Sanation.
- Foreign-loan payments are now covered by printing money (at a worse rate)
  when the treasury is empty; default happens only in hyperinflation or by
  choice. A passive game no longer defaults in 1921.
- Politics tab in the UI.

### Phase 5 — diplomacy & AI powers
- `diplomacy.go`: treaties (alliance, non-aggression pact, guarantee; an
  alliance can be limited to one aggressor, like the 1921 Polish-Romanian
  one), starting with the French and Romanian alliances. AI powers have
  profiles (claims on Poland, alliance reliability). Hostility comes from
  relations, claims, Nazi ideology and the partition protocol; deterrence is
  Poland's army plus allies weighted by reliability (×5 with a nuclear
  weapon). A hostile, "ready" power whose force exceeds 1.5× deterrence
  builds up war preparations (tension 0–100); at 100 it attacks (phase 6).
- Player actions: diplomatic missions, proposing pacts, alliances and
  guarantees (willingness shown in the UI with reasons), denouncing treaties,
  the Wilno compromise with Lithuania. Alignments: French system, German
  bloc (Anti-Comintern: France leaves), Soviet bloc (transit rights, domestic
  backlash), Intermarium (≥ 3 full alliances in Central Europe).
- AI-AI events: Rapallo, the Axis, Anschluss, Prague and Molotov–Ribbentrop,
  conditional on Poland's choices; annexations are shown on the map.
- Diplomacy tab and a diplomatic map mode (allies, pacts, hostile powers).

### Phase 6 — war
- `war.go`: region graph built from the map (adjacency, terrain defence,
  economic weight). Fronts are the Polish-held regions touching
  enemy-held ones. A month at war is fought as four weekly rounds: enemy
  commitment (reduced by great-power allies tying it down), Polish forces
  per front (mobilised reservists count fully), posture (hold / offensive /
  fighting retreat), terrain, fortifications, and allied neighbours on the
  same front. Losses destroy units; regions change hands; occupation cuts
  the economy; stability falls with casualties.
- Wars start from ultimatums (a power at full war readiness demands
  provinces: give in → cession, refuse → war), from the partition protocol
  (the USSR joins two weeks into a German war), from Operation East (the
  German-alliance path), or from the player declaring war. Allies decide
  whether to honour treaties (reliability, relations); treaties can be
  limited to one aggressor (France and Britain only cover Germany).
- Peace: white peace, peace on the front line, victor's peace; the enemy
  offers peace when exhausted or when it has lost key regions. Annexed
  regions add population and capital; ceded provinces are lost.
- Truce: a power that signs a peace keeps it for three years (`Truce`,
  `truceMonths`): its war readiness does not grow and it sends no
  ultimatum. Barbarossa does not go through Poland while Germany is in a
  truce with it, or while Germany is weaker than Poland's deterrence: it
  attacks the Soviet Union around Poland instead. (Before, a peace with
  Germany in 1941 or later was followed the same month by the same
  ultimatum, and so on without end.)
- Capitulation ends the campaign (game-over screen). Air power and supply
  are abstracted into unit power, terrain and infrastructure for now.
- Calibration: a passive Poland that refuses Germany's demands is attacked
  in September 1939, the Red Army follows in week two, Poland falls within
  about a month; the German-alliance path takes Soviet land.

### Phase 7 — beyond 1939
- `world.go`: wars between AI powers (side strengths, monthly progress,
  attrition, occupation of the losers; remote powers make peace instead).
  They start from Poland's war (great-power allies fight the enemy), from
  Germany turning west in 1940 and Barbarossa in 1941 (through, with or
  against Poland depending on its alignment), and the US entry in December
  1941. A defeated Germany is split into zones, its conquests are freed and
  Poland's war with it ends; a defeated USSR loses its western borderlands.
- Era-dependent AI behaviour: war economies, post-war demobilisation,
  the golden age, Soviet stagnation and collapse; alliance reliability rises
  after 1945 (USA 0.7); nuclear powers (USA 1945, USSR 1949) shift
  deterrence; an American alliance gives a nuclear umbrella.
- 17 post-war events (watch events fire whenever their condition first
  holds): the peace conference (Poland's western lands), the bomb, the UN,
  the iron curtain, the Marshall Plan, NATO, the Soviet bomb, Stalin's death,
  the Common Market, Sputnik, decolonisation, Cuba, the oil shock, the 1980
  strikes, the Soviet collapse, EU enlargement, the pandemic.
- 18 new technologies to the Internet (computers, transistors, missiles,
  thermonuclear weapons, nuclear power, automation …) and four new unit
  types; the world business cycle runs to the 2020s; the demographic
  transition slows population growth.
- The game has no end date: it lasts as long as Poland survives.

### Phase 8 — polish & balance (first pass)
- Military calibration: AI armies rescaled so that in 1939 the Wehrmacht
  facing Poland is about 2.5–3× the mobilised Polish army (it was ~6×);
  France about equal to Germany; deterrence uses mobilisable strength, so a
  Poland that invests in reserves and allies can actually deter Germany.
  Wartime and post-war AI spending rescaled accordingly; era-dependent
  fighting quality (Blitzkrieg until 1943, Red Army recovery from 1942).
  War preparations start at 1.25× superiority. The USSR attacks only with
  the partition protocol, against a Poland already at war, or from 1944.
- Conquest is limited to regions bordering Polish land; peace treaties
  settle each region once (no double annexation); annexed populations
  partly flee.
- `goals.go`: 13 goals (sound money, economic miracle, the Republic
  endures, Intermarium, Polish bomb, deterrence, survive 1939 / the war,
  eastern march, western lands, NATO, rich country, great power); campaign
  report with verdict, score, benchmarks against history, gains and losses.
- UI: Report screen (also on game over), first-time tutorial (10 steps,
  replay with "?"), log colours for war, world and goal entries.
- Passive calibration (seed 3): GDP 16.0k (1921) → 27.6k (1929) →
  23.0k (1933) → 32.3k (1938); Germany attacks in August–September 1939
  and the USSR two weeks later; Poland falls within about six weeks.

### Armies — operational command
- `army.go`: field armies (up to 12) built from the national formations;
  everything not in an army is the garrison, which mans the borders first.
  Reservists are split 60% to the armies (by their size) and 40% to the
  garrison. The war of 1920 leaves three armies (Warsaw, Nowogródek, Poznań).
- Orders: hold (terrain and fortification bonus), fighting retreat, move by
  rail (two provinces a week in wartime, at once in peacetime), attack a
  neighbouring enemy-held province (armies attacking the same province
  combine; allied help adds to the attack). An order takes the army from
  the general staff; "Auto" hands it back.
- Weekly war on the map: the enemy spreads its committed army over the
  provinces facing Poland and picks one or two main thrusts each month
  where Polish defences are thin relative to the target's value; it attacks
  where it has local superiority. The number of breakthroughs a week follows
  its overall superiority (one province a week at 3:1), as in the old
  front model. Armies in a fallen province fall back towards the capital,
  or are destroyed if surrounded; armies cut off from the capital lose 4% a
  week. The government moves if Warsaw falls.
- Week by week: `EndWeek` fights one week with its own dice
  (seed + turn·7919 + (week+1)·104729) and logs it; after the fourth week
  the month closes. `Campaign.Week` counts the weeks already fought; End
  month with Week > 0 fights the rest. With Week = 0 End month is the old
  path (one generator for the month), so recorded walkthroughs are kept.
- Organisation: `Army.Fatigue` (0..100) and `Rested` (quiet weeks).
  A week's assault +12 (+18 more if it fails), defending +8, marching +3;
  replacements give −6 to a supplied army in battle, a quiet week −20 (−5
  cut off). Attack × (1 − 0.5·fatigue) × 1.10 when rested a week; defence
  × (1 − 0.3·fatigue). The general staff does not attack with armies above
  60. Calibration: the German Barbarossa walkthrough keeps its course; the
  careful Polish one lasts to Jul 1941 (was Oct 1940).
- Attack forecast (`ArmyView.Forecasts`): `attackOdds` with the armies
  already ordered to the target, the defence through the map's ±20%
  intelligence noise, the chance of a breakthrough this week, the expected
  loss, the organisation afterwards, the factors and advice.
- Mobile defence (from playtesting: the enemy always struck where no army
  stood, so armies took part in 1–2 of ~140 defensive battles). Armies on
  Hold support an attacked neighbour with `supportShare` (0.5) of their
  defence there, the most dangerous attack first, one battle a week each;
  armies holding next to a province lost this week counter-attack at once
  (hasty: ×0.8 against 0.6 × the attacking force) when the odds are 1.3:1.
  Armies now fight in about 45% of defensive battles; well-placed armies
  keep Poland in the 1940 war about a year longer than none. Defending costs
  4 organisation (support 3) against 6 restored in supply. The enemy's
  attack threshold falls for armies below 60% organisation or cut off;
  the Soviet army is ×1.25 in its winter (non-Polish games). The general
  staff commits armies to a target until 2.2:1 (`enough`). Non-Polish
  games: a great power offers peace for its capital, 35% of its land, or
  20% with its army at 60%, and not more often than every 16 weeks.
- Battle report: `Campaign.Battles` (reset when a month's fighting
  begins) records each assault, defence, landing and airdrop of the week
  with its odds, chance, losses, result and a note on why it went so; the
  dice and the rules are unchanged. `Army.From`/`Moved` keep the army's
  last move (the month's, or the week's when fought week by week) for the
  map's trails; the UI animates counters between positions.
- The general staff commands "auto" armies: it covers the threatened
  provinces (water-filling by threat × value), and follows the front's
  directive: hold the line (counter-attack only to win back Polish land),
  offensive (adjacent armies attack a weak province together), or fighting
  retreat. In peacetime it stations armies facing the most dangerous
  neighbours; new formations reinforce its armies (20% stay as garrison).
- Intelligence on enemy concentrations (±20%) and main thrusts; the map
  shows army counters, enemy forces and attack/move arrows; armies are
  commanded by clicking a counter and then a province.
- Calibration (seed 3): passive Poland falls in September 1939 as before;
  with a Soviet alliance Germany is held and, on the offensive, East
  Prussia is taken.
- The war API routes (`/war/front`, `/war/declare`, `/war/peace`) were
  missing from the router since phase 6 and are now registered.
- Playtest fixes (December 2026):
  - The front report compares like with like: the whole army plus allied
    help against the enemy's committed forces ("enemy 1.1× stronger"). The
    old figure added defensive bonuses and looked favourable while losing.
  - A held position favours the defender (attacker losses 1.2% of the
    defence a week, defender 0.9% of the attack). The garrison weights
    provinces facing an enemy at war 4×, other foreign borders 2×.
  - Germany and the USSR as allies fight mainly on their own front: they
    lower the enemy's commitment and add only 15% of their army to the
    Polish front (it was 40% on top, counted twice).
  - Polish offensives: like the enemy, breakthroughs a week follow overall
    superiority; attacks lose 20% a step beyond Polish land, and provinces
    larger than a voivodeship defend up to 2.5× (√area). When the
    offensive directive is set and the army is 1.2× stronger, the staff
    masses 60% of its armies next to the weakest valuable province.
  - Peace treaties annex only land bordering pre-war Poland; the rest
    goes back. Operation East starts the German-Soviet war at once; if the
    USSR falls, Poland as Germany's co-belligerent gets the Soviet
    borderlands that touch it (Minsk, Kiev, Odessa).
  - "Judgement of the victors": if Germany is defeated while allied with
    Poland, Poland either returns the land taken from the USSR, cuts its
    army by a third and pays reparations, or refuses and faces the USSR
    without the West.
  - Printing money and collateral seizures are reported once (and every
    January), not every month.
- Second round:
  - "Germany attacks France": a French ally may strike Germany while the
    Wehrmacht is in the west, or stay out and lose the alliance. Allies
    actually at war with the enemy pull its forces away in earnest
    (0.25 + relative size, regardless of reliability).
  - Peace: a beaten enemy cedes land only when it is losing (8+ weeks and
    outnumbered or bled), not because it has lost one province; a refused
    offer returns after 8 weeks. A separate peace while allies fight on
    ends those alliances (the offer says so).
  - The enemy keeps 20% of its committed army as a mobile reserve that
    stiffens any province Poland attacks; near parity the front stalls
    (breakthroughs follow (ratio − 0.8)/2.2 a week).
  - With two fronts, the Polish army is split between them by the enemy
    forces on each, in the report and in the combat odds.
  - Russia's depth: AI wars against the USSR progress at half speed.
  - The budget panel projects next month's balance with projects and debt
    service, and says when the treasury runs dry and printing begins.

### Industry — plants, resources, war production
- `industry.go`: twelve plant types built level by level as province
  projects: coal and iron ore mines and oil wells (only where the deposits
  are), power plants, steelworks, refineries, synthetic fuel (technology),
  industrial plants, armament, vehicle & tank and aircraft works, shipyards
  (coast). Each level adds capital and a share of the province's industry.
- Goods: coal, iron ore, crude oil, steel, fuel and electricity, settled
  each month stage by stage (extraction → power → processing →
  manufacturing). Plants without inputs work partially. In peacetime
  shortages are imported and surpluses exported; the budget shows the trade
  compared with 1921 (the 1921 trade is already in the GDP), so the passive
  calibration is unchanged. In wartime the sea is closed: imports only
  through friendly neighbours not at war (Romania; the USSR if friendly),
  exports stop, plants in occupied provinces stand still, and idle
  factories cut output.
- 1921: Upper Silesia (coal, steel), the Dąbrowa basin, Borysław oil,
  Warsaw, Łódź, Cegielski in Poznań, arms works. The COP (1936) adds the
  Stalowa Wola steelworks, Mielec aircraft works and Starachowice arms works.
- Military production: each branch (infantry & artillery, armour, aircraft,
  warships) is limited by its works' capacity; beyond that formations are
  bought abroad at +40%, in wartime only as far as imports reach.
- Fuel: tanks, motorised troops, aircraft and warships burn fuel (2.5× in
  combat); a shortage lowers their quality down to 30%.
- Plants (except mines and wells) can be evacuated to another province:
  three months by rail, 30% of the cost.
- UI: Industry tab (goods, capacity, plants by province, evacuation),
  plants in the province panel, Industry map mode, capacity in the
  production queue, raw-material trade in the budget.

Further balancing ideas: tune the Operation East path (the USSR is
somewhat weak in 1939), give AI powers their own technology, and add
government-in-exile play after capitulation.

### Atomic bombs

- `nuclear.go`: the Nuclear Weapon technology gives the first bomb; more are
  built one at a time from the treasury (300 mln zł, 6 months). A bomb needs a
  bomber squadron. War tab: a strike on an enemy concentration on the front
  (85% of it destroyed) or on the capital (Berlin, Moscow, Prague, Kaunas: 10%
  of the army, GDP −8%, the government collapses).
- Two bombs on one enemy, or one on its capital: unconditional surrender. Its
  wars with others end first (so the peace is not a separate one), then
  Poland takes the borderlands it holds or that border it (not the bombed
  places).
- Every strike: relations −25 with everyone (−35 Britain and the USA, −50 the
  enemy), stability −3; a nuclear enemy (the USA after Trinity, the USSR
  after 1949) strikes back: GDP −15%, stability −25. Bombed regions carry a ☢
  marker on the map. The 1945 Trinity event acknowledges a Polish bomb.

### Free history

- `Campaign.Free` (`POST /api/campaign/new {free: true}`; the New dialog
  offers Historical or Free history). The walkthroughs stay historical.
- `DeclareWar` needs no border; `annexable` is always true, so a peace keeps
  every province held; `checkTotalConquest` ends a nation all of whose land
  is Polish (`Control[id] = POL`). `TechStatus` ignores world-knowledge dates.
- A war with no land front (`War.Distant`, set at the start and each month)
  is fought by `distantMonth` (`free.go`): Polish reach (destroyers,
  submarines, bombers, fighters, missiles, weighted; plus allied powers)
  against the enemy's reachable share (Britain 30%, USA 20%, great powers
  12%, others 6%). The weaker side loses ships and aircraft, both raid
  trade (GDP), Poland loses stability; `Pressure` accumulates
  3·ln(ratio)+1.5 a month. The enemy commits nothing to land fronts. After
  six months it offers reparations (pressure > 30), an indemnity
  (< −30, 4% of Polish GDP) or, after nine, a white peace.
- New peace terms for every war: `indemnity` (Poland pays) and
  `reparations` (the enemy pays).
- `JoinAIWar(war, sideA)` (`POST /api/campaign/war/join`): Poland declares
  war on every independent nation on the other side; the chosen side are
  its allies in those wars.

### Navy, landings and airdrops (`navy.go`)

- 22 sea zones (`seaZones`, with a hand-drawn adjacency graph); every
  coastal region gets the zones its shore touches (`assignZones`: ocean
  tiles next to the region, nearest zone centre).
- Ships not in a fleet are in port (`portShips`); `CreateFleet` takes them
  to sea from the home port (Gdynia's zone). Orders: hold, move (three
  zones a month in war, at once in peace), raid, bombard a province.
- Enemy navies: `navalShare` of a nation's forces (Britain 30%, Japan 25%,
  USA 22%, Germany 8%, USSR 5%), spread over `navalBases` or its coasts;
  rebuilt at 3% of the gap a month.
- `navalMonth` (before `warTick`): fleets sail; in each zone with Polish
  fleets and enemy ships a battle (losses scale with the strength ratio,
  allied navies help); `SeaControl` per zone; raids cut enemy GDP;
  bombardment supports attacks and landings (`bombard`) and wears down the
  defenders. No fleets, no battles: the historical walkthroughs are
  unchanged.
- Sea lane: holding Gdynia's zone with a way to the North Sea adds 30% to
  wartime import access. `supplyNetwork` adds held coastal provinces off a
  held zone.
- Landings (`OrderLand`): an army in a Polish coastal province, any enemy
  coast; it goes in when a Polish fleet holds a zone off the target, at
  60% strength plus bombardment against `landingDefence` (the local enemy
  forces or a coastal garrison of 3–28% of the enemy army). Airdrops
  (`OrderAirdrop`): armies of airborne brigades only (new unit, needs
  Aviation), up to four provinces beyond Polish land, at 75%. A failed
  landing costs 15% (airdrop 30%) more. A beachhead opens a land front; a
  distant enemy that loses over half its land sues for peace.
- UI: Navy section in the Military tab; fleets, enemy navies and zone names
  and control on the map; click a fleet, then a sea (sail) or an enemy
  coast (bombard); an army in a port or of airborne troops lands or drops
  on a click. Battles, raids, landings and airdrops join the month's news.

### War across the sea for the great powers (`sealift.go`)

- Ports (`isPort`): a built port, or — for every nation but Poland — any
  coastal province of its own; `portZones` / `mainBaseZone` (the zone with
  most naval bases). `CreateFleet(name, zone)` forms a fleet in any port
  zone.
- Home and overseas (`overseasSet`): provinces joined to our own land over
  our own roads are home; the rest we hold, and allies' provinces our
  armies stand in (`stagingRegions`), are overseas. `passable`: armies march
  through our provinces and friendly ones (allied, or at war with our enemy
  in an AI war); the general staff keeps to our own roads (`ownRoads`).
- `OrderShip`: an army in a port sails to an overseas province of ours or a
  friendly coast (`shipOptions`); `sailWeeks` = 1 + sea zones on the way;
  no defence at sea, half while embarking (`sailing`, weekly).
- Landings for great powers reach any enemy coast by `zonePath` (the convoy
  sails with its escort) once our fleet holds the zone or an ally's
  presence outweighs the enemy's (`alliedHold`). The first wave is capped
  by `liftIn(zone)` (the battle power of our fleets there, plus allied
  presence) times carrier cover. `homelandDefence`: an enemy defends its
  own land with 40–70% of its army, spread over its coasts.
  `landingForecast` gives odds, the weekly chance and advice (hover).
- Supply overseas follows the convoy routes (`seaSupplied`); front strength
  overseas (`overseasFront`) is the armies in the theatre.
- `pearlHarborBlow` (American player): a quarter of the destroyers and
  submarines in port, 40% of the battle line at Hawaii. `ger_steel` (May
  1939, Pact of Steel) and `italyEntersWar` bring Italy into a German
  player's war; `jointArmistice` ends the allies' wars with the enemy too.
  A remote great power's unconditional surrender ends our war with it.
- Carrier strikes (`strike.go`, `FleetStrike`): a fleet with carriers sails
  (three zones a month, in peace too) to a zone where a foreign navy is
  based; on arrival its aircraft attack it. If we are at peace the strike
  starts the war (`goToWar`; Japan striking America after the embargo:
  `japanStrikesSouth`, the Hull note dropped); a surprise also in the first
  four weeks of a war we started. Hit = min(60%, carrier power × 0.5 ×
  luck / ships there), kept in `Struck` (nation:zone, ×0.93 a month; the
  American Pacific fleet as `USA:pacific`, which `usPacificFleet` turns
  into the recovery ramp — no strike, no loss). Without surprise it is a
  battle. The striking force returns to where it sailed from. A strike is
  a sea battle of kind `strike` (✈ on the map), the American side's
  Pearl Harbor (`pearlHarborBlow`) too. On the map a sailing fleet shows
  its course as a dashed arrow (orange for a strike). Walkthroughs show the
  strike on the map twice: the course after the order, and the strike
  where it fell (`WalkStep.Sea`/`Fleet`: the map flies there and selects
  the fleet).
- Walkthroughs (`walkops.go`): a nation's `seaPlan` forms fleets after
  its war begins and runs landing operations in history's order, never
  before their month, one at a time per fleet: sail the fleet off the
  beach, win the sea, form an army in the fleet's port, reinforce it until
  the odds are 1.8:1, land, hand the beachhead to the general staff. A beach
  next to one we hold is reached overland instead (ship to the beachhead);
  an operation without a chance for half a year is called off — unless what
  is short is the lift (too few warships for the first wave): then it waits
  for the fleet, the factories build carriers (`seaPlan.build`) and new
  ships in port join the fleet (`manFleets`). An operation with `alts`
  lands on the least defended of its beaches. The United States: the
  Pacific and Atlantic fleets — Malaya, Torch, Sicily, Salerno, Formosa,
  Japan, Normandy; Japan: the Southern Force and Kidō Butai — Malaya,
  Mindanao, Burma, Hawaii; Britain: the Home Fleet — D-Day (Normandy, Nord,
  Aquitaine, Languedoc or Provence).
- Land operations in walkthroughs (`walkplan.land`, `landOps`): a named
  army (or the nearest) takes a share of the garrison's divisions, marches
  to the front and attacks its objectives one by one at 1.5:1 or better.
  Short of that, the neighbouring armies that would make it 1.5:1 attack
  with it (`concentrate`; the forecast counts every army ordered against
  the province); otherwise, or when the army is worn out (fatigue over 40),
  it holds and rests. After `patience` months (default three) without fair
  odds the operation ends; at the end the armies go back to Auto. Poland:
  Silesia, East Prussia, the offensive of 1942; the Soviet Union: eastern
  Poland 1939, the Vistula, East Prussia, Berlin; France: the Saar, the
  Alps, the Rhine; Britain: East Africa.

### Air force (`air.go`)

- No counters: `Air.Fighters` (front | defend) and `Air.Bombers` (support |
  strategic | naval | reserve, optional target nation), set in the
  Military tab (`POST /api/campaign/air/missions`).
- `airMonth` (before the fleets and the land war), for every enemy within
  eight provinces of Polish land: enemy air force = `airShare` of its army
  (5% before 1930, 8% to 1939, 12% after; ×1.4 Nazi Germany, Britain, USA;
  ×0.7 minor powers), 60% fighters. Polish fighters over the front (a third
  when defending) plus allies' against the enemy's fighters give
  `War.Sky` in −1..1 (log base 3 of the ratio); both lose aircraft.
- `enemyEdge` × `airEdge` = 1 − 0.12·sky − 0.1·support: the sky and bomber
  support tip every land battle. Support also strengthens landings and
  airdrops; under an enemy sky airdrops lose 30%.
- Strategic bombing: up to 2% of enemy GDP a month, arms production, war
  pressure; Britain, the USA and Sweden think less of Poland. Naval
  strikes add to Polish fleets' battles or hit enemy ships off the Polish
  coast. Enemy bombers destroy Polish capital, less with fighters at home
  and anti-aircraft regiments.
- Raids (`Air.Raids`) fly across the map (mapfx: bombers, falling bombs);
  dogfights circle over each front; raids join the month's news.

### Living map

- `web/campaign/mapfx.js`: `MapFx`, a transparent canvas (`#map-fx`) over
  the map, redrawn about 30 times a second on its own; it follows the map's
  pan and zoom through `toScreen`. The scene comes from the game state
  (`syncMapFx` in `campaign.js`): battles at the provinces the fronts
  attack (fire, smoke, flashes; enemy thrusts weaker), marching chevrons
  along the army arrows, factory halls with smoking chimneys at the
  provinces' plants (zoom ≥ 6), cranes with a progress ring at projects
  under way, a star at Warsaw, a glow at struck regions.
- `mapNews(prev, cur)` runs when a month ends: province control changes,
  atomic strikes, projects started and finished, fighting, new formations
  and research become labelled bursts on the map and a clickable list in
  the corner; a click flies there (`WorldMapView.flyTo`, eased, 0.9 s).
- ⛶ (`#map-big`) hides the side panels; the map takes the whole window.
- Army counters (`drawArmies`, `counterPlate`, `natoBox`, `armyPicture`
  in `map.js`) are styled like a wartime staff map. Each is a plate in the
  uniform's colour (`TOKEN_COLOURS`: field grey, khaki, olive, horizon
  blue) with the flag as a tab down its left side, pinned to its province.
  `armyMix` in `campaign.js` groups an army's units by kind (infantry,
  cavalry, armour, motorised, artillery, air) as shares of combat power.
  - The main kind is drawn twice: as a cream silhouette (a helmeted
    soldier with a rifle, a tank with road wheels and a long gun, a lorry,
    a field gun, an aircraft) and as its military map symbol in a frame (X
    infantry, an oval armour, a slash cavalry, a dot artillery). "XXXX"
    marks an army.
  - The next two kinds are small symbols, and the name and strength are
    stencilled.
  - Under the plate are a bar of the mix and the organisation bar.
  - A STAFF tag marks armies under the general staff, a round badge shows
    the order, and the selected army has a gold frame and glow.
  - Unsupplied armies turn khaki and are hatched.
  - Enemy forces are crimson counters with an infantry symbol, "?" for an
    unknown size and an estimated strength, with a red glow at spearheads.
  - Fleets are naval-grey counters with a warship profile; enemy fleets
    are crimson.
  The effects layer keeps the counters clear of smoke.
- Painted unit sprites (`cmd/sprites`, set `units`). Pictures for the
  counters are generated with Google's Gemini image models ("Nano Banana"):
  - Every subject shares one style prompt: a painted tabletop-miniature
    look, side view facing right, on a flat magenta background.
  - The tool removes the background (including the magenta fringe), trims
    and scales each picture to a 128-pixel PNG in `web/campaign/img/units/`
    (`<NATION>_<kind>.png`), and lists them in `index.json`. The originals
    stay in `.cache/sprites` (not in git), and `-process` redoes the cut-out
    without calling the API.
  - The map (`UnitSprites`) loads only the listed sprites. An army counter
    shows its nation's sprite for its main kind of troops, and enemy
    counters show the enemy's infantry. Anything without a sprite falls
    back to the drawn silhouette.
  - German, Soviet and Polish infantry, armour, cavalry, artillery,
    lorries and aircraft; French, British, American and Italian infantry
    and armour.
  - Each picture is a paid API call (the key is read from
    `GEMINI_API_KEY`). A style reference (`-ref`) makes the model copy
    shapes from the reference, so precise subject descriptions work better.
- The painted map (`buildPainted` in `map.js`), built once at the fine
  resolution (4 pixels a tile) with two smaller copies for zoomed-out views.
  Terrain colours are blended across tiles at noise-warped sample points,
  so edges are organic. Relief is shaded from the north-west from heights
  given by terrain (mountains, hills), softened and roughened with ridged
  noise. High peaks get snow, forests get canopy speckle. The sea deepens
  with the distance to land and has bright shallows along the shore.
- Up close (`mapdetail.js`, `mapdetail-worker.js`): the painted map is
  stretched many times when zoomed in, so the screen is covered with
  512-pixel pieces painted at 8 to 64 pixels a tile (never stretched more
  than twice), by up to three workers, the nearest first; each fades in
  over the soft map when ready, and the 56 used last are kept. The same
  painting at more pixels: smooth coastlines (the 0.5 contour of the
  softened land raster), bicubic heights, mountain ranges from ridged noise
  in octaves (the finer ones once there are pixels for them), eased light,
  plus forest crowns, strips of farmland, dunes and waves. The layer fades
  in with zoom from 8 device pixels a tile, so it does not pop up. With it,
  terrain mode no longer switches to the classic textured tiles; without
  workers they remain, their edges feathered, and a seamless grain is laid
  over the soft map instead.
- Rivers (`buildRivers`, `drawRivers`): the data's straight runs (a tile
  or two) are bent into meanders by midpoint displacement seeded by each
  run's ends (the same every time; the ends stay put, so tributaries still
  meet) and rounded off, used from zoom 6. A darker bank under the water,
  the width in tiles by the river's size (never under a hairline, at most
  10 px), and a glint along the big rivers up close.
- Nations (`buildPolitical`): a light wash inside and a bright band along
  each nation's edge (a distance field from its borders and coasts), with a
  white-and-dark line on national borders. Its name goes on its home
  territory (the land connected to its capital), letter-spaced and kept on
  screen.
- Cities: a disc (a gold star for capitals). From zoom 7 the capitals and
  large cities, and from 12 every city, get a banner in the colours of the
  nation that holds the city. Labels never overlap: the larger cities claim
  their place first, then the province names. A soft vignette is drawn over
  the map.

### Pictures in place of text (`ui.js`)

The screens show state as pictures and keep the numbers for hovering:

- Top bar: seven gauges with icons (treasury, economy, inflation,
  stability, debt, rating, research). Each has a trend arrow for last
  month, green when it is good news, and a tooltip with the exact figure
  and what it means. Walkthrough, help, save, load and a new game are in
  the ☰ menu; the report is the scroll icon.
- Economy panel: three tiles (population, military strength, currency)
  and bars for the 0–1 measures (integration, factories busy, unemployment,
  education, infrastructure). The rest is under "More figures".
- Budget: one-click splits (Balanced, Build, Rearm, Science), a coloured
  bar showing the split, the tax and spending sliders, and the projection
  as a coloured line. The six share sliders are under "Fine-tune the split"
  (a walkthrough step that points at one opens it). Last month is an
  in/out bar pair with the balance, with the full account below.
- Monthly report: grouped by month under sticky headings, an icon per kind
  of entry, and the "new formation ready" notices counted on one line.
- After each turn the map news box opens with the month's change in
  treasury, GDP, inflation and stability as chips.
- Events: a painted illustration (`img/events/`, mapped by event id in
  `EVENT_ART`, by prefix for peace offers, ultimatums, war entries and
  coalitions; `telegram` otherwise). Each choice's effect line becomes
  chips: icon, name and change, green when good (more inflation is bad).
- Research: a tree with one lane per branch. A technology sits one column
  right of its last prerequisite, curves join them (green when done, gold
  when it can be researched now), and each node has a painted icon
  (`img/tech/`). Hovering shows what it does in words with ▮ to ▮▮▮ for size;
  clicking an available one starts it.
- Agreements: offers are highlighted cards with the terms as chips and
  Accept / Decline. Lenders are cards (indicative rate, credit still free
  as a bar, conditions they ask) that pick the partner; the deal type is a
  three-way switch (`#p-type` is a hidden input, so walkthrough fills still
  work); three loan presets fill the form, asking for about the lender's
  indicative rate; a line under the form works out the instalment, the
  interest-only months and the interest paid in all; conditions are toggle
  chips and the rounds of talks left are three dots. Our agreements are
  cards with a repaid bar, the debt owed and the monthly instalment;
  finished ones fold away.
- Each screen (agreements, politics, military, industry, war, research,
  diplomacy, the economy panel) has a painted banner (`img/banners/`)
  fading into the panel.
- Advisers (`advice()` in `ui.js`): an invented minister's portrait
  (`img/portraits/`) and one line of advice drawn from the state, over the
  banner of the screen in view (it fades when the screen is scrolled) and
  above the budget. Treasury: printing, inflation, a deficit that empties
  the treasury, a currency reform ready, a full treasury. Bankers and
  foreign affairs: offers waiting, missed payments, a lender with room.
  Prime minister: stability, disloyal provinces. General staff: the war,
  or an unfriendly army stronger than ours. Industry: idle plants,
  projects. Academy: the current research or idle laboratories. Diplomacy:
  the most hostile power. The colour of its edge says good, warning or bad.
- Buildings (`img/buildings/`, isometric pieces): the province panel shows
  what stands there (plants with their level, greyed when idle; forts; the
  port) and offers projects as a grid of building tiles. In Industry map
  mode each province shows its plants as small buildings with their level.
  The buildings set removes any magenta cast (`Despill`), smoke included.
- Long screens are folding sections (`section()` in `ui.js`, open or
  closed remembered per section); explanations moved into ⓘ tips.
- Military: three painted doctrine cards (`img/doctrines/`), a training
  slider, strength bars, and units as picture cards (build 1/5, disband)
  in sections for land, air, navy, the queue and the arms market.
- Air force: fighters, bombers and anti-aircraft as picture tiles with their
  strength; the missions are switches that apply at once (the mission's
  effect in a line below), the bombing target a row of chips; each war's
  control of the sky is a bar, its last report on hover.
- Navy: home port, shipyards and the sea lane as chips; ships in port and in
  each fleet as small pictures with counts; fleets as cards. "Command" opens
  the ship rows (−1/+1/all) and the orders as a switch (hold, sail, raid,
  bombard); only the sea or the coast to bombard is still a list, shown for
  the order that needs it. Contested sea zones are chips, red or green.
- Buy abroad: a card per seller with its relations bar; formations as
  picture buttons and licences as technology icons, with their prices.
  Choosing a formation opens an order panel (quantity stepper, cash or
  credit, years and interest with the monthly instalment) in place of three
  prompts. The player's own nation is not a seller.
- Map legend (bottom right, folds away): what the colours mean in each mode
  (diplomatic categories actually on the map, terrain swatches, the nation
  played) and, in wartime, the front line, arrows, battle results and
  counters.
- Front lines: where our side meets the enemy's (allies included) a bold red
  line; other powers' wars a thinner dashed orange one.
- Counters no longer pile up: armies and enemy forces that would overlap are
  pushed apart on screen, each keeping a pin to its province.
- Diplomatic colours follow the nation played (us blue, at war red); they
  assumed Poland before.
- Labels: counters claim their place on the map first, then cities, then
  country names, largest nations first; a name that would cover something
  tries a spot just above or below, a long name shrinks to about twice its
  country's width, and a small nation's name gives way. Counters shrink when
  zoomed out (to 60% at world view).
- "⛶ Wide" on the Map tab folds the side panels into thin strips (click one
  to unfold); other tabs keep them, and the choice is remembered.
- Provinces that changed hands this month are washed and outlined in green
  (won), red (lost) or orange (other powers' wars), pulsing for a moment
  when the month turns.
- The map tooltip over one of our provinces adds population, loyalty, forts,
  the port and the plants (pictures with counts), and who holds it if
  occupied.
- Province names have a dark halo to read on any terrain; a fleet counter
  widens to fit its whole name.
- The atlas look (political, diplomatic and industry modes): paper-toned
  land with a hint of its terrain and soft relief, a muted sea deepening
  gently, and three water lines echoing every coast (from a smoothed
  distance to the shore). The terrain mode keeps the painted map.
- Occupied land is striped: the occupier's colour over the original owner's,
  so the map tells occupation from annexation.
- Only capitals keep a banner; other cities are a dot and a name with a
  dark halo. Sea names are spaced italics (dark on the atlas sea), a compass
  rose sits in the corner, and enemy counters are a softer red.
- A European nation palette (NATION_PALETTE in map.js) replaces the data's
  colours: Poland crimson, the USSR plum-burgundy, Germany slate blue-grey
  (no longer the grey of empty land), Britain a light imperial pink, Finland
  pale blue, and the Baltic and Danubian states spread so no neighbours match.
  Second pass: stronger, more varied hues (France a clear blue, Norway brick,
  Romania amber) and a stronger wash (60% in the political mode), and a
  properly blue atlas sea with darker water lines and light sea names.
- The army card on the map: a picture of the main troops, the name, the
  province and the order; strength as a big number beside the organisation
  bar; the formations as picture tiles with counts; the orders as a switch
  (hold, retreat, general staff); each attack option a single row with our
  strength against theirs as a bar, the chance this week and the button. The
  advice and the reasons are in the row's tooltip, the how-to behind a "?".
- War: each front is a tug-of-war bar (our force against theirs) with
  chips for allies, commitment, losses and the sky; the directive is three
  buttons that apply at once (the walkthroughs click the button), peace
  offers fold into a menu, armies are cards with their picture and
  strength, battles compact rows grouped by week.
- Industry: a tile per good (`img/goods/`, `ore` uses the `iron` picture)
  with production against demand, red when short; capacity bars per arms
  branch; each province's plants as buildings with "Move…" folded away.
- Diplomacy: threats as deterrence-against-force bars with a war
  preparations meter; nations as cards with a relations bar from −100 to
  +100, treaty badges (✕ denounces) and the treaty buttons.
- Politics: regime and government with meters for legitimacy, army
  loyalty, unrest and coalition patience; the parliament as a 100-seat
  hemicycle; policies as switches (one click; the walkthroughs click the
  option); provinces' loyalty as bars, folded unless some are disloyal.

The art comes from `cmd/sprites` (`-set units|tech|events|banners|buildings|portraits|goods|doctrines|all`).
Prompts keep people anonymous (no likeness of a real person) and forbid
lettering, emblems and political symbols. Rate limits (20 a minute) are
waited out, and an image whose original is in `.cache/sprites/<set>/` is
not paid for again unless `-force` is given. The magenta key adapts to the
background the model actually drew.

### Playing other nations (`nations.go`, `worldplay.go`)

- `Campaign.PlayerID` (JSON `player`; empty means Poland) and `c.me()`
  replace the `PlayerNation` constant everywhere in the rules.
  `c.polish()` keeps Poland's own content (its events, goals, tutorial,
  walkthroughs, Polish debts and treaties). A Polish game takes exactly the
  old code path, so the walkthroughs replay unchanged.
- `nationPack`, per playable nation:
  - the capital;
  - the 1921 economy (human capital, infrastructure, integration,
    utilisation, inflation, budget) and an industry level;
  - the regime and names for the seven party slots, with their support
    and the first cabinet. The rules treat the slots as right, centre,
    agrarian, socialist, minorities, the ruling camp and the communists;
  - how the AI powers see the player (relations, interest, profiles,
    threats, claims);
  - province data by region (Soviet Russia has 1926-census-style data;
    the others get theirs from the map);
  - its armies and the mix of its forces. `Active` is the standing share
    of the 1921 strength, chosen so upkeep fits the first budget.
- Starting a non-Polish game:
  - `NewCampaignAs(seed, id)` builds the player's full economy from the
    nation's row (`aiRows`, plus `polandRow` when Poland is an AI power).
  - `initNationProvinces` gives the regions the pack has no data for their
    share of population and industry by economic weight.
  - `initNationIndustry` scales Poland's 1921 plant mix to the economy:
    mines go where the deposits are (`regionResources`), works where the
    industry is.
  - `initNationArmies` places the armies; `newMilitaryFor` scales the
    1921 forces.
- Events: `World` events happen to everyone. The `NotFor` actors decide
  for themselves; for example the German player gets its own Hitler event
  (`ger_hitler`) instead of the world one. When someone else is played, a world event uses `AIText`
  and `AICond` where given, and offers its choices only if `AnyChoice`.
  `Only` marks one nation's events (`sovietEvents`). Event texts and log
  lines are localised: "Poland", "Polish" and "Warsaw" become the player's
  name, adjective and capital (`localise`, also applied to API errors).
  Names passed as arguments are left alone, so Poland as an AI power keeps
  its name; the UI does the same with `loc()` and a zero-width joiner in
  `nationName('POL')`.
- Wars, through `powerWar`:
  - A scripted war that hits the player becomes the player's own war.
  - One the player would start does not happen: the player decides.
  - Otherwise the AIs fight it.
- Scripted events when Poland is an AI power:
  - `invadePoland` (September 1939): Germany against Poland; France and
    Britain join, or are asked (`join:` events) when one of them is
    played.
  - The USSR invades separately ("Soviet invasion of Poland"), or as the
    player decides (`partition:` event).
  - Barbarossa against the Soviet player happens unless the Red Army
    deters it: German force at least half of Soviet deterrence, a third
    after a purge.
  - The US player is offered entry into the war after Pearl Harbor.
- Strategic bombing of a large country only reaches the industry within
  two provinces of enemy-held land (`exposedIndustry`).
- Germany played (`germany.go`): `germanEvents` (`Only: "GER"`) make each
  step the player's: the Ruhr (passive resistance prints the strike pay:
  `PrintingAvg` drives the hyperinflation), the Rentenmark and the Dawes
  loan, Locarno, Hindenburg's choice (Hitler sets `FlagNazi` and a
  dictatorship; Schleicher `ger_revision`), conscription, the Rhineland,
  the Axis (a pact, not an alliance: Mussolini promises nothing), Austria,
  the Sudetenland, Prague (Czech arms, a British guarantee of Poland), the
  pact with Stalin, Case White, Case Yellow (the Ardennes cut France's army
  by a third) and Barbarossa. The AI scripts never start Germany's wars
  (`invadePoland` and the turn west skip a German player); `germanGoals`.
- When the player attacks a country, its great-power allies and guarantors
  declare war (`victimAlliesJoin`; smaller allies half the time).
- `partitionPoland`: the peace with a beaten Poland, with the protocol
  signed, gives the east (`sovietSphere`) to the USSR and the rest to
  Germany, ends the Soviet war with Poland, and Poland ceases to exist.
- Outside the Polish campaign (which is calibrated without these):
  - land held at a peace is kept if it is joined to home through land the
    player holds (`heldFromHome`);
  - powers facing a much stronger player rearm (`armsRace`, up to 10% of
    GDP), and a great power at war with the player goes to total war (14%);
  - the AI-run USSR lives through the Great Terror (`sov_purge_ai`: −15%,
    and a Red Army fighting at 0.8 until mid-1942);
  - strategic surprise: in the first three months of a war the player
    starts, the enemy fights at 0.75, and for six months its air force
    counts half (destroyed on the ground);
  - armour and motorised troops offset the vastness of large provinces
    (`mobileShare`), and Russian seasons slow attacks on Soviet land: mud
    0.7 (Oct–Nov), winter 0.5 (Dec–Feb), thaw 0.8 (Mar–Apr).
- The German walkthrough (`walkgermany.go`, plan `barbarossa`): the
  recorder takes a `nation`; Germany's budget (Versailles' 10% for the army,
  then 25–50% under Hitler, 65% at war), investments, production queue,
  peace rules (no indemnity, Poland only with the partition, no compromise
  with the USSR), directives, and in June 1941 three army groups formed at
  East Prussia, Warsaw and Lublin, each sent at a Soviet province, then
  handed to the general staff. The recorder counts log lines absolutely
  (`logTotal`), so the monthly overviews stay right after the game trims
  its log.
- The walkthroughs of the other great powers (`walknations.go`, narration
  in `walknations_text.go`; plans `soviet`, `france`, `britain`, `usa`,
  `japan`): a `nationWalk` gives each nation its research order, its
  investments (provinces and plant types), the units it builds, the rivals
  whose forces it compares and the nations its overviews watch. Every
  event takes the historical choice (choice 0). The narration reads the
  game as it stands — the wars, the provinces taken and lost, the powers
  already beaten — so a seed that goes another way is told as it is.
  Recording them fixed a few things for every nation: the currency reform
  click names the nation's currency (the German walkthrough said złoty),
  event choices are logged with the label the player saw, wars with no land
  front get no directive click (the War tab shows none), and an empty list
  of threats or a province the map does not draw no longer breaks the page.
- UI:
  - New game: a nation chooser (`derived.playable`).
  - `state.player` and `derived.player`; the title, the home view
    (`HOME_VIEW`) and the currency (`CURRENCY`) follow the nation played.
  - Army and fleet cards show its colours (`FLAG_COLOURS`).

### Wars between the powers on the map (`aifront.go`)

- Who wins an AI war is still decided by `Progress` (strength against
  strength, in `worldTick`); the front line follows it. Four times a month
  `aiFrontWeek` lets each side take border provinces of the other until the
  share of the enemy's land it holds (weighted by value) is 0.85 × its
  progress: `aiTake` picks the most valuable enemy province next to its own
  land (up to three a week); when the war turns, `aiGiveBack` returns them.
  Its own RNG (`Seed + Turn·7919 + 91`), so the rest of the game is unchanged.
- Polish land and land Poland holds are never part of these fronts.
- Each war has a theatre (`inTheatre`): the European wars are fought west
  of the Urals and north of the Sahara (Europe, North Africa, the Middle
  East), so they no longer roll up Siberia or the colonies of Africa and
  India overland; the Asian wars east of 88°E (see the Far East).
- `AIWar.Attacks` (from, to) and `Taken` are the month's changes, logged as
  one line per war; `AIWarView.Front` lists the provinces on the front.
- Peace (`endAIWar` → `settleAIWarMap`): the winners get their own land
  back; the losers' land held by the winners is returned unless the loser
  is occupied.
- UI: arrows for the month's attacks (side A orange, side B blue), battles
  at the provinces fought over, a burst in the month's news for each change
  of hands (up to 8), and in Diplomacy last month's changes with *Show the
  front on the map* (frames the densest part of the front, so Europe before
  the colonies).

### The Far East (`fareast.go`)

Japan and China are AI powers (the last rows of `aiRows`, so the order of
the others is unchanged; saves without them skip all of this). Their
history runs as the backdrop of every game, each step with conditions:

- Sep 1931 Mukden: Japan takes Manchuria, the army rules in Tokyo.
- Jul 1937 the war with China (`Theatre: "asia"`, starting at +20 for
  Manchuria). China's depth: Japan's gains ×0.4 and a stop at +55 while
  China has an army; China loses men at 0.4 the rate, and once the front
  stalls both sides fight at 0.3 intensity — the quiet years of 1939–44.
  China's own offensives go at half speed and cannot cross the sea.
- Aug 1939 Khalkhin Gol decides north or south (Red Army Far East vs the
  Kwantung Army); Apr 1941 the neutrality pact if Japan was beaten.
- Sep 1940 the Tripartite Pact once Germany is at war or has beaten France
  (an event for the German player); Japan moves into French Indochina if
  France has fallen.
- Jul 1941 the oil embargo (an event for the American player: *Keep
  selling* means no Pearl Harbor), Dec 1941 Pearl Harbor and the Pacific
  War against America, Britain and the Netherlands — or, for a Japan that
  won at Khalkhin Gol or sees the USSR collapsing, a strike north.
- The Pacific War: the attacker's first six months, then slow advances
  (×0.6) to the perimeter of 1942 (+60); America and Britain bring their
  strength over 30 months (`pacificRamp`). The home islands fall last
  (Formosa −30, Korea −50, Japan −85). Aug 1945 the Soviet entry once
  Germany is beaten; the American bomb ends it (`japanSurrender`), Japan
  is occupied by America and gives back everything it took.
- Oct 1949 the People's Republic.

What it changes in Europe (`farEastShare`): the Soviet Union keeps 12% of
its army in the Far East (8% after the pact, 5% once Japan goes south, 30%
at war with Japan) — less of a threat to Poland, weaker against Germany;
America (40%) and Britain (15%) split their forces between two oceans
(`theatreShare`). The US enters the war in Europe after Pearl Harbor if
Germany stands by Japan, otherwise in June 1942.

The Asian fronts (`aifront.go`): east of 88°E, provinces weighted by
people and riches (`asiaWeights`) rather than area, joined across narrow
seas (`seaLinks`), one province a week, handed back only when the front
still meets its target without it (no back and forth); in the Pacific
America takes the islands, and China's land is left to the China war.

### Japan played (`japan.go`)

Japan is a playable nation: the home islands, Korea and Formosa in 1921, a
party democracy (Seiyūkai, Kenseikai … the army and the navy in the ruling
camp's slot), gold yen. When the player governs Japan, `farEastTick` runs
`japanPlayerTick` instead of the AI timeline, and the decisions are events
(the first choice is history's): the Washington Conference, the Kantō
earthquake, universal suffrage, the bank panic, Zhang Zuolin, the London
treaty, Mukden (Manchukuo: the province, its coal and iron, not its
people), May 15, the Lytton report, February 26, the Marco Polo Bridge (the
China war is the player's own war), the Tripartite Pact, Indochina, the
embargo and the Hull note (strike south: war with America and Britain and
the Indies seized; or accept: peace with China, the army humiliated).

- America answers: an oil embargo (oil and fuel imports ×0.2) once Japan
  fights in China or holds Indochina, unless the Indies are Japan's; their
  tankers bring 70% of the oil home until mid-1943, then 35%.
- An island empire: the narrow seas join Japan, Korea, Formosa and the
  south as borders for the player's armies (`linkNarrowSeas`); its trade
  sails to the South China Sea, cut only by a war with a naval power.
- China trades space for time: advances into China ×0.45 (`chinaDepth`)
  and it makes peace only if Sichuan falls or its armies are gone.
- American bombers reach the home islands only from the Marianas (late
  1944, or when the war at sea is lost); a month of raids can burn at most
  2% of the capital stock (all nations).
- Aug 1945: the Soviet Union attacks once Germany is beaten; with the bomb
  the Emperor is asked to surrender (`fareast:bomb`). Surrender ends every
  war and the empire; Japan goes on, occupied and disarmed.

### A finer Far East (`worldmap/refine.go`, `mapupgrade.go`)

Seventeen provinces are carved out of their 1921 regions: Western Japan
and Hokkaido; Shandong, Shanxi, the Lower Yangtze (Shanghai, Nanking),
Hunan, Fujian, Guangxi, Yunnan and Northern Manchuria; Sumatra, Borneo,
Celebes and Dutch New Guinea (Java keeps the name Dutch East Indies);
Mindanao, British Borneo and Hawaii. A tile of a parent goes to the nearest
of the parent's anchor and its children. The map only grows: every older
region keeps its number (saves and recorded walkthroughs refer to them),
the new provinces are numbered after all of them and carry their parent.
A save from the older map is upgraded on load: regions rebuilt, each new
piece held by whoever held its parent, the player's own provinces split by
area. The oil of the Indies is Sumatra's (60%) and Borneo's (40%); the
narrow seas and the provinces' weights follow the finer map.

### Balance across the nations

A survey plays every nation on autopilot to 1946 (three seeds each). From it:
each nation's economy has a productivity `Drift` so that one following history
grows as its real economy did 1921–38 (all within 2%); the Soviet Union no
longer grows sevenfold. A player's land fronts outside Europe, North Africa
and the Middle East (and Asia, when Japan fights) run only where the two
sides' own lands meet, so a fallen France's colonies do not carry a German
army to Nigeria and India; an enemy keeps fewer troops on a front far from
its capital (`frontReach`). Distant wars take no share of the land army. In
AI wars the weaker side loses ground as fast as the stronger gains it, a
war with no land contact moves slowly, and a player fighting without a land
front still draws on the enemy. Outside Poland's campaign a great power at
war with the player surrenders when it loses its capital and half its land
or its army, or (Japan against an American player) after the bomb; a
democratic great power offers a fascist player no white peace; America
declares war on a fascist European player fighting Britain or Russia; the
Soviet Union, invaded by a player, calls up its reserves and goes over to a
war economy. Autopilots of Allied powers refuse a separate peace with the
Axis, and outside Poland attack at 1.5× superiority.

### Landings from the sea (`invasion.go`)

The computer can now reach a player it has no land front with. Each month
an enemy at war with the player (outside Poland's campaign) picks the sea
of its next landing — one its navy can sail to from its bases through
waters the player does not hold (not the Black Sea, behind the Turkish
straits), where the player's fleet is weak, and off the coast nearest the
player's capital — and gathers a quarter of its fleet there; the player
is warned. Once that sea is its own it lands an expeditionary force (a
quarter of its army with no other front, a tenth otherwise; co-belligerents
without a front of their own add half of theirs), but only with a force
that beats the coast's defenders and is a quarter of the player's whole
army. The beachhead is a land front like any other, supplied across the
sea it holds. The player's garrison mans coasts facing an enemy sea. A
Japan that collapses while at war with America surrenders and goes on, as
in 1945. A German player following history is now beaten in 1944, Japan in
1945.

### What-ifs and the player's wars

Alternative histories were run on the autopilot for seeds 1–3 to 1946. Most
are reasonable: a Germany that never goes to war, a Japan that accepts the
Hull note, a neutral Italy and a Soviet strike on a Germany still fighting in
the West. The results led to these rules:

- **Army quality in the player's wars.** `enemyEdge` uses the square root of
  the two sides' `fightingQuality`, clamped to 0.8–1.25. The Nazi doctrine
  edge of 1.15 stays as a floor. The rule covers the Wehrmacht of 1940, the
  purged Red Army and the Japanese of 1941. Poland and China keep the old
  rules. Result: a French player beats Germany in two seeds out of three.
- **Help across an ocean** (`distantPlayerFront`). A player's distant war
  adds 5% of its army to an AI ally's war, growing by 10% a year to 30%.
  With a war in Europe, the Pacific gets 0.35 × 0.6 of that. The help
  shifts the balance more than it kills. An American player sees Japan fall
  in December 1944 and Germany in April 1945.
- **Sea-only wars hold no divisions.** In `polFront`, a war with no land
  front no longer takes a share of the land army.
- **Opportunists** (`opportunists`). A rival great power (see `rivalPairs`)
  strikes a player who is losing a war with another great power. Three
  conditions must hold: the enemy leads that front by 1.25× after 26 weeks,
  the enemy holds homeland near the capital, and the rival is at least as
  strong as 60% of the player's army. A pact holds until mid-1942. Each
  rival strikes once.

### Poland and Germany revisited

- **The road through the player** (`landContact`). A war between two AI
  sides counts the player's land as a road only for a member that borders
  the player. France, allied to Poland, no longer conquers Russia through it.
- **Who takes a province** (`strongestAt`). In Europe, a province goes to
  the attacker with the most strength to spare among those touching it.
  The Wehrmacht takes Paris, not Italy.
- **Every great power at war with the enemy ties down its divisions**
  (`enemyCommitment`), not only the player's formal allies.
- **The blockade** (`seaDependence`) hurts an economy as much as it lives
  on shipping: Britain and Japan fully, Germany and Poland at 0.4, the USA
  and the USSR at 0.25.
- **Narrow straits** (`strait`, `holdsShore`). An invasion fleet cannot pass
  or use the Danish Straits while the player holds land on them. The
  Allies land on the North Sea coast or through the Channel instead.

### The air war, the home fleet and wartime stability

- **Aircraft are not ground troops** (`landLossWeight`). In land battles,
  air units take a quarter of the losses and warships none. Air units fight
  their own war in `air.go`.
- **Air losses count once.** When the enemy is within reach of the air war,
  the sea-and-air war (`free.go`) costs only ships.
- **An outmatched air force or fleet husbands itself.** Losses grow with the
  odds only up to 2× (dogfights) and 1.5× (sea and air). Before this, a
  weaker force died ever faster, a spiral that took the Luftwaffe from 174
  fighter squadrons to 11 in fifteen months.
- **The home fleet** (`homeFleet`). Warships in port sortie against an
  invasion of their home waters, weighted by how much of the navy the base
  holds. They count when the enemy plans a landing, and they can turn back
  the transports.
- **War absorbs the unemployed.** At war, unemployment from slack capacity
  and the business cycle falls by three quarters. Before this, unemployment
  rose to 23% in 1945 Germany and dragged stability to zero.
- **War weariness by regime** (`warWeariness`). Casualties, bombing and the
  war at sea cost a dictatorship half as much stability as a democracy,
  and an authoritarian state three quarters.
- **The British autopilot builds a navy**: destroyers, fighters and
  submarines first, plus carriers once `naval_aviation` is researched.

### Stalin waits for the collapse (`warWeek`)

With the partition pact signed, the Red Army no longer crosses the border
two weeks into the German war. Stalin moved on 17 September 1939, when the
Polish army was broken and Warsaw surrounded; the game asks the same
question:

- **Weeks 2–10.** The Soviets invade if Germany holds 5% of Poland, or
  its capital.
- **Later, while Poland fights Germany.** They still take their share if
  Poland breaks: 25% occupied, or the capital lost. Until then Soviet
  tension towards Poland does not grow, so no ultimatum comes either
  (flag `stalin_waits`).

A Poland that is well prepared holds its border and fights on one front.
Across three seeds the careful plan survives every time; Germany is
defeated by 1946, and Poland pays with stability and half its GDP during
the war. The historical plan loses border provinces in September in two
seeds of three, and then falls on two fronts. The careful walkthrough's
narration follows the war that is actually fought: one front or two, and
whether France has fallen.

### Fortifications (`fortlines.go`)

Forts used to add 12% per level to the local defence and nothing else. They
did not change how often the enemy breaks through, which depends on the
overall balance, so a fortified border barely helped.

- **A level adds 20%** to the province's defence (level 5 doubles it). The
  enemy's attack forecast lists the fortifications among its factors.
- **A fortified front breaks less often.** The weekly number of
  breakthroughs is computed from the overall ratio divided by the mean
  fortification of our provinces on that front. Gaps in the line still
  decide where the enemy breaks in.
- **Price.** A level costs 200 mln zł and takes 24 months (it was 100 mln
  zł and 18 months). Level 3 along the western border costs about a year
  of Polish revenue, about what the Maginot Line cost France. Forts have
  no upkeep, unlike divisions.
- **Historical lines** stand for their builders and only while they hold
  the province; captured forts face the wrong way:
  - the Maginot Line (Alsace-Lorraine 5, from 1936; the Belgian border
    stays open);
  - the Czechoslovak border forts (Bohemia, Moravia 3, from mid-1937);
  - Liège and Eben-Emael (Belgium 2);
  - the Stalin Line (Minsk, Kiev 2, from 1938);
  - the Mannerheim Line (Karelia 3, from 1939);
  - the West Wall (Rhineland 3, Württemberg 2, from mid-1939; a played
    Germany needs the Rhineland remilitarised).
- Computer attackers go round fortified provinces. The map tooltip names
  the line.

Results, historical plan, three seeds:

| Forts | Survives |
|---|---|
| none | 1 |
| level 2 on the western and southern border from 1930 | 2 |
| level 3 from 1932 | 3 |

The fortified Polands survive poorer: in 1946 their GDP is about half
that of the careful plan, and their stability is about 20. In the survey
a played France now holds in every seed. A played Germany still falls,
and Barbarossa against a Soviet player can come two months later, after
France capitulates.

### Five balance fixes (after the fortifications)

A survey of every nation over three seeds found five problems:
1. A played Germany could not win.
2. A played Soviet Union always won, and fast.
3. A careful Poland never lost a province.
4. Poland's fate hung on a coin flip in September 1939.
5. The computer powers did the same thing in every seed.

**Bugs found on the way**
- *Case Yellow* said the army went "through Belgium" but left Belgium
  neutral, so a German player could only attack the Maginot Line. It now
  overruns the home provinces of Belgium, the Netherlands and Luxembourg.
  Their colonies stay out of it.
- An occupied computer power kept its full arms production.
  `warEconomyLeft` now cuts production by the economic share it has lost.
  The Soviet Union keeps half of what it loses, because it moved its
  factories beyond the Urals.
- Japan joined Germany's attack on the Soviet Union through the Axis
  alliance, which tied down 30% of the Red Army in Siberia. Beaten at
  Khalkhin Gol, or bound by the neutrality pact, it now stays out.
- The Stalin Line is stripped once the Soviet border has moved west into
  Poland (1939–41).

**Germany (1)**
- *Pockets.* A province the player takes at 2:1 odds or better traps part
  of its defenders: up to 70%, more with armour.
- With these fixes, the Barbarossa walkthrough reaches Moscow in two of
  three seeds. Germany then falls in 1944, because Hitler refuses Stalin's
  peace.
- A Germany that accepts the peace survives two of three seeds, weakened.
  "Keeps the pact" survives all three.

**The Soviet Union (2)**
- When the player is attacked without warning (`War.Surprise`,
  Barbarossa), the enemy is 30% stronger for twelve weeks.
- The purge weakens a Soviet player's own army until mid-1942.
- The Far Eastern garrison stays on the Amur.
- In `enemyCommitment`, a power at war with the enemy but without a land
  front (Britain, the USA) ties down far less of its army (×0.3), whether
  it is our ally or not. Germany therefore keeps more of its army in the
  East.
- The Soviet player still wins, as the USSR did, but the war lasts longer
  in some seeds.

**Poland (3, 4)**
- *The phoney war.* For eight months, a western front that has not moved
  ties down half as much of the enemy army. A member that does not border
  the enemy by land counts as a sea front.
- In autumn 1939 the careful plan now fights at parity rather than with
  superiority, and survives every seed.
- The historical plan survives one seed with 30% occupied. In the others
  it falls in 1944, when the Soviet Union turns on a Poland no longer at
  war with Germany.

**Fortune (5)**
Each computer power's interwar growth (±0.4% a year) and starting army
(±8%) vary with the seed. Germany now beats the Soviet Union in about one
world in three where neither is played, and the European wars end
differently from seed to seed.

### Carriers and the Pacific at sea (`carriers.go`)

Naval Aviation (from 1922, after Modern Aviation) unlocks the aircraft
carrier (cost 250, upkeep 5, power 160: about eight destroyers). In a
battle at sea each side's ships count for more by its lead in air power
(the carriers' share of the fleet; the computer's navies have carriers in
the share their country built them — Japan up to 35% until Midway, America
up to 45% with the Essex class); a carrier fleet covers a landing in its
zone (up to +40%) and its aircraft add to a bombardment. The Pacific has
the seas of the island war: the Sea of Japan, the East China Sea, the
Philippine Sea, the Java Sea, the Coral Sea, the Central Pacific and
Hawaiian waters. Against a Japan the player governs, the US Pacific Fleet
is a wreck after Pearl Harbor and grows from 40% to 140% by 1944, its
bases moving west year by year (Hawaii and the Coral Sea, the Solomons
and the Gilberts, the Marianas and Leyte, Okinawa); Britain's Far Eastern
fleet is gone. The Indies' tankers get through as far as the South China
and Java Seas are not the enemy's. China has no navy at sea. The autopilot
gives Japan aviation research first and builds about one carrier to eight
escorts; America never offers Japan peace after Pearl Harbor.

### Alliances for any pair (`camps.go`)

Diplomacy no longer assumes the player is Poland. Every nation has a camp
(democracy, authoritarian, fascist, communist — the player's follows its
regime, an AI's follows history and the flags) and willingness adds the
camps' affinity. Shared enemies are any power hostile to the player that
the partner fights, borders or fears for its creed. Rivalries are one
symmetric table: a great power refuses to ally with an ally of its great
rival or of a nation it is at war with; lesser rivalries cost willingness.
Danzig and Wilno are conditions only for Poland. When a new AI war begins
(`callToArms`), AI allies defend a nation they are bound to (great powers
always, small ones half the time) but never join a war of conquest, and
the player is asked whenever a nation on either side is its ally. Money is
shown in the player's unit (zł, rub., RM, F, £, $, L., ¥).

### Walkthrough — a recorded campaign

- Two plans (`walkPlans` in `record.go`): *careful* and *nuclear*. The
  nuclear player spends 18% of the budget on science, researches the bomb's
  prerequisites, then leaves research empty to bank points until fission
  (Dec 1938) — enrichment, reactor and weapon follow one a month; it signs a
  trade treaty with Czechoslovakia for uranium (1930), keeps two bomber
  squadrons, saves for more bombs, and in war strikes the largest enemy army
  first, then capitals. Recorded until Jan 1942 (`walknuclear.go`).
- `cmd/walkthrough [-plan nuclear]` plays seed 7 with a scripted, careful player
  (`internal/campaign/record.go`): balanced budget from the start, a US
  stabilisation loan and the złoty in 1921, coalition demands met, projects
  kept within 10% of revenue, cheap allied credit, alliances with France,
  Romania and Latvia, refusing Germany in 1938 and honouring the French
  alliance in 1940. Poland holds its border in September 1939, so Stalin
  waits, and it fights Germany alone until Germany falls.
- Every month opens with an overview step: the indicators, the last month's
  news in Poland and abroad, the wars between the powers, a table of the
  neighbours and great powers (army and its monthly change, arms budget,
  relations, war preparation against Poland) and the month's plan.
- Every click of the player is a step (kind `click`) holding the game as it
  was just before it, the CSS selector of the element, the action and the
  reason; form fields to show filled in (`fill`) and the budget draft with
  the sliders moved so far (`budget`). A budget change is one step per
  slider plus Apply; a loan request is the form, Propose and Accept; a
  project is the province on the map and the project button. The UI points a
  golden arrow at the element (at the province itself on the map) and
  treats a click on it as Next. About 40 highlights carry a commentary
  (`walknarration.go`; numbers are taken from the game, so the text follows
  the recording). About 830 steps, kept as gzipped JSON in memory.
- The server records the game on the first request (two or three seconds); there
  are no files, so the recording always follows the current rules
  (deterministic: seed 7).
- API: `GET /api/campaign/walkthrough` (the plans), `?plan=id` (its steps and turns), `POST
  /api/campaign/walkthrough/load {plan, step}` (replaces the game with the
  snapshot). The UI panel shows the turn and commentary over the game; on
  highlights it switches tab, map mode and view, opens a province and
  highlights the element discussed. Buttons: step back/forward (arrow keys),
  previous/next month, previous/next highlight, Auto (a step every 2.5 s,
  stopping at highlights) and Play from here.

### Starting later (`fastforward.go`)

`NewCampaignAt(map, seed, nation, free, date)` builds a January 1921 game
and plays it month by month to the chosen date with the walkthrough
recorder in quick mode (no snapshots). The plan is `autopilotPlan(nation)`:
the *barbarossa* walkthrough for Germany, the `history` plan for Poland
(`historyChoices` for the events, and `treatyList` with the alliances with
Romania and France, the 1932 pact with the USSR and the 1939 British
guarantee) and a neutral plan for the others (default answers, books kept,
army built). `historyDirector` makes history's turning points happen when
the game alone would not: Poland's alliances deter Germany, so in
September 1939 it raises German tension to 100 and issues the ultimatum.
The suggested dates are `StartDates`, served with the walkthroughs
(`GET /api/campaign/walkthrough` → `dates`). `POST /api/campaign/new`
takes `start: {year, month}`. Without a given seed it tries up to eight
histories for one in which the nation still exists, and otherwise refuses
with "choose an earlier date".

Limits: the war between the powers follows the game, not the calendar,
so France played to June 1941 is usually still fighting, and the Soviet
player starting in June 1941 meets Barbarossa during that month.
