package jianying

// FilterTypes 包含所有可用的滤镜类型
// 从 pyJianYingDraft 元数据 (filter_meta.py) 提取
// 格式: 名称 -> FilterType{Name, ResourceID, EffectID, MD5, IsVIP}
var FilterTypes = map[string]*FilterType{
	// 免费特效
	"original": {
		Name:       "原生",
		ResourceID: "0",
		EffectID:   "0",
		MD5:        "",
		IsVIP:      false,
	},
	"1980": {
		Name:       "1980",
		ResourceID: "7127828208690433311",
		EffectID:   "7127828208690433311",
		MD5:        "d3595847ee8348c69c6037b8003a76e9",
		IsVIP:      false,
	},
	"ABG": {
		Name:       "ABG",
		ResourceID: "7127679308897832206",
		EffectID:   "7127679308897832206",
		MD5:        "d07b36b0b8e1893ce49df327ba926804",
		IsVIP:      false,
	},
	"Ditto": {
		Name:       "Ditto",
		ResourceID: "7195816046077496635",
		EffectID:   "7195816046077496635",
		MD5:        "09d18408ca0dee53716c3a4f41dd35e1",
		IsVIP:      false,
	},
	"KE1": {
		Name:       "KE1",
		ResourceID: "7127819154018536741",
		EffectID:   "7127819154018536741",
		MD5:        "5ece7eff894e25a356b9111e78478c56",
		IsVIP:      false,
	},
	"KV5D": {
		Name:       "KV5D",
		ResourceID: "7127578859217620254",
		EffectID:   "7127578859217620254",
		MD5:        "57940599e2c8d85a7f73824c7360bfca",
		IsVIP:      false,
	},
	"Lofi II": {
		Name:       "Lofi II",
		ResourceID: "7232216810031025468",
		EffectID:   "7232216810031025468",
		MD5:        "7d5f9e106b93bf758725da54daa1843f",
		IsVIP:      false,
	},
	"VHS III": {
		Name:       "VHS III",
		ResourceID: "7127669764905782542",
		EffectID:   "7127669764905782542",
		MD5:        "c8d7adad4773fccc2128d8eafa569572",
		IsVIP:      false,
	},
	// 更多滤镜类型...
	"亮肤": {
		Name:       "亮肤",
		ResourceID: "7127655008715230495",
		EffectID:   "7127655008715230495",
		MD5:        "2aaa463c5deee34e73384d549edc7c15",
		IsVIP:      false,
	},
	"冷白": {
		Name:       "冷白",
		ResourceID: "7127614731187178783",
		EffectID:   "7127614731187178783",
		MD5:        "a47ab1d817480c87ff6de4c9ba10b204",
		IsVIP:      false,
	},
	"冷蓝": {
		Name:       "冷蓝",
		ResourceID: "7127618237117877518",
		EffectID:   "7127618237117877518",
		MD5:        "accf4492064dabe05dce1c28457b6f89",
		IsVIP:      false,
	},
	"初恋": {
		Name:       "初恋",
		ResourceID: "7195812984306814267",
		EffectID:   "7195812984306814267",
		MD5:        "9fdc53e8dab072725d9bb088b8930869",
		IsVIP:      false,
	},
	"奶油": {
		Name:       "奶油",
		ResourceID: "7127618513048571173",
		EffectID:   "7127618513048571173",
		MD5:        "dd39d5622353128e5f7c1de20020359a",
		IsVIP:      false,
	},
	"奶绿": {
		Name:       "奶绿",
		ResourceID: "7127684319300029733",
		EffectID:   "7127684319300029733",
		MD5:        "8924565ec41520d2a8a88d846069768f",
		IsVIP:      false,
	},
	"姜饼红": {
		Name:       "姜饼红",
		ResourceID: "7127624030135389471",
		EffectID:   "7127624030135389471",
		MD5:        "22925be3f36caa278eb5df6a0278c636",
		IsVIP:      false,
	},
	"安愉": {
		Name:       "安愉",
		ResourceID: "7190242827543022880",
		EffectID:   "7190242827543022880",
		MD5:        "ed7e951505cbf70dee0f4d144d239828",
		IsVIP:      false,
	},
	"小镇": {
		Name:       "小镇",
		ResourceID: "7127654151688965384",
		EffectID:   "7127654151688965384",
		MD5:        "fc386676ee752b20918fb61c42c28a7b",
		IsVIP:      false,
	},
	"山系": {
		Name:       "山系",
		ResourceID: "7127662738884545806",
		EffectID:   "7127662738884545806",
		MD5:        "d9d5332152b0f951229402d7d840263e",
		IsVIP:      false,
	},
	"巧克力": {
		Name:       "巧克力",
		ResourceID: "7363220647767592243",
		EffectID:   "7363220647767592243",
		MD5:        "6e513d9dcb9357219e35097b945a3881",
		IsVIP:      false,
	},
	"布兰卡": {
		Name:       "布兰卡",
		ResourceID: "7242208887883992381",
		EffectID:   "7242208887883992381",
		MD5:        "1774e2dd335a10a5f3174062c08403a2",
		IsVIP:      false,
	},
	"布朗": {
		Name:       "布朗",
		ResourceID: "7273777590102527290",
		EffectID:   "7273777590102527290",
		MD5:        "b6bee72111d56fd16679adcf9543a05a",
		IsVIP:      false,
	},
	"希望": {
		Name:       "希望",
		ResourceID: "7271141541521968396",
		EffectID:   "7271141541521968396",
		MD5:        "fdb975090cbdc5a5fb2e56ae982514a2",
		IsVIP:      false,
	},
	"彩果": {
		Name:       "彩果",
		ResourceID: "7175101541198679353",
		EffectID:   "7175101541198679353",
		MD5:        "b5d50eae497be9aab963a96993a80df1",
		IsVIP:      false,
	},
	"德古拉": {
		Name:       "德古拉",
		ResourceID: "7127678346472819982",
		EffectID:   "7127678346472819982",
		MD5:        "f8bfba1ebdb6c5054eec4eb1e9433e72",
		IsVIP:      false,
	},
	"料理": {
		Name:       "料理",
		ResourceID: "7127656350833806622",
		EffectID:   "7127656350833806622",
		MD5:        "31ebabffaf3ed8653e0db318dfbeaa9d",
		IsVIP:      false,
	},
	"日系奶油": {
		Name:       "日系奶油",
		ResourceID: "7127664177870671135",
		EffectID:   "7127664177870671135",
		MD5:        "8e779b2183d399fb192decf3616f8c27",
		IsVIP:      false,
	},
	"日落橘": {
		Name:       "日落橘",
		ResourceID: "7127669630667066655",
		EffectID:   "7127669630667066655",
		MD5:        "1ff996d1537f8a485f193314861c6b5b",
		IsVIP:      false,
	},
	"旧乐园": {
		Name:       "旧乐园",
		ResourceID: "7239977329668263227",
		EffectID:   "7239977329668263227",
		MD5:        "604ff64bec0ae328aa1d1c19fb89bfa2",
		IsVIP:      false,
	},
	"星云": {
		Name:       "星云",
		ResourceID: "7127672042069036319",
		EffectID:   "7127672042069036319",
		MD5:        "b73b7e9c33f8e387cbb579a5c11f01b9",
		IsVIP:      false,
	},
	"暖食": {
		Name:       "暖食",
		ResourceID: "7127653100269210916",
		EffectID:   "7127653100269210916",
		MD5:        "47b7c1b9f560b85b528c24f7cbbb6cd4",
		IsVIP:      false,
	},
	"暗夜": {
		Name:       "暗夜",
		ResourceID: "7127823728070659358",
		EffectID:   "7127823728070659358",
		MD5:        "788c476ccf299db46035bd930d90c342",
		IsVIP:      false,
	},
	"暗雅": {
		Name:       "暗雅",
		ResourceID: "7127656352410848548",
		EffectID:   "7127656352410848548",
		MD5:        "c5207d449099512b7efd9419c75378f7",
		IsVIP:      false,
	},
	"暮光": {
		Name:       "暮光",
		ResourceID: "7242211155131862332",
		EffectID:   "7242211155131862332",
		MD5:        "b5e36cb0438d74eac97fb6c7ec66260f",
		IsVIP:      false,
	},
	"暮色": {
		Name:       "暮色",
		ResourceID: "7127594686541237535",
		EffectID:   "7127594686541237535",
		MD5:        "adbf6d3bbbd6a6d4525300d78323a7d2",
		IsVIP:      false,
	},
	"月升之国": {
		Name:       "月升之国",
		ResourceID: "7127819487419567373",
		EffectID:   "7127819487419567373",
		MD5:        "46638e887295beddd23c84206af26a1b",
		IsVIP:      false,
	},
	"月夜": {
		Name:       "月夜",
		ResourceID: "7143532202112912670",
		EffectID:   "7143532202112912670",
		MD5:        "67cfe630584f194d007e3001052f5094",
		IsVIP:      false,
	},
	"松果棕": {
		Name:       "松果棕",
		ResourceID: "7127669342325443854",
		EffectID:   "7127669342325443854",
		MD5:        "d68bcfc1e312f0e3e52f164a59cff686",
		IsVIP:      false,
	},
	"林间": {
		Name:       "林间",
		ResourceID: "7127663793827564808",
		EffectID:   "7127663793827564808",
		MD5:        "c1ff0cd2a3eea239334b9604d31b4947",
		IsVIP:      false,
	},
	"柠檬青": {
		Name:       "柠檬青",
		ResourceID: "7127676358766923016",
		EffectID:   "7127676358766923016",
		MD5:        "0437481ce079dd3f1160351c1038d628",
		IsVIP:      false,
	},
	"棕咖": {
		Name:       "棕咖",
		ResourceID: "7273779209934245179",
		EffectID:   "7273779209934245179",
		MD5:        "d661b0ee2e5417c12e824af664490161",
		IsVIP:      false,
	},
	"椰林": {
		Name:       "椰林",
		ResourceID: "7252674515287788856",
		EffectID:   "7252674515287788856",
		MD5:        "d0e4bf788a131db36ccf98e09f6cf056",
		IsVIP:      false,
	},
	"樱粉": {
		Name:       "樱粉",
		ResourceID: "7127632545272925470",
		EffectID:   "7127632545272925470",
		MD5:        "a5411e69fdf93e03f1d0c29ee6822173",
		IsVIP:      false,
	},
	"比佛利": {
		Name:       "比佛利",
		ResourceID: "7127657040348040479",
		EffectID:   "7127657040348040479",
		MD5:        "0b705ff4b8eb7fe5090848b588139e75",
		IsVIP:      false,
	},
	"气泡水": {
		Name:       "气泡水",
		ResourceID: "7127619120761212168",
		EffectID:   "7127619120761212168",
		MD5:        "4a0b28181b76b9ba2dd4ccdf66aa905a",
		IsVIP:      false,
	},
	"江浙沪": {
		Name:       "江浙沪",
		ResourceID: "7127838224344435981",
		EffectID:   "7127838224344435981",
		MD5:        "9287d59bc7ff0bce6f4893b0383c4bfe",
		IsVIP:      false,
	},
	"泥金": {
		Name:       "泥金",
		ResourceID: "7208495760520842529",
		EffectID:   "7208495760520842529",
		MD5:        "62be11e3055851b4816ae3a55a7c1106",
		IsVIP:      false,
	},
	"流光金属": {
		Name:       "流光金属",
		ResourceID: "7127675565779307789",
		EffectID:   "7127675565779307789",
		MD5:        "0c75bf2670f41bb66be90753649cd4a2",
		IsVIP:      false,
	},
	"浅岛": {
		Name:       "浅岛",
		ResourceID: "7281163331245821239",
		EffectID:   "7281163331245821239",
		MD5:        "dc6d03248744c082a2929bb29184f820",
		IsVIP:      false,
	},
	"海街日记": {
		Name:       "海街日记",
		ResourceID: "7127615915004366116",
		EffectID:   "7127615915004366116",
		MD5:        "8ac09d35b39a8b6f289ef5f4330a3d62",
		IsVIP:      false,
	},
	"海雾": {
		Name:       "海雾",
		ResourceID: "7189595107610447163",
		EffectID:   "7189595107610447163",
		MD5:        "3099b6872219761db76f4c7cc86ea0e5",
		IsVIP:      false,
	},
	"海鸥DC": {
		Name:       "海鸥DC",
		ResourceID: "7127830050786823437",
		EffectID:   "7127830050786823437",
		MD5:        "8cd726548b6275553ce2668cca28f32e",
		IsVIP:      false,
	},
	"深秋": {
		Name:       "深秋",
		ResourceID: "7295596083101633842",
		EffectID:   "7295596083101633842",
		MD5:        "7f3622e3b0947e47bb12a835bf80c686",
		IsVIP:      false,
	},
	"深褐": {
		Name:       "深褐",
		ResourceID: "7127615347703811336",
		EffectID:   "7127615347703811336",
		MD5:        "e7e999ed75f9f3a0626cf946b08c4f35",
		IsVIP:      false,
	},
	"清澈": {
		Name:       "清澈",
		ResourceID: "7359419156619332902",
		EffectID:   "7359419156619332902",
		MD5:        "a40f003f9ea1ff5570314e7fa1e0a289",
		IsVIP:      false,
	},
	"温述": {
		Name:       "温述",
		ResourceID: "7351580023742090535",
		EffectID:   "7351580023742090535",
		MD5:        "207610064067f787d8339e8661a19d72",
		IsVIP:      false,
	},
	"港历": {
		Name:       "港历",
		ResourceID: "7346017304909581587",
		EffectID:   "7346017304909581587",
		MD5:        "a60377ccb7d2eba39c9c9a54178f2869",
		IsVIP:      false,
	},
	"港风": {
		Name:       "港风",
		ResourceID: "7127830945243090184",
		EffectID:   "7127830945243090184",
		MD5:        "44c277e7933012ecceaa669d4bc64452",
		IsVIP:      false,
	},
	"漫步": {
		Name:       "漫步",
		ResourceID: "7263357613050563852",
		EffectID:   "7263357613050563852",
		MD5:        "de874f8a3993f93bb067593f0dfcfa5a",
		IsVIP:      false,
	},
	"漫谷": {
		Name:       "漫谷",
		ResourceID: "7312002825054211378",
		EffectID:   "7312002825054211378",
		MD5:        "c201f700471bac64dddec7f4844ee3a7",
		IsVIP:      false,
	},
	"漫彩": {
		Name:       "漫彩",
		ResourceID: "7177269429972045089",
		EffectID:   "7177269429972045089",
		MD5:        "71885c8e558e4b6fece843e3d4464e62",
		IsVIP:      false,
	},
	"烘培": {
		Name:       "烘培",
		ResourceID: "7127675183246200072",
		EffectID:   "7127675183246200072",
		MD5:        "55cb15f600fff6aa4bda19f490aa7548",
		IsVIP:      false,
	},
	"烟霞": {
		Name:       "烟霞",
		ResourceID: "7143533042978524424",
		EffectID:   "7143533042978524424",
		MD5:        "e33d66d89891ebab00dabb91a4b4caee",
		IsVIP:      false,
	},
	"熔金": {
		Name:       "熔金",
		ResourceID: "7143575737881120037",
		EffectID:   "7143575737881120037",
		MD5:        "870a7dad3d5f5aae975be2b353d2ed06",
		IsVIP:      false,
	},
	"燃力": {
		Name:       "燃力",
		ResourceID: "7248571956860079395",
		EffectID:   "7248571956860079395",
		MD5:        "f8deda9b7cb4ff2f4e6382795c7265a7",
		IsVIP:      false,
	},
	"牛皮纸": {
		Name:       "牛皮纸",
		ResourceID: "7127822013074263310",
		EffectID:   "7127822013074263310",
		MD5:        "351a03b45cb0cd2e13911113e7b06ca5",
		IsVIP:      false,
	},
	"珠光蓝": {
		Name:       "珠光蓝",
		ResourceID: "7127657509501914399",
		EffectID:   "7127657509501914399",
		MD5:        "2b91f0f9a4a9cac90b3cd1be50637f58",
		IsVIP:      false,
	},
	"珠落": {
		Name:       "珠落",
		ResourceID: "7213575938615872823",
		EffectID:   "7213575938615872823",
		MD5:        "9ced1b064be8feb4c3c3b2989b61e286",
		IsVIP:      false,
	},
	"白皙": {
		Name:       "白皙",
		ResourceID: "7127668617147141413",
		EffectID:   "7127668617147141413",
		MD5:        "d029402b10782b63f67967b4d1bc1c03",
		IsVIP:      false,
	},
	"矿野": {
		Name:       "矿野",
		ResourceID: "7281162649314889015",
		EffectID:   "7281162649314889015",
		MD5:        "7e645e33c8e3d019669e9cb5d03d6886",
		IsVIP:      false,
	},
	"空灵": {
		Name:       "空灵",
		ResourceID: "7353555308448419098",
		EffectID:   "7353555308448419098",
		MD5:        "341afbfb8058ac32a1994b2dc39be59c",
		IsVIP:      false,
	},
	"空谷": {
		Name:       "空谷",
		ResourceID: "7143532176313699620",
		EffectID:   "7143532176313699620",
		MD5:        "03d4f2901ecb0ea047b731273f2ee3d0",
		IsVIP:      false,
	},
	"复古工业": {
		Name:       "复古工业",
		ResourceID: "7127608212483820837",
		EffectID:   "7127608212483820837",
		MD5:        "cf8d236e185f6b174544151be3baba93",
		IsVIP:      false,
	},
	"奈良": {
		Name:       "奈良",
		ResourceID: "7351684015906147621",
		EffectID:   "7351684015906147621",
		MD5:        "2a7ada2a5ac7a8742b37c3bc794b07b0",
		IsVIP:      false,
	},
	"奥本海默": {
		Name:       "奥本海默",
		ResourceID: "7271142654505766183",
		EffectID:   "7271142654505766183",
		MD5:        "2a1f03001d0db5f28f73bee7bc00ccf7",
		IsVIP:      false,
	},
	"奶杏": {
		Name:       "奶杏",
		ResourceID: "7297134192100379938",
		EffectID:   "7297134192100379938",
		MD5:        "89ae84878534d61d0b7d62ba395fc8b7",
		IsVIP:      false,
	},
	"富士CC_II": {
		Name:       "富士CC II",
		ResourceID: "7268561903721401641",
		EffectID:   "7268561903721401641",
		MD5:        "cb92e0b13cd9b9a3aca8bb00b1a9c328",
		IsVIP:      false,
	},
	"寻荷": {
		Name:       "寻荷",
		ResourceID: "7295362817874480425",
		EffectID:   "7295362817874480425",
		MD5:        "0230f2fb3e9ea72df20f8819542b4410",
		IsVIP:      false,
	},
	"日出": {
		Name:       "日出",
		ResourceID: "7325383700240256296",
		EffectID:   "7325383700240256296",
		MD5:        "628b7f7c8a7fea3f89edaff21f4c9d25",
		IsVIP:      false,
	},
	"晴颜": {
		Name:       "晴颜",
		ResourceID: "7297968738131873035",
		EffectID:   "7297968738131873035",
		MD5:        "97b54d7d49c75162656379068221e3a1",
		IsVIP:      false,
	},
	"敦刻尔克": {
		Name:       "敦刻尔克",
		ResourceID: "7127568601921408293",
		EffectID:   "7127568601921408293",
		MD5:        "6b4a7017eecf10aa48e3f93586e04a6a",
		IsVIP:      false,
	},
	"三洋VPC": {
		Name:       "三洋VPC",
		ResourceID: "7127669338089311495",
		EffectID:   "7127669338089311495",
		MD5:        "73c77a4b9c5085af6175a523d24bc7c6",
		IsVIP:      false,
	},
	"喜市": {
		Name:       "喜市",
		ResourceID: "7185440129442417931",
		EffectID:   "7185440129442417931",
		MD5:        "5210a45933f4265e5f262d3018a78d64",
		IsVIP:      false,
	},
	"四喜": {
		Name:       "四喜",
		ResourceID: "7312102522733268251",
		EffectID:   "7312102522733268251",
		MD5:        "7ae54f18e5dc446f9269686b7d14f404",
		IsVIP:      false,
	},
	"夏日风吟": {
		Name:       "夏日风吟",
		ResourceID: "7127684611802418445",
		EffectID:   "7127684611802418445",
		MD5:        "3120cfc3dd0f1fe2090749012d60a20b",
		IsVIP:      false,
	},
	"亢奋": {
		Name:       "亢奋",
		ResourceID: "7166472327801097476",
		EffectID:   "7166472327801097476",
		MD5:        "93c16f48d5d45cb663270a82a06f72b8",
		IsVIP:      false,
	},
	"仲夏绿光": {
		Name:       "仲夏绿光",
		ResourceID: "7127675970252754189",
		EffectID:   "7127675970252754189",
		MD5:        "970f4b2c797e2890787f7420d8c0613b",
		IsVIP:      false,
	},
	"似锦": {
		Name:       "似锦",
		ResourceID: "7188014191834418493",
		EffectID:   "7188014191834418493",
		MD5:        "869cb94d6bbec5c6b771092ec1ef8cfe",
		IsVIP:      false,
	},
	"低保真": {
		Name:       "低保真",
		ResourceID: "7304170509661506843",
		EffectID:   "7304170509661506843",
		MD5:        "db39172ffff69e973886c2e8598dbc75",
		IsVIP:      false,
	},
	"侘寂灰": {
		Name:       "侘寂灰",
		ResourceID: "7127609569416711455",
		EffectID:   "7127609569416711455",
		MD5:        "17547e013b45f87dc7e4e1f7059d7e62",
		IsVIP:      false,
	},
	"冬漫": {
		Name:       "冬漫",
		ResourceID: "7302324323270872346",
		EffectID:   "7302324323270872346",
		MD5:        "a883a2e3b66f3e9c7bcaa1672e51ee9a",
		IsVIP:      false,
	},
	"冬离": {
		Name:       "冬离",
		ResourceID: "7300786822068571418",
		EffectID:   "7300786822068571418",
		MD5:        "b5389102a96557d6c03047e814756936",
		IsVIP:      false,
	},
	"冰火": {
		Name:       "冰火",
		ResourceID: "7303812389177265447",
		EffectID:   "7303812389177265447",
		MD5:        "61065880d8580b8b1a206de0b0773571",
		IsVIP:      false,
	},
	"冰肌": {
		Name:       "冰肌",
		ResourceID: "7199089344756370743",
		EffectID:   "7199089344756370743",
		MD5:        "18c6b91685b82ef1cd3d7b7261f997ea",
		IsVIP:      false,
	},
	"冷气机": {
		Name:       "冷气机",
		ResourceID: "7263359186883366155",
		EffectID:   "7263359186883366155",
		MD5:        "740c1bfa9cb365344bd8a51bf7ef037b",
		IsVIP:      false,
	},
	"卡露尔": {
		Name:       "卡露尔",
		ResourceID: "7301224597033192716",
		EffectID:   "7301224597033192716",
		MD5:        "c95b8177a1b57996fcdb4b04d789ac28",
		IsVIP:      false,
	},
	"即刻春光": {
		Name:       "即刻春光",
		ResourceID: "7127675868641594654",
		EffectID:   "7127675868641594654",
		MD5:        "ba343f6bb3720ba81a8662d669b6b743",
		IsVIP:      false,
	},
	"原木": {
		Name:       "原木",
		ResourceID: "7127675195812351239",
		EffectID:   "7127675195812351239",
		MD5:        "a2cb1c6dd47c2ce4aeb0dd7303353438",
		IsVIP:      false,
	},
	"古罗马": {
		Name:       "古罗马",
		ResourceID: "7242212640498568503",
		EffectID:   "7242212640498568503",
		MD5:        "3d438e293e65d63e71af3db73b03bc4e",
		IsVIP:      false,
	},
	"彩檐": {
		Name:       "彩檐",
		ResourceID: "7226234868059917628",
		EffectID:   "7226234868059917628",
		MD5:        "6c4502f0bd36c8d702db0c2b2f9ad18a",
		IsVIP:      false,
	},
	"影叙": {
		Name:       "影叙",
		ResourceID: "7349953761059638555",
		EffectID:   "7349953761059638555",
		MD5:        "72e02210098c120bbcddca245656aaca",
		IsVIP:      false,
	},
	"快照I": {
		Name:       "快照I",
		ResourceID: "7143537677655100709",
		EffectID:   "7143537677655100709",
		MD5:        "526ce6c2fd2228cda17fc5f64a7267cf",
		IsVIP:      false,
	},
	"忽风": {
		Name:       "忽风",
		ResourceID: "7330123964305378586",
		EffectID:   "7330123964305378586",
		MD5:        "c455bc6760bd9829f2d467866527a1b1",
		IsVIP:      false,
	},
	"旧时代I": {
		Name:       "旧时代I",
		ResourceID: "7232218563270954300",
		EffectID:   "7232218563270954300",
		MD5:        "9532fcb213a6eb45c2441d8d0466f9ef",
		IsVIP:      false,
	},
	"清明上河": {
		Name:       "清明上河",
		ResourceID: "7208495962887621899",
		EffectID:   "7208495962887621899",
		MD5:        "9fa5e1e67f3217c48cb8e64c26469fc1",
		IsVIP:      false,
	},
	"千里江山": {
		Name:       "千里江山",
		ResourceID: "7208495854938901793",
		EffectID:   "7208495854938901793",
		MD5:        "e084a0e8da69837502a97b63bf85b0a8",
		IsVIP:      false,
	},
	"千玺IXU": {
		Name:       "千玺IXU",
		ResourceID: "7127824119294364959",
		EffectID:   "7127824119294364959",
		MD5:        "12af151fa57d3226ee3781a070ae54a6",
		IsVIP:      false,
	},
}

