package worldmap

// Political geography of January 1921, hand-authored.
// Modern Natural Earth countries (ADM0_A3 codes) are mapped to their 1921
// owners, then hand-drawn polygons correct the borders that changed since
// (Poland, Germany, Danzig, Romania, Czechoslovakia, Finland, Italy).
// Coordinates are approximate (± ~20 km), good enough for 27 km tiles.

// Owners1921 lists the political entities of 1921. The first entry is
// "no owner" (sea, unclaimed land).
var Owners1921 = []Owner{
	{"", "", ""},
	{"POL", "Poland", "#d8333f"},
	{"GER", "Germany", "#6b6b6b"},
	{"DAN", "Free City of Danzig", "#c9a227"},
	{"SOV", "Soviet Russia", "#9c2a2a"},
	{"FRA", "France", "#6f7fd6"},
	{"GBR", "United Kingdom", "#c8506b"},
	{"USA", "United States", "#4b8a57"},
	{"ITA", "Italy", "#5da35d"},
	{"CZE", "Czechoslovakia", "#4aa3a3"},
	{"ROU", "Romania", "#d9b13b"},
	{"HUN", "Hungary", "#7c9c4a"},
	{"AUT", "Austria", "#d98c8c"},
	{"LTU", "Lithuania", "#b7c94a"},
	{"LVA", "Latvia", "#8e3b5e"},
	{"EST", "Estonia", "#6fa58f"},
	{"FIN", "Finland", "#e0e0f0"},
	{"SWE", "Sweden", "#d6c04a"},
	{"NOR", "Norway", "#b04a4a"},
	{"DNK", "Denmark", "#c96f4a"},
	{"NLD", "Netherlands", "#e08a2e"},
	{"BEL", "Belgium", "#c9b04a"},
	{"LUX", "Luxembourg", "#c98fb7"},
	{"CHE", "Switzerland", "#e05050"},
	{"ESP", "Spain", "#e0c040"},
	{"PRT", "Portugal", "#3f9a6a"},
	{"YUG", "Kingdom of Serbs, Croats and Slovenes", "#7a5ab0"},
	{"BGR", "Bulgaria", "#5a9a3a"},
	{"GRC", "Greece", "#b9a6d6"},
	{"ALB", "Albania", "#a04040"},
	{"TUR", "Turkey", "#b8862e"},
	{"ISL", "Iceland", "#c0b0a0"},
	{"IRN", "Persia", "#6aa06a"},
	{"AFG", "Afghanistan", "#a08a5a"},
	{"SAU", "Nejd & Hejaz", "#8aa05a"},
	{"YEM", "Yemen", "#a07a5a"},
	{"ETH", "Ethiopia", "#9a6a3a"},
	{"LBR", "Liberia", "#5a7aa0"},
	{"CHN", "Republic of China", "#d0a050"},
	{"MNG", "Mongolia", "#b06a3a"},
	{"JPN", "Japan", "#e07a8a"},
	{"THA", "Siam", "#6ab0a0"},
	{"NPL", "Nepal", "#a05a7a"},
	{"BTN", "Bhutan", "#c08a4a"},
	{"CAN", "Canada", "#d06a6a"},
	{"AUS", "Australia", "#d0905a"},
	{"NZL", "New Zealand", "#90b070"},
	{"ZAF", "South Africa", "#7aa05a"},
	{"MEX", "Mexico", "#6a9a5a"},
	{"BRA", "Brazil", "#5ab05a"},
	{"ARG", "Argentina", "#c0c090"},
	{"CHL", "Chile", "#c05a5a"},
	{"PER", "Peru", "#b07a5a"},
	{"COL", "Colombia", "#d0c05a"},
	{"VEN", "Venezuela", "#a05ab0"},
	{"BOL", "Bolivia", "#5aa080"},
	{"PRY", "Paraguay", "#9a7ab0"},
	{"URY", "Uruguay", "#80a0a0"},
	{"ECU", "Ecuador", "#c0a07a"},
	{"CUB", "Cuba", "#5a5ab0"},
	{"HTI", "Haiti", "#8a5a8a"},
	{"DOM", "Dominican Republic", "#5a8a8a"},
	{"GTM", "Guatemala", "#7a8a5a"},
	{"HND", "Honduras", "#5a8ab0"},
	{"SLV", "El Salvador", "#8ab05a"},
	{"NIC", "Nicaragua", "#b08a5a"},
	{"CRI", "Costa Rica", "#5ab08a"},
	{"PAN", "Panama", "#b05a8a"},
	{"AND", "Andorra", "#c0c05a"},
}

