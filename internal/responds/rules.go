package responds

// keyword, jawaban, reaksi
// 
type Rule struct {
	Keywords []string
	// bisa make "{user}" placeholder
	Replies []string
	Reactions []string
	
	// hapus pesan ori?
	DeleteOriginal bool
	// bsok snin :nosad:
	SundayReminder bool
}

// single registry
var responseRules = []Rule{
	// --- Greetings ---
	{
		Keywords: []string{
			"pagi","pgi", 
			"morning", "mrning", "mornng",
			"ohayou", "ohayo",
		},
		Replies: []string{
			"Pagi juga {user}, semoga harimu daijobu  <:lmao:881567205857300521><:respectbro:881558234010386442>",
			"Pagi {user}, jangan lupa sarapan biar ga oleng",
			"ohayo {user}",
			"lnjut turu",
		},
		SundayReminder: true,
	},
	{
		Keywords: []string{
			"siang", "siagn", 
			"noon",
			"sianggg", "siangg",
		},
		Replies: []string{
			"turu",
			"siang siang gini enaknya es teh manis ygy",
			"panas bet cuk, ngadem dulu",
		},
		SundayReminder: true,
	},
	{
		Keywords: []string{
			"sore", "sre", 
			"afternoon", 
			"sonten",
		},
		Replies: []string{
			"sore jgn bobok y {user}<:kagett:909771071501262908> <a:lic:884363894519394304>",
			"turu aja lh",
			"ingfokan permabaran",
			"ngopi",
		},
		SundayReminder: true,
	},
	{
		Keywords: []string{
			"malam", "malem", "mlm", "mlam", 
			"night", "good night",
		},
		Replies: []string{
			"<:he:888085436948414614>",
			"malem {user}, masih melek aja <:arkantol:1119535048115355658>",
			"udah malem, awas begadang keterusan",
		},
		SundayReminder: true,
	},
	{
		Keywords: []string{
			"bobok", "turu", 
			"ngantuk", "mimir",
			"tidur",
		},
		Replies: []string{
			"Begadang ae nanggung cuk",
			"nanggung cuk begadang ae",
			"Begadang ae cuk, nanggung <a:lic:884363894519394304>",
			"cuk nanggung, begadang ae",
			"no",
			"bobok lh gw g pduli",
			"silahkan, gada yg larang",
			"sok a6",
		},
		SundayReminder: true,
	},

	// --- Triggers & Memes ---
	{
		Keywords: []string{"no memes in general"},
		Replies: []string{
			"yoi pmimir stress",
			"sabar bang, general bukan tempat meme",
			"pindah ke channel meme sono",
		},
	},
	{
		Keywords: []string{
			"gtw", "gatau", "entah", 
			"nth", "ntah", "ndatawu",
		},
		Replies: []string{
			"ancrit bat beliau",
			"lah kok gatau, tanya mbah google",
			"sama, gw juga bingung",
			"woooooo",
		},
		SundayReminder: true,
	},
	{
		Keywords: []string{
			"sfi", "spi",
			"sepi" , "sefi",
		},
		Replies: []string{
			"iyh <:turu:942197383159222332>",
			"hadir, ada apa?",
			"apaan nih panggil-panggil",
			"turu",
		},
		SundayReminder: true,
	},
	{
		Keywords: []string{"lic"},
		Replies: []string{
			"<a:lic:884363894519394304>",
			"<a:lic:884363894519394304> <a:lic:884363894519394304>",
		},
		DeleteOriginal: true,
	},
	{
		Keywords: []string{
			"tumben g mabaw", "tumben g wabam", 
			"wabam g nebmut", "nebmut g wabam",
			"mabar", "mbr", "mbar", "login",
		},
		Replies: []string{
			"iyh <:turu:942197383159222332>",
			"ingfokan",
			"ingfokan mabaw",
			"kuy",
			"mabaw wut",
			"turu bilek",
		},
	},

	// --- Custom Emoji Triggers & Reactions ---
	{
		Keywords: []string{"<:turu:942197383159222332>"},
		Replies: []string{
			"turu tros",
			"kakean turu",
			"bangun woi, udah siang",
		},
		SundayReminder: true,
	},
	{
		Keywords: []string{"<:hehey:887529578397044796>"},
		Replies: []string{
			"<:iyah:944751227273633802>",
			"iyain",
			"mencurigakan senyumnya",
		},
		SundayReminder: true,
	},
	{
		Keywords: []string{"<:mengsad:881562924169195550>"},
		Replies: []string{
			"<:yahaha:876108456782884884>",
			"cup cup jangan mengsad",
			"sabar yach <:iyah:944751227273633802>",
		},
		SundayReminder: true,
	},
	{
		Keywords:  []string{"<:enggak:947350160445407252>"},
		Reactions: []string{"iyah:944751227273633802", "enggak:947350160445407252"},
	},
}

// pingReplies holds randomized flavor lines for the "ping" trigger.
var pingReplies = []string{
	"Pong!",
	"Pang.",
	"What are you doing?",
	"Peng",
	"U-Uh... h-hi",
	"W-Was I fast enough?",
}