// GetFilterByName 根据名称（中文或英文）返回滤镜类型
func GetFilterByName(name string) *FilterType {
	if ft, ok := FilterTypes[name]; ok {
		return ft
	}
	// 回退: 通过 Name 字段搜索
	for _, ft := range FilterTypes {
		if ft.Name == name {
			return ft
		}
	}
	// 返回原生作为默认值
	return FilterTypes["original"]
}

// GetFilterByEffectID 根据特效ID返回滤镜类型
func GetFilterByEffectID(effectID string) *FilterType {
	for _, ft := range FilterTypes {
		if ft.EffectID == effectID {
			return ft
		}
	}
	return nil
}

// ListFilterNames 返回所有可用的滤镜名称
func ListFilterNames() []string {
	names := make([]string, 0, len(FilterTypes))
	for name := range FilterTypes {
		names = append(names, name)
	}
	return names
}

// =============================================================================
// TransitionTypes - 转场类型
// =============================================================================

// TransitionTypes 包含所有可用的转场类型
var TransitionTypes = map[string]*TransitionType{
	"dissolve": {
		Name:            "叠化",
		ResourceID:      "0",
		EffectID:        "0",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  1000000, // 1 second
		IsOverlap:       true,
	},
	"fade_black": {
		Name:            "黑场",
		ResourceID:      "",
		EffectID:        "",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  1000000,
		IsOverlap:       true,
	},
	"fade_white": {
		Name:            "白场",
		ResourceID:      "",
		EffectID:        "",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  1000000,
		IsOverlap:       true,
	},
	"circle_open": {
		Name:            "圆形扩展",
		ResourceID:      "720",
		EffectID:        "720",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  500000,
		IsOverlap:       false,
	},
	"circle_reveal": {
		Name:            "圆形聚变",
		ResourceID:      "721",
		EffectID:        "721",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  500000,
		IsOverlap:       false,
	},
	"clock_wipe": {
		Name:            "时钟擦除",
		ResourceID:      "726",
		EffectID:        "726",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  500000,
		IsOverlap:       false,
	},
	"flash": {
		Name:            "闪黑",
		ResourceID:      "734",
		EffectID:        "734",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  200000,
		IsOverlap:       false,
	},
	"slide_left": {
		Name:            "向左滑动",
		ResourceID:      "728",
		EffectID:        "728",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  500000,
		IsOverlap:       false,
	},
	"slide_right": {
		Name:            "向右滑动",
		ResourceID:      "729",
		EffectID:        "729",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  500000,
		IsOverlap:       false,
	},
	"slide_up": {
		Name:            "向上滑动",
		ResourceID:      "730",
		EffectID:        "730",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  500000,
		IsOverlap:       false,
	},
	"slide_down": {
		Name:            "向下滑动",
		ResourceID:      "731",
		EffectID:        "731",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  500000,
		IsOverlap:       false,
	},
	"rectangle_open": {
		Name:            "矩形扩展",
		ResourceID:      "722",
		EffectID:        "722",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  500000,
		IsOverlap:       false,
	},
	"rectangle_reveal": {
		Name:            "矩形收缩",
		ResourceID:      "723",
		EffectID:        "723",
		MD5:             "",
		IsVIP:           false,
		DefaultDuration:  500000,
		IsOverlap:       false,
	},
}

