package main

import "sort"

// item: one picture. Subject is what is drawn; the set gives the style.
type item struct {
	ID      string
	Subject string
}

// set: a group of pictures sharing a style, a shape and a treatment.
type set struct {
	Name   string
	Style  string // prompt template; %s is the subject
	Aspect string // Gemini aspect ratio
	Key    bool   // magenta background keyed out to a transparent PNG; else a JPEG
	Size   int    // processed size: the longer side (keyed) or the width (JPEG)
	// Despill removes any magenta tint, also inside the subject (smoke the
	// model painted over the background); off where purple is wanted.
	Despill bool
	Items   []item
}

// despillItems: pictures of a set without Despill whose magenta tint
// is removed anyway (windows and rotors the background showed through).
var despillItems = map[string]bool{"GBR_motorised": true, "ITA_motorised": true, "any_helicopter": true}

func (s *set) ext() string {
	if s.Key {
		return ".png"
	}
	return ".jpg"
}

func setNames() []string {
	var n []string
	for _, s := range sets {
		n = append(n, s.Name)
	}
	sort.Strings(n)
	return n
}

// The rules every picture keeps: no likeness of a real person, no writing
// (the model garbles it, and the game localises its text), no emblems.
const noPeopleNoText = `People appear only as anonymous figures — seen from behind, from a distance, small, or in shadow — never a portrait or likeness of any real person.
No text, no letters, no numbers, no captions, no signs with writing, no flags with emblems, no swastikas or other political symbols, no border or frame.`

const unitStyle = `Create a single game sprite of %s.
Style: a painted, semi-realistic tabletop-miniature look for a Second World War grand strategy game; muted period colours; soft light from the upper left; crisp clean silhouette.
Composition: side view facing right, slight three-quarter angle from above; the whole subject visible, centred, filling about 80%% of the frame with a margin all round.
Background: solid flat pure magenta (#FF00FF) everywhere around the subject — no ground, no cast shadow, no gradient, no scenery.
No text, no letters, no numbers, no border, no frame, no national insignia or political symbols.`

const techStyle = `Create a single icon for a technology in a twentieth-century grand strategy game: %s.
Style: a painted, semi-realistic object with bold, simple, readable shapes, like a premium strategy-game icon; muted period colours with one warm highlight; soft light from the upper left; crisp clean silhouette that reads at 48 pixels.
Composition: the object alone, centred, filling about 80%% of the frame, slight three-quarter view.
Background: solid flat pure magenta (#FF00FF) everywhere — no ground, no cast shadow, no gradient, no scenery, no circle or badge behind it.
No text, no letters, no numbers, no border, no frame, no national insignia or political symbols.`

const eventStyle = `Create the illustration for an event card in a grand strategy game about the twentieth century: %s.
Style: a painted illustration in the manner of a mid-century oil painting or lithograph; muted, warm period colours; a strong, simple composition with clear light and shadow; reads well at small size.
` + noPeopleNoText

const bannerStyle = `Create a wide panoramic header painting for one screen of a grand strategy game about the twentieth century: %s.
Style: a painted illustration in the manner of a mid-century oil painting; muted, warm period colours; calm, atmospheric, with the main interest in the centre and quieter, darker edges.
The painting fills the whole frame edge to edge: no title, no caption, no lettering of any kind, no white margins or torn-paper edges.
` + noPeopleNoText

const buildingStyle = `Create a single building piece for a city-builder style strategy game set in the 1920s–1950s: %s.
Style: a painted, semi-realistic isometric miniature on a small square patch of grass or ground, like a premium strategy-game building icon; muted period colours; soft light from the upper left; crisp clean silhouette that reads at 40 pixels.
Composition: isometric view from above at about 30 degrees, the whole piece centred, filling about 80%% of the frame.
Background: solid flat pure magenta (#FF00FF) everywhere around the piece — no cast shadow on the background, no gradient, no scenery beyond the patch.
No text, no letters, no numbers, no signs with writing, no border, no frame, no flags, no national insignia or political symbols.`

