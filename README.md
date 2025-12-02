# Coffee Shop Data Structures

A full-stack web application that demonstrates fundamental data structures (Queue, Stack, Tree) through an interactive coffee shop management system.

## 🎯 Project Overview

This educational application showcases how core data structures are used in real-world applications. Users can interact with a coffee shop system where:

- **Tree Structure** organizes the menu hierarchically
- **Queue Structure** manages order processing (FIFO)
- **Stack Structure** handles order history and undo functionality (LIFO)

## 🛠️ Tech Stack

- **Frontend**: React with TypeScript, React Router
- **Backend**: Go with Gin framework
- **Database**: MongoDB
- **Styling**: Modern CSS with gradients and animations

## 🌳 Data Structures Demonstrated

### 1. Tree Structure - Menu Organization
- **Purpose**: Hierarchical menu categorization
- **Operations**: Tree traversal, category-based searching
- **Real-world**: File systems, DOM trees, organization charts

### 2. Queue Structure - Order Processing
- **Purpose**: First-In-First-Out (FIFO) order management
- **Operations**: Enqueue (add order), Dequeue (process order), Peek
- **Real-world**: Print queues, call center systems, task scheduling

### 3. Stack Structure - Order History & Undo
- **Purpose**: Last-In-First-Out (LIFO) order history with undo capability
- **Operations**: Push (complete order), Pop (undo last order), Peek
- **Real-world**: Undo/redo systems, browser history, function call stack

## 📁 Project Structure

```
coffee-shop-data-structures/
├── frontend/                 # React TypeScript frontend
│   ├── src/
│   │   ├── components/       # React components
│   │   ├── services/         # API services
│   │   ├── types/           # TypeScript type definitions
│   │   └── App.tsx          # Main application component
│   └── package.json
├── backend/                  # Go backend
│   ├── main.go              # Main server file with data structures
│   └── go.mod               # Go module definition
├── start.bat                 # Windows startup script
├── start.sh                  # Unix startup script
└── README.md
```

## 🚀 Getting Started

### Prerequisites
- Node.js (v14+) and npm
- Go (v1.19+)
- MongoDB (installed and running)

### Quick Start

1. **Start MongoDB**
   ```bash
   # Windows
   mongod

   # macOS/Linux
   sudo mongod
   ```

2. **Run the Application**
   ```bash
   # Windows
   start.bat

   # macOS/Linux
   chmod +x start.sh
   ./start.sh
   ```

   Or manually:
   ```bash
   # Terminal 1: Backend
   cd backend
   go run main.go

   # Terminal 2: Frontend
   cd frontend
   npm start
   ```

3. **Access the Application**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080

## 📱 Features

### Interactive Pages

1. **🏠 Menu Page** - Browse tree-structured menu with categories
2. **📝 Create Order** - Add items to cart and place orders
3. **🚚 Order Queue** - View and process FIFO order queue
4. **📚 Order History** - Browse LIFO order history with undo capability
5. **🔬 Data Structures Info** - Learn about data structures with performance comparisons

### Real-time Features
- Live order queue updates
- Interactive data structure visualizations
- Performance metrics and complexity analysis
- Educational explanations for each data structure

## 🛠️ API Endpoints

### Menu Operations
- `GET /api/menu` - Retrieve tree-structured menu
- `POST /api/menu` - Add new menu item

### Order Operations
- `POST /api/orders` - Create new order (enqueues to order queue)
- `GET /api/orders/queue` - View current order queue
- `POST /api/orders/complete` - Process next order (dequeues and pushes to history)
- `GET /api/orders/history` - Get completed orders stack
- `POST /api/orders/undo` - Undo last completed order (pops from history)

## 🎓 Educational Value

This application demonstrates:

- **Data Structure Selection**: Why certain structures are better for specific problems
- **Performance Characteristics**: Time and space complexity analysis
- **Real-world Applications**: How abstract concepts apply to practical scenarios
- **Interactive Learning**: Hands-on manipulation of data structures

## 🔧 Development

### Backend Data Structures (Go)

```go
// Queue for order processing
type OrderQueue struct {
    Orders []*Order
}

// Stack for order history
type OrderStack struct {
    Orders []*Order
}

// Tree for menu categorization
type MenuTree struct {
    Root *MenuItem
}
```

### Frontend Components (React/TypeScript)

- `Menu.tsx` - Tree visualization and navigation
- `OrderQueue.tsx` - Queue visualization and management
- `OrderHistory.tsx` - Stack visualization with undo
- `DataStructuresInfo.tsx` - Educational content

## 📊 Performance Comparison

| Data Structure | Insert | Delete | Search | Memory | Best Use Case |
|----------------|--------|--------|--------|--------|---------------|
| Tree | O(log n) | O(log n) | O(log n) | O(n) | Hierarchical data |
| Queue | O(1) | O(1) | O(n) | O(n) | FIFO processing |
| Stack | O(1) | O(1) | O(n) | O(n) | LIFO processing |

## 🎯 Learning Outcomes

After using this application, you'll understand:

- How to choose the right data structure for specific problems
- Real-world applications of abstract data structures
- Performance implications of data structure choices
- How to implement and interact with data structures in web applications

## 🤝 Contributing

This project is designed for educational purposes. Feel free to:

- Add new data structure demonstrations
- Improve the UI/UX
- Add real-time features
- Extend the coffee shop functionality

## 📄 License

This project is open source and available under the MIT License.