// GetTransitionByName 根据名称返回转场类型
func GetTransitionByName(name string) *TransitionType {
	if tt, ok := TransitionTypes[name]; ok {
		return tt
	}
	// 回退: 通过 Name 字段搜索
	for _, tt := range TransitionTypes {
		if tt.Name == name {
			return tt
		}
	}
	return nil
}

// ListTransitionNames 返回所有可用的转场名称
func ListTransitionNames() []string {
	names := make([]string, 0, len(TransitionTypes))
	for name := range TransitionTypes {
		names = append(names, name)
	}
	return names
}

// =============================================================================
// MaskTypes - 蒙版类型
// =============================================================================

// MaskTypes 包含所有可用的蒙版类型
var MaskTypes = map[string]*MaskType{
	"circle": {
		Name:               "圆形",
		ResourceType:       "ellipse",
		ResourceID:         "",
		EffectID:           "",
		MD5:                "",
		DefaultAspectRatio: 1.0,
	},
	"rectangle": {
		Name:               "矩形",
		ResourceType:       "rectangle",
		ResourceID:         "",
		EffectID:           "",
		MD5:                "",
		DefaultAspectRatio: 1.0,
	},
	"linear": {
		Name:               "线性",
		ResourceType:       "linear",
		ResourceID:         "",
		EffectID:           "",
		MD5:                "",
		DefaultAspectRatio: 0.0,
	},
	"heart": {
		Name:               "爱心",
		ResourceType:       "heart",
		ResourceID:         "",
		EffectID:           "",
		MD5:                "",
		DefaultAspectRatio: 1.0,
	},
	"star": {
		Name:               "星形",
		ResourceType:       "star",
		ResourceID:         "",
		EffectID:           "",
		MD5:                "",
		DefaultAspectRatio: 1.0,
	},
	"diamond": {
		Name:               "菱形",
		ResourceType:       "diamond",
		ResourceID:         "",
		EffectID:           "",
		MD5:                "",
		DefaultAspectRatio: 1.0,
	},
}

