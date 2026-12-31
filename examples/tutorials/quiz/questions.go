package quiz

// questions are the quiz, in order.
var questions = []Question{
	{
		Prompt:      "Which planet has the shortest year?",
		Choices:     []string{"Venus", "Mercury", "Mars", "Earth"},
		Right:       1,
		Explanation: "Mercury goes round the Sun in 88 days, the fastest of all the planets.",
	},
	{
		Prompt:      "Which star is closest to the Earth?",
		Choices:     []string{"Proxima Centauri", "Sirius", "The Sun", "Polaris"},
		Right:       2,
		Explanation: "The Sun is a star, eight light minutes away. Proxima Centauri is next, four light years away.",
	},
	{
		Prompt:      "Which planet spins on its side?",
		Choices:     []string{"Neptune", "Saturn", "Jupiter", "Uranus"},
		Right:       3,
		Explanation: "Uranus is tilted by 98 degrees, so it rolls round the Sun like a ball.",
	},
	{
		Prompt:      "What makes the northern lights?",
		Choices:     []string{"Moonlight on polar ice", "Particles from the Sun meeting the air", "City lights on high clouds", "Meteors burning up"},
		Right:       1,
		Explanation: "Charged particles from the Sun follow the Earth's magnetic field and make the upper air glow.",
	},
	{
		Prompt:      "How long does sunlight take to reach the Earth?",
		Choices:     []string{"About 8 seconds", "About 8 minutes", "About 8 hours", "About 8 days"},
		Right:       1,
		Explanation: "Light crosses the 150 million kilometres in about 8 minutes and 20 seconds.",
	},
}
