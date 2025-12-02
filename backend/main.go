package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Data Structures

// Queue for order processing (FIFO)
type OrderQueue struct {
	Orders []*Order `json:"orders"`
}

func NewOrderQueue() *OrderQueue {
	return &OrderQueue{
		Orders: []*Order{},
	}
}

func (q *OrderQueue) Enqueue(order *Order) {
	q.Orders = append(q.Orders, order)
}

func (q *OrderQueue) Dequeue() *Order {
	if len(q.Orders) == 0 {
		return nil
	}
	order := q.Orders[0]
	q.Orders = q.Orders[1:]
	return order
}

func (q *OrderQueue) Peek() *Order {
	if len(q.Orders) == 0 {
		return nil
	}
	return q.Orders[0]
}

func (q *OrderQueue) IsEmpty() bool {
	return len(q.Orders) == 0
}

// Stack for order history (LIFO)
type OrderStack struct {
	Orders []*Order `json:"orders"`
}

func NewOrderStack() *OrderStack {
	return &OrderStack{
		Orders: []*Order{},
	}
}

func (s *OrderStack) Push(order *Order) {
	s.Orders = append(s.Orders, order)
}

func (s *OrderStack) Pop() *Order {
	if len(s.Orders) == 0 {
		return nil
	}
	index := len(s.Orders) - 1
	order := s.Orders[index]
	s.Orders = s.Orders[:index]
	return order
}

func (s *OrderStack) Peek() *Order {
	if len(s.Orders) == 0 {
		return nil
	}
	return s.Orders[len(s.Orders)-1]
}

func (s *OrderStack) IsEmpty() bool {
	return len(s.Orders) == 0
}

// Tree for menu categorization
type MenuItem struct {
	ID       string      `json:"id" bson:"id"`
	Name     string      `json:"name" bson:"name"`
	Price    float64     `json:"price" bson:"price"`
	Category string      `json:"category" bson:"category"`
	Children []*MenuItem `json:"children" bson:"children"`
}

type MenuTree struct {
	Root *MenuItem `json:"root"`
}

func NewMenuTree() *MenuTree {
	return &MenuTree{
		Root: &MenuItem{
			ID:       "root",
			Name:     "Menu",
			Category: "root",
			Children: []*MenuItem{},
		},
	}
}

func (t *MenuTree) AddItem(parentCategory string, item *MenuItem) {
	parent := t.findCategory(t.Root, parentCategory)
	if parent != nil {
		parent.Children = append(parent.Children, item)
	}
}

func (t *MenuTree) findCategory(node *MenuItem, category string) *MenuItem {
	if node.Category == category {
		return node
	}
	for _, child := range node.Children {
		if found := t.findCategory(child, category); found != nil {
			return found
		}
	}
	return nil
}

func (t *MenuTree) GetAllItems() []*MenuItem {
	var items []*MenuItem
	t.collectItems(t.Root, &items)
	return items
}

func (t *MenuTree) collectItems(node *MenuItem, items *[]*MenuItem) {
	if node.ID != "root" {
		*items = append(*items, node)
	}
	for _, child := range node.Children {
		t.collectItems(child, items)
	}
}

// Data Models
type Order struct {
	ID         string      `json:"id" bson:"id"`
	CustomerName string     `json:"customerName" bson:"customerName"`
	Items      []OrderItem `json:"items" bson:"items"`
	Total      float64     `json:"total" bson:"total"`
	Status     string      `json:"status" bson:"status"` // pending, completed, cancelled
	CreatedAt  time.Time   `json:"createdAt" bson:"createdAt"`
	CompletedAt *time.Time `json:"completedAt,omitempty" bson:"completedAt,omitempty"`
}

type OrderItem struct {
	MenuItemID string `json:"menuItemID" bson:"menuItemID"`
	Name       string `json:"name" bson:"name"`
	Price      float64 `json:"price" bson:"price"`
	Quantity   int    `json:"quantity" bson:"quantity"`
}

// Application state
var (
	orderQueue       *OrderQueue
	orderHistory     *OrderStack
	menuTree         *MenuTree
	orderCollection  *mongo.Collection
	menuCollection   *mongo.Collection
	historyCollection *mongo.Collection
	mongoClient      *mongo.Client
	mongoAvailable   bool
)

// Helper function to check if MongoDB is available
func isMongoAvailable() bool {
	return mongoAvailable && orderCollection != nil
}

