package main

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

	// Full-screen 25x16 close-up face pressed against the LED glass ("стук в стекло").
	spriteCloseupOpen = []string{
		"  +##               ##+  ",
		" #####             ##### ",
		"#########################",
		"#########################",
		"###____###########____###",
		"###_#__###########_#__###",
		"###____###########____###",
		"###____###########____###",
		"#########################",
		"#########_______#########",
		"########_#######_########",
		"#########################",
		"#########################",
		" ####################### ",
		"  #####################  ",
		"   ###################   ",
	}

	spriteCloseupBlink = []string{
		"  +##               ##+  ",
		" #####             ##### ",
		"#########################",
		"#########################",
		"#########################",
		"#########################",
		"###____###########____###",
		"#########################",
		"#########################",
		"#########_______#########",
		"########_#######_########",
		"#########################",
		"#########################",
		" ####################### ",
		"  #####################  ",
		"   ###################   ",
	}

	// Little paw tapping the glass during close-up (5x4).
	spritePaw = []string{
		" _#_ ",
		"_###_",
		"_###_",
		" ___ ",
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
