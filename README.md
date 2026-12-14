# YaC (Yet Another Civilization)

![Yet Another Civilization](Yet_Another_Civilization_v3.png)

A web-based, single-player strategy game inspired by Civilization 1 (1991), built with Go backend and HTML5 Canvas frontend.

## Features

- **Procedural Map Generation**: Random or Earth-like maps with continents, oceans, mountains, hills, forests, and deserts
- **Rivers & Lakes**: Natural river systems flowing from highlands to ocean with deltas, plus inland lakes
- **Resources**: Various resources (gold, iron, coal, horses, wheat, etc.) scattered across the map
- **Units**: Settlers, Warriors, Phalanx, Archers, Horsemen, Catapults
- **Cities**: Found cities, manage production, build units and buildings
- **Combat**: Turn-based combat with terrain bonuses and fortification
- **Roads**: Build roads with settlers to connect your empire
- **AI Opponents**: Computer-controlled players with basic strategy
- **Save/Load**: Save and load game progress

## Campaign mode: Poland 1921

A second, separate game mode, *The Century of Nations*, at [http://localhost:8888/campaign/](http://localhost:8888/campaign/)
(also linked from the start screen; it opens on a start screen of its own — continue
the game in progress, start a new one, watch a walkthrough, load a save or take
the tour, and ☰ → Main menu leads back to it): a turn-based grand-strategy sim that
starts in Poland in January 1921 and lasts as long as Poland survives. One
turn is one month. It is built to test alternative strategies: a modern
economy and science (up to a Polish atomic bomb), an alliance with France,
with Germany against the USSR, with the USSR against Germany, or an
Intermarium bloc.

**Other nations.** *New* also offers Soviet Russia, Germany, France, the
United Kingdom, the United States and Italy. Each starts in January 1921
with its own economy, provinces (every region it owns on the map), parties
and government, army and threats; Poland is then a computer-run power.
The world runs as before: Hitler, the pact, the invasion of Poland, the
fall of France, Barbarossa. When the scripted wars hit the nation played,
they become its own wars: the Soviet player meets Barbarossa (unless the
Red Army is strong enough to deter it), and France and Britain fight
Germany. Some wars are offered instead of forced: France and Britain
choose whether to honour the guarantee to Poland, the USSR whether to
march into Poland under the secret protocol, the US whether to go to war
after Pearl Harbor. Soviet Russia has its own events (the NEP, Lenin's
succession, the Five-Year Plan, the purge, Ribbentrop in Moscow) and
goals. So does Germany, where every step to war is the player's own
decision: the Ruhr and the hyperinflation of 1923, the Rentenmark,
Locarno, Hindenburg's choice (Hitler, Schleicher's generals or the
Republic), conscription, the Rhineland, Austria, the Sudetenland, Prague,
the pact with Stalin, Case White, Case Yellow and Barbarossa. Attacking a
country brings in those who guaranteed it; the secret protocol divides a
beaten Poland. The other nations have common goals for now. Poland's
campaign, with its events, tutorial and walkthroughs, is unchanged.