// Initialize database with sample data
func initializeDatabase(database *mongo.Database) {
	ctx := context.Background()

	// Clear existing menu data and initialize with extended menu data
	log.Println("Clearing existing menu collection and loading extended menu data...")

	// Drop existing menu collection
	err := database.Collection("menu").Drop(ctx)
	if err != nil {
		log.Printf("Warning: Could not drop menu collection: %v", err)
	}

	// Insert extended menu data
	extendedMenu := getExtendedMenuData()

	log.Printf("Preparing to insert %d menu items", len(extendedMenu))
	for i, item := range extendedMenu {
		if itemMap, ok := item.(map[string]interface{}); ok {
			log.Printf("Item %d: %s (ID: %s, Price: %v, Category: %s)",
				i+1, itemMap["name"], itemMap["id"], itemMap["price"], itemMap["category"])
		}
	}

	_, err = database.Collection("menu").InsertMany(ctx, extendedMenu)
	if err != nil {
		log.Printf("Error inserting extended menu: %v", err)
	} else {
		log.Println("Extended menu data inserted successfully!")
		log.Printf("Added %d menu items across all categories", len(extendedMenu))
	}

	// Check if we have any orders in history, create sample orders if empty
	historyCount, err := database.Collection("order_history").CountDocuments(ctx, map[string]interface{}{})
	if err == nil && historyCount == 0 {
		log.Println("Creating sample order history...")

		sampleOrders := []interface{}{
			map[string]interface{}{
				"id":           "sample-order-1",
				"customerName": "John Doe",
				"items": []interface{}{
					map[string]interface{}{
						"menuItemID": "espresso",
						"name":       "Espresso",
						"price":      2.50,
						"quantity":   2,
					},
				},
				"total":       5.00,
				"status":      "completed",
				"createdAt":   time.Now().Add(-2*time.Hour).Format(time.RFC3339),
				"completedAt": time.Now().Add(-1*time.Hour).Format(time.RFC3339),
			},
			map[string]interface{}{
				"id":           "sample-order-2",
				"customerName": "Jane Smith",
				"items": []interface{}{
					map[string]interface{}{
						"menuItemID": "cappuccino",
						"name":       "Cappuccino",
						"price":      3.50,
						"quantity":   1,
					},
					map[string]interface{}{
						"menuItemID": "croissant",
						"name":       "Croissant",
						"price":      3.00,
						"quantity":   1,
					},
				},
				"total":       6.50,
				"status":      "completed",
				"createdAt":   time.Now().Add(-3*time.Hour).Format(time.RFC3339),
				"completedAt": time.Now().Add(-2*time.Hour).Format(time.RFC3339),
			},
		}

		_, err = database.Collection("order_history").InsertMany(ctx, sampleOrders)
		if err != nil {
			log.Printf("Error inserting sample orders: %v", err)
		} else {
			log.Println("Sample order history created successfully!")
		}
	}

	log.Println("Database initialization completed!")
}