// countryOwner1921 maps modern countries (Natural Earth ADM0_A3) to 1921
// owners. Countries not listed are left without an owner.
var countryOwner1921 = map[string]string{
	// Europe
	"POL": "GER", // the 1921 Polish polygon below takes most of it back
	"DEU": "GER", "FRA": "FRA", "GBR": "GBR", "IRL": "GBR", "ITA": "ITA", "SMR": "ITA", "VAT": "ITA",
	"CZE": "CZE", "SVK": "CZE", "ROU": "ROU", "MDA": "ROU", "HUN": "HUN", "AUT": "AUT", "LIE": "CHE",
	"LTU": "LTU", "LVA": "LVA", "EST": "EST", "FIN": "FIN", "ALD": "FIN", "SWE": "SWE", "NOR": "NOR",
	"DNK": "DNK", "FRO": "DNK", "GRL": "DNK", "ISL": "ISL", "NLD": "NLD", "BEL": "BEL", "LUX": "LUX",
	"CHE": "CHE", "ESP": "ESP", "PRT": "PRT", "AND": "AND", "MCO": "FRA",
	"SRB": "YUG", "HRV": "YUG", "SVN": "YUG", "BIH": "YUG", "MNE": "YUG", "MKD": "YUG", "KOS": "YUG",
	"BGR": "BGR", "GRC": "GRC", "ALB": "ALB", "TUR": "TUR", "CYP": "GBR", "CYN": "GBR", "MLT": "GBR",
	// Soviet Russia (the USSR is formed in Dec 1922; Ukraine, Belarus and
	// Transcaucasia are Soviet republics allied with the RSFSR)
	"RUS": "SOV", "BLR": "SOV", "UKR": "SOV", "GEO": "SOV", "ARM": "SOV", "AZE": "SOV",
	"KAZ": "SOV", "UZB": "SOV", "TKM": "SOV", "KGZ": "SOV", "TJK": "SOV",
	// British Empire
	"IND": "GBR", "PAK": "GBR", "BGD": "GBR", "MMR": "GBR", "LKA": "GBR", "MYS": "GBR", "SGP": "GBR",
	"BRN": "GBR", "KAS": "GBR", "EGY": "GBR", "SDN": "GBR", "SDS": "GBR", "KEN": "GBR", "UGA": "GBR",
	"TZA": "GBR", "ZMB": "GBR", "MWI": "GBR", "ZWE": "GBR", "BWA": "GBR", "LSO": "GBR", "SWZ": "GBR",
	"NGA": "GBR", "GHA": "GBR", "SLE": "GBR", "GMB": "GBR", "SOL": "GBR", "IRQ": "GBR", "JOR": "GBR",
	"ISR": "GBR", "PSX": "GBR", "KWT": "GBR", "ARE": "GBR", "QAT": "GBR", "BHR": "GBR", "OMN": "GBR",
	"GUY": "GBR", "BLZ": "GBR", "JAM": "GBR", "BHS": "GBR", "TTO": "GBR", "BRB": "GBR", "FJI": "GBR",
	"SLB": "GBR", "HKG": "GBR", "MUS": "GBR", "FLK": "GBR", "BMU": "GBR", "MDV": "GBR", "SYC": "GBR",
	// Dominions
	"CAN": "CAN", "AUS": "AUS", "PNG": "AUS", "NZL": "NZL", "ZAF": "ZAF", "NAM": "ZAF",
	// French Empire
	"DZA": "FRA", "TUN": "FRA", "MAR": "FRA", "MRT": "FRA", "SEN": "FRA", "MLI": "FRA", "BFA": "FRA",
	"NER": "FRA", "GIN": "FRA", "CIV": "FRA", "BEN": "FRA", "TGO": "FRA", "CMR": "FRA", "TCD": "FRA",
	"CAF": "FRA", "COG": "FRA", "GAB": "FRA", "MDG": "FRA", "DJI": "FRA", "SYR": "FRA", "LBN": "FRA",
	"VNM": "FRA", "LAO": "FRA", "KHM": "FRA", "COM": "FRA", "NCL": "FRA", "PYF": "FRA", "ATF": "FRA",
	// Other empires
	"SAH": "ESP", "GNQ": "ESP",
	"AGO": "PRT", "MOZ": "PRT", "GNB": "PRT", "TLS": "PRT", "CPV": "PRT", "STP": "PRT", "MAC": "PRT",
	"COD": "BEL", "RWA": "BEL", "BDI": "BEL",
	"LBY": "ITA", "ERI": "ITA", "SOM": "ITA",
	"IDN": "NLD", "SUR": "NLD",
	"USA": "USA", "PHL": "USA", "PRI": "USA", "GUM": "USA", "ASM": "USA", "VIR": "USA",
	"JPN": "JPN", "KOR": "JPN", "PRK": "JPN", "TWN": "JPN",
	// Independent states
	"IRN": "IRN", "AFG": "AFG", "SAU": "SAU", "YEM": "YEM", "ETH": "ETH", "LBR": "LBR", "CHN": "CHN",
	"MNG": "MNG", "THA": "THA", "NPL": "NPL", "BTN": "BTN",
	"MEX": "MEX", "BRA": "BRA", "ARG": "ARG", "CHL": "CHL", "PER": "PER", "COL": "COL", "VEN": "VEN",
	"BOL": "BOL", "PRY": "PRY", "URY": "URY", "ECU": "ECU", "CUB": "CUB", "HTI": "HTI", "DOM": "DOM",
	"GTM": "GTM", "HND": "HND", "SLV": "SLV", "NIC": "NIC", "CRI": "CRI", "PAN": "PAN",
}

