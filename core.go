package main

import (
	"fmt"
	"strings"
)

// Categories of destination for a discarded item.
const (
	CatRecycle = "recycle" // curbside / selective collection recycling
	CatSpecial = "special" // drop-off point / reverse logistics
	CatCompost = "compost" // organic waste / composting
	CatTrash   = "trash"   // regular landfill waste
	CatReuse   = "reuse"   // reuse, donate or store drop-off
	CatUnknown = "unknown" // not in catalog: check local rules
)

// Categories in display order.
var Categories = []string{CatRecycle, CatSpecial, CatCompost, CatTrash, CatReuse}

// LText is a trilingual text (English primary, Portuguese, Spanish).
type LText struct{ EN, PT, ES string }

func (t LText) Pick(lang string) string {
	switch lang {
	case "pt":
		return t.PT
	case "es":
		return t.ES
	default:
		return t.EN
	}
}

func normLang(lang string) string {
	if lang == "pt" || lang == "es" {
		return lang
	}
	return "en"
}

// Item is one catalog entry: what it is, where it goes, how to prepare it.
type Item struct {
	ID       string
	Name     LText
	Aliases  []string // normalized (lowercase, no accents), EN/PT/ES
	Category string
	Material LText
	Prep     LText
	Caution  LText
}

// Catalog is the built-in trilingual item catalog. Guidance is generic:
// local rules vary, so every result carries that caveat.
var Catalog = []Item{
	{"plastic-bottle", LText{"Plastic bottle (PET)", "Garrafa plástica (PET)", "Botella de plástico (PET)"},
		[]string{"plastic bottle", "pet bottle", "garrafa pet", "garrafa de plastico", "garrafa plastica", "botella de plastico", "botella pet"},
		CatRecycle, LText{"Plastic", "Plástico", "Plástico"},
		LText{"Empty it, give it a quick rinse and flatten it; keep the cap on if your program accepts it.", "Esvazie, enxágue rapidamente e amasse; mantenha a tampa se o programa local aceitar.", "Vacíala, enjuágala rápidamente y aplástala; deja la tapa si tu programa lo acepta."},
		LText{"Bottles that held chemicals or oil may not be accepted curbside.", "Garrafas que guardaram produtos químicos ou óleo podem não ser aceitas na coleta comum.", "Las botellas que contuvieron químicos o aceite pueden no aceptarse en la recogida común."}},
	{"glass-jar", LText{"Glass jar", "Pote de vidro", "Frasco de vidrio"},
		[]string{"glass jar", "glass bottle", "pote de vidro", "garrafa de vidro", "vidro", "frasco de vidrio", "botella de vidrio", "vidrio"},
		CatRecycle, LText{"Glass", "Vidro", "Vidrio"},
		LText{"Empty and rinse; remove the metal lid and recycle it separately.", "Esvazie e enxágue; retire a tampa de metal e recicle-a separadamente.", "Vacía y enjuaga; retira la tapa metálica y recíclala por separado."},
		LText{"Broken glass: wrap it, label it, and follow local rules — never loose in the bin.", "Vidro quebrado: embrulhe, identifique e siga a regra local — nunca solto na lixeira.", "Vidrio roto: envuélvelo, etiquétalo y sigue la norma local, nunca suelto en el contenedor."}},
	{"aluminum-can", LText{"Aluminum can", "Lata de alumínio", "Lata de aluminio"},
		[]string{"aluminum can", "aluminium can", "soda can", "lata de aluminio", "lata de refrigerante", "lata", "lata de refresco"},
		CatRecycle, LText{"Metal", "Metal", "Metal"},
		LText{"Empty and rinse; crushing is optional and saves space.", "Esvazie e enxágue; amassar é opcional e economiza espaço.", "Vacía y enjuaga; aplastarla es opcional y ahorra espacio."},
		LText{"Aerosol cans are different — see the special drop-off entry.", "Latas de aerossol são diferentes — veja o item de coleta especial.", "Las latas de aerosol son distintas: consulta el punto especial."}},
	{"cardboard-box", LText{"Cardboard box", "Caixa de papelão", "Caja de cartón"},
		[]string{"cardboard box", "cardboard", "caixa de papelao", "papelao", "caja de carton", "carton"},
		CatRecycle, LText{"Paper / cardboard", "Papel / papelão", "Papel / cartón"},
		LText{"Flatten it and keep it dry; remove tape and plastic labels when easy.", "Desmonte, achate e mantenha seco; retire fitas e etiquetas plásticas quando der.", "Aplánala y mantenla seca; retira cintas y etiquetas de plástico si es fácil."},
		LText{"Wet or food-soiled cardboard usually goes to compost or trash instead.", "Papelão molhado ou sujo de comida costuma ir para compostagem ou lixo comum.", "El cartón mojado o sucio de comida suele ir a compostaje o basura común."}},
	{"newspaper", LText{"Newspaper and office paper", "Jornal e papel de escritório", "Periódico y papel de oficina"},
		[]string{"newspaper", "office paper", "paper", "jornal", "papel", "periodico", "papel de oficina"},
		CatRecycle, LText{"Paper", "Papel", "Papel"},
		LText{"Keep it dry and loose; staples are usually fine.", "Mantenha seco e solto; grampos geralmente não são problema.", "Mantenlo seco y suelto; las grapas no suelen ser problema."},
		LText{"Shredded paper and receipts (thermal paper) are often not accepted curbside.", "Papel picado e recibos (papel térmico) muitas vezes não são aceitos na coleta comum.", "El papel triturado y los recibos (papel térmico) a menudo no se aceptan en la recogida común."}},
	{"pizza-box", LText{"Greasy pizza box", "Caixa de pizza engordurada", "Caja de pizza con grasa"},
		[]string{"pizza box", "caixa de pizza", "caja de pizza"},
		CatCompost, LText{"Soiled cardboard", "Papelão sujo", "Cartón sucio"},
		LText{"Tear off any clean, dry lid part for recycling; compost the greasy part if your program accepts it.", "Recorte a parte limpa e seca da tampa para reciclar; composte a parte engordurada se o programa aceitar.", "Recorta la parte limpia y seca para reciclar; composta la parte con grasa si tu programa lo acepta."},
		LText{"Grease ruins paper recycling — never put a greasy box in the paper bin.", "A gordura estraga a reciclagem do papel — nunca coloque caixa engordurada no papel.", "La grasa arruina el reciclaje del papel: nunca pongas una caja grasosa en el papel."}},
	{"battery", LText{"Battery", "Pilha / bateria", "Pila / batería"},
		[]string{"battery", "batteries", "pilha", "pilhas", "bateria", "pila", "pilas"},
		CatSpecial, LText{"Hazardous / e-waste", "Perigoso / eletrônico", "Peligroso / electrónico"},
		LText{"Tape the terminals, keep them dry in a jar and take them to a battery drop-off point.", "Isole os polos com fita, guarde secas num pote e leve a um ponto de coleta de pilhas.", "Cubre los terminales con cinta, guárdalas secas en un frasco y llévalas a un punto de recogida de pilas."},
		LText{"Never in household trash or recycling: batteries can leak and start fires.", "Nunca no lixo comum nem na reciclagem: pilhas vazam e podem causar incêndio.", "Nunca en la basura ni en el reciclaje: las pilas pueden filtrar y provocar incendios."}},
	{"cell-phone", LText{"Cell phone / electronics", "Celular / eletrônicos", "Celular / electrónicos"},
		[]string{"cell phone", "phone", "electronics", "e-waste", "celular", "eletronicos", "lixo eletronico", "movil", "electronicos", "basura electronica"},
		CatSpecial, LText{"E-waste", "Lixo eletrônico", "Residuo electrónico"},
		LText{"Back up and erase your data, remove the SIM, and use an e-waste or manufacturer take-back point.", "Faça backup, apague seus dados, retire o chip e use um ponto de lixo eletrônico ou do fabricante.", "Haz copia, borra tus datos, retira la SIM y usa un punto de residuos electrónicos o del fabricante."},
		LText{"Swollen lithium batteries are a fire risk — do not puncture or crush them.", "Baterias de lítio estufadas são risco de incêndio — não perfure nem amasse.", "Las baterías de litio hinchadas son riesgo de incendio: no las perfores ni aplastes."}},
	{"cooking-oil", LText{"Used cooking oil", "Óleo de cozinha usado", "Aceite de cocina usado"},
		[]string{"cooking oil", "used oil", "oleo de cozinha", "oleo usado", "aceite de cocina", "aceite usado"},
		CatSpecial, LText{"Liquid waste", "Resíduo líquido", "Residuo líquido"},
		LText{"Let it cool, funnel it into a sealed bottle and take it to an oil collection point.", "Espere esfriar, coloque numa garrafa fechada e leve a um ponto de coleta de óleo.", "Déjalo enfriar, pásalo a una botella cerrada y llévalo a un punto de recogida de aceite."},
		LText{"Never pour oil down the drain — it clogs pipes and pollutes water.", "Nunca jogue óleo na pia — entope canos e polui a água.", "Nunca viertas aceite por el desagüe: atasca tuberías y contamina el agua."}},
	{"paint-can", LText{"Paint can / leftover paint", "Lata de tinta / resto de tinta", "Lata de pintura / resto de pintura"},
		[]string{"paint can", "paint", "lata de tinta", "tinta", "lata de pintura", "pintura"},
		CatSpecial, LText{"Chemical waste", "Resíduo químico", "Residuo químico"},
		LText{"Keep the lid sealed and take leftover paint to a household hazardous-waste point.", "Mantenha a tampa fechada e leve o resto de tinta a um ponto de resíduos perigosos.", "Mantén la tapa cerrada y lleva el resto de pintura a un punto de residuos peligrosos."},
		LText{"Empty, fully dry cans may be recyclable in some cities — check local rules first.", "Latas vazias e totalmente secas podem ser recicláveis em algumas cidades — confira a regra local.", "Las latas vacías y secas pueden reciclarse en algunas ciudades: revisa la norma local."}},
	{"medicine", LText{"Expired medicine", "Remédio vencido", "Medicamento vencido"},
		[]string{"medicine", "expired medicine", "pills", "remedio vencido", "remedio", "medicamento vencido", "medicamento", "pastillas"},
		CatSpecial, LText{"Pharmaceutical waste", "Resíduo farmacêutico", "Residuo farmacéutico"},
		LText{"Take it to a pharmacy take-back program, in its original packaging when possible.", "Leve a um programa de coleta em farmácia, na embalagem original quando possível.", "Llévalo a un programa de recogida en farmacia, en su envase original si es posible."},
		LText{"Do not flush medicine or toss it loose in the trash unless officials say so.", "Não jogue remédio no vaso nem solto no lixo, salvo orientação oficial.", "No tires medicamentos al inodoro ni sueltos a la basura, salvo indicación oficial."}},
	{"fluorescent-lamp", LText{"Fluorescent lamp / light bulb", "Lâmpada fluorescente", "Lámpara fluorescente"},
		[]string{"fluorescent lamp", "light bulb", "lamp", "lampada fluorescente", "lampada", "lampara fluorescente", "bombilla", "foco"},
		CatSpecial, LText{"Hazardous (mercury)", "Perigoso (mercúrio)", "Peligroso (mercurio)"},
		LText{"Keep it unbroken in its box and take it to a lamp drop-off point.", "Mantenha inteira na caixa e leve a um ponto de coleta de lâmpadas.", "Mantenla entera en su caja y llévala a un punto de recogida de lámparas."},
		LText{"Fluorescent lamps contain mercury — if one breaks, ventilate the room and follow official guidance.", "Lâmpadas fluorescentes têm mercúrio — se quebrar, ventile o ambiente e siga a orientação oficial.", "Las lámparas fluorescentes contienen mercurio: si se rompe una, ventila y sigue la guía oficial."}},
	{"aerosol-can", LText{"Aerosol spray can", "Lata de aerossol / spray", "Lata de aerosol / spray"},
		[]string{"aerosol can", "spray can", "aerosol", "lata de aerossol", "spray", "lata de aerosol"},
		CatSpecial, LText{"Pressurized metal", "Metal pressurizado", "Metal presurizado"},
		LText{"Use it up completely, do not puncture it, and check whether your city takes empty cans as metal or hazardous waste.", "Use até o fim, não perfure e confira se sua cidade aceita a lata vazia como metal ou resíduo perigoso.", "Úsala por completo, no la perfores y revisa si tu ciudad acepta la lata vacía como metal o residuo peligroso."},
		LText{"Partly full or pressurized cans can explode in trucks and compactors.", "Latas com conteúdo ou pressão podem explodir em caminhões e compactadores.", "Las latas con contenido o presión pueden explotar en camiones y compactadores."}},
	{"tire", LText{"Old tire", "Pneu velho", "Neumático viejo"},
		[]string{"tire", "tyre", "pneu", "neumatico", "llanta"},
		CatSpecial, LText{"Rubber / reverse logistics", "Borracha / logística reversa", "Caucho / logística inversa"},
		LText{"Return it to a tire shop or municipal collection point; many sellers must take the old one back.", "Devolva a uma borracharia/loja de pneus ou ponto municipal; muitos vendedores devem receber o velho.", "Devuélvelo a una tienda de neumáticos o punto municipal; muchos vendedores deben recibir el viejo."},
		LText{"Tires hold standing water and breed mosquitoes — never dump them outdoors.", "Pneus acumulam água e criam mosquitos — nunca abandone ao ar livre.", "Los neumáticos acumulan agua y crían mosquitos: nunca los abandones al aire libre."}},
	{"banana-peel", LText{"Banana peel / fruit scraps", "Casca de banana / restos de fruta", "Cáscara de plátano / restos de fruta"},
		[]string{"banana peel", "fruit scraps", "food scraps", "casca de banana", "restos de fruta", "restos de comida", "cascara de platano", "restos de comida organica"},
		CatCompost, LText{"Organic", "Orgânico", "Orgánico"},
		LText{"Chop big pieces and mix with dry leaves or shredded cardboard in the compost.", "Pique pedaços grandes e misture com folhas secas ou papelão picado na composteira.", "Corta los trozos grandes y mézclalos con hojas secas o cartón triturado en el compost."},
		LText{"Meat, dairy and oils attract pests — keep them out of home compost.", "Carne, laticínios e óleos atraem pragas — deixe fora da composteira doméstica.", "Carne, lácteos y aceites atraen plagas: déjalos fuera del compost casero."}},
	{"coffee-grounds", LText{"Coffee grounds and filter", "Borra e filtro de café", "Posos y filtro de café"},
		[]string{"coffee grounds", "coffee filter", "borra de cafe", "filtro de cafe", "posos de cafe", "filtro de cafe usado"},
		CatCompost, LText{"Organic", "Orgânico", "Orgánico"},
		LText{"Compost grounds and the paper filter together; they are a good nitrogen source.", "Composte a borra junto com o filtro de papel; é boa fonte de nitrogênio.", "Composta los posos junto con el filtro de papel; son buena fuente de nitrógeno."},
		LText{"Plastic or foil coffee capsules are not compostable — check capsule take-back programs.", "Cápsulas de café de plástico ou alumínio não são compostáveis — procure coleta do fabricante.", "Las cápsulas de café de plástico o aluminio no son compostables: busca la recogida del fabricante."}},
	{"eggshell", LText{"Eggshells", "Cascas de ovo", "Cáscaras de huevo"},
		[]string{"eggshell", "eggshells", "casca de ovo", "cascas de ovo", "cascara de huevo", "cascaras de huevo"},
		CatCompost, LText{"Organic", "Orgânico", "Orgánico"},
		LText{"Crush them before composting so they break down faster.", "Triture antes de compostar para decompor mais rápido.", "Tritúralas antes de compostar para que se descompongan más rápido."},
		LText{"Rinse shells if you store them, to avoid odor.", "Enxágue as cascas se for guardar, para evitar odor.", "Enjuaga las cáscaras si las guardas, para evitar olores."}},
	{"paper-towel", LText{"Used paper towel", "Papel-toalha usado", "Papel de cocina usado"},
		[]string{"paper towel", "papel toalha", "papel de cocina", "servilleta de papel"},
		CatCompost, LText{"Soiled paper", "Papel sujo", "Papel sucio"},
		LText{"If it only touched food or water, compost it; if it touched chemicals, trash it.", "Se só tocou comida ou água, composte; se tocou produtos químicos, vai para o lixo comum.", "Si solo tocó comida o agua, compóstalo; si tocó químicos, va a la basura común."},
		LText{"Used paper towels are never recyclable as paper.", "Papel-toalha usado nunca é reciclável como papel.", "El papel de cocina usado nunca es reciclable como papel."}},
	{"styrofoam", LText{"Styrofoam / EPS foam", "Isopor / EPS", "Poliestireno expandido / EPS"},
		[]string{"styrofoam", "eps foam", "isopor", "eps", "poliestireno", "unicel"},
		CatTrash, LText{"Foam plastic", "Plástico expandido", "Plástico expandido"},
		LText{"Break it down to save space and put it in regular trash, unless a local EPS program exists.", "Quebre para economizar espaço e coloque no lixo comum, salvo programa local de EPS.", "Rómpelo para ahorrar espacio y ponlo en la basura común, salvo programa local de EPS."},
		LText{"Foam breaks into beads that spread easily — bag it so it does not litter.", "O isopor se desfaz em bolinhas que se espalham — ensaque para não sujar.", "El EPS se deshace en bolitas que se dispersan: embólsalo para no ensuciar."}},
	{"broken-mirror", LText{"Broken mirror", "Espelho quebrado", "Espejo roto"},
		[]string{"broken mirror", "mirror", "espelho quebrado", "espelho", "espejo roto", "espejo"},
		CatTrash, LText{"Coated glass", "Vidro com revestimento", "Vidrio con recubrimiento"},
		LText{"Wrap shards in thick cardboard, tape it shut, label it 'broken glass' and put it in regular trash.", "Embrulhe os cacos em papelão grosso, feche com fita, identifique 'vidro quebrado' e coloque no lixo comum.", "Envuelve los fragmentos en cartón grueso, ciérralo con cinta, etiquétalo 'vidrio roto' y ponlo en la basura común."},
		LText{"Mirror glass is not recyclable with bottle glass, and loose shards injure collectors.", "Espelho não recicla junto com vidro de garrafa, e cacos soltos machucam coletores.", "El espejo no se recicla con el vidrio de botella, y los fragmentos sueltos hieren a los recolectores."}},
	{"cigarette-butt", LText{"Cigarette butt", "Bituca de cigarro", "Colilla de cigarrillo"},
		[]string{"cigarette butt", "bituca", "bituca de cigarro", "colilla", "colilla de cigarrillo"},
		CatTrash, LText{"Contaminated fiber", "Fibra contaminada", "Fibra contaminada"},
		LText{"Make sure it is fully out, then put it in regular trash — ideally in a sealed container.", "Garanta que apagou por completo e coloque no lixo comum — de preferência em recipiente fechado.", "Asegúrate de que esté apagada y ponla en la basura común, idealmente en un recipiente cerrado."},
		LText{"Butts are plastic fiber full of toxins — never on the ground, drains or compost.", "Bitucas são fibra plástica cheia de toxinas — nunca no chão, bueiros ou compostagem.", "Las colillas son fibra plástica con toxinas: nunca en el suelo, desagües ni compost."}},
	{"diaper", LText{"Disposable diaper", "Fralda descartável", "Pañal desechable"},
		[]string{"diaper", "fralda descartavel", "fralda", "panal desechable", "panal"},
		CatTrash, LText{"Mixed / sanitary", "Misto / sanitário", "Mixto / sanitario"},
		LText{"Roll it closed with its own tapes, bag it and put it in regular trash.", "Enrole fechando com as próprias fitas, ensaque e coloque no lixo comum.", "Enróllalo cerrando con sus cintas, embólsalo y ponlo en la basura común."},
		LText{"Never in recycling or compost, even 'biodegradable' ones, unless a specific program exists.", "Nunca na reciclagem ou compostagem, nem as 'biodegradáveis', salvo programa específico.", "Nunca en reciclaje ni compost, ni los 'biodegradables', salvo programa específico."}},
	{"plastic-bag", LText{"Plastic shopping bag", "Sacola plástica", "Bolsa de plástico"},
		[]string{"plastic bag", "shopping bag", "sacola plastica", "sacola", "bolsa de plastico", "bolsa plastica"},
		CatReuse, LText{"Film plastic", "Plástico filme", "Plástico film"},
		LText{"Reuse it first; when worn out, take clean dry bags to a store film-plastic drop-off if available.", "Reutilize primeiro; quando gastar, leve sacolas limpas e secas a coleta de plástico filme em lojas, se houver.", "Reutilízala primero; cuando se gaste, lleva bolsas limpias y secas a la recogida de plástico film en tiendas, si existe."},
		LText{"Loose bags jam recycling machinery — never in the curbside recycling bin.", "Sacolas soltas travam máquinas de reciclagem — nunca na coleta seletiva comum.", "Las bolsas sueltas atascan la maquinaria de reciclaje: nunca en la recogida común."}},
	{"old-clothing", LText{"Old clothing / t-shirt", "Roupa velha / camiseta", "Ropa vieja / camiseta"},
		[]string{"old clothing", "t-shirt", "clothes", "roupa velha", "camiseta", "roupa", "ropa vieja", "camiseta vieja", "ropa"},
		CatReuse, LText{"Textile", "Têxtil", "Textil"},
		LText{"Donate wearable pieces; turn worn-out cotton into cleaning rags; use textile collection where it exists.", "Doe peças usáveis; transforme algodão gasto em panos de limpeza; use coleta têxtil onde houver.", "Dona las prendas usables; convierte el algodón gastado en trapos; usa la recogida textil donde exista."},
		LText{"Wet or moldy textiles contaminate donation bins — trash those instead.", "Têxteis molhados ou mofados contaminam pontos de doação — esses vão para o lixo comum.", "Los textiles mojados o con moho contaminan la donación: esos van a la basura común."}},
	{"wooden-pallet", LText{"Wooden pallet / crate", "Palete / engradado de madeira", "Palé / caja de madera"},
		[]string{"wooden pallet", "pallet", "palete de madeira", "palete", "engradado", "pale de madera", "pale"},
		CatReuse, LText{"Wood", "Madeira", "Madera"},
		LText{"Offer it for reuse (gardens, furniture) or return it to the seller; untreated wood can be chipped.", "Ofereça para reuso (jardins, móveis) ou devolva ao vendedor; madeira sem tratamento pode ser triturada.", "Ofrécelo para reutilizar (jardines, muebles) o devuélvelo al vendedor; la madera sin tratar puede triturarse."},
		LText{"Chemically treated or oil-stained wood needs special disposal — do not burn it.", "Madeira tratada quimicamente ou com óleo exige descarte especial — não queime.", "La madera tratada químicamente o con aceite requiere descarte especial: no la quemes."}},
}

