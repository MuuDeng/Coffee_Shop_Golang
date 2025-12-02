#!/bin/bash

echo "Starting Coffee Shop Data Structures Application..."
echo

echo "Starting MongoDB (make sure MongoDB is installed and running)"
echo "If MongoDB is not running, start it first with: mongod"
echo

echo "Starting Go backend..."
cd backend
go run main.go &
BACKEND_PID=$!

echo "Waiting for backend to start..."
sleep 5

echo "Starting React frontend..."
cd ../frontend
npm start &
FRONTEND_PID=$!

echo
echo "Application should be starting..."
echo "Frontend: http://localhost:3000"
echo "Backend: http://localhost:8080"
echo
echo "Press Ctrl+C to stop both services"

# Wait for interrupt signal
trap "echo 'Stopping services...'; kill $BACKEND_PID $FRONTEND_PID 2>/dev/null; exit" INT
wait