// colonyNames gives region names to colonial territories (modern code → 1921 name).
var colonyNames = map[string]string{
	"IND": "British India", "PAK": "British India (North-West)", "BGD": "Bengal", "MMR": "Burma",
	"LKA": "Ceylon", "MYS": "Malaya", "EGY": "Egypt", "SDN": "Anglo-Egyptian Sudan", "SDS": "Southern Sudan",
	"KEN": "Kenya", "UGA": "Uganda", "TZA": "Tanganyika", "ZMB": "Northern Rhodesia", "MWI": "Nyasaland",
	"ZWE": "Southern Rhodesia", "BWA": "Bechuanaland", "NGA": "Nigeria", "GHA": "Gold Coast",
	"SLE": "Sierra Leone", "GMB": "Gambia", "SOL": "British Somaliland", "IRQ": "Mesopotamia",
	"JOR": "Transjordan", "ISR": "Palestine", "PSX": "Palestine", "IRL": "Ireland", "GUY": "British Guiana",
	"DZA": "Algeria", "TUN": "Tunisia", "MAR": "Morocco", "MRT": "Mauritania", "SEN": "Senegal",
	"MLI": "French Sudan", "BFA": "Upper Volta", "NER": "Niger", "GIN": "French Guinea", "CIV": "Ivory Coast",
	"BEN": "Dahomey", "TGO": "Togoland", "CMR": "Cameroun", "TCD": "Chad", "CAF": "Ubangi-Shari",
	"COG": "Middle Congo", "GAB": "Gabon", "MDG": "Madagascar", "DJI": "French Somaliland", "SYR": "Syria",
	"LBN": "Lebanon", "VNM": "Indochina (Annam & Tonkin)", "LAO": "Laos", "KHM": "Cambodia",
	"SAH": "Spanish Sahara", "AGO": "Angola", "MOZ": "Mozambique", "GNB": "Portuguese Guinea",
	"COD": "Belgian Congo", "RWA": "Ruanda-Urundi", "BDI": "Ruanda-Urundi", "LBY": "Libya", "ERI": "Eritrea",
	"SOM": "Italian Somaliland", "IDN": "Dutch East Indies", "SUR": "Suriname", "PHL": "Philippines",
	"KOR": "Korea", "PRK": "Korea", "TWN": "Formosa", "GRL": "Greenland", "NAM": "South West Africa",
	"PNG": "Papua", "UKR": "Ukraine", "BLR": "Byelorussia", "GEO": "Georgia", "ARM": "Armenia",
	"AZE": "Azerbaijan", "KAZ": "Kazakh Steppe", "UZB": "Turkestan", "TKM": "Turkmenia", "KGZ": "Kirghizia",
	"TJK": "Tajikistan", "SVK": "Slovakia", "MDA": "Bessarabia",
	"SRB": "Serbia", "HRV": "Croatia", "SVN": "Slovenia", "BIH": "Bosnia", "MNE": "Montenegro", "MKD": "Macedonia",
}

// Override polygons (lon, lat), applied in order after the country mapping.
type override struct {
	owner string
	name  string // region name for the covered tiles ("" keeps the base region)
	poly  [][2]float64
}