// normalize lowercases, strips accents and punctuation for alias matching.
func normalize(s string) string {
	accents := map[rune]rune{
		'à': 'a', 'á': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a',
		'è': 'e', 'é': 'e', 'ê': 'e', 'ë': 'e',
		'ì': 'i', 'í': 'i', 'î': 'i', 'ï': 'i',
		'ò': 'o', 'ó': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
		'ù': 'u', 'ú': 'u', 'û': 'u', 'ü': 'u',
		'ç': 'c', 'ñ': 'n', 'ý': 'y', 'ÿ': 'y',
	}
	var b strings.Builder
	lastSpace := true
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if a, ok := accents[r]; ok {
			r = a
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteRune(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

// Result is the localized answer for one queried item.
type Result struct {
	Query    string `json:"query"`
	Found    bool   `json:"found"`
	ID       string `json:"id,omitempty"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Material string `json:"material,omitempty"`
	Prep     string `json:"prep"`
	Caution  string `json:"caution"`
}

var unknownPrep = LText{
	"Not in the catalog. Check your city or building rules, the product label, or ask the local collection service before discarding it.",
	"Não está no catálogo. Confira as regras da sua cidade ou condomínio, o rótulo do produto ou pergunte ao serviço local de coleta antes de descartar.",
	"No está en el catálogo. Revisa las normas de tu ciudad o edificio, la etiqueta del producto o pregunta al servicio local de recogida antes de descartarlo.",
}
var unknownCaution = LText{
	"When in doubt, keep it out of recycling: one wrong item can contaminate a whole batch. Hazardous, electronic or medical items almost always need a special drop-off.",
	"Na dúvida, deixe fora da reciclagem: um item errado pode contaminar um lote inteiro. Itens perigosos, eletrônicos ou médicos quase sempre exigem coleta especial.",
	"Ante la duda, déjalo fuera del reciclaje: un artículo erróneo puede contaminar todo un lote. Los artículos peligrosos, electrónicos o médicos casi siempre requieren un punto especial.",
}
var unknownName = LText{"Unknown item", "Item desconhecido", "Artículo desconocido"}

// Lookup finds the best catalog match for a free-text query in any of the
// three languages: exact alias first, then containment, then token overlap.
func Lookup(query, lang string) Result {
	lang = normLang(lang)
	q := normalize(query)
	if q != "" {
		// 1) exact alias
		for _, it := range Catalog {
			for _, a := range it.Aliases {
				if q == a {
					return resultFor(query, it, lang)
				}
			}
		}
		// 2) containment either way, longest alias wins
		best, bestLen := -1, 0
		for i, it := range Catalog {
			for _, a := range it.Aliases {
				if len(a) >= 4 && (strings.Contains(q, a) || strings.Contains(a, q)) && len(a) > bestLen {
					best, bestLen = i, len(a)
				}
			}
		}
		if best >= 0 {
			return resultFor(query, Catalog[best], lang)
		}
		// 3) token overlap
		qt := map[string]bool{}
		for _, t := range strings.Fields(q) {
			if len(t) >= 3 {
				qt[t] = true
			}
		}
		bestScore := 0
		for i, it := range Catalog {
			score := 0
			for _, a := range it.Aliases {
				for _, t := range strings.Fields(a) {
					if qt[t] {
						score++
					}
				}
			}
			if score > bestScore {
				best, bestScore = i, score
			}
		}
		if best >= 0 && bestScore >= 2 {
			return resultFor(query, Catalog[best], lang)
		}
	}
	return Result{Query: query, Found: false, Name: unknownName.Pick(lang),
		Category: CatUnknown, Prep: unknownPrep.Pick(lang), Caution: unknownCaution.Pick(lang)}
}

func resultFor(query string, it Item, lang string) Result {
	return Result{Query: query, Found: true, ID: it.ID, Name: it.Name.Pick(lang),
		Category: it.Category, Material: it.Material.Pick(lang),
		Prep: it.Prep.Pick(lang), Caution: it.Caution.Pick(lang)}
}

// CatalogEntry is one localized catalog row for the page/API.
type CatalogEntry struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Material string `json:"material"`
	Prep     string `json:"prep"`
	Caution  string `json:"caution"`
	Aliases  string `json:"aliases"`
}

func CatalogList(lang string) []CatalogEntry {
	lang = normLang(lang)
	out := make([]CatalogEntry, 0, len(Catalog))
	for _, it := range Catalog {
		out = append(out, CatalogEntry{it.ID, it.Name.Pick(lang), it.Category,
			it.Material.Pick(lang), it.Prep.Pick(lang), it.Caution.Pick(lang),
			strings.Join(it.Aliases, " · ")})
	}
	return out
}

// CatalogCounts counts catalog entries per destination category.
func CatalogCounts() map[string]int {
	counts := map[string]int{}
	for _, c := range Categories {
		counts[c] = 0
	}
	for _, it := range Catalog {
		counts[it.Category]++
	}
	return counts
}

// Summary is the answer for a batch of items.
type Summary struct {
	Agent    string         `json:"agent"`
	Date     string         `json:"date"`
	Lang     string         `json:"lang"`
	Total    int            `json:"total"`
	Known    int            `json:"known"`
	Counts   map[string]int `json:"counts"`
	Results  []Result       `json:"results"`
	CatalogN int            `json:"catalog_size"`
}

// Check classifies a list of free-text items.
func Check(items []string, lang string) (Summary, error) {
	lang = normLang(lang)
	var clean []string
	for _, s := range items {
		if strings.TrimSpace(s) != "" {
			clean = append(clean, strings.TrimSpace(s))
		}
	}
	if len(clean) == 0 {
		return Summary{}, fmt.Errorf("no items")
	}
	s := Summary{Agent: "ara1056", Date: "2026-12-17", Lang: lang,
		Total: len(clean), Counts: map[string]int{}, CatalogN: len(Catalog)}
	for _, q := range clean {
		r := Lookup(q, lang)
		s.Results = append(s.Results, r)
		s.Counts[r.Category]++
		if r.Found {
			s.Known++
		}
	}
	return s, nil
}

// DemoItems is the deterministic offline demo batch (mixed languages).
func DemoItems() []string {
	return []string{"plastic bottle", "caixa de pizza", "pilha", "banana peel",
		"camiseta", "aceite de cocina usado", "mystery gadget xyz"}
}

// SortedCategories returns category keys present in counts, display order first.
func SortedCategories(counts map[string]int) []string {
	order := append(append([]string{}, Categories...), CatUnknown)
	var out []string
	for _, c := range order {
		if counts[c] > 0 {
			out = append(out, c)
		}
	}
	return out
}
