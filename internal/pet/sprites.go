package pet

// Classic chubby Tamagotchi pet sprites (grayscale 25x16 pixel art).
var (
	// Front-facing standing idle (11x8).
	spriteIdle = []string{
		" +#     #+ ",
		" ######### ",
		"##_#####_##",
		"##_#####_##",
		"####___####",
		"###########",
		" ######### ",
		" ##     ## ",
	}

	// Front-facing blink (11x8).
	spriteBlink = []string{
		" +#     #+ ",
		" ######### ",
		"###########",
		"#__#####__#",
		"####___####",
		"###########",
		" ######### ",
		" ##     ## ",
	}

	// Front-facing hungry / pouty look (11x8).
	spriteHungry = []string{
		" +.     .+ ",
		" ######### ",
		"##_#####_##",
		"##_#####_##",
		"#####_#####",
		"####_#_####",
		" ######### ",
		" ##     ## ",
	}

	// Big cute yawn (11x8).
	spriteYawn = []string{
		" +.     .+ ",
		" ######### ",
		"#__#####__#",
		"####___####",
		"###_____###",
		"####___####",
		" ######### ",
		" ##     ## ",
	}

	// Pre-sneeze scrunch (11x8).
	spriteScrunch = []string{
		"           ",
		" +#     #+ ",
		" ######### ",
		"#__#####__#",
		"##_#####_##",
		"###########",
		" ######### ",
		" ##     ## ",
	}

	// Attentive listening with Alice: perked ears & alert look (11x9, y=6..14).
	spriteListenA = []string{
		" ##     ## ",
		" ##     ## ",
		" ######### ",
		"##_#####_##",
		"##_#####_##",
		"#####_#####",
		"###########",
		" ######### ",
		" ##     ## ",
	}

	spriteListenB = []string{
		" +#     ## ",
		" ##     ## ",
		" ######### ",
		"##_#####_##",
		"##_#####_##",
		"####___####",
		"###########",
		" ######### ",
		" ##     ## ",
	}

	// Curious "?" bubble next to pet while listening with Alice (4x5).
	spriteQuestion = []string{
		" ## ",
		"#  #",
		"  # ",
		"    ",
		"  # ",
	}

	// Walking right (eyes & smile shifted +1 right; mirror for walking left).
	spriteWalkA = []string{
		" +#     #+ ",
		" ######### ",
		"###_#####_#",
		"###_#####_#",
		"#####__####",
		"###########",
		" ######### ",
		"##      ## ",
	}

	spriteWalkB = []string{
		" +#     #+ ",
		" ######### ",
		"###_#####_#",
		"###_#####_#",
		"#####__####",
		"###########",
		" ######### ",
		"  ##   ##  ",
	}

	// Happy / petted dance frames (^ ^ happy squint + jumping paws).
	spriteHappyA = []string{
		" ##     ## ",
		" ######### ",
		"##_#####_##",
		"#_#_###_#_#",
		"###_____###",
		"###########",
		" ######### ",
		"##       ##",
	}

	spriteHappyB = []string{
		" ##     ## ",
		"+#########+",
		"#__#####__#",
		"###########",
		"###_____###",
		"###########",
		" ######### ",
		"  ##   ##  ",
	}

	// Music dance with sleek pixel headphones (13x9, y=6..14).
	spriteDanceA = []string{
		"  +#######+  ",
		" + ####### + ",
		"###_#####_###",
		"##_#_###_#_##",
		"##+#######+##",
		" ####___#### ",
		" ########### ",
		"  #########  ",
		" ##       ## ",
	}

	spriteDanceB = []string{
		"             ",
		"  +#######+  ",
		" + ####### + ",
		"###_#####_###",
		"###_#####_###",
		"##+#######+##",
		" ####___#### ",
		"  #########  ",
		"   ##   ##   ",
	}

	// Bathing / scrubbing under the shower (11x8, cozy happy closed eyes).
	spriteBathA = []string{
		" +#     #+ ",
		" ######### ",
		"#__#####__#",
		"###########",
		"####___####",
		"+#########+",
		" ######### ",
		" ##     ## ",
	}

	spriteBathB = []string{
		" +.     .+ ",
		" ######### ",
		"###########",
		"#__#####__#",
		"###_____###",
		"###########",
		" ######### ",
		"  ##   ##  ",
	}

	// Overhead pixel showerhead bar (9x2, y=0..1).
	spriteShowerHead = []string{
		"  +###+  ",
		" +#####+ ",
	}

	// Eating right (mouth wide open vs chomping closed; mirror when eating left).
	spriteEatOpen = []string{
		" +#     #+ ",
		" ######### ",
		"###_#####_#",
		"#########__",
		"#######____",
		"#########__",
		" ######### ",
		" ##     ## ",
	}

	spriteEatClose = []string{
		" +#     #+ ",
		" ######### ",
		"###__###__#",
		"###########",
		"#######___#",
		"###########",
		" ######### ",
		" ##     ## ",
	}

	// Sleeping curled up (11x6, sits low on the floor y=9..14).
	spriteSleepA = []string{
		"  +.   .+  ",
		" ######### ",
		"#__#####__#",
		"###########",
		"###########",
		" +#######+ ",
	}

	spriteSleepB = []string{
		"  ++   ++  ",
		" ######### ",
		"###########",
		"#__#####__#",
		"###########",
		" +#######+ ",
	}

	// Waving goodbye (13x8, right paw waving up/down).
	spriteWaveA = []string{
		"  +#     #+ #",
		"  ######### #",
		" ##_#####_##+",
		" ##_#####_## ",
		" ####___#### ",
		" ########### ",
		"  #########  ",
		"  ##     ##  ",
	}

	spriteWaveB = []string{
		"  +#     #+  ",
		"  #########  ",
		" ##_#####_## ",
		" ##_#####_###",
		" ####___###+#",
		" ########### ",
		"  #########  ",
		"  ##     ##  ",
	}

	// Hatching egg sprites (9x9, centered on screen).
	spriteEgg = []string{
		"   ###   ",
		"  #####  ",
		" ####### ",
		" ##+#### ",
		"####+####",
		"####+####",
		" ####### ",
		"  #####  ",
		"   ###   ",
	}

	spriteEggCrack = []string{
		"   ###   ",
		"  #####  ",
		" ####### ",
		" ##_#### ",
		"###_#_###",
		"##_###_##",
		" ####### ",
		"  #####  ",
		"   ###   ",
	}

	spriteShellTop = []string{
		"   ###   ",
		"  #####  ",
		" ##_#_## ",
	}

	spriteShellBottom = []string{
		"##_###_##",
		" ####### ",
		"  #####  ",
	}

	// Food 1: Apple (5x5).
	spriteFoodFull = []string{
		"  +  ",
		" ### ",
		"#####",
		"#####",
		" ### ",
	}

	spriteFoodHalf = []string{
		"     ",
		"  ## ",
		" ### ",
		"#### ",
		" ##  ",
	}

	spriteFoodTiny = []string{
		"     ",
		"     ",
		"  ## ",
		" ### ",
		"  #  ",
	}

	// Food 2: Fish (6x5).
	spriteFishFull = []string{
		"  ##  ",
		"# ###+",
		"#####_",
		"# ####",
		"  ##  ",
	}

	spriteFishHalf = []string{
		"  ##  ",
		"# ##  ",
		"####  ",
		"# ##  ",
		"  #   ",
	}

	spriteFishTiny = []string{
		"      ",
		"# #   ",
		"##    ",
		"# #   ",
		"      ",
	}

	// Food 3: Cupcake / Cake with candle (5x5).
	spriteCakeFull = []string{
		"  #  ",
		"  +  ",
		"#####",
		"+#+#+",
		"#####",
	}

	spriteCakeHalf = []string{
		"     ",
		"     ",
		" ### ",
		"+#+# ",
		"#### ",
	}

	spriteCakeTiny = []string{
		"     ",
		"     ",
		"     ",
		" ##  ",
		"###  ",
	}

	// Food 4: Wrapped Candy (6x4).
	spriteCandyFull = []string{
		"+ ## +",
		"######",
		"######",
		"+ ## +",
	}

	spriteCandyHalf = []string{
		"+ ##  ",
		"####  ",
		"####  ",
		"+ ##  ",
	}

	spriteCandyTiny = []string{
		"      ",
		"+ #   ",
		"+ #   ",
		"      ",
	}

	// Bouncy ball for Play mode (3x3).
	spriteBall = []string{
		" + ",
		"+#+",
		" + ",
	}

	// Floating decorations & music notes & bubbles & butterfly.
	spriteHeart = []string{
		" # # ",
		"#####",
		" ### ",
		"  #  ",
	}

	spriteMiniHeart = []string{
		"# #",
		"###",
		" # ",
	}

	spriteZBig = []string{
		"####",
		"  # ",
		" #  ",
		"####",
	}

	spriteZSmall = []string{
		"###",
		" # ",
		"###",
	}

	spriteSparkle = []string{
		" + ",
		"+#+",
		" + ",
	}

	spriteNoteA = []string{
		" ##",
		" # ",
		"## ",
		"## ",
	}

	spriteNoteB = []string{
		" ####",
		" #  #",
		"## ##",
		"## ##",
	}

	spriteBubbleSmall = []string{
		"+.",
		".+",
	}

	spriteBubbleBig = []string{
		" + ",
		"+ +",
		" + ",
	}

	spriteButterflyA = []string{
		"# #",
		" + ",
		"# #",
	}

	spriteButterflyB = []string{
		" . ",
		"+#+",
		" . ",
	}

	// Festive winter Santa hat (7x4, perched above pet's head).
	spriteSantaHat = []string{
		"    + #",
		"  ###  ",
		" ##### ",
		"+#####+",
	}
)