var overrides1921 = []override{
	// East Prussia (Königsberg) — today the Kaliningrad oblast.
	{"GER", "East Prussia", [][2]float64{{19.6, 54.42}, {19.9, 54.96}, {21.2, 55.3}, {22.4, 55.1},
		{22.9, 54.95}, {22.85, 54.36}, {22.0, 54.33}, {20.5, 54.3}}},
	// The Second Polish Republic (borders after the Treaty of Riga and the
	// Upper Silesian partition; includes the Vilnius region).
	{"POL", "", [][2]float64{
		{17.98, 54.83}, {18.4, 54.8}, {18.8, 54.62}, {18.56, 54.47}, {18.42, 54.38}, {18.33, 54.25},
		{18.55, 54.12}, {18.78, 54.1}, {18.8, 53.95}, {18.85, 53.75}, {19.1, 53.6}, {19.45, 53.4},
		{19.8, 53.32}, {20.1, 53.3}, {20.6, 53.25}, {21.2, 53.27}, {21.6, 53.42}, {22.0, 53.5},
		{22.4, 53.62}, {22.6, 53.9}, {22.8, 54.36}, {23.3, 54.25}, {23.7, 54.1}, {24.0, 54.05},
		{24.4, 54.3}, {24.7, 54.75}, {25.0, 55.0}, {25.6, 55.3}, {26.3, 55.6}, {26.6, 55.75},
		{27.6, 55.8}, {28.2, 55.65}, {27.8, 55.1}, {27.6, 54.6}, {27.3, 54.2}, {27.0, 53.7},
		{26.9, 53.35}, {27.0, 52.9}, {27.4, 52.3}, {27.7, 51.6}, {27.6, 51.2}, {27.3, 50.8},
		{27.2, 50.4}, {26.7, 50.1}, {26.3, 49.9}, {26.15, 49.5}, {26.2, 49.0}, {26.4, 48.55},
		{25.6, 48.5}, {25.2, 48.26}, {24.9, 47.95}, {24.2, 48.35}, {23.5, 48.72}, {22.6, 49.08},
		{22.1, 49.2}, {21.5, 49.42}, {20.9, 49.35}, {20.3, 49.4}, {19.9, 49.2}, {19.5, 49.4},
		{19.0, 49.4}, {18.85, 49.5}, {18.6, 49.75}, {18.4, 49.95}, {18.35, 50.2}, {18.6, 50.35},
		{18.8, 50.5}, {18.7, 50.75}, {18.4, 50.95}, {18.1, 51.2}, {17.5, 51.4}, {17.2, 51.55},
		{16.9, 51.6}, {16.6, 51.75}, {16.3, 51.95}, {16.0, 52.1}, {15.8, 52.3}, {15.95, 52.6},
		{16.2, 52.85}, {16.6, 53.05}, {17.2, 53.2}, {17.45, 53.45}, {17.35, 53.75}, {17.5, 54.0},
		{17.75, 54.3}, {17.85, 54.6}}},
	// Free City of Danzig.
	{"DAN", "Danzig", [][2]float64{{18.56, 54.47}, {18.42, 54.38}, {18.33, 54.25}, {18.55, 54.12},
		{18.8, 54.1}, {19.1, 54.1}, {19.25, 54.25}, {19.3, 54.36}, {19.0, 54.38}, {18.7, 54.43}}},
	// Carpathian Ruthenia (Czechoslovakia).
	{"CZE", "Subcarpathian Ruthenia", [][2]float64{{22.1, 48.4}, {22.15, 48.95}, {22.6, 49.1}, {23.5, 48.72},
		{24.2, 48.35}, {24.85, 47.8}, {24.0, 47.95}, {23.0, 47.98}, {22.6, 48.1}}},
	// Bessarabia and Bukovina (Romania).
	{"ROU", "Bessarabia", [][2]float64{{24.9, 47.7}, {25.2, 48.05}, {25.6, 48.45}, {26.4, 48.56}, {27.0, 48.45},
		{27.6, 48.42}, {28.2, 48.1}, {28.9, 47.6}, {29.3, 47.15}, {29.6, 46.8}, {29.95, 46.5},
		{30.35, 46.05}, {29.75, 45.4}, {29.6, 45.2}, {28.2, 45.4}, {27.0, 46.5}, {26.0, 47.5}}},
	// Southern Dobruja (Romania 1913–1940).
	{"ROU", "Southern Dobruja", [][2]float64{{26.4, 44.1}, {27.3, 44.15}, {28.6, 43.75}, {28.6, 43.4},
		{28.0, 43.35}, {27.0, 43.7}, {26.4, 43.95}}},
	// Finnish Karelia and Petsamo.
	{"FIN", "Karelia", [][2]float64{{27.75, 60.55}, {29.3, 60.15}, {30.0, 60.15}, {30.6, 60.75}, {32.9, 61.25},
		{31.6, 62.1}, {30.0, 62.0}}},
	{"FIN", "Petsamo", [][2]float64{{28.4, 69.05}, {29.3, 69.8}, {31.5, 69.75}, {31.0, 69.5}, {30.0, 69.0}, {29.0, 68.9}}},
	// Julian March, Istria (Italy, Treaty of Rapallo 1920).
	{"ITA", "Julian March", [][2]float64{{13.6, 46.5}, {13.85, 46.4}, {14.15, 46.0}, {14.3, 45.7}, {14.45, 45.35},
		{14.2, 45.05}, {13.9, 44.8}, {13.5, 45.1}, {13.4, 45.6}}},
}

// Terrain corrections (hand-drawn): the Polesie (Pripet) marshes.
var marshPolys = [][][2]float64{
	{{24.0, 52.4}, {25.5, 52.65}, {27.5, 52.45}, {29.5, 52.15}, {30.6, 51.6}, {28.5, 51.3}, {26.0, 51.35}, {24.4, 51.6}},
}

// Arid areas not covered by Natural Earth desert polygons.
var aridPolys = [][][2]float64{
	{{35, 32}, {48, 30}, {56, 24}, {59, 22}, {52, 16}, {43, 13}, {38, 20}, {34, 28}},           // Arabia
	{{50, 35}, {62, 36}, {66, 30}, {61, 25}, {54, 27}, {50, 30}},                               // Iranian plateau
	{{52, 46}, {62, 46}, {68, 43}, {64, 38}, {55, 38}, {52, 42}},                               // Turan
	{{120, -20}, {135, -18}, {141, -25}, {138, -32}, {125, -31}, {117, -27}},                   // Australian interior
	{{-120, 43}, {-114, 42}, {-111, 37}, {-114, 33}, {-118, 35}, {-120, 39}},                   // Great Basin
	{{-17, 28}, {0, 30}, {20, 31}, {33, 28}, {36, 20}, {33, 16}, {15, 17}, {0, 18}, {-16, 18}}, // Sahara band
	{{76, 46}, {96, 45}, {106, 42}, {98, 38}, {80, 37}, {75, 40}},                              // Tarim & Gobi
}

