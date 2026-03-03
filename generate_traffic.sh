#!/bin/bash

# Colores para mejor visualización
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuración
TASKS_URL="http://localhost:8082"
TOKEN_VALIDO="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzI2Mzg2ODksImlhdCI6MTc3MjU1MjI4OSwic3ViIjoi0YLQtdGB0YLQvtCy0YvQuV_Qv9C-0LvRjNC30L7QstCw0YLQtdC70YwifQ.00491g26elBYP1CZJ6WgRT9BPE1fpV_AsFMEe-E56JI"

# Función para hacer peticiones con timeout
make_request() {
    local method=$1
    local url=$2
    local token=$3
    
    if [ -z "$token" ]; then
        curl -s -o /dev/null -w "%{http_code}" -X $method "$url" --max-time 2 2>/dev/null
    else
        curl -s -o /dev/null -w "%{http_code}" -X $method "$url" \
            -H "Authorization: Bearer $token" --max-time 2 2>/dev/null
    fi
}

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}🚀 Generador de tráfico para métricas${NC}"
echo -e "${BLUE}========================================${NC}\n"

# Verificar que el servicio tasks está corriendo
echo -e "${YELLOW}Verificando servicio tasks en $TASKS_URL...${NC}"
if curl -s "$TASKS_URL/metrics" > /dev/null 2>&1; then
    echo -e "${GREEN}✅ Servicio tasks OK${NC}\n"
else
    echo -e "${RED}❌ Error: No se puede conectar a $TASKS_URL${NC}"
    echo -e "${YELLOW}¿Está corriendo el servicio tasks? (go run main.go)${NC}"
    exit 1
fi

# 1. Peticiones exitosas GET /tasks
echo -e "${GREEN}📊 1. Generando peticiones EXITOSAS (GET /tasks)${NC}"
echo -n "Progreso: "
for i in {1..50}; do
    status=$(make_request "GET" "$TASKS_URL/tasks" "$TOKEN_VALIDO")
    if [ "$status" = "200" ]; then
        echo -n "✅"
    else
        echo -n "❌($status)"
    fi
    sleep 0.1
done
echo -e "\n${GREEN}✓ 50 peticiones exitosas completadas${NC}\n"

# 2. Errores 401 (token inválido)
echo -e "${RED}🔴 2. Generando ERRORES 401 (token inválido)${NC}"
echo -n "Progreso: "
for i in {1..25}; do
    status=$(make_request "GET" "$TASKS_URL/tasks" "token-invalido")
    if [ "$status" = "401" ]; then
        echo -n "🔴"
    else
        echo -n "❌($status)"
    fi
    sleep 0.1
done
echo -e "\n${GREEN}✓ 25 errores 401 completados${NC}\n"

# 3. Peticiones a /tasks/{id} (para ver diferentes rutas)
echo -e "${BLUE}📌 3. Generando peticiones a /tasks/{id}${NC}"
echo -n "Progreso: "
for i in {1..30}; do
    # Alternamos entre diferentes IDs para probar la normalización de rutas
    id=$((RANDOM % 100 + 1))
    status=$(make_request "GET" "$TASKS_URL/tasks/$id" "$TOKEN_VALIDO")
    if [ "$status" = "200" ]; then
        echo -n "📌"
    else
        echo -n "❌($status)"
    fi
    sleep 0.2
done
echo -e "\n${GREEN}✓ 30 peticiones a /tasks/{id} completadas${NC}\n"

# 4. POST requests (crear tareas)
echo -e "${YELLOW}➕ 4. Generando peticiones POST (crear tareas)${NC}"
echo -n "Progreso: "
for i in {1..20}; do
    # Simulamos creación de tareas con datos aleatorios
    status=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$TASKS_URL/tasks" \
        -H "Authorization: Bearer $TOKEN_VALIDO" \
        -H "Content-Type: application/json" \
        -d "{\"title\":\"Tarea $i\",\"description\":\"Descripción $i\"}" \
        --max-time 2 2>/dev/null)
    
    if [ "$status" = "201" ] || [ "$status" = "200" ]; then
        echo -n "➕"
    else
        echo -n "❌($status)"
    fi
    sleep 0.2
done
echo -e "\n${GREEN}✓ 20 peticiones POST completadas${NC}\n"

# 5. Mezcla de tráfico (todo a la vez)
echo -e "${BLUE}🔄 5. Generando tráfico MIXTO (simulando carga real)${NC}"
echo -n "Progreso: "
for i in {1..40}; do
    # Elegir aleatoriamente qué tipo de petición hacer
    case $((RANDOM % 4)) in
        0) # GET /tasks exitoso
            status=$(make_request "GET" "$TASKS_URL/tasks" "$TOKEN_VALIDO")
            [ "$status" = "200" ] && echo -n "✅" || echo -n "❌"
            ;;
        1) # GET /tasks con error
            status=$(make_request "GET" "$TASKS_URL/tasks" "token-invalido")
            [ "$status" = "401" ] && echo -n "🔴" || echo -n "❌"
            ;;
        2) # GET /tasks/{id}
            id=$((RANDOM % 100 + 1))
            status=$(make_request "GET" "$TASKS_URL/tasks/$id" "$TOKEN_VALIDO")
            [ "$status" = "200" ] && echo -n "📌" || echo -n "❌"
            ;;
        3) # POST
            status=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$TASKS_URL/tasks" \
                -H "Authorization: Bearer $TOKEN_VALIDO" \
                -H "Content-Type: application/json" \
                -d "{\"title\":\"Mixta $i\"}" --max-time 2 2>/dev/null)
            [ "$status" = "201" ] || [ "$status" = "200" ] && echo -n "➕" || echo -n "❌"
            ;;
    esac
    sleep 0.1
done
echo -e "\n${GREEN}✓ 40 peticiones mixtas completadas${NC}\n"

# Resumen final
echo -e "${BLUE}========================================${NC}"
echo -e "${GREEN}✅ Generación de tráfico COMPLETADA${NC}"
echo -e "${BLUE}========================================${NC}"
echo -e "${YELLOW}📊 Verifica en Grafana:${NC}"
echo -e "   - RPS: http://localhost:3000 (panel superior)"
echo -e "   - Errores: http://localhost:3000 (panel inferior izquierdo)"
echo -e "   - Latencia P95: http://localhost:3000 (panel inferior derecho)"
echo -e "\n${YELLOW}⏱️  Espera 30 segundos para que Prometheus recolecte los datos...${NC}"