const portraitStyle = `Create a head-and-shoulders portrait for an adviser card in a grand strategy game set between the world wars: %s.
The person is entirely invented, a fictional character who must not resemble any real historical or living person.
Style: a painted oil portrait in the manner of the 1930s, muted warm colours, a plain dark background, soft light from the left; the face clearly visible and friendly-serious.
No text, no letters, no name plate, no medals or insignia of any real country, no flags, no political symbols, no border or frame.`

var sets = []*set{
	{Name: "units", Style: unitStyle, Aspect: "1:1", Key: true, Size: 128, Items: []item{
		{"GER_infantry", "a German Wehrmacht rifleman of 1941 in a field-grey uniform and M35 steel helmet, carrying a Kar98k rifle, marching"},
		{"GER_armour", "a German Panzer III medium tank of 1941 in dark grey paint, with a short 50 mm gun"},
		{"SOV_infantry", "a Soviet Red Army rifleman of 1941 in a khaki gymnastyorka tunic and SSh-40 steel helmet, carrying a Mosin-Nagant rifle, marching"},
		{"SOV_armour", "a Soviet T-34 model 1941 medium tank in olive-green paint: a low hull with steeply sloped armour all round, a small cast turret set far forward with a 76 mm gun, five large rubber-rimmed road wheels on each side (Christie suspension, no return rollers) and wide tracks"},
		{"POL_infantry", "a Polish Army infantryman of 1939 in a khaki uniform and wz. 31 steel helmet, carrying a Mauser rifle, marching"},
		{"POL_armour", "a Polish 7TP light tank of 1939: a small, boxy, riveted tank, much smaller than a medium tank, with one small round turret carrying a short 37 mm gun, a raised engine deck, and Vickers-style suspension of small road wheels paired in bogies with leaf springs; painted in three-colour camouflage of green, sand and brown"},

		{"GER_cavalry", "a German cavalryman of 1939 in field grey and a steel helmet on a brown horse, rifle slung on his back, at a walk"},
		{"GER_artillery", "a German 10.5 cm leFH 18 field howitzer of 1940 in dark grey, with two large spoked steel wheels and split trail, barrel raised"},
		{"GER_motorised", "a German Opel Blitz army lorry of 1940 in dark grey with a canvas-covered cargo bed"},
		{"GER_air", "a German Messerschmitt Bf 109 E fighter of 1940 in flight, splinter camouflage of greens over light blue underside, no markings"},
		{"SOV_cavalry", "a Soviet cavalryman of 1941 in a khaki tunic and a pilotka side cap on a chestnut horse, a sabre at his side and a rifle on his back, at a walk"},
		{"SOV_artillery", "a Soviet 76 mm ZiS-3 divisional field gun of 1942 in olive green, with a low gun shield, two road wheels and split trail"},
		{"SOV_motorised", "a Soviet GAZ-AA army lorry of 1941 in olive green with an open wooden cargo bed"},
		{"SOV_air", "a Soviet Yakovlev Yak-1 fighter of 1941 in flight, olive-green upper surfaces and light blue underside, no markings"},
		{"POL_cavalry", "a Polish uhlan cavalryman of 1939 in a khaki uniform and steel helmet on a bay horse, a lance held upright and a carbine on his back, at a walk"},
		{"POL_artillery", "a Polish 75 mm field gun wz. 1897 of 1939 in olive drab, with two tall spoked wooden wheels and a gun shield"},
		{"POL_motorised", "a Polish Polski Fiat 621 army lorry of 1939 in olive drab with a canvas-covered cargo bed"},
		{"POL_air", "a Polish PZL P.11 gull-winged fighter of 1939 in flight, khaki-olive upper surfaces, no markings"},

		{"FRA_infantry", "a French Army infantryman of 1940 in a mustard-khaki greatcoat with the front corners buttoned back and an Adrian steel helmet, carrying a Lebel rifle, marching"},
		{"FRA_armour", "a French Char B1 bis heavy tank of 1940: a tall, long, riveted hull with a hull-mounted short 75 mm howitzer low in the front, a small turret with a 47 mm gun, and tracks running all the way round the hull side; painted in green and brown camouflage"},
		{"GBR_infantry", "a British Army infantryman of 1940 in khaki battledress and a Brodie steel helmet, carrying a Lee-Enfield rifle, marching"},
		{"GBR_armour", "a British Matilda II infantry tank of 1940: heavily armoured, with long armoured side skirts over the tracks with mud chutes, a small cast turret with a 2-pounder gun; painted in light stone and green"},
		{"USA_infantry", "a United States Army infantryman of 1943 in olive drab uniform and an M1 steel helmet, carrying an M1 Garand rifle, marching"},
		{"USA_armour", "an American M4 Sherman medium tank of 1943 in olive drab, with a rounded cast hull, a 75 mm gun in the turret and vertical volute bogie suspension"},
		{"ITA_infantry", "an Italian Army infantryman of 1940 in a grey-green uniform and an M33 steel helmet, carrying a Carcano rifle, marching"},
		{"ITA_armour", "an Italian M13/40 medium tank of 1940: a small riveted tank with a 47 mm gun in a small turret, in sand-coloured paint"},

		{"JPN_infantry", "an Imperial Japanese Army infantryman of 1941 in a khaki-olive uniform and a Type 90 steel helmet covered with netting, puttees on his legs, carrying an Arisaka rifle with a long bayonet, marching"},
		{"JPN_armour", "a Japanese Type 97 Chi-Ha medium tank of 1941: a small riveted hull, a small turret with a short 57 mm gun and a horseshoe-shaped radio antenna round the turret top, small road wheels; painted in three-colour camouflage of brown, green and sand with thin yellow stripes, no markings"},
		{"JPN_cavalry", "a Japanese cavalryman of 1937 in a khaki-olive uniform and a peaked field cap on a small brown horse, a sabre at his side and a carbine on his back, at a walk"},
		{"JPN_artillery", "a Japanese Type 91 10 cm field howitzer of 1937 in olive brown, with two spoked wheels, a small gun shield and split trail, barrel raised"},
		{"JPN_motorised", "a Japanese Isuzu Type 94 army lorry of 1940 in khaki-olive with a canvas-covered cargo bed"},
		{"JPN_air", "a Japanese Nakajima Ki-43 fighter of 1942 in flight: a slim single-engine radial fighter with a bubble canopy, dark green upper surfaces and pale grey underside, no markings"},
		{"USA_cavalry", "a United States Army cavalryman of 1940 in olive drab uniform and an M1917 steel helmet on a bay horse, a rifle in a saddle scabbard, at a walk"},
		{"USA_artillery", "an American M2A1 105 mm howitzer of 1943 in olive drab, with two rubber-tyred wheels, a small gun shield and split trail, barrel raised"},
		{"USA_motorised", "an American GMC CCKW two-and-a-half-ton army truck of 1943 in olive drab, six wheels, with a canvas-covered cargo bed"},
		{"USA_air", "an American P-51D Mustang fighter of 1944 in flight, bare polished aluminium with an olive-drab anti-glare panel in front of the bubble canopy, no markings"},
		{"GBR_cavalry", "a British yeomanry cavalryman of 1940 in khaki battledress and a Brodie steel helmet on a dark bay horse, a rifle in a saddle bucket, at a walk"},
		{"GBR_artillery", "a British Ordnance QF 25-pounder field gun of 1941 in dark green, with two rubber-tyred wheels, a box trail and a round firing platform carried beneath it"},
		{"GBR_motorised", "a British Bedford QL army lorry of 1941 in khaki-green with a canvas-covered cargo bed"},
		{"GBR_air", "a British Supermarine Spitfire Mk I fighter of 1940 in flight, with elliptical wings, dark earth and dark green camouflage on top and sky-blue underside, no markings"},
		{"FRA_cavalry", "a French dragoon of 1940 in a mustard-khaki uniform and an Adrian steel helmet on a grey horse, a carbine on his back and a sabre at his side, at a walk"},
		{"FRA_artillery", "a French Canon de 75 modèle 1897 field gun of 1940 in khaki-green, with two tall spoked wooden wheels, a gun shield and a single trail"},
		{"FRA_motorised", "a French Laffly S20 army lorry of 1940 in khaki-green, with a canvas-covered cargo bed"},
		{"FRA_air", "a French Dewoitine D.520 fighter of 1940 in flight, slim and pointed, green, brown and grey-blue camouflage on top and pale grey underside, no markings"},
		{"ITA_cavalry", "an Italian cavalryman of 1941 in a grey-green uniform and an M33 steel helmet on a chestnut horse, a sabre at his side and a carbine on his back, at a walk"},
		{"ITA_artillery", "an Italian Obice da 75/18 howitzer of 1940 in grey-green, with two spoked steel wheels, a small gun shield and split trail, barrel raised"},
		{"ITA_motorised", "an Italian Fiat 626 army lorry of 1940 in sand-coloured paint, with a canvas-covered cargo bed"},
		{"ITA_air", "an Italian Macchi C.202 Folgore fighter of 1942 in flight, sand-coloured upper surfaces with small green blotches and light grey underside, no markings"},
		{"CHN_infantry", "a Chinese National Revolutionary Army infantryman of 1938 in a grey-blue cotton uniform, puttees and a German-style M35 steel helmet, carrying a Hanyang rifle, marching"},

		// Generic pictures for any nation (unitPic prefers any_<unit>).
		{"any_carrier", "an aircraft carrier of about 1942 under way, a long grey hull shown down to the waterline with a flat wooden flight deck and a small island superstructure on the right side, a few single-engine aircraft parked at the stern; no sea or water around it beyond a small white wake at the waterline"},
		{"any_paratroopers", "a paratrooper of about 1943 descending under an open round khaki parachute, in an olive jump smock and a round steel helmet, a rifle strapped to his side, no insignia"},
		{"any_aa", "a towed anti-aircraft gun of about 1940 on a cruciform mount with four folding outriggers, its long barrel pointed steeply up into the sky, painted olive green"},
		{"any_jet_fighter", "a swept-wing jet fighter of about 1970 in flight, grey-green camouflage on top and light grey underside, a pointed nose and a single tail fin, no markings"},
		{"any_helicopter", "a military transport helicopter of about 1970 in flight, olive drab, a single main rotor and a tail rotor, open side door, no markings"},
		{"any_mbt", "a main battle tank of about 1980: a low, angular hull and wide flat turret of composite armour, a long smoothbore gun with a thermal sleeve, side skirts over the tracks; painted in green, brown and black camouflage, no markings"},
		{"any_missile", "a mobile ballistic missile launcher of about 1970: a long olive-green missile raised at an angle on an eight-wheeled military truck, no markings"},
		{"any_bomber", "a twin-engine medium bomber of about 1940 in flight, with a glazed nose, olive-green upper surfaces and a light grey underside, no markings"},
		{"any_destroyer", "a destroyer warship of about 1939 under way, a long narrow grey hull shown down to the waterline with a bow wave, two funnels, gun turrets fore and aft and torpedo tubes amidships; no sea or water around it beyond a small white wake at the waterline"},
		{"any_submarine", "a submarine of about 1940 surfaced and under way, a long low grey hull shown down to the waterline, a conning tower with a deck gun in front of it; no sea or water around it beyond a small white wake at the waterline"},
	}},

	{Name: "tech", Style: techStyle, Aspect: "1:1", Key: true, Size: 112, Items: []item{
		{"electrification", "a heavy industrial electric motor with copper windings and a bright electric spark"},
		{"steel", "a steel ladle pouring glowing molten steel"},
		{"chemistry", "laboratory glassware: a retort and two flasks with coloured liquids"},
		{"automotive", "a black 1930s family car"},
		{"synthetic_fuel", "a steel fuel barrel in front of a small distillation column"},
		{"mass_production", "three identical machined gears on a short conveyor belt"},
		{"land_consolidation", "a surveyor's tripod theodolite standing on a neat patchwork of rectangular green and gold fields"},
		{"fertilisers", "a burlap sack spilling white granules beside sprouting green wheat"},
		{"mechanised_farming", "a 1930s farm tractor with big rear wheels"},
		{"rail_unification", "a black steam locomotive with red wheels"},
		{"port_engineering", "a harbour crane on a stone quay with a small cargo ship"},
		{"power_grid", "a steel lattice high-voltage pylon with power lines"},
		{"radio", "a 1930s wooden table radio receiver with a round speaker grille"},
		{"modern_administration", "a wooden filing cabinet with an open drawer of folders and a rubber stamp on top"},
		{"university_reform", "a stack of leather-bound books with an academic mortarboard cap on top"},
		{"modern_physics", "a glowing model of an atom: a nucleus with three elliptical electron orbits"},
		{"radiochemistry", "a small lead container with a glowing green glass vial"},
		{"cryptology", "a brass cipher disk with two concentric rings of engraved, abstract symbols"},
		{"enigma", "a cipher machine in a wooden box with three rotors and a keyboard of blank keys"},
		{"electronics", "three glowing vacuum tubes on a small chassis"},
		{"radar", "a radar antenna: a tall mast with a lattice dish"},
		{"naval_aviation", "a carrier aircraft with folded wings and a tail hook on a short stretch of wooden flight deck, an arrester wire across the deck"},
		{"jet_propulsion", "a jet engine with a flame from the exhaust"},
		{"fission", "an atomic nucleus splitting in two with a burst of bright energy"},
		{"enrichment", "a row of tall silver centrifuge cylinders"},
		{"reactor", "a nuclear reactor pile: a block of graphite with control rods and a faint blue glow"},
		{"nuclear_weapon", "a small atomic mushroom cloud"},
		{"infantry_weapons", "a light machine gun on a bipod"},
		{"anti_tank", "a small anti-tank gun with a gun shield"},
		{"anti_aircraft", "an anti-aircraft gun with its barrel pointing steeply up"},
		{"aviation", "a silver 1930s monoplane fighter in flight"},
		{"tanks", "a 1930s tank with a turret"},
		{"motorisation", "an olive-green 1930s army lorry"},
		{"radio_command", "a military field radio set with a headset and a whip antenna"},
		{"motorways", "a curving four-lane motorway on a concrete bridge"},
		{"rocketry", "a liquid-fuelled rocket rising on a flame"},
		{"computers", "an early electronic computer cabinet with rows of dials, switches and lights"},
		{"transistor", "a single transistor with three wire legs, enlarged"},
		{"helicopters", "a 1950s helicopter"},
		{"ballistic_missiles", "a white ballistic missile standing on its launch pad"},
		{"thermonuclear", "a huge thermonuclear fireball with a ring of cloud"},
		{"nuclear_power", "two cooling towers of a nuclear power station with white steam"},
		{"main_battle_tank", "a modern main battle tank with a long gun"},
		{"television", "a 1950s television set with a glowing screen"},
		{"containerisation", "stacked steel shipping containers in different colours under a gantry crane"},
		{"satellites", "an artificial satellite with solar panels"},
		{"green_revolution", "golden ears of wheat with green leaves"},
		{"microelectronics", "a microchip with gold pins"},
		{"automation", "an orange industrial robot arm"},
		{"precision_weapons", "a guided missile with a targeting crosshair"},
		{"internet", "a globe wrapped in glowing network lines and nodes"},
	}},

	{Name: "events", Style: eventStyle, Aspect: "16:9", Key: false, Size: 1024, Items: []item{
		{"earthquake", "a great city of wooden houses and brick buildings in flames after an earthquake, collapsed roofs and a vast column of smoke over a bay, people fleeing in the distance"},
		{"terror", "a dark city street at night in the 1930s, a black closed car waiting under a single street lamp by an apartment block, lit windows, figures in long coats seen from behind"},
		{"naval_treaty", "a line of grey battleships and cruisers at anchor in a harbour under an overcast sky, their guns trained fore and aft, a small launch carrying officers across the water"},
		{"market_returns", "a busy market square in a Russian town of the 1920s: peasants selling grain and vegetables from carts, small shops reopening, onion domes in the distance"},
		{"treaty", "diplomats in morning coats signing a treaty at a long table in an ornate hall with chandeliers, pens and seals on the table"},
		{"secret_pact", "two diplomats shaking hands at night across a table in a dim, vast hall, a single lamp, a map of Eastern Europe on the table"},
		{"armistice", "delegates around a table in a railway dining carriage in a forest clearing, an officer handing over a document"},
		{"crisis_map", "statesmen leaning over a large map of Central Europe in a smoky conference room at night"},
		{"parliament", "a parliament chamber in session: a semicircle of benches, deputies standing to vote, the speaker's rostrum, tall windows"},
		{"coup", "soldiers and an armoured car on a city bridge in May 1926, smoke rising over a European capital, onlookers watching"},
		{"torchlight", "a torchlight march through a German city street at night, a long column of torches, buildings lit orange, seen from above"},
		{"new_money", "freshly printed banknotes being stacked by clerks in a central bank vault with gold bars"},
		{"bankers", "bankers in a wood-panelled New York office with a ticker-tape machine, a window over skyscrapers"},
		{"crash", "an anxious crowd in the street outside a stock exchange with classical columns, October 1929, papers in the wind"},
		{"customs", "a border customs post with a striped barrier and a long line of halted freight wagons, customs officers inspecting"},
		{"mines", "coal-mine pithead towers and slag heaps in Upper Silesia under a smoky sky, miners walking to a shift"},
		{"port", "a new harbour being built: cranes, a long concrete breakwater, a cargo ship entering, workers on the quay"},
		{"steelworks", "a brand-new steelworks rising in a pine forest in the 1930s, blast furnaces, scaffolding and railway sidings"},
		{"matches", "a match factory floor with stacks of matchboxes and workers at machines"},
		{"axis_parade", "a long military parade along a wide avenue of a Mediterranean capital past ancient ruins, columns of soldiers and tanks"},
		{"occupation", "troops and lorries marching across a bridge into an old Central European city, silent crowds lining the street"},
		{"mobilisation", "soldiers in summer uniforms digging trenches at the edge of a wheat field, summer 1939, a village in the distance"},
		{"invasion", "tanks and infantry crossing a border at dawn, a broken barrier, dive bombers overhead, smoke on the horizon"},
		{"ruins", "a European city in ruins after the war, broken walls, a lone tram line, people clearing rubble"},
		{"laboratory", "a physics laboratory of the 1930s with glowing apparatus, coils and a scientist seen from behind at a blackboard of formulas"},
		{"atom_bomb", "an atomic mushroom cloud rising over a desert at dawn"},
		{"iron_curtain", "a barbed-wire border with a watchtower at dusk cutting across a snowy field"},
		{"aid_ships", "cargo ships unloading sacks of grain and machinery in a European harbour, cranes and dockers"},
		{"funeral", "a vast state funeral procession in a snowy city square, black and red mourning banners without emblems, crowds"},
		{"europe", "statesmen signing a treaty in a modern 1950s conference hall in Rome, photographers' flashes"},
		{"space", "a rocket lifting off at night from a launch pad on a steppe, a bright star-like satellite in the sky"},
		{"africa", "a joyful crowd in an African capital celebrating independence in 1960, a new flag without emblems rising on a pole"},
		{"blockade", "a grey warship intercepting a freighter at sea in 1962, seen from the air, a patrol plane overhead"},
		{"oil", "a long queue of 1970s cars at a closed petrol station, an empty forecourt"},
		{"shipyard_strike", "workers gathered at a shipyard gate decorated with flowers, giant cranes behind, 1980"},
		{"wall_falls", "a jubilant crowd standing on top of a concrete wall at night, 1989, someone with a hammer"},
		{"pandemic", "an empty city square with a few masked people and pigeons, 2020"},
		{"telegram", "a desk by a window with a telegram, a telephone, a map and a cup of coffee, morning light"},
	}},

	{Name: "banners", Style: bannerStyle, Aspect: "21:9", Key: false, Size: 1400, Items: []item{
		{"economy", "the ministry of finance: a desk with ledgers, coins, banknotes and an abacus under a green lamp, tall windows behind"},
		{"agreements", "a negotiating table in a bank boardroom with leather chairs, open contracts, a fountain pen and a globe"},
		{"politics", "a parliament chamber with a semicircle of benches and a gallery, in warm light"},
		{"military", "a barracks parade ground with rows of soldiers, field guns and lorries, morning mist"},
		{"industry", "a vast factory hall with lathes, overhead cranes and sparks from a furnace"},
		{"war", "an army staff room: a large map table with unit counters, telephones, field radios and officers seen from behind"},
		{"research", "a university laboratory with blackboards of formulas, glassware, a radio set and books"},
		{"world", "an embassy reception hall with a large globe, maps on the walls and diplomats talking in small groups"},
		{"title", "a sweeping panorama of Europe between the wars at dusk: a river port city with steamships and cranes on the left, factory chimneys and a railway viaduct with a steam train in the middle, a column of soldiers and lorries on a country road and biplanes in a glowing sky on the right; the left third of the picture darker and calmer, for a menu over it"},
		{"charts", "a statistics office: long tables with ledgers, hand-drawn line graphs and bar charts pinned to the walls, a mechanical calculator, clerks seen from behind"},
	}},

	{Name: "buildings", Style: buildingStyle, Aspect: "1:1", Key: true, Size: 96, Despill: true, Items: []item{
		{"railway", "a small railway station with a platform, a short stretch of track and a steam locomotive"},
		{"industry", "a brick factory with a saw-tooth roof and a tall chimney"},
		{"power", "a coal power station with two chimneys and a transformer yard"},
		{"coal_mine", "a coal mine: a steel pithead tower with a winding wheel and a black slag heap"},
		{"iron_mine", "an open-pit iron ore mine with reddish terraces and a small loading tower"},
		{"oil_wells", "two wooden oil derricks with a pump and a storage tank"},
		{"steelworks", "a steelworks with a blast furnace, glowing orange, and a chimney"},
		{"refinery", "an oil refinery with a distillation tower, pipes and round storage tanks"},
		{"synthetic_fuel", "a chemical plant with tall reaction towers, pipes and a gas holder"},
		{"arms_works", "an armament works: a long grey factory hall with field guns lined up outside"},
		{"vehicle_works", "a tank and lorry factory: an assembly hall with a tank and a lorry outside"},
		{"aircraft_works", "an aircraft works: a curved-roof hangar with a propeller monoplane in front of it"},
		{"shipyard", "a shipyard: a slipway with a ship's hull under construction and a tall crane, by the water"},
		{"school", "a two-storey village school with a bell on the roof and a small yard"},
		{"land_reform", "a small new farmstead with a cottage, a barn and neat strips of fields"},
		{"fort", "a concrete bunker with a gun slit, half-buried, with anti-tank obstacles in front"},
		{"port", "a harbour quay with a crane, a warehouse and a cargo ship moored alongside"},
	}},

	{Name: "portraits", Style: portraitStyle, Aspect: "3:4", Key: false, Size: 360, Items: []item{
		{"finance", "a minister of the treasury, a careful man in his fifties with spectacles, a dark three-piece suit and a fountain pen in his pocket"},
		{"diplomat", "a foreign minister, an elegant woman in her forties in a dark tailored suit with a pearl necklace, composed and shrewd"},
		{"general", "a chief of the general staff, a grey-haired officer in his fifties in a plain khaki service uniform without any badges"},
		{"scientist", "a physicist, a woman in her thirties in a white laboratory coat with her hair pinned up, thoughtful"},
		{"industrialist", "an industrialist, a broad-shouldered man in his forties in a tweed suit with rolled-up blueprints under his arm"},
		{"politician", "a prime minister, a man in his sixties with a grey moustache in a dark suit and a bow tie, tired but resolute"},
		{"banker", "an international banker, a slim man in his fifties in a pinstripe suit with a pocket watch chain"},
		{"admiral", "a naval chief of staff, a weather-beaten officer in his fifties in a plain dark navy uniform without any badges"},
	}},

	{Name: "goods", Style: techStyle, Aspect: "1:1", Key: true, Size: 96, Items: []item{
		{"coal", "a heap of shiny black coal lumps in a small mine cart"},
		{"iron", "a pile of rust-red iron ore rocks"},
		{"oil", "a wooden barrel of crude oil with black oil dripping"},
		{"steel", "a stack of steel I-beams and a steel ingot"},
		{"fuel", "a green metal jerrycan of fuel"},
		{"power", "a large bright electric lightning bolt over a porcelain insulator"},
	}},

	{Name: "doctrines", Style: eventStyle, Aspect: "4:3", Key: false, Size: 480, Items: []item{
		{"defensive", "a line of concrete bunkers and trenches with infantry and field guns behind barbed wire, seen from behind the line"},
		{"mobile", "a column of tanks, armoured cars and lorries racing across open plains with cavalry on the flank, dust rising"},
		{"mass", "a vast parade ground filled with thousands of reservists in long rows, drilling with rifles"},
	}},
}