// Region seeds: owners whose territory is split into several provinces by
// nearest seed. Poland's seeds are the 1921 voivodeship capitals.
var regionSeeds = map[string][]struct {
	Name     string
	Lon, Lat float64
}{
	"POL": {
		{"Warsaw Voivodeship", 21.01, 52.23}, {"Łódź Voivodeship", 19.46, 51.76}, {"Kielce Voivodeship", 20.63, 50.87},
		{"Lublin Voivodeship", 22.57, 51.25}, {"Białystok Voivodeship", 23.16, 53.13}, {"Wilno Land", 25.6, 54.85},
		{"Nowogródek Voivodeship", 25.82, 53.6}, {"Polesie Voivodeship", 25.4, 52.15}, {"Wołyń Voivodeship", 25.6, 50.85},
		{"Lwów Voivodeship", 23.2, 49.9}, {"Stanisławów Voivodeship", 24.71, 48.85}, {"Tarnopol Voivodeship", 25.6, 49.4},
		{"Kraków Voivodeship", 20.3, 49.9}, {"Silesian Voivodeship", 18.85, 50.1}, {"Poznań Voivodeship", 17.0, 52.3},
		{"Pomeranian Voivodeship", 18.3, 53.6},
	},
	"GER": {
		{"East Prussia", 20.8, 54.2}, {"Pomerania", 15.5, 53.6}, {"Brandenburg & Berlin", 13.4, 52.4},
		{"Silesia", 17.0, 51.0}, {"Saxony", 12.9, 51.1}, {"Bavaria", 11.6, 48.6}, {"Rhineland", 7.0, 50.2},
		{"Hanover", 9.5, 52.6}, {"Schleswig-Holstein & Hamburg", 9.8, 54.0}, {"Württemberg & Baden", 8.9, 48.5},
		{"Westphalia", 7.8, 51.7}, {"Hesse & Thuringia", 9.8, 50.6}, {"Mecklenburg", 12.2, 53.7},
	},
	"SOV": {
		{"Petrograd", 31.0, 59.5}, {"Moscow", 37.6, 55.75}, {"Kiev", 30.5, 50.4}, {"Kharkov", 36.2, 49.9},
		{"Minsk", 28.5, 53.9}, {"Odessa", 30.7, 47.0}, {"Smolensk", 32.0, 54.8}, {"Don", 40.0, 47.5},
		{"Tsaritsyn", 44.5, 49.0}, {"Kazan", 49.1, 55.8}, {"Arkhangelsk", 42.0, 64.0}, {"Urals", 60.6, 56.8},
		{"Transcaucasia", 44.8, 41.7}, {"Turkestan", 66.0, 41.0}, {"Kazakh Steppe", 68.0, 48.0},
		{"Western Siberia", 75.0, 57.0}, {"Central Siberia", 95.0, 60.0}, {"Irkutsk", 104.0, 53.0},
		{"Yakutia", 125.0, 64.0}, {"Far East", 135.0, 50.0}, {"Kamchatka & Chukotka", 165.0, 64.0},
		{"Murmansk & Karelia", 33.5, 66.0}, {"Volga", 46.0, 53.0}, {"Voronezh", 39.2, 51.7},
	},
	"FRA": {
		{"Île-de-France", 2.35, 48.85}, {"Normandy & Brittany", -1.5, 48.3}, {"Nord", 3.0, 50.3},
		{"Alsace-Lorraine", 6.8, 48.6}, {"Lyonnais", 4.8, 45.8}, {"Provence", 5.8, 43.7}, {"Aquitaine", -0.6, 44.8},
		{"Languedoc", 2.5, 43.6}, {"Loire", 0.7, 47.3}, {"Burgundy", 4.8, 47.3},
	},
	"GBR": {{"England", -1.5, 52.5}, {"Scotland", -4.0, 56.8}, {"Wales", -3.6, 52.3}, {"Ireland", -7.8, 53.2}},
	"ITA": {{"Northern Italy", 10.0, 45.3}, {"Central Italy", 12.5, 42.8}, {"Southern Italy", 15.5, 40.6}, {"Sicily", 14.2, 37.5}, {"Sardinia", 9.0, 40.0}},
	"CZE": {{"Bohemia", 14.4, 50.0}, {"Moravia & Silesia", 17.2, 49.5}, {"Slovakia", 19.5, 48.7}},
	"ROU": {{"Wallachia", 25.5, 44.6}, {"Transylvania", 24.0, 46.5}, {"Moldavia", 27.0, 47.0}, {"Dobruja", 28.3, 44.4}},
	"USA": {{"Northeast", -75.0, 41.5}, {"South", -86.0, 33.0}, {"Midwest", -90.0, 42.0}, {"Great Plains", -100.0, 41.0},
		{"Texas", -99.0, 31.0}, {"Mountain West", -110.0, 41.0}, {"Pacific Coast", -121.0, 40.0}, {"Alaska", -150.0, 64.0}},
	"CAN": {{"Eastern Canada", -72.0, 47.0}, {"Ontario", -82.0, 48.0}, {"Prairies", -105.0, 53.0}, {"British Columbia", -124.0, 54.0}, {"Northern Territories", -110.0, 65.0}},
	"CHN": {{"North China", 116.0, 38.0}, {"Yangtze", 114.0, 30.5}, {"South China", 112.0, 24.0}, {"Manchuria", 126.0, 45.0},
		{"Sichuan", 104.0, 30.0}, {"Xinjiang", 85.0, 41.0}, {"Tibet", 90.0, 32.0}, {"Inner Mongolia", 112.0, 42.0}},
	"BRA": {{"Southeast Brazil", -46.0, -22.0}, {"Northeast Brazil", -39.0, -8.0}, {"Amazonia", -60.0, -4.0}, {"South Brazil", -52.0, -28.0}, {"Centre-West", -54.0, -15.0}},
	"AUS": {{"New South Wales", 147.0, -33.0}, {"Queensland", 145.0, -21.0}, {"Western Australia", 120.0, -26.0}, {"South Australia & NT", 134.0, -24.0}, {"Victoria & Tasmania", 145.0, -38.0}, {"Papua", 145.0, -6.0}},
}

