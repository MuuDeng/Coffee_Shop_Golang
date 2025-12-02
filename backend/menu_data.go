package main

// Extended menu data for the coffee shop database
func getExtendedMenuData() []interface{} {
	return []interface{}{
		// Coffee Categories
		map[string]interface{}{
			"id":       "coffee",
			"name":     "Coffee",
			"price":    0,
			"category": "coffee",
		},
		// Coffee Beverages
		map[string]interface{}{
			"id":       "espresso",
			"name":     "Espresso",
			"price":    2.50,
			"category": "coffee",
		},
		map[string]interface{}{
			"id":       "doubleshot",
			"name":     "Double Espresso",
			"price":    3.50,
			"category": "coffee",
		},
		map[string]interface{}{
			"id":       "americano",
			"name":     "Americano",
			"price":    3.00,
			"category": "coffee",
		},
		map[string]interface{}{
			"id":       "cappuccino",
			"name":     "Cappuccino",
			"price":    4.00,
			"category": "coffee",
		},
		map[string]interface{}{
			"id":       "latte",
			"name":     "Caffe Latte",
			"price":    4.50,
			"category": "coffee",
		},
		map[string]interface{}{
			"id":       "mocha",
			"name":     "Cafe Mocha",
			"price":    4.75,
			"category": "coffee",
		},
		map[string]interface{}{
			"id":       "caramel-macchiato",
			"name":     "Caramel Macchiato",
			"price":    5.25,
			"category": "coffee",
		},
		map[string]interface{}{
			"id":       "flat-white",
			"name":     "Flat White",
			"price":    4.25,
			"category": "coffee",
			},
		map[string]interface{}{
			"id":       "irish-coffee",
			"name":     "Irish Coffee",
			"price":    4.00,
			"category": "coffee",
		},
		map[string]interface{}{
			"id":       "iced-coffee",
			"name":     "Iced Coffee",
			"price":    3.00,
			"category": "coffee",
			},
		map[string]interface{}{
			"id":       "iced-latte",
			"name":     "Iced Latte",
			"price":    4.25,
			"category": "coffee",
		},
		map[string]interface{}{
			"id":       "affogato",
			"name":     "Affogato",
			"price":    3.75,
			"category": "coffee",
		},

		// Tea Categories
		map[string]interface{}{
			"id":       "tea",
			"name":     "Tea",
			"price":    0,
			"category": "tea",
		},
		// Hot Teas
		map[string]interface{}{
			"id":       "black-tea",
			"name":     "Black Tea",
			"price":    2.00,
			"category": "tea",
		},
		map[string]interface{}{
			"id":       "green-tea",
			"name":     "Green Tea",
			"price":    2.50,
			"category": "tea",
		},
		map[string]interface{}{
			"id":       "earl-grey",
			"name":     "Earl Grey Tea",
			"price":    2.50,
			"category": "tea",
		},
		map[string]interface{}{
			"id":       "chamomile",
			"name":     "Chamomile Tea",
			"price":    3.00,
			"category": "tea",
		},
		map[string]interface{}{
			"id":       "peppermint",
			"name":     "Peppermint Tea",
			"price":    3.00,
			"category": "tea",
		},
		map[string]interface{}{
			"id":       "jasmine",
			"name":     "Jasmine Tea",
			"price":    3.50,
			"category": "tea",
		},
		map[string]interface{}{
			"id":       "oolong",
			"name":     "Oolong Tea",
			"price":    3.25,
			"category": "tea",
		},
		// Iced Teas
		map[string]interface{}{
			"id":       "iced-green-tea",
			"name":     "Iced Green Tea",
			"price":    2.75,
			"category": "tea",
		},
		map[string]interface{}{
			"id":       "iced-black-tea",
			"name":     "Iced Black Tea",
			"price":    2.25,
			"category": "tea",
		},
		map[string]interface{}{
			"id":       "peach-tea",
			"name":     "Peach Tea",
			"price":    3.50,
			"category": "tea",
		},

		// Juice Categories
		map[string]interface{}{
			"id":       "juice",
			"name":     "Fresh Juice",
			"price":    0,
			"category": "juice",
		},
		map[string]interface{}{
			"id":       "orange-juice",
			"name":     "Fresh Orange Juice",
			"price":    4.50,
			"category": "juice",
		},
		map[string]interface{}{
			"id":       "apple-juice",
			"name":     "Fresh Apple Juice",
			"price":    4.00,
			"category": "juice",
		},
		map[string]interface{}{
			"id":       "carrot-juice",
			"name":     "Fresh Carrot Juice",
			"price":    4.50,
			"category": "juice",
		},
		map[string]interface{}{
			"id":       "beetroot-juice",
			"name":     "Fresh Beetroot Juice",
			"price":    4.75,
			"category": "juice",
		},
		map[string]interface{}{
			"id":       "watermelon-juice",
			"name":     "Watermelon Juice",
			"price":    4.00,
			"category": "juice",
		},
		map[string]interface{}{
			"id":       "pineapple-juice",
			"name":     "Fresh Pineapple Juice",
			"price":    5.00,
			"category": "juice",
		},

		// Smoothies
		map[string]interface{}{
			"id":       "banana-smoothie",
			"name":     "Banana Smoothie",
			"price":    5.50,
			"category": "juice",
		},
		map[string]interface{}{
			"id":       "berry-smoothie",
			"name":     "Mixed Berry Smoothie",
			"price":    6.00,
			"category": "juice",
		},
		map[string]interface{}{
			"id":       "mango-smoothie",
			"name":     "Mango Smoothie",
			"price":    5.75,
			"category": "juice",
		},

		// Pastries Categories
		map[string]interface{}{
			"id":       "pastries",
			"name":     "Pastries",
			"price":    0,
			"category": "pastries",
		},
		map[string]interface{}{
			"id":       "croissant",
			"name":     "Butter Croissant",
			"price":    3.50,
			"category": "pastries",
		},
		map[string]interface{}{
			"id":       "almond-croissant",
			"name":     "Almond Croissant",
			"price":    4.00,
			"category": "pastries",
		},
		map[string]interface{}{
			"id":       "chocolate-croissant",
			"name":     "Chocolate Croissant",
			"price":    4.25,
			"category": "pastries",
		},
		map[string]interface{}{
			"id":       "blueberry-muffin",
			"name":     "Blueberry Muffin",
			"price":    3.00,
			"category": "pastries",
		},
		map[string]interface{}{
			"id":       "chocolate-muffin",
			"name":     "Chocolate Chip Muffin",
			"price":    3.00,
			"category": "pastries",
		},
		map[string]interface{}{
			"id":       "banana-nut-bread",
			"name":     "Banana Nut Bread",
			"price":    3.50,
			"category": "pastries",
		},
		map[string]interface{}{
			"id":       "cinnamon-roll",
			"name":     "Cinnamon Roll",
			"price":    4.00,
			"category": "pastries",
		},

		// Cakes and Desserts
		map[string]interface{}{
			"id":       "desserts",
			"name":     "Desserts",
			"price":    0,
			"category": "desserts",
		},
		map[string]interface{}{
			"id":       "chocolate-cake",
			"name":     "Chocolate Cake",
			"price":    6.00,
			"category": "desserts",
		},
		map[string]interface{}{
			"id":       "cheesecake",
			"name":     "New York Cheesecake",
			"price":    7.00,
			"category": "desserts",
		},
		map[string]interface{}{
			"id":       "tiramisu",
			"name":     "Tiramisu",
			"price":    6.50,
			"category": "desserts",
		},
		map[string]interface{}{
			"id":       "apple-pie",
			"name":     "Apple Pie",
			"price":    5.50,
			"category": "desserts",
			},
		map[string]interface{}{
			"id":       "brownie",
			"name":     "Chocolate Brownie",
			"price":    4.50,
			"category": "desserts",
		},
		map[string]interface{}{
			"id":       "cookie",
			"name":     "Chocolate Chip Cookie",
			"price":    2.00,
			"category": "desserts",
		},
		map[string]interface{}{
			"id":       "tart",
			"name":     "Fruit Tart",
			"price":    5.00,
			"category": "desserts",
		},

		// Sandwiches
		map[string]interface{}{
			"id":       "sandwiches",
			"name":     "Sandwiches",
			"price":    0,
			"category": "sandwiches",
		},
		map[string]interface{}{
			"id":       "club-sandwich",
			"name":     "Club Sandwich",
			"price":    7.50,
			"category": "sandwiches",
		},
		map[string]interface{}{
			"id":       "grilled-cheese",
			"name":     "Grilled Cheese",
			"price":    6.00,
			"category": "sandwiches",
		},
		map[string]interface{}{
			"id":       "turkey-club",
			"name":     "Turkey Club Sandwich",
			"price":    8.50,
			"category": "sandwiches",
		},
		map[string]interface{}{
			"id":       "veggie-wrap",
			"name":     "Vegetable Wrap",
			"price":    6.50,
			"category": "sandwiches",
		},
		map[string]interface{}{
			"id":       "chicken-sandwich",
			"name":     "Chicken Sandwich",
			"price":    7.00,
			"category": "sandwiches",
		},

		// Breakfast Items
		map[string]interface{}{
			"id":       "breakfast",
			"name":     "Breakfast",
			"price":    0,
			"category": "breakfast",
		},
		map[string]interface{}{
			"id":       "scrambled-eggs",
			"name":     "Scrambled Eggs",
			"price":    4.50,
			"category": "breakfast",
		},
		map[string]interface{}{
			"id":       "omelette",
			"name":     "Cheese Omelette",
			"price":    5.00,
			"category": "breakfast",
		},
		map[string]interface{}{
			"id":       "french-toast",
			"name":     "French Toast",
			"price":    5.50,
			"category": "breakfast",
			},
		map[string]interface{}{
			"id":       "pancakes",
			"name":     "Stack of Pancakes",
			"price":    6.00,
			"category": "breakfast",
		},
		map[string]interface{}{
			"id":       "waffles",
			"name":     "Belgian Waffles",
			"price":    6.50,
			"category": "breakfast",
		},
		map[string]interface{}{
			"id":       "bagel",
			"name":     "Toasted Bagel",
			"price":    2.50,
			"category": "breakfast",
		},
		map[string]interface{}{
			"id":       "breakfast-sandwich",
			"name":     "Breakfast Sandwich",
			"price":    5.00,
			"category": "breakfast",
		},

		// Snacks
		map[string]interface{}{
			"id":       "snacks",
			"name":     "Snacks",
			"price":    0,
			"category": "snacks",
		},
		map[string]interface{}{
			"id":       "chips",
			"name":     "Potato Chips",
			"price":    2.00,
			"category": "snacks",
		},
		map[string]interface{}{
			"id":       "granola-bar",
			"name":     "Granola Bar",
			"price":    2.50,
			"category": "snacks",
		},
		map[string]interface{}{
			"id":       "energy-bar",
			"name":     "Energy Bar",
			"price":    3.00,
			"category": "snacks",
		},
		map[string]interface{}{
			"id":       "fruit-salad",
			"name":     "Fresh Fruit Salad",
			"price":    4.50,
			"category": "snacks",
		},
		map[string]interface{}{
			"id":       "yogurt-parfait",
			"name":     "Yogurt Parfait",
			"price":    4.00,
			"category": "snacks",
		},

		// Hot Beverages
		map[string]interface{}{
			"id":       "hot-drinks",
			"name":     "Hot Beverages",
			"price":    0,
			"category": "hot-drinks",
		},
		map[string]interface{}{
			"id":       "hot-chocolate",
			"name":     "Hot Chocolate",
			"price":    3.50,
			"category": "hot-drinks",
		},
		map[string]interface{}{
			"id":       "chai-latte",
			"name":     "Chai Latte",
			"price":    4.25,
			"category": "hot-drinks",
		},
		map[string]interface{}{
			"id":       "matcha-latte",
			"name":     "Matcha Latte",
			"price":    5.00,
			"category": "hot-drinks",
		},
		map[string]interface{}{
			"id":       "steam-milk",
			"name":     "Steamed Milk",
			"price":    2.50,
			"category": "hot-drinks",
		},
	}
}