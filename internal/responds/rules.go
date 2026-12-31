package responds

// keyword, jawaban, reaksi
// 
type Rule struct {
	Keywords []string
	// bisa make "{user}" placeholder
	Replies []string

	// jawaban khusus klo make ni
	UserReplies map[string][]string
	
	// emot
	Reactions   []string
	
	// hapus pesan ori?
	DeleteOriginal bool
	// bsok snin :nosad:
	SundayReminder bool
}

// single registry
var responseRules = []Rule{
	// greet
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

	//siang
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

	//sore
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

	//malam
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

	//turu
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

	//meme general
	{
		Keywords: []string{"no memes in general"},
		Replies: []string{
			"yoi pmimir stress",
			"sabar bang, general bukan tempat meme",
			"pindah ke channel meme sono",
		},
	},

	//gtw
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

	//sepi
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
		// klo pmimir yg ngirim ntr make pmimirReplies
		UserReplies: map[string][]string{
			pmimirID: pmimirReplies,
		},
		SundayReminder: true,
	},

	//lic
	{
		Keywords: []string{"lic"},
		Replies: []string{
			"<a:lic:884363894519394304>",
			"<a:lic:884363894519394304> <a:lic:884363894519394304>",
		},
		DeleteOriginal: true,
	},

	//mabar
	{
		Keywords: []string{
			"tumben g mabaw", "tumben g wabam", 
			"wabam g nebmut", "nebmut g wabam",
			"mabar", "mbr", "mbar", "login",
			"gin", "lgin", "logn", 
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

	//idk
	{
		Keywords:  []string{
			"p", "pp", "ppp", "peh", "pe",
			"woi", "woy", "woe",
			"halo", "hi", "hai",
			"punten", "misi", 
		},
		Replies: []string{
			"<:iyah:944751227273633802>",
			"<:bobok:1150369686584823819>",
			"<:arkantol:1119535048115355658>",
			"<:turu:942197383159222332>",
			"<:ngopi:887531050899759124>",
			"<:hah:897643639050731540>",
			"<:he:888085436948414614>",
			"<:hmm:959422267236945970>",
			"<:nyimakae:876109086389862410>",
			"<:catderp:1321877706605854800>",
			"<:boba:1172490885292892160>",
			"<:hadir:947842216620072971>",
		},
	},

	{
		Keywords:  []string{
			"ha", "h?",
		},
		Replies: []string{
			"heho",
			"hihu",
			"ha",
		},
	},

	//turu
	{
		Keywords: []string{"<:turu:942197383159222332>"},
		Replies: []string{
			"turu tros",
			"kakean turu",
			"bangun woi",
		},
		SundayReminder: true,
	},

	//hehey
	{
		Keywords: []string{"<:hehey:887529578397044796>"},
		Replies: []string{
			"<:iyah:944751227273633802>",
			"iyain",
			"mencurigakan senyumnya",
		},
		SundayReminder: true,
	},

	//mengsad
	{
		Keywords: []string{"<:mengsad:881562924169195550>"},
		Replies: []string{
			"<:yahaha:876108456782884884>",
			"cup cup jangan mengsad",
			"sabar yach <:iyah:944751227273633802>",
		},
		SundayReminder: true,
	},
	// ni kekny gada, nth ilang emot ny aja ndatau dri mana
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

var pmimirReplies = []string{
	"https://klipy.com/gifs/malas-1",
	"ha",
	"pmmir clek",
	"orang pake topi bertumpuk 😅",
	"<:arkantol:1119535048115355658>",
	"aoa cona",
	"iyh king 😅",
	"hooh",
}
