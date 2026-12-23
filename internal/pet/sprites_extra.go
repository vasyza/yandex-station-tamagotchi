package pet

// Additional sprites for evolution stages, live weather, tricks, gifts,
// fireworks, buddy visits, full-screen glass knock, and status bars.
var (
	// Baby evolution stage (9x6, sits low at y=9..14).
	spriteBabyIdle = []string{
		"  +   +  ",
		" ####### ",
		"##_###_##",
		"###___###",
		" ####### ",
		" ##   ## ",
	}

	spriteBabyBlink = []string{
		"  +   +  ",
		" ####### ",
		"#__###__#",
		"###___###",
		" ####### ",
		" ##   ## ",
	}

	spriteBabyWalkA = []string{
		"  +   +  ",
		" ####### ",
		"###_##_##",
		"####__###",
		" ####### ",
		"##     ##",
	}

	spriteBabyWalkB = []string{
		"  +   +  ",
		" ####### ",
		"###_##_##",
		"####__###",
		" ####### ",
		"  ## ##  ",
	}

	spriteBabyHappy = []string{
		"  #   #  ",
		" ####### ",
		"#_#_#_#_#",
		"##_____##",
		" ####### ",
		"#       #",
	}

	// Royal evolution crown (5x3).
	spriteCrown = []string{
		"# # #",
		"#####",
		"+###+",
	}

	// Live weather visuals & accessories.
	spriteSunA = []string{
		"  +  ",
		" ### ",
		"+###+",
		" ### ",
		"  +  ",
	}

	spriteSunB = []string{
		"+   +",
		" ### ",
		" ### ",
		" ### ",
		"+   +",
	}

	spriteMoon = []string{
		" ++ ",
		"++  ",
		"++  ",
		"++  ",
		" ++ ",
	}

	spriteCloud = []string{
		"  ...  ",
		" .+++. ",
		".+++++.",
	}

	// Cool sunglasses overlay for sunny weather (9x2, sits over eyes).
	spriteSunglasses = []string{
		"___+++___",
		"___   ___",
	}

	// Cozy pixel umbrella held over head during rain/storm (11x5).
	spriteUmbrella = []string{
		"   #####   ",
		" ######### ",
		"###########",
		"     +     ",
		"     +     ",
	}

	// Coffee mug (5x4).
	spriteCoffee = []string{
		"#### ",
		"###+#",
		"#### ",
		" ++  ",
	}

	// Somersault / backflip mid-air frames (11x8).
	spriteFlip90 = []string{
		"  ######   ",
		" ########  ",
		"#####_#### ",
		"########_##",
		"#####_#### ",
		" ########  ",
		"  ######   ",
		"           ",
	}

	spriteFlip180 = []string{
		" ##     ## ",
		" ######### ",
		"###########",
		"####___####",
		"##_#####_##",
		"##_#####_##",
		" ######### ",
		" +#     #+ ",
	}

	spriteFlip270 = []string{
		"   ######  ",
		"  ######## ",
		" ####_#####",
		"##_########",
		" ####_#####",
		"  ######## ",
		"   ######  ",
		"           ",
	}

	// Startled / scared pet (11x9) + exclamation mark (2x5).
	spriteScared = []string{
		" #       # ",
		" ##     ## ",
		" ######### ",
		"##__###__##",
		"##__###__##",
		"####___####",
		"####___####",
		" ######### ",
		" #       # ",
	}

	spriteExclaim = []string{
		"##",
		"##",
		"##",
		"  ",
		"##",
	}

	// Tickled on back laughing & kicking paws in the air (11x7).
	spriteTickleA = []string{
		" ##     ## ",
		"  #######  ",
		"###########",
		"###_____###",
		"##_#_#_#_##",
		" ######### ",
		"  +#####+  ",
	}

	spriteTickleB = []string{
		"#         #",
		"  #######  ",
		"###########",
		"###_____###",
		"#__#####__#",
		" ######### ",
		"  +#####+  ",
	}

	// Gift box (7x6) + prize star (5x5).
	spriteGiftClosed = []string{
		" + # + ",
		"  ###  ",
		"###+###",
		"###+###",
		"+++++++",
		"###+###",
	}

	spriteGiftOpen = []string{
		"       ",
		"       ",
		"#  +  #",
		"###+###",
		"+++++++",
		"###+###",
	}

	spriteStarBig = []string{
		"  #  ",
		" ### ",
		"#####",
		" ### ",
		"  #  ",
	}

	// Seated pet gazing up in awe at fireworks (11x7, y=8..14).
	spriteLookUp = []string{
		" +#     #+ ",
		"##_#####_##",
		"###########",
		"####___####",
		"###########",
		" ######### ",
		" +#######+ ",
	}

	// Mini buddy friend visiting (7x6).
	spriteFriendA = []string{
		" #   # ",
		" ##### ",
		"#_###_#",
		"##___##",
		" ##### ",
		" #   # ",
	}

	spriteFriendB = []string{
		" #   # ",
		" ##### ",
		"#_###_#",
		"##___##",
		" ##### ",
		"  # #  ",
	}

	// Close-up smiling face peering in on the left (17x16), leaving dark glass
	// on the right (x=17..24) for the tapping paw and knock ripple rings.
	spriteCloseupOpen = []string{
		"  +#         #+  ",
		" ###         ### ",
		" ############### ",
		"#################",
		"###___#####___###",
		"###_#_#####_#_###",
		"###___#####___###",
		"#################",
		"#################",
		"#####_#####_#####",
		"######_____######",
		"#################",
		" ############### ",
		"  #############  ",
		"   ###########   ",
		"    #########    ",
	}

	spriteCloseupBlink = []string{
		"  +#         #+  ",
		" ###         ### ",
		" ############### ",
		"#################",
		"#################",
		"###___#####___###",
		"#################",
		"#################",
		"#################",
		"#####_#####_#####",
		"######_____######",
		"#################",
		" ############### ",
		"  #############  ",
		"   ###########   ",
		"    #########    ",
	}

	// Little bright paw tapping on the dark glass on the right (4x4).
	spritePaw = []string{
		" ## ",
		"####",
		"####",
		" ++ ",
	}

	// 4x4 icons for status bar screen (Hunger, Cleanliness, Mood).
	spriteIconFood = []string{
		" ++ ",
		"####",
		"####",
		" ## ",
	}

	spriteIconDrop = []string{
		"  # ",
		" ## ",
		"####",
		" ## ",
	}

	spriteIconHeart = []string{
		"# # ",
		"### ",
		" #  ",
		"    ",
	}
)