// Cities of about 1921 with contemporary names; Pop in millions (metro, approx.).
var cities1921 = []struct {
	Name     string
	Lon, Lat float64
	Pop      float64
	Capital  bool
}{
	// Poland
	{"Warsaw", 21.01, 52.23, 0.94, true}, {"Łódź", 19.46, 51.76, 0.45, false}, {"Lwów", 24.03, 49.84, 0.22, false},
	{"Kraków", 19.94, 50.06, 0.18, false}, {"Poznań", 16.93, 52.41, 0.17, false}, {"Wilno", 25.28, 54.69, 0.13, false},
	{"Katowice", 19.02, 50.26, 0.12, false}, {"Lublin", 22.57, 51.25, 0.09, false}, {"Białystok", 23.16, 53.13, 0.08, false},
	{"Częstochowa", 19.12, 50.81, 0.08, false}, {"Sosnowiec", 19.13, 50.29, 0.09, false}, {"Bydgoszcz", 18.0, 53.12, 0.09, false},
	{"Toruń", 18.6, 53.01, 0.04, false}, {"Gdynia", 18.53, 54.52, 0.002, false}, {"Brześć", 23.65, 52.1, 0.03, false},
	{"Łuck", 25.33, 50.75, 0.02, false}, {"Stanisławów", 24.71, 48.92, 0.03, false}, {"Tarnopol", 25.6, 49.55, 0.03, false},
	{"Kielce", 20.63, 50.87, 0.04, false}, {"Radom", 21.15, 51.4, 0.06, false}, {"Grodno", 23.83, 53.68, 0.04, false},
	{"Pińsk", 26.1, 52.12, 0.03, false}, {"Nowogródek", 25.82, 53.6, 0.01, false}, {"Przemyśl", 22.77, 49.78, 0.05, false},
	// Germany & Danzig
	{"Berlin", 13.4, 52.52, 3.9, true}, {"Hamburg", 10.0, 53.55, 1.0, false}, {"Munich", 11.58, 48.14, 0.63, false},
	{"Cologne", 6.96, 50.94, 0.63, false}, {"Breslau", 17.04, 51.11, 0.53, false}, {"Königsberg", 20.51, 54.71, 0.26, false},
	{"Stettin", 14.55, 53.43, 0.23, false}, {"Leipzig", 12.37, 51.34, 0.6, false}, {"Dresden", 13.74, 51.05, 0.58, false},
	{"Frankfurt", 8.68, 50.11, 0.43, false}, {"Essen", 7.01, 51.46, 0.44, false}, {"Gleiwitz", 18.67, 50.29, 0.07, false},
	{"Danzig", 18.65, 54.35, 0.36, true},
	// Soviet Russia
	{"Moscow", 37.62, 55.75, 1.0, true}, {"Petrograd", 30.32, 59.94, 0.72, false}, {"Kiev", 30.52, 50.45, 0.37, false},
	{"Kharkov", 36.23, 49.99, 0.29, false}, {"Odessa", 30.73, 46.48, 0.43, false}, {"Minsk", 27.57, 53.9, 0.1, false},
	{"Smolensk", 32.05, 54.78, 0.07, false}, {"Rostov", 39.7, 47.23, 0.18, false}, {"Tsaritsyn", 44.51, 48.71, 0.08, false},
	{"Kazan", 49.12, 55.79, 0.15, false}, {"Baku", 49.87, 40.41, 0.26, false}, {"Tiflis", 44.79, 41.72, 0.23, false},
	{"Tashkent", 69.24, 41.3, 0.3, false}, {"Yekaterinburg", 60.6, 56.84, 0.08, false}, {"Omsk", 73.37, 54.98, 0.15, false},
	{"Irkutsk", 104.3, 52.29, 0.1, false}, {"Vladivostok", 131.9, 43.12, 0.1, false}, {"Arkhangelsk", 40.54, 64.54, 0.05, false},
	// Rest of Europe
	{"Paris", 2.35, 48.85, 4.5, true}, {"Lyon", 4.83, 45.76, 0.56, false}, {"Marseille", 5.37, 43.3, 0.59, false},
	{"Bordeaux", -0.58, 44.84, 0.27, false}, {"Lille", 3.06, 50.63, 0.2, false}, {"Strasbourg", 7.75, 48.57, 0.17, false},
	{"London", -0.12, 51.5, 7.4, true}, {"Manchester", -2.24, 53.48, 0.73, false}, {"Glasgow", -4.25, 55.86, 1.03, false},
	{"Birmingham", -1.9, 52.48, 0.92, false}, {"Dublin", -6.26, 53.35, 0.4, false}, {"Belfast", -5.93, 54.6, 0.4, false},
	{"Rome", 12.5, 41.9, 0.69, true}, {"Milan", 9.19, 45.46, 0.72, false}, {"Naples", 14.27, 40.85, 0.86, false},
	{"Turin", 7.69, 45.07, 0.5, false}, {"Trieste", 13.77, 45.65, 0.24, false}, {"Fiume", 14.44, 45.33, 0.05, false},
	{"Prague", 14.42, 50.09, 0.68, true}, {"Brno", 16.61, 49.2, 0.22, false}, {"Bratislava", 17.11, 48.15, 0.09, false},
	{"Vienna", 16.37, 48.21, 1.86, true}, {"Budapest", 19.04, 47.5, 0.93, true}, {"Bucharest", 26.1, 44.43, 0.38, true},
	{"Kishinev", 28.86, 47.0, 0.13, false}, {"Czernowitz", 25.94, 48.29, 0.09, false}, {"Cluj", 23.6, 46.77, 0.08, false},
	{"Kaunas", 23.9, 54.9, 0.09, true}, {"Memel", 21.13, 55.71, 0.03, false}, {"Riga", 24.1, 56.95, 0.29, true},
	{"Tallinn", 24.75, 59.44, 0.12, true}, {"Helsinki", 24.94, 60.17, 0.19, true}, {"Viipuri", 28.74, 60.71, 0.05, false},
	{"Stockholm", 18.07, 59.33, 0.42, true}, {"Gothenburg", 11.97, 57.71, 0.2, false}, {"Oslo", 10.75, 59.91, 0.26, true},
	{"Copenhagen", 12.57, 55.68, 0.7, true}, {"Amsterdam", 4.9, 52.37, 0.68, true}, {"Rotterdam", 4.48, 51.92, 0.51, false},
	{"Brussels", 4.35, 50.85, 0.8, true}, {"Antwerp", 4.4, 51.22, 0.3, false}, {"Luxembourg", 6.13, 49.61, 0.05, true},
	{"Bern", 7.45, 46.95, 0.1, true}, {"Zürich", 8.54, 47.37, 0.21, false}, {"Madrid", -3.7, 40.42, 0.75, true},
	{"Barcelona", 2.17, 41.39, 0.71, false}, {"Lisbon", -9.14, 38.72, 0.49, true}, {"Belgrade", 20.46, 44.8, 0.11, true},
	{"Zagreb", 15.98, 45.81, 0.11, false}, {"Sofia", 23.32, 42.7, 0.15, true}, {"Athens", 23.73, 37.98, 0.45, true},
	{"Tirana", 19.82, 41.33, 0.01, true}, {"Constantinople", 28.98, 41.01, 0.9, false}, {"Ankara", 32.86, 39.93, 0.03, true},
	{"Smyrna", 27.14, 38.42, 0.2, false}, {"Reykjavík", -21.9, 64.15, 0.02, true},
	// World
	{"Washington", -77.04, 38.9, 0.44, true}, {"New York", -74.0, 40.71, 5.6, false}, {"Chicago", -87.63, 41.88, 2.7, false},
	{"Philadelphia", -75.16, 39.95, 1.8, false}, {"Detroit", -83.05, 42.33, 0.99, false}, {"Los Angeles", -118.24, 34.05, 0.58, false},
	{"San Francisco", -122.42, 37.77, 0.51, false}, {"Ottawa", -75.7, 45.42, 0.1, true}, {"Montreal", -73.57, 45.5, 0.62, false},
	{"Toronto", -79.38, 43.65, 0.52, false}, {"Mexico City", -99.13, 19.43, 0.62, true}, {"Havana", -82.37, 23.11, 0.36, true},
	{"Rio de Janeiro", -43.17, -22.9, 1.16, true}, {"São Paulo", -46.63, -23.55, 0.58, false}, {"Buenos Aires", -58.38, -34.6, 1.6, true},
	{"Santiago", -70.67, -33.45, 0.5, true}, {"Lima", -77.04, -12.05, 0.22, true}, {"Bogotá", -74.07, 4.71, 0.14, true},
	{"Caracas", -66.9, 10.5, 0.09, true}, {"Montevideo", -56.16, -34.9, 0.36, true},
	{"Cairo", 31.24, 30.04, 0.79, false}, {"Alexandria", 29.92, 31.2, 0.44, false}, {"Algiers", 3.06, 36.75, 0.2, false},
	{"Casablanca", -7.59, 33.57, 0.1, false}, {"Tunis", 10.18, 36.8, 0.17, false}, {"Dakar", -17.45, 14.69, 0.03, false},
	{"Lagos", 3.38, 6.45, 0.1, false}, {"Addis Ababa", 38.75, 9.03, 0.07, true}, {"Nairobi", 36.82, -1.29, 0.02, false},
	{"Johannesburg", 28.05, -26.2, 0.29, false}, {"Cape Town", 18.42, -33.92, 0.21, true}, {"Léopoldville", 15.27, -4.32, 0.02, false},
	{"Jerusalem", 35.21, 31.77, 0.06, false}, {"Baghdad", 44.36, 33.31, 0.2, false}, {"Damascus", 36.29, 33.51, 0.17, false},
	{"Beirut", 35.5, 33.89, 0.08, false}, {"Tehran", 51.39, 35.69, 0.21, true}, {"Kabul", 69.17, 34.53, 0.1, true},
	{"Riyadh", 46.72, 24.69, 0.02, true}, {"Mecca", 39.83, 21.42, 0.08, false}, {"Delhi", 77.21, 28.61, 0.49, false},
	{"Bombay", 72.88, 19.08, 1.18, false}, {"Calcutta", 88.36, 22.57, 1.33, false}, {"Madras", 80.27, 13.08, 0.53, false},
	{"Karachi", 67.0, 24.86, 0.22, false}, {"Rangoon", 96.16, 16.84, 0.34, false}, {"Colombo", 79.86, 6.93, 0.24, false},
	{"Bangkok", 100.5, 13.75, 0.5, true}, {"Saigon", 106.66, 10.76, 0.18, false}, {"Hanoi", 105.85, 21.03, 0.1, false},
	{"Singapore", 103.82, 1.35, 0.42, false}, {"Batavia", 106.85, -6.21, 0.31, false}, {"Manila", 120.98, 14.6, 0.28, false},
	{"Peking", 116.4, 39.9, 1.0, true}, {"Shanghai", 121.47, 31.23, 1.5, false}, {"Canton", 113.26, 23.13, 0.9, false},
	{"Wuhan", 114.3, 30.59, 0.8, false}, {"Harbin", 126.53, 45.8, 0.3, false}, {"Urga", 106.92, 47.92, 0.03, true},
	{"Tokyo", 139.69, 35.69, 2.2, true}, {"Osaka", 135.5, 34.69, 1.25, false}, {"Keijō", 126.98, 37.57, 0.25, false},
	{"Taihoku", 121.56, 25.03, 0.16, false}, {"Sydney", 151.21, -33.87, 0.9, false}, {"Melbourne", 144.96, -37.81, 0.77, true},
	{"Perth", 115.86, -31.95, 0.15, false}, {"Wellington", 174.78, -41.29, 0.1, true}, {"Auckland", 174.76, -36.85, 0.15, false},
	{"Kathmandu", 85.32, 27.71, 0.1, true}, {"Monrovia", -10.8, 6.3, 0.01, true},
	// The finer Far East.
	{"Fukuoka", 130.4, 33.59, 0.1, false}, {"Hiroshima", 132.46, 34.39, 0.16, false}, {"Sapporo", 141.35, 43.06, 0.1, false},
	{"Nanking", 118.8, 32.06, 0.4, false}, {"Tsingtao", 120.38, 36.07, 0.08, false}, {"Taiyuan", 112.55, 37.87, 0.1, false},
	{"Changsha", 112.94, 28.23, 0.2, false}, {"Foochow", 119.3, 26.08, 0.3, false}, {"Nanning", 108.37, 22.82, 0.05, false},
	{"Kunming", 102.83, 24.88, 0.1, false}, {"Chungking", 106.55, 29.56, 0.4, false}, {"Mukden", 123.43, 41.8, 0.2, false},
	{"Palembang", 104.75, -2.98, 0.1, false}, {"Balikpapan", 116.83, -1.24, 0.02, false}, {"Makassar", 119.42, -5.14, 0.05, false},
	{"Davao", 125.61, 7.07, 0.02, false}, {"Honolulu", -157.86, 21.31, 0.08, false}, {"Kuching", 110.35, 1.55, 0.03, false},
}
