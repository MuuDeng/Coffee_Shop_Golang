@echo off
echo Starting Coffee Shop Data Structures Application...
echo.

echo Starting MongoDB (make sure MongoDB is installed and running)
echo If MongoDB is not running, start it first!

echo.
echo Starting Go backend...
start cmd /k "cd backend && go run main.go"

echo.
echo Waiting for backend to start...
timeout /t 5

echo.
echo Starting React frontend...
start cmd /k "cd frontend && npm start"

echo.
echo Application should be starting...
echo Frontend: http://localhost:3000
echo Backend: http://localhost:8080
echo.
echo Press any key to exit...
pause