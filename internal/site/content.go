package site

// The restaurant's facts, in one place so the header, the pages and the
// footer cannot disagree.

// Phone is one pickup line.
type Phone struct{ Display, Tel string }

var phones = []Phone{
	{Display: "727-549-1688", Tel: "tel:+17275491688"},
	{Display: "727-544-0103", Tel: "tel:+17275440103"},
}

// Service is a delivery service.
type Service struct{ Name, Href, Icon string }

var deliveryServices = []Service{
	{Name: "Uber Eats", Icon: "ubereats", Href: "https://www.ubereats.com/store/lotus-vegetarian-restaurant-pinellas-park/h4izgJ7OTvei46tngubVoA"},
	{Name: "Grubhub", Icon: "grubhub", Href: "https://www.grubhub.com/restaurant/lotus-vegan-restaurant-6575-n-pk-blvd-pinellas-park/5557992"},
	{Name: "DoorDash", Icon: "doordash", Href: "https://www.doordash.com/store/lotus-vegan-restaurant-244457/"},
}

const (
	instagramURL  = "https://www.instagram.com/lotusveganpinellas/"
	facebookURL   = "https://www.facebook.com/LotusVeg/"
	tiktokURL     = "https://www.tiktok.com/@lotusveganrestaurant"
	directionsURL = "https://www.google.com/maps/search/?api=1&query=Lotus+Vegan+Restaurant+6575+Park+Blvd+N+Pinellas+Park+FL+33781"
)

// buffetPrice is one line of the Sunday buffet's prices, from the
// restaurant's flyer.
type buffetPrice struct{ Who, Price string }

var buffetPrices = []buffetPrice{
	{Who: "Adults", Price: "$24.99"},
	{Who: "Kids 5–14", Price: "$14.99"},
	{Who: "Under 5", Price: "Free"},
}

// menuBlurbs name a few dishes of each menu group, by slug, for the home
// page's menu board. TestMenuBlurbs holds every group to one.
var menuBlurbs = map[string]string{
	"house-specials":                    "Pizza, lasagna, banh xeo crepe",
	"appetizers":                        "Fresh rolls, wontons, vegan wings",
	"raw-meals-and-salads":              "Raw pasta, raw taco, mango salad",
	"noodle-soups":                      "Pho, bun hue, hot pots for two",
	"subs-and-burgers":                  "Banh mi, burgers, paninis",
	"fresh-wraps":                       "BBQ, portobello, vegan fish",
	"stir-fried-noodles":                "Pad thai, crispy noodles, soba",
	"lunch-special":                     "Rice combos, 11am–4pm",
	"rice-dishes":                       "Curries, sesame tofu, fried rice",
	"dim-sum":                           "Dumplings, taro buns, turnip cake",
	"extra-sides":                       "Rice, fries, steamed veggies",
	"beverages-fresh-juices-fruit-teas": "Green juice, passion fruit, lychee tea",
	"beverages-fresh-smoothies":         "Mango, avocado, taro boba",
	"additional-beverages":              "Vietnamese coffee, Thai tea, matcha",
	"desserts":                          "Cheesecake, flan, sesame balls",
}

// Plate is one photo on the "Be Vegan, Make Peace" table: a dish or drink
// in the restaurant's own photography. Name is its name on the menu, which
// the plate's link searches for; Place is its seat at the table.
type Plate struct {
	Name, Alt, Src, Place string
	Width, Height         int
}

var plates = []Plate{
	{Name: "Portobello Noodle", Src: "/assets/portobello-noodle.jpg", Width: 1067, Height: 800, Place: HomeStyle.SeatPortobello(),
		Alt: "Yellow noodles with mushrooms, broccoli and peppers in ginger sauce"},
	{Name: "King’s Garden Hot Pot", Src: "/assets/instagram-garden-hot-pot.webp", Width: 1080, Height: 1080, Place: HomeStyle.SeatHotPot(),
		Alt: "Hot pot with tofu in broth, fresh vegetables and rice noodles"},
	{Name: "Sesame Tofu", Src: "/assets/instagram-sesame-tofu.webp", Width: 1080, Height: 1080, Place: HomeStyle.SeatTofu(),
		Alt: "Glazed tofu under sesame seeds, with brown rice, cucumber, lettuce and tomato"},
	{Name: "Raw Pasta", Src: "/assets/instagram-raw-pasta.webp", Width: 1080, Height: 1080, Place: HomeStyle.SeatPasta(),
		Alt: "Raw zucchini noodles with tomato cashew sauce, fresh tomato and parsley"},
	{Name: "Vegan Cheese Sticks", Src: "/assets/instagram-vegan-cheese-sticks.webp", Width: 567, Height: 567, Place: HomeStyle.SeatSticks(),
		Alt: "Golden breaded sticks beside a dish of marinara"},
	{Name: "Coffee Frappuccino", Src: "/assets/instagram-coffee-frappuccino.webp", Width: 1080, Height: 1080, Place: HomeStyle.SeatCoffee(),
		Alt: "Tall blended iced coffee topped with foam"},
	{Name: "Vegan Chocolate Milk", Src: "/assets/instagram-chocolate-milk.webp", Width: 1080, Height: 1080, Place: HomeStyle.SeatMilk(),
		Alt: "Iced chocolate milk with chocolate foam and a striped straw"},
}
