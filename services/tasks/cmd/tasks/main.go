package main

import (
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/ybotet/pz4-metricas/services/tasks/internal/clients"
	"github.com/ybotet/pz4-metricas/services/tasks/internal/handlers"

	// Алиас для внутреннего middleware (tasks)
	"github.com/prometheus/client_golang/prometheus/promhttp"
	internalMiddleware "github.com/ybotet/pz4-metricas/services/tasks/internal/middleware"

	// Общие пакеты
	"github.com/ybotet/pz4-metricas/shared/logger"
	"github.com/ybotet/pz4-metricas/shared/metrics"    // общий пакет метрик
	"github.com/ybotet/pz4-metricas/shared/middleware" // общий middleware
)

func main() {
    tasksPort := os.Getenv("TASKS_PORT")
    if tasksPort == "" {
        tasksPort = "8082"
    }

    authAddr := os.Getenv("AUTH_GRPC_ADDR")
    if authAddr == "" {
        authAddr = "localhost:50051"
    }

    log := logger.New(logger.Config{
        ServiceName: "tasks",
        Environment: "development",
        LogLevel:    "debug",
        JSONFormat:  true,
    })
    
    metrics := metrics.NewMetrics("tasks")
	log.Info("Métricas de Prometheus inicializadas")

    // Роутер
    r := mux.NewRouter()
    
    r.Use(middleware.MetricsMiddleware(metrics)) // 1º - Medir desde el principio
    r.Use(middleware.RequestID)                  // 2º - Añadir ID
    r.Use(middleware.Logging(log))                // 3º - Loguear (ya con el ID)

    // Подключение к Auth service
    authClient, err := clients.NewAuthClient(authAddr)
    if err != nil {
        log.Fatalf("Ошибка подключения к Auth service: %v", err)
    }
    defer authClient.Close()

    // Создание middleware и обработчиков
    // Используем internalMiddleware (с алиасом) для NewAuthMiddleware
    authMiddleware := internalMiddleware.NewAuthMiddleware(authClient.GetClient())  
    taskHandler := handlers.NewTaskHandler()

    // Настройка маршрутов
    r.HandleFunc("/tasks", authMiddleware.Authenticate(taskHandler.GetTasks)).Methods("GET")
    r.HandleFunc("/tasks", authMiddleware.Authenticate(taskHandler.CreateTask)).Methods("POST")
    r.HandleFunc("/tasks/{id}", authMiddleware.Authenticate(taskHandler.GetTaskByID)).Methods("GET")
    r.HandleFunc("/tasks/{id}", authMiddleware.Authenticate(taskHandler.DeleteTask)).Methods("DELETE")
    r.Handle("/metrics", promhttp.Handler()).Methods("GET") // Endpoint для метрик

    log.Printf("Сервер Tasks слушает порт %s", tasksPort)
    log.Fatal(http.ListenAndServe(":"+tasksPort, r))
}