func main() {
	// Initialize data structures
	orderQueue = NewOrderQueue()
	orderHistory = NewOrderStack()
	menuTree = NewMenuTree()

	// Connect to MongoDB
	log.Println("Attempting to connect to MongoDB Atlas...")

	// Try MongoDB Atlas first
	atlasURI := "mongodb+srv://root:nuERWHczXOStG7HV@muudeng.wwgnh1z.mongodb.net/coffee_shop?retryWrites=true&w=majority"
	localURI := "mongodb://localhost:27017"

	var client *mongo.Client

	// Function to try connecting with a URI
	tryConnect := func(uri string, description string) *mongo.Client {
		log.Printf("Trying %s...", description)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		clientOptions := options.Client().
			ApplyURI(uri).
			SetRetryWrites(true).
			SetTimeout(60 * time.Second).
			SetServerSelectionTimeout(60 * time.Second).
			SetConnectTimeout(60 * time.Second).
			SetMaxPoolSize(10)

		client, err := mongo.Connect(ctx, clientOptions)
		if err != nil {
			log.Printf("Failed to connect to %s: %v", description, err)
			return nil
		}

		// Test the connection
		err = client.Ping(ctx, nil)
		if err != nil {
			log.Printf("Failed to ping %s: %v", description, err)
			client.Disconnect(ctx)
			return nil
		}

		log.Printf("Successfully connected to %s!", description)
		return client
	}

	// Try Atlas first
	client = tryConnect(atlasURI, "MongoDB Atlas")

	// If Atlas fails, try local MongoDB
	if client == nil {
		log.Println("Atlas connection failed, trying local MongoDB...")
		client = tryConnect(localURI, "local MongoDB")
	}

	if client == nil {
		log.Println("WARNING: Could not connect to MongoDB. Running in memory-only mode.")
		log.Println("To persist data, please:")
		log.Println("1. Start local MongoDB: mongod")
		log.Println("2. Or check MongoDB Atlas connection settings")
		log.Println("")

		// Set collections to nil to indicate in-memory mode
		orderCollection = nil
		menuCollection = nil
		historyCollection = nil
		mongoAvailable = false
	} else {
		mongoAvailable = true
		log.Println("MongoDB connection established successfully!")

		// Initialize collections if MongoDB is connected
		database := client.Database("coffee_shop")
		orderCollection = database.Collection("orders")
		menuCollection = database.Collection("menu")
		historyCollection = database.Collection("order_history")

		// Initialize database with sample data
		initializeDatabase(database)

		// Store the client for later use
		mongoClient = client
	}

	// Mock menu initialization removed - using real MongoDB data only

	// Setup Gin router
	router := gin.Default()
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// API Routes
	api := router.Group("/api")
	{
		// Menu endpoints
		api.GET("/menu", getMenu)
		api.POST("/menu", addMenuItem)

		// Order endpoints
		api.POST("/orders", createOrder)
		api.GET("/orders/queue", getOrderQueue)
		api.POST("/orders/complete", completeOrder)
		api.GET("/orders/history", getOrderHistory)
		api.POST("/orders/undo", undoLastOrder)
	}

	// Start server
	log.Println("Server starting on port 8080...")
	router.Run(":8080")
}

// Mock menu initialization removed - now using real MongoDB data only

// API Handlers

func getMenu(c *gin.Context) {
	if !isMongoAvailable() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not available"})
		return
	}

	ctx := context.Background()

	// Fetch menu from MongoDB database
	cursor, err := menuCollection.Find(ctx, map[string]interface{}{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch menu"})
		return
	}
	defer cursor.Close(ctx)

	var menuItems []MenuItem
	if err = cursor.All(ctx, &menuItems); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse menu data"})
		return
	}

	log.Printf("Loaded %d total items from database", len(menuItems))
	for _, item := range menuItems {
		log.Printf("Database item: %s (ID: %s, Price: %.2f, Category: %s)", item.Name, item.ID, item.Price, item.Category)
	}

	// Build menu tree from database items
	rootMenu := MenuItem{
		ID:       "root",
		Name:     "Menu",
		Category: "root",
		Price:    0,
		Children: []*MenuItem{},
	}

	// Separate categories and items
	categories := make(map[string]*MenuItem)
	items := []*MenuItem{}

	for _, item := range menuItems {
		if item.Price == 0 { // Category
			categories[item.ID] = &MenuItem{
				ID:       item.ID,
				Name:     item.Name,
				Price:    item.Price,
				Category: item.Category,
				Children: []*MenuItem{},
			}
		} else { // Actual menu item
			items = append(items, &MenuItem{
				ID:       item.ID,
				Name:     item.Name,
				Price:    item.Price,
				Category: item.Category,
				Children: []*MenuItem{},
			})
		}
	}

	// Build tree structure
	for _, category := range categories {
		if category.ID != "root" {
			rootMenu.Children = append(rootMenu.Children, category)
		}
	}

	// Add items to their categories
	for _, item := range items {
		log.Printf("Processing item: %s (category: %s, price: %.2f)", item.Name, item.Category, item.Price)
		if parent, exists := categories[item.Category]; exists {
			log.Printf("Adding %s to category %s", item.Name, item.Category)
			parent.Children = append(parent.Children, item)
		} else {
			log.Printf("WARNING: Category '%s' not found for item '%s'", item.Category, item.Name)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"menu": rootMenu,
	})
}

func addMenuItem(c *gin.Context) {
	var item MenuItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	menuTree.AddItem(item.Category, &item)

	// Save to database if available
	if isMongoAvailable() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := menuCollection.InsertOne(ctx, item)
		if err != nil {
			log.Printf("Warning: Failed to save menu item to database: %v", err)
		}
	}

	c.JSON(http.StatusCreated, item)
}

func createOrder(c *gin.Context) {
	var order Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order.ID = generateID()
	order.Status = "pending"
	order.CreatedAt = time.Now()

	// Calculate total
	for _, item := range order.Items {
		order.Total += item.Price * float64(item.Quantity)
	}

	// Add to queue (FIFO)
	orderQueue.Enqueue(&order)

	// Save to database if available
	if isMongoAvailable() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := orderCollection.InsertOne(ctx, order)
		if err != nil {
			log.Printf("Warning: Failed to save order to database: %v", err)
		}
	}

	c.JSON(http.StatusCreated, order)
}

func getOrderQueue(c *gin.Context) {
	if !isMongoAvailable() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not available"})
		return
	}

	ctx := context.Background()

	// Fetch pending orders from MongoDB
	cursor, err := orderCollection.Find(ctx, map[string]interface{}{
		"status": "pending",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch order queue"})
		return
	}
	defer cursor.Close(ctx)

	var orders []Order
	if err = cursor.All(ctx, &orders); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse order data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"queue": orders,
		"count": len(orders),
	})
}

func completeOrder(c *gin.Context) {
	if !isMongoAvailable() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not available"})
		return
	}

	ctx := context.Background()

	// Find the first pending order (FIFO - oldest first)
	var order Order
	err := orderCollection.FindOneAndUpdate(
		ctx,
		map[string]interface{}{"status": "pending"},
		map[string]interface{}{
			"$set": map[string]interface{}{
				"status":      "completed",
				"completedAt": time.Now(),
			},
		},
		&options.FindOneAndUpdateOptions{
			Sort: bson.D{{Key: "createdAt", Value: 1}}, // Sort by creation time (FIFO)
		},
	).Decode(&order)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No orders in queue"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to complete order"})
		}
		return
	}

	// Remove from orders collection and add to history
	_, err = orderCollection.DeleteOne(ctx, map[string]interface{}{"_id": order.ID})
	if err != nil {
		log.Printf("Warning: Failed to delete order from active collection: %v", err)
	}

	// Add to history collection
	_, err = historyCollection.InsertOne(ctx, order)
	if err != nil {
		log.Printf("Warning: Failed to add order to history: %v", err)
	}

	c.JSON(http.StatusOK, order)
}

func getOrderHistory(c *gin.Context) {
	if !isMongoAvailable() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not available"})
		return
	}

	ctx := context.Background()

	// Fetch completed orders from history collection (LIFO - newest first)
	cursor, err := historyCollection.Find(ctx, map[string]interface{}{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch order history"})
		return
	}
	defer cursor.Close(ctx)

	var history []Order
	if err = cursor.All(ctx, &history); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse history data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"history": history,
		"count":   len(history),
	})
}

func undoLastOrder(c *gin.Context) {
	if !isMongoAvailable() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not available"})
		return
	}

	ctx := context.Background()

	log.Println("Attempting to undo last order...")

	// Find the most recently completed order from database (LIFO - newest first)
	var order Order
	err := historyCollection.FindOneAndUpdate(
		ctx,
		map[string]interface{}{},
		map[string]interface{}{
			"$set": map[string]interface{}{
				"status":      "pending",
				"completedAt": nil,
			},
		},
		&options.FindOneAndUpdateOptions{
			Sort: bson.D{{Key: "completedAt", Value: -1}}, // Sort by completion time (newest first)
		},
	).Decode(&order)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Println("No orders found in history to undo")
			c.JSON(http.StatusBadRequest, gin.H{"error": "No orders to undo"})
		} else {
			log.Printf("Error finding order to undo: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to undo order"})
		}
		return
	}

	log.Printf("Found order to undo: %s (Customer: %s, Total: %.2f)", order.ID, order.CustomerName, order.Total)

	// Remove from history collection and add back to orders collection
	_, err = historyCollection.DeleteOne(ctx, map[string]interface{}{"id": order.ID})
	if err != nil {
		log.Printf("Warning: Failed to delete order from history collection: %v", err)
	}

	// Add back to active orders collection
	_, err = orderCollection.InsertOne(ctx, order)
	if err != nil {
		log.Printf("Warning: Failed to add order back to active collection: %v", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Order undone and added back to queue",
		"order":       order,
	})
}

func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(6)
}

func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}