// GetMaskByName 根据名称返回蒙版类型
func GetMaskByName(name string) *MaskType {
	if mt, ok := MaskTypes[name]; ok {
		return mt
	}
	// 回退: 通过 Name 字段搜索
	for _, mt := range MaskTypes {
		if mt.Name == name {
			return mt
		}
	}
	return nil
}

// ListMaskNames 返回所有可用的蒙版名称
func ListMaskNames() []string {
	names := make([]string, 0, len(MaskTypes))
	for name := range MaskTypes {
		names = append(names, name)
	}
	return names
}

// =============================================================================
// MixModeTypes - 混合模式类型
// =============================================================================

// MixModeTypes 包含所有可用的混合模式类型
var MixModeTypes = map[string]*MixModeType{
	"normal": {
		Name:       "正常",
		ResourceID: "",
		EffectID:   "normal",
		MD5:        "",
		IsVIP:      false,
	},
	"multiply": {
		Name:       "正片叠底",
		ResourceID: "",
		EffectID:   "multiply",
		MD5:        "",
		IsVIP:      false,
	},
	"screen": {
		Name:       "滤色",
		ResourceID: "",
		EffectID:   "screen",
		MD5:        "",
		IsVIP:      false,
	},
	"overlay": {
		Name:       "叠加",
		ResourceID: "",
		EffectID:   "overlay",
		MD5:        "",
		IsVIP:      false,
	},
	"soft_light": {
		Name:       "柔光",
		ResourceID: "",
		EffectID:   "soft_light",
		MD5:        "",
		IsVIP:      false,
	},
	"hard_light": {
		Name:       "强光",
		ResourceID: "",
		EffectID:   "hard_light",
		MD5:        "",
		IsVIP:      false,
	},
	"color_dodge": {
		Name:       "颜色减淡",
		ResourceID: "",
		EffectID:   "color_dodge",
		MD5:        "",
		IsVIP:      false,
	},
	"color_burn": {
		Name:       "颜色加深",
		ResourceID: "",
		EffectID:   "color_burn",
		MD5:        "",
		IsVIP:      false,
	},
	"linear_burn": {
		Name:       "线性加深",
		ResourceID: "",
		EffectID:   "linear_burn",
		MD5:        "",
		IsVIP:      false,
	},
	"lighten": {
		Name:       "变亮",
		ResourceID: "",
		EffectID:   "lighten",
		MD5:        "",
		IsVIP:      false,
	},
	"darken": {
		Name:       "变暗",
		ResourceID: "",
		EffectID:   "darken",
		MD5:        "",
		IsVIP:      false,
	},
	"difference": {
		Name:       "差值",
		ResourceID: "",
		EffectID:   "difference",
		MD5:        "",
		IsVIP:      false,
	},
	"exclusion": {
		Name:       "排除",
		ResourceID: "",
		EffectID:   "exclusion",
		MD5:        "",
		IsVIP:      false,
	},
}

// GetMixModeByName 根据名称返回混合模式类型
func GetMixModeByName(name string) *MixModeType {
	if mmt, ok := MixModeTypes[name]; ok {
		return mmt
	}
	// 回退: 通过 Name 字段搜索
	for _, mmt := range MixModeTypes {
		if mmt.Name == name {
			return mmt
		}
	}
	return nil
}

// ListMixModeNames 返回所有可用的混合模式名称
func ListMixModeNames() []string {
	names := make([]string, 0, len(MixModeTypes))
	for name := range MixModeTypes {
		names = append(names, name)
	}
	return names
}
