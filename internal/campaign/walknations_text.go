package campaign

import "fmt"

// The narration of the great powers' walkthroughs. Every text reads the
// game as it stands: a world that goes another way than history is told
// as it is.

// at: whether this is the month of a turning point.
func (r *recorder) at(year, month int) bool { return r.c.Date.Year == year && r.c.Date.Month == month }

// warStep: a step on the War tab, or a note that we are at peace.
func (r *recorder) warStep(id, title, intro, peace string) {
	if len(r.c.Wars) == 0 {
		r.snapAt(WalkStep{ID: id, Title: title, Tab: "world", Text: r.nationWarText(peace)})
		return
	}
	r.snapAt(WalkStep{ID: id, Title: title, Tab: "war", Text: r.nationWarText(intro)})
}

// --- The Soviet Union ---------------------------------------------------

func sovietSteps(r *recorder) {
	c := r.c
	p := c.Player()
	switch {
	case r.at(1921, 1):
		r.nationIntro("The Soviet Union, January 1921", `
<p><b>From the NEP to the war with Germany.</b> This walkthrough plays the Soviet Union from the end of the Civil War to the war with Germany, following history at every fork: the New Economic Policy, Stalin, the Five-Year Plans, the purge of the Red Army and the pact with Hitler.</p>
<p>The country lies in ruins: industry makes a fifth of its pre-war output, the rouble is worthless, and the sailors of Kronstadt and the peasants of Tambov are in revolt. What it has is size — the largest country on earth, the coal of the Don and the iron of the Urals.</p>`)
	case r.at(1924, 2):
		r.snapAt(WalkStep{ID: "stalin", Title: "Stalin", Tab: "politics", Text: `
<p>The Politics tab. Lenin is dead, and the recorded player follows Stalin: "socialism in one country" — build up the Soviet state first, export the revolution later. One party, no elections: the regime lives on the loyalty of the army and the security police, and on stability.</p>`})
	case r.at(1929, 1):
		r.snapAt(WalkStep{ID: "five-year", Title: "The Five-Year Plan", Tab: "map", MapMode: "industry", View: "home", Text: fmt.Sprintf(`
<p>The Industry map mode. The First Five-Year Plan industrialises at any cost: steelworks in the Urals, power stations, tractor and tank works in Kharkov, oil in the Caucasus. The recorded player places the projects province by province — far from the western border, where an invader cannot reach them.</p>
<p>The price is paid by the countryside: forced collectivisation and famine (stability is %.0f).</p>`, p.Stability)})
	case r.at(1937, 7):
		text := `<p>The Military tab. ` + r.forces() + `</p>`
		if c.Flags["purge"] {
			text += `<p>The Great Terror has taken the Red Army's marshals, most of its generals and thousands of officers. Colonels now command corps: until mid-1942 our army fights below its strength, and Hitler knows it.</p>`
		}
		r.snapAt(WalkStep{ID: "purge", Title: "The purge", Tab: "military", Text: text})
	case r.at(1939, 11):
		r.warStep("poland", "The share of Poland", `
<p>The pact with Hitler is signed and the secret protocol divides Eastern Europe. While Germany breaks the Polish army in the west, the Red Army crosses the eastern border "to protect the Ukrainian and Belarusian population".</p>`, `
<p>The pact with Hitler is signed. Germany is at war in the west; we are not — yet.</p>`)
	case r.at(1941, 7):
		if w := c.war("GER"); w != nil {
			r.snapAt(WalkStep{ID: "barbarossa", Title: "22 June 1941", Tab: "war", Text: r.nationWarText(`
<p>Operation Barbarossa: three million German soldiers cross the border along its whole length. The first weeks belong to the attacker — our airfields and depots are lost in days, and the purged officer corps learns its trade under fire. Part of the army still stands in the Far East, facing Japan.</p>
<p>The general staff fights; the recorded player keeps the war economy running. Every province lost takes its factories with it — the plants beyond the Urals are what the war will be won with.</p>`)})
		} else {
			r.snapAt(WalkStep{ID: "barbarossa", Title: "Summer 1941", Tab: "world", Text: r.nationWarText(`<p>Germany has not attacked. ` + r.forces() + ` Hitler weighs the Red Army against his own.</p>`)})
		}
	case r.at(1942, 1):
		r.warStep("winter", "The first winter", `<p>January 1942.`+r.fallen()+` `+r.forces()+`</p>`, `<p>January 1942: the Soviet Union is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	case r.at(1943, 7):
		r.warStep("tide", "Summer 1943", `<p>`+r.fallen()+` `+r.forces()+`</p>`, `<p>Summer 1943, and the Soviet Union is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	}
}

// --- France -------------------------------------------------------------

func frenchSteps(r *recorder) {
	c := r.c
	switch {
	case r.at(1921, 1):
		r.nationIntro("France, January 1921", `
<p><b>The Maginot Line and the war with Germany.</b> This walkthrough plays France from the victory of 1918 to the Second World War, following history: reconstruction, the franc, alliances with Poland and Czechoslovakia, the Maginot Line, Munich — and the war for Poland in September 1939.</p>
<p>France won the war but lost 1.4 million men; its north-east is a field of ruins. Germany is to pay for it, and France's safety rests on its army, its alliances in the East and the demilitarised Rhineland.</p>`)
	case r.at(1928, 1):
		r.snapAt(WalkStep{ID: "franc", Title: "The Poincaré franc", Tab: "charts", Text: `
<p>The Charts tab. The franc has been stabilised at a fifth of its pre-war value: inflation is over and the budget balanced. With money sound, the recorded player invests — coal, steel, power, the car and aircraft works of the Paris region.</p>`})
	case r.at(1936, 4):
		text := `<p>Hover over Alsace-Lorraine: <b>the Maginot Line</b> stands, a chain of forts that doubles the defence of the province. It ends at the Belgian border — Belgium was an ally, and fortifying against it was thought impossible. That gap is where Germany will come.</p>
<p>The recorded player adds fortifications of its own in Burgundy and the Nord. ` + r.forces() + `</p>`
		r.snapAt(WalkStep{ID: "maginot", Title: "The Maginot Line", Tab: "map", MapMode: "political", View: "home", Text: text})
	case r.at(1938, 10):
		r.snapAt(WalkStep{ID: "munich", Title: "After Munich", Tab: "world", Text: `
<p>The World tab. At Munich, Britain and France gave the Sudetenland to Hitler; Czechoslovakia, France's ally, has lost its fortifications. ` + r.forces() + ` Rearmament now has to make up for lost years.</p>`})
	case r.at(1939, 11):
		r.warStep("war", "War", `
<p>France has gone to war for Poland. The army mobilises behind the Maginot Line; the recorded player leaves the directives to the general staff. A quiet front in the West — the "phoney war" — lets Germany send most of its army east.</p>`, `
<p>France is not at war.</p>`)
	case r.at(1940, 7):
		text := `<p>Summer 1940. `
		if c.Flags["fall_gelb"] || c.controller("BEL") != "BEL" {
			text += `Germany has come through the Low Countries, round the Maginot Line. `
		}
		r.warStep("1940", "Summer 1940", text+r.forces()+`</p>`, `<p>Summer 1940: France is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	case r.at(1942, 1):
		r.warStep("1942", "1942", `<p>January 1942.`+r.fallen()+` `+r.forces()+`</p>`, `<p>January 1942: France is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	case r.at(1944, 1):
		r.warStep("1944", "1944", `<p>January 1944.`+r.fallen()+` `+r.forces()+`</p>`, `<p>January 1944: France is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	}
}

// --- Britain ------------------------------------------------------------

func britishSteps(r *recorder) {
	c := r.c
	switch {
	case r.at(1921, 1):
		r.nationIntro("Britain, January 1921", `
<p><b>Empire, appeasement and the war at sea.</b> This walkthrough plays Britain from the end of the Great War to the Second World War, following history: the return to gold, the slump, appeasement and Munich, the guarantee to Poland — and a war fought at sea and in the air.</p>
<p>Britain rules a quarter of the world, from Canada to India and Malaya, and the largest navy on earth guards it. But the war has cost it its savings and a generation; the City wants the pound back on gold, and the Treasury wants economies.</p>`)
	case r.at(1931, 10):
		r.snapAt(WalkStep{ID: "slump", Title: "The slump", Tab: "charts", Text: fmt.Sprintf(`
<p>The Charts tab. The world slump has reached Britain: unemployment soars, and the recorded player defends the currency. GDP is %s.</p>
<p>An empire is also a market: the Ottawa conference (1932) will close it to the rest of the world with tariffs.</p>`, fmtNum(c.Player().GDP))})
	case r.at(1936, 1):
		r.snapAt(WalkStep{ID: "rearm", Title: "The Navy and the RAF", Tab: "military", Text: `
<p>The Military tab. An island empire builds the Navy first — destroyers and submarines for the convoys, carriers when naval aviation allows — then fighters for the RAF and bombers. The army comes last. ` + r.forces() + `</p>`})
	case r.at(1938, 10):
		r.snapAt(WalkStep{ID: "munich", Title: "Munich", Tab: "world", Text: `
<p>The World tab. Chamberlain has flown to Munich and given the Sudetenland to Hitler: "peace for our time". The recorded player follows him — Britain is not ready to fight. ` + r.forces() + `</p>`})
	case r.at(1939, 11):
		r.warStep("war", "War", `
<p>Britain has kept its guarantee to Poland and declared war. Where there is no land front, the war is fought at sea and in the air: submarines and destroyers against the U-boats, fighters and bombers in the sky. The War tab shows the balance of each front.</p>`, `
<p>Britain is not at war.</p>`)
	case r.at(1940, 9):
		r.warStep("battle", "Autumn 1940", `<p>`+r.forces()+` Watch the air war in the monthly report: the bombing costs GDP and stability on both sides.</p>`, `<p>Britain is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	case r.at(1942, 1):
		text := `<p>January 1942. `
		if c.Flags[FlagPearlHarbor] {
			text += `Japan has struck in the Pacific: Malaya, Burma and India are now in danger, and the Navy must fight on two oceans. `
		}
		r.warStep("1942", "Two oceans", text+r.forces()+`</p>`, `<p>January 1942: Britain is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	case r.at(1944, 1):
		r.warStep("1944", "1944", `<p>January 1944.`+r.fallen()+` `+r.forces()+`</p>`, `<p>January 1944: Britain is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	}
}

// --- The United States --------------------------------------------------

func americanSteps(r *recorder) {
	c := r.c
	switch {
	case r.at(1921, 1):
		r.nationIntro("The United States, January 1921", `
<p><b>From boom to the arsenal of democracy.</b> This walkthrough plays the United States from the twenties to the Second World War, following history: the boom, the Crash, neutrality while Europe and Asia go to war, Pearl Harbor — and the war across two oceans, fleet by fleet and landing by landing: North Africa, Sicily, Italy, the Pacific islands, Normandy.</p>
<p>America makes a third of the world's industrial goods and has lent Europe the money for its war; the Senate has refused the League of Nations. Its army is small, its navy second to none but Britain's.</p>`)
	case r.at(1929, 11):
		r.snapAt(WalkStep{ID: "crash", Title: "The Crash", Tab: "charts", Text: `
<p>The Charts tab. Black Thursday: the stock market has crashed, and the recorded player defends the gold dollar, as Hoover did. Watch GDP and unemployment over the next years — the price of deflation.</p>`})
	case r.at(1937, 8):
		r.snapAt(WalkStep{ID: "china", Title: "Japan in China", Tab: "world", Text: `
<p>The World tab. Japan has invaded China. America protests, sells Japan oil and scrap iron — and watches. ` + r.forces() + `</p>`})
	case r.at(1940, 7):
		r.snapAt(WalkStep{ID: "europe", Title: "Europe at war", Tab: "world", Text: r.nationWarText(`
<p>The World tab lists the wars between the other powers. America stays neutral, but the recorded player builds: carriers and destroyers for two oceans, aircraft, tanks. ` + r.forces() + `</p>`)})
	case r.at(1941, 8):
		r.snapAt(WalkStep{ID: "embargo", Title: "The oil embargo", Tab: "world", Text: `
<p>America, Britain and the Netherlands have frozen Japanese assets and stopped selling it oil. Japan has oil for a year or two: it must give up China, or take the oil of the Dutch East Indies — and to do that, strike America first.</p>`})
	case r.at(1942, 1):
		text := `<p>January 1942. `
		if c.Flags[FlagPearlHarbor] {
			text = `<p>On 7 December Japanese carriers struck Pearl Harbor: the battle line of the Pacific Fleet lies sunk or burning in the harbour, but the carriers were at sea. Japanese troops are landing in the Philippines and Malaya; Germany and Italy have declared war too.</p>
<p>America fights on two oceans. The War tab shows each front — at first all at sea and in the air, for there is no land front until our armies go ashore. The recorded player forms two fleets, sends them to win the sea off each beach, and lands armies there in history's order: the first counter-offensive in the Pacific, Torch in North Africa, Sicily and Salerno, the islands towards Japan, and Normandy. `
		}
		r.warStep("pearl", "Pearl Harbor", text+r.forces()+`</p>`, `<p>January 1942: America is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	case r.at(1943, 7):
		r.warStep("1943", "1943", `<p>`+r.fallen()+` `+r.forces()+`</p>`, `<p>Summer 1943: America is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	}
}

// --- Japan --------------------------------------------------------------

func japaneseSteps(r *recorder) {
	c := r.c
	switch {
	case r.at(1921, 1):
		r.nationIntro("Japan, January 1921", `
<p><b>The road to Pearl Harbor.</b> This walkthrough plays Japan from the Washington Conference to the Pacific War, following history at every fork: Taishō democracy, the bank panic, Manchuria and the army's rise, the war with China, the oil embargo and the strike at Pearl Harbor.</p>
<p>Japan was on the winning side in 1918 and is the only non-Western great power — but it has little coal, less iron and almost no oil. Everything its industry and its navy need comes by sea.</p>`)
	case r.at(1923, 10):
		r.snapAt(WalkStep{ID: "earthquake", Title: "The earthquake", Tab: "charts", Text: `
<p>The Charts tab. The Great Kantō earthquake has destroyed Tokyo and Yokohama; the recorded player rebuilds with reconstruction bonds, and the debt will weigh on the banks for years.</p>`})
	case r.at(1931, 10):
		r.snapAt(WalkStep{ID: "manchuria", Title: "Manchukuo", Tab: "map", MapMode: "political", View: "home", Text: r.nationWarText(`
<p>The Kwantung Army has seized Manchuria on its own, and the recorded player backs it, as Tokyo did. From now on the army, not the cabinet, makes policy.</p>`)})
	case r.at(1937, 8):
		r.warStep("china", "The war with China", `
<p>Shots at the Marco Polo Bridge have become a full war. China trades space for time: it gives in only when most of the country that matters is lost. The War tab shows the front.</p>`, `<p>Japan is not at war.</p>`)
	case r.at(1940, 10):
		r.snapAt(WalkStep{ID: "axis", Title: "The Axis", Tab: "agreements", Text: `
<p>The Agreements tab. Japan has signed the Tripartite Pact with Germany and Italy. ` + r.forces() + `</p>`})
	case r.at(1941, 8):
		r.snapAt(WalkStep{ID: "embargo", Title: "The oil embargo", Tab: "industry", Text: `
<p>The Industry tab: watch the oil line in the goods table. America, Britain and the Netherlands have stopped selling Japan oil, and the reserves will last a year or two. Give up China — or take the oil of the Dutch East Indies.</p>`})
	case r.at(1942, 1):
		text := `<p>January 1942. `
		if c.Flags[FlagPearlHarbor] {
			text = `<p>The Hull note was answered with war, and the army is landing in Malaya, the Philippines and the Dutch East Indies. `
			if h := c.Struck["USA:pacific"]; h > 0 {
				text += fmt.Sprintf(`The Kidō Butai sailed in the first days of the war and its aircraft caught the American battle line at anchor in Pearl Harbor: %.0f%% of the ships there sunk or crippled. America's shipyards will need a year to make up the loss — that year is Japan's. `, h*100)
			} else {
				text += `The carriers never struck Pearl Harbor: the American fleet is intact and on alert. `
			}
			text += `Japan must win quickly: America's industry is many times ours. `
		}
		r.warStep("pacific", "The Pacific War", text+r.forces()+`</p>`, `<p>January 1942: Japan is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	case r.at(1942, 8):
		r.warStep("tide", "Summer 1942", `<p>`+r.fallen()+` `+r.forces()+`</p>`, `<p>Japan is at peace.`+r.fallen()+` `+r.forces()+`</p>`)
	}
}