**Start later.** *New* also asks when to take over: January 1921 (the
default), January 1933, September 1938 (Munich), September 1939, May 1940,
June 1941 (Barbarossa), December 1941 or June 1944. The months before are
played by an autopilot that follows history as far as the game allows:
the recorded German player for Germany; for Poland the governments'
historical answers (Riga, Gdynia, no preventive war, Zaolzie, "no peace at
any price"), the alliances with France and Romania, the pact with Moscow
and the British guarantee; for the other powers a player who keeps the
books, builds the army and answers events. Poland starting in September
1939 finds Germany's ultimatum waiting. Every month on the way is in the
log. History is played with chance, so the server tries up to eight
histories for one in which the chosen nation still exists at that month:
Poland survives to June 1941 in about a third of them; if none does, it
asks for an earlier date.

- **Economy**: production function, budget, inflation and money printing,
  currency reform, credit rating, business cycle including the Depression.
- **Agreements**: loans, trade treaties, concessions, arms deals and
  licences, negotiated with counter-offers and conditions; default.
- **World map**: the whole world on a 0.4°×0.25° grid with 1921 borders,
  16 Polish voivodeships with census data and province investments.
  The map is alive: battles burn and smoke where the fronts are, armies'
  marches move along their arrows, factories smoke in the provinces that
  have them, projects under way show a crane with their progress, the
  capital has a star and struck cities glow. After each month a list
  *"<month> on the map"* shows what happened where (provinces taken and
  lost, fighting, projects started and finished, new formations, research);
  a click flies the map there. ⛶ hides the side panels for a big map.
  Army counters show the Polish colours, a picture of the army's main
  troops (soldier, uhlan lance, tank, lorry, field gun, aeroplane), small
  pictures of the next ones, a bar of its mix and its order; enemy
  concentrations are red diamonds sized by strength, thrusts ringed.
- **Science**: ~50 technologies from electrification to the Internet, gated
  by world knowledge (no fission before December 1938).
- **Politics**: parties, elections, coalitions with demands, regimes,
  coups, minority loyalty, domestic policies.
- **Diplomacy**: treaties, AI hostility versus deterrence, war preparations
  and ultimatums, historical AI events conditional on Poland's choices.
- **Industry**: mines, power plants, steelworks, refineries, armament,
  tank and aircraft works in specific provinces; coal, ore, oil, steel, fuel
  and power balances; war production capacity, blockade and evacuation.
- **Free history** (chosen at *New*): any what-if. Declare war on any
  nation — one without a land front (the USA, Britain, Sweden…) is fought
  at sea, in the air and with money, and ends in a white peace, an
  indemnity Poland pays or reparations it receives; join any war between
  the powers on either side; keep every province held at the peace (a
  nation that loses all its land ceases to exist); research anything once
  its prerequisites are done, without the world's discovery dates.
- **Navy and landings**: build destroyers and submarines (cheaper with a
  shipyard on the coast), form fleets in Gdynia and command them on the map
  across 22 sea zones: hold a zone (fight the enemy fleet for it), sail,
  raid enemy shipping or bombard an enemy coast. Enemy navies sit in their
  home waters. A zone Poland holds keeps imports coming through Gdynia in
  wartime and supplies troops ashore. Armies in a Polish port **land** on
  any enemy coast off which a Polish fleet holds the sea — even Sweden,
  Britain or America — and airborne brigades (with Aviation) **drop** on
  enemy provinces up to four beyond the front.
- **War across the sea** (every nation but Poland): a great power's own
  coasts are its ports. Fleets form in any of them; an army in a port
  **ships** (⛴) to any of our provinces overseas or an ally's, sailing a
  week per sea zone, and **lands** (🚢) on an enemy coast once our fleet
  holds the sea off it — or an ally's navy does. The first wave is what the
  warships off the beach can cover; hovering a beach shows the odds, the
  chance and advice. An enemy defends its homeland with its reserves, so a
  landing in Britain or Japan needs far more than one in their colonies.
  Italy enters the war at Germany's side when France is falling; an
  armistice covers our allies.
- **Carrier strikes**: a fleet with aircraft carriers ordered to **Strike**
  sails unseen to a foreign fleet base and its aircraft attack the ships
  there, then turn for home. As the act that starts a war — or in the first
  month of a war we started — the ships are caught at anchor (up to 60% of
  them out of action, repaired over the following year); later the enemy
  is on alert and it is a battle. Pearl Harbor is such an operation: as
  Japan, send the Kidō Butai to the Hawaiian Waters — before the Hull note
  (the strike starts the war and the move south) or in the war's first
  month. Without it the American fleet enters the war intact. Playing
  America, a computer Japan's strike costs part of the fleet.
- **Air force**: missions instead of counters. Fighters fight for the sky
  over the fronts (control of the sky makes the enemy weaker or stronger on
  the ground) or defend Polish cities with the anti-aircraft regiments;
  bombers support the army, landings and airdrops, bomb the enemy's
  industry or strike enemy fleets. Enemy bombers raid Polish factories.
  Raids and dogfights are shown on the map.
- **Attacking**: click your army on the map — red arrows and ⚔ markers
  show the enemy provinces it can attack (🚢 landing and 🪂 airdrop targets
  too); hovering a province tells what a click would do and compares
  strengths. Clicking an enemy province lists the armies and fleets that
  can attack it, with a button for each. The War tab explains it step by
  step.
- **Commanding the battle**: at war, **Week ▶** fights one week at a time
  (End month fights the rest), so orders can change between rounds. Each
  army has **organisation**: attacking wears it down (more when the attack
  fails), defending and marching a little, and a quiet week in supply
  restores it; a worn-out army hits up to 50% weaker and the general staff
  rests it. An army that held for a week before attacking strikes 10%
  harder. Before an attack the army panel shows the staff's **forecast**
  for each neighbouring enemy province: the odds, the chance of taking it
  this week, the expected losses, the organisation afterwards and why
  (terrain, space, supply lines, season, enemy quality and reserve).
- **Holding the line**: an army on Hold backs up the neighbouring
  provinces — when one is attacked it joins the defence with half its
  strength (one battle a week, the most dangerous first) — and counter-
  attacks at once to retake one just lost when the odds are good. The
  enemy, for its part, strikes worn-out and cut-off armies even when it is
  weaker; the Red Army hits harder in its winter. The general staff commits
  only enough armies to a blow (about 2.2:1) and uses the rest elsewhere.
  A great power offers peace when it loses its capital or a real part of
  its land, not after the first defeats.
- **Battles on the map**: every fight of the month is recorded — where,
  which armies, strength against strength, losses on both sides, the
  breakthrough chance, the result and why (too weak, bad luck, the front
  gave way elsewhere). The map marks each with crossed swords (green taken,
  blue held, amber our attack failed, red lost; the latest week bright),
  with lines to where the blows came from; clicking one shows the details.
  Armies glide to their new positions after each week and leave trails
  (advance, retreat, march, landing). The War tab lists the battles week by
  week, and the map's news pops up each week's results.
- **War**: field armies you compose, place and command on the map (hold,
  fighting retreat, move, attack) or leave to the general staff; enemy
  thrusts and intelligence, encirclement, weekly combat rounds, allies,
  occupation, peace terms, capitulation; AI wars (the Second World War,
  Barbarossa) and the post-war world to the 2020s. The wars between other
  powers are fought on the map too: each week the side that is winning takes
  border provinces (orange and blue arrows, battles, the month's news), gives
  them back when the war turns, and the map is settled at the peace. The
  Diplomacy tab lists each war with last month's changes and a button that
  flies to its front.
- **Goals, report and tutorial**: 13 scenario goals, a report comparing your
  Poland with the historical one, and a first-time tutorial.
- **Walkthrough**: one whole campaign (1921–1941, 252 monthly turns)
  replayed click by click, like a tutorial. Each month opens with an
  overview: what happened in Poland, what the other countries did (their
  wars, armies, arms budgets, relations with Poland and war preparations) and
  the plan for the month. Then a golden arrow points at every click the
  player makes — each budget slider, form field, button and map province —
  with what to do and why. About 40 highlights explain the game. ◀ ▶ (or the
  arrow keys, or clicking the element the arrow points at) move one step,
  « » one month, ⏮ ⏭ between highlights; **Auto** plays on and stops at each
  highlight; **Play from here** hands the game over to you. Eight walkthroughs:
  *The careful player* (1921–1946), *The Polish bomb* (1921–1942: science
  first, uranium from Czechoslovakia, the bomb in 1939, used in 1940) and
  *Germany: the road to Barbarossa* (1921–1942, played as Germany: the
  hyperinflation, Hitler, rearmament, Austria, Munich, Prague, the pact,
  Poland and France, then on 22 June 1941 three army groups formed on the
  map and sent east, to the mud and the winter before Moscow), and one for
  each of the other great powers, following history at every fork:
  *The Soviet Union* (1921–1943: the NEP, Stalin, the Five-Year Plans, the
  purge, the pact, the share of Poland and Barbarossa), *France* (1921–1945:
  the franc, the Maginot Line, Munich, the war for Poland), *Britain*
  (1921–1945: the slump, the Navy and the RAF, Munich, the war at sea and in
  the air, East Africa, the build-up and D-Day), *The United States* (1921–1945: the Crash,
  neutrality, the oil embargo, Pearl Harbor, then two fleets and the
  landings: Malaya, Torch, Sicily, Salerno, Formosa, Japan and D-Day) and *Japan* (1921–1943:
  Manchukuo, the war with China, the Axis, the embargo, Pearl Harbor, the
  Southern Force's landings and the gamble for Hawaii). Every walkthrough
  fights its war click by click: armies given divisions, marched to the
  front and sent to attack (with neighbouring armies joining in when one
  army alone is too weak, and rest when it is worn out) — Poland's Silesian
  and East Prussian offensives, the Soviet march into Poland, the Vistula,
  East Prussia and Berlin, France's Saar, Alpine and Rhine offensives,
  Britain's East African campaign and D-Day, built up for with carriers. A
  step can be linked directly: `/campaign/?walk=12&plan=nuclear`.
- **Atomic bomb**: the Nuclear Weapon technology gives one bomb; more are
  built in the Military tab (300 mln zł, 6 months). In war, a bomber squadron
  drops one on an enemy army or capital (War tab): two bombs, or one on the
  capital, force a surrender — and every nation turns against Poland; a
  nuclear enemy strikes back.

Design and status: [docs/POLAND_1921_PLAN.md](docs/POLAND_1921_PLAN.md).
Tests: `go test ./internal/campaign`. After changing the game rules,
check the walkthroughs with `go run ./cmd/walkthrough [-plan nuclear|barbarossa|soviet|france|britain|usa|japan]` (the log of
the recorded game; `-steps` lists the highlights). The server records it in memory on the
first request, so it always follows the current rules. The map is rebuilt with
`scripts/fetch_mapdata.sh` and `go run ./cmd/mapbuild` from public-domain
Natural Earth and NOAA ETOPO1 data.

## Tech Stack

- **Backend**: Go with WebSocket for real-time updates
- **Frontend**: HTML5 Canvas with vanilla JavaScript
- **Architecture**: Server-authoritative game state

## Prerequisites

- Go 1.21 or later
- Modern web browser (Chrome, Firefox, Safari, Edge)

## Building & Running

```bash
# Clone the repository
git clone <repository-url>
cd civilization

# Build the server
make

# Run the server
make run
```

The server starts at [http://localhost:8888](http://localhost:8888)

## Project Structure

```
civilization/
├── cmd/server/main.go           # Entry point
├── internal/
│   ├── game/                    # Core game logic
│   │   ├── game.go              # GameState, turn processing
│   │   ├── player.go            # Player struct
│   │   ├── map.go               # Map, Tile, terrain types
│   │   ├── unit.go              # Units, movement
│   │   ├── city.go              # Cities, production
│   │   ├── combat.go            # Combat resolution
│   │   ├── actions.go           # Player actions
│   │   └── constants.go         # Balance constants
│   ├── mapgen/                  # Map generation
│   │   ├── generator.go         # Main generator
│   │   └── noise.go             # Perlin noise
│   ├── ai/                      # AI opponents
│   │   ├── ai.go                # AI controller
│   │   ├── strategy.go          # Decision making
│   │   └── pathfinding.go       # A* pathfinding
│   └── api/                     # HTTP/WebSocket layer
│       ├── server.go            # HTTP server
│       ├── websocket.go         # WebSocket hub
│       └── messages.go          # Message types
├── web/                         # Frontend
│   ├── index.html
│   ├── css/style.css
│   └── js/
│       ├── main.js              # Bootstrap
│       ├── game.js              # Client state
│       ├── renderer.js          # Canvas rendering
│       ├── input.js             # Mouse/keyboard
│       ├── ui.js                # UI management
│       ├── websocket.js         # WS client
│       ├── sprites.js           # Sprite management
│       └── config.js            # Configuration
├── assets/                      # Game assets
│   ├── tiles/                   # Terrain sprites
│   ├── units/                   # Unit sprites
│   └── resources/               # Resource sprites
├── go.mod
└── README.md
```

## Controls

### Mouse
- **Left Click**: Select units/cities, interact with UI
- **Right Click + Drag**: Pan the map
- **Scroll Wheel / Touchpad**: Pan the map
- **Minimap Click**: Jump to location

### Keyboard
| Key | Action |
|-----|--------|
| Arrow Keys | Move selected unit / Pan map |
| Shift + Arrows | Pan map |
| Numpad 1-9 | 8-directional unit movement |
| M | Enter move mode |
| A | Enter attack mode |
| F | Fortify unit |
| B | Build city (settlers only) |
| R | Build road (settlers only) |
| Space / S | Skip unit |
| Tab | Select next unit |
| Enter | End turn |
| C | Center on selected unit |

## Game Mechanics

### Terrain Types
| Terrain | Movement Cost | Defense Bonus | Food | Production |
|---------|---------------|---------------|------|------------|
| Ocean | - (impassable) | - | 1 | 0 |
| Grassland | 1 | 1.0x | 2 | 0 |
| Plains | 1 | 1.0x | 1 | 1 |
| Desert | 1 | 1.0x | 0 | 0 |
| Hills | 2 | 1.5x | 1 | 2 |
| Mountains | 3 | 2.0x | 0 | 1 |
| Forest | 2 | 1.5x | 1 | 2 |

### Units
| Type | Attack | Defense | Movement | Cost | Special |
|------|--------|---------|----------|------|---------|
| Settler | 0 | 1 | 1 | 40 | Can found cities, build roads |
| Warrior | 1 | 1 | 1 | 10 | - |
| Phalanx | 1 | 2 | 1 | 20 | - |
| Archer | 2 | 1 | 1 | 20 | - |
| Horseman | 2 | 1 | 2 | 20 | - |
| Catapult | 6 | 1 | 1 | 40 | - |

### Buildings
| Building | Cost | Effect |
|----------|------|--------|
| Barracks | 40 | Units built are veterans |
| Granary | 60 | Keep 50% food on growth |
| Walls | 80 | 2x defense in city |

## Configuration

The server listens on port 8080 by default. Configuration can be modified in:
- `cmd/server/main.go` - Server settings
- `web/js/config.js` - Client settings

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Inspired by Sid Meier's Civilization (1991)
- Built with Go and vanilla JavaScript
