# Coffee Shop Data Structures API Specification

## Overview
This API demonstrates fundamental data structures (Queue, Stack, Tree) through a coffee shop management system with **100% real MongoDB database** integration.

**Base URL**: `http://localhost:8080/api`

---

## Data Structures Implemented

### 1. Queue (FIFO - First-In-First-Out)
- **Purpose**: Order processing queue
- **Operations**: Enqueue (add order), Dequeue (complete order), Peek (view next order)
- **Real Implementation**: MongoDB with `status: "pending"` and FIFO sorting by `createdAt`

### 2. Stack (LIFO - Last-In-First-Out)
- **Purpose**: Order history with undo functionality
- **Operations**: Push (add completed order), Pop (undo last order), Peek (view last order)
- **Real Implementation**: MongoDB `order_history` collection with natural insertion order

### 3. Tree (Hierarchical)
- **Purpose**: Menu categorization
- **Structure**: Root → Categories (Coffee, Tea, Pastries) → Items
- **Real Implementation**: MongoDB menu collection with parent-child relationships

---

## API Endpoints

### Menu Management

#### `GET /api/menu`
Fetches the complete hierarchical menu tree structure.

**Response:**
```json
{
  "menu": {
    "id": "root",
    "name": "Menu",
    "price": 0,
    "category": "root",
    "children": [
      {
        "id": "coffee",
        "name": "Coffee",
        "price": 0,
        "category": "coffee",
        "children": [
          {
            "id": "espresso",
            "name": "Espresso",
            "price": 2.50,
            "category": "coffee",
            "children": null
          }
        ]
      }
    ]
  }
}
```

#### `POST /api/menu`
Adds a new menu item to the tree structure.

**Request Body:**
```json
{
  "id": "latte",
  "name": "Caffe Latte",
  "price": 4.00,
  "category": "coffee"
}
```

**Response:** Created menu item object

---

### Order Management

#### `POST /api/orders`
Creates a new order and adds it to the processing queue.

**Request Body:**
```json
{
  "customerName": "John Doe",
  "items": [
    {
      "menuItemID": "espresso",
      "name": "Espresso",
      "price": 2.50,
      "quantity": 2
    }
  ]
}
```

**Response:**
```json
{
  "id": "20251201231937-GGGGGG",
  "customerName": "John Doe",
  "items": [...],
  "total": 5.00,
  "status": "pending",
  "createdAt": "2025-12-01T23:19:37.3367104+07:00"
}
```

#### `GET /api/orders/queue`
Retrieves all pending orders in FIFO queue order.

**Response:**
```json
{
  "queue": [
    {
      "id": "20251201231937-GGGGGG",
      "customerName": "John Doe",
      "items": [...],
      "total": 5.00,
      "status": "pending",
      "createdAt": "2025-12-01T23:19:37.3367104+07:00"
    }
  ],
  "count": 1
}
```

#### `POST /api/orders/complete`
Completes the next order in FIFO queue (Dequeues from queue, adds to history stack).

**Response:**
```json
{
  "id": "20251201231937-GGGGGG",
  "customerName": "John Doe",
  "items": [...],
  "total": 5.00,
  "status": "completed",
  "createdAt": "2025-12-01T23:19:37.3367104+07:00",
  "completedAt": "2025-12-01T23:20:00.564517+07:00"
}
```

#### `GET /api/orders/history`
Retrieves completed orders in LIFO stack order (most recent first).

**Response:**
```json
{
  "history": [
    {
      "id": "20251201231937-GGGGGG",
      "customerName": "John Doe",
      "items": [...],
      "total": 5.00,
      "status": "completed",
      "createdAt": "2025-12-01T23:19:37.3367104+07:00",
      "completedAt": "2025-12-01T23:20:00.564517+07:00"
    }
  ],
  "count": 1
}
```

#### `POST /api/orders/undo`
Undoes the most recently completed order (Pops from history stack).

**Response:** Undone order object

---

## Data Models

### MenuItem
```json
{
  "id": "string",
  "name": "string",
  "price": "number",
  "category": "string",
  "children": ["MenuItem"] | null
}
```

### Order
```json
{
  "id": "string",
  "customerName": "string",
  "items": ["OrderItem"],
  "total": "number",
  "status": "pending|completed",
  "createdAt": "ISO8601 timestamp",
  "completedAt": "ISO8601 timestamp | null"
}
```

### OrderItem
```json
{
  "menuItemID": "string",
  "name": "string",
  "price": "number",
  "quantity": "number"
}
```

---

## Database Schema

### MongoDB Collections

#### `menu` Collection
- Stores hierarchical menu tree structure
- Categories have `price: 0`
- Items have `price > 0` and reference parent `category`

#### `orders` Collection
- Stores active/pending orders (`status: "pending"`)
- FIFO queue implemented with `createdAt` sorting

#### `order_history` Collection
- Stores completed orders (`status: "completed"`)
- LIFO stack implemented with natural insertion order

---

## Data Structure Operations

### Queue Operations (FIFO)
1. **Enqueue**: `POST /api/orders` - Adds order to back of queue
2. **Dequeue**: `POST /api/orders/complete` - Removes from front of queue
3. **Peek**: `GET /api/orders/queue` - Views front of queue

### Stack Operations (LIFO)
1. **Push**: Automatic when order is completed
2. **Pop**: `POST /api/orders/undo` - Removes most recent completed order
3. **Peek**: `GET /api/orders/history` - Views most recent completed order

### Tree Operations
1. **Insert**: `POST /api/menu` - Adds node to tree
2. **Search**: `GET /api/menu` - Traverses tree structure
3. **Traversal**: Built-in hierarchical navigation

---

## Real Database Features

✅ **No Mock Data** - 100% MongoDB Atlas integration
✅ **Persistence** - Data survives server restarts
✅ **Scalability** - Production-ready database operations
✅ **ACID Compliance** - Atomic order operations
✅ **Real-time Updates** - Live data structure operations

## Error Responses

All endpoints return appropriate HTTP status codes:
- `200` - Success
- `201` - Created
- `400` - Bad Request
- `500` - Internal Server Error
- `503` - Service Unavailable (Database issues)

Error format:
```json
{
  "error": "Error description"
}
```

---

## Performance Characteristics

### Time Complexity
- **Queue Operations**: O(1) for enqueue/dequeue
- **Stack Operations**: O(1) for push/pop
- **Tree Traversal**: O(n) where n is total nodes
- **Database Operations**: O(log n) with MongoDB indexes

### Space Complexity
- **Queue**: O(n) where n is pending orders
- **Stack**: O(n) where n is completed orders
- **Tree**: O(n) where n is menu items
- **Database**: Scales horizontally with MongoDB Atlas

---

## Example Workflow

1. **Customer places order** → `POST /api/orders` → Enqueued in pending queue
2. **Barista processes next order** → `POST /api/orders/complete` → Dequeued, added to history
3. **Manager needs to undo last order** → `POST /api/orders/undo` → Popped from history, re-queued
4. **Update menu items** → `POST /api/menu` → Tree structure updated

This demonstrates all three fundamental data structures in a practical, real-world application with persistent database storage.