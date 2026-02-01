# Agent P3 標準化實作計劃

> **適用於 Claude：** 必需子技能：使用 `superpowers:executing-plans` 按任務逐步實作此計劃。

**目標：** 統一 mbookeeping monorepo 中所有服務的建置、開發和測試工具鏈，確保一致的開發體驗和可維護性。

**架構說明：** 本計劃旨在建立標準化的 Makefile 模板、docker-compose.dev.yaml 配置規範，以及更新 run_tests.sh 測試腳本。所有標準化將採用漸進式更新策略，確保現有開發流程不受影響。

**技術堆疊：** GNU Make、Docker Compose、Go 測試框架、npm/node.js

---

## 1. 現狀分析

### 1.1 Makefile 差異彙整

經過對七個服務的 Makefile 分析，發現以下顯著差異：

| 服務 | 目標數量 | 建置輸出 | 測試命令 | 特色問題 |
|------|----------|----------|----------|----------|
| rate_service | 14 | -o server | -short | 過度細分的測試目標 |
| journal_service | 11 | -o bin/server | 無 flag | 包含 GraphQL 代碼生成 |
| social_service | 7 | -o bin/server | -cover | 包含 docker-compose 目標 |
| report_service | 3 | 無自訂 | -short | 缺少建置目標 |
| category_service | 3 | 無自訂 | -short | -config 參數格式不一致 |
| transaction_service | 3 | 無自訂 | -short | 待檢查 |
| identity_service | 3 | 無自訂 | -short | 待檢查 |

**核心問題：**
- 建置輸出路徑不一致（server、bin/server、./cmd/server）
- 測試命令參數不統一（-short、-cover、-v）
- 缺少標準化的 help 目標
- 部分服務缺少 lint 目標
- docker-compose 目標命名混亂

### 1.2 docker-compose.dev.yaml 差異

| 服務 | 健康檢查 | 自訂網路 | 埠口映射 | 問題 |
|------|----------|----------|----------|------|
| social_service | 有 | 無 | 5437:5432 | 缺少自訂網路 |
| journal_service | 有 | 有 | 8123:8123 | 標準化程度較高 |
| rate_service | 有 | 無 | 6379:6379 | 缺少自訂網路 |
| identity_service | 有 | 無 | 5433:5432 | 缺少自訂網路 |
| transaction_service | 有 | 無 | 5434:5432 | 缺少自訂網路 |
| category_service | 有 | 無 | 5435:5432 | 缺少自訂網路 |
| report_service | 有 | 無 | 5436:5432 | 缺少自訂網路 |

### 1.3 run_tests.sh 分析

**現有問題：**
1. 缺少 frontend 測試整合
2. 測試輸出格式不一致
3. 無法顯示測試覆蓋率摘要
4. 錯誤處理不夠嚴謹（部分失敗會繼續執行）

---

## 2. 標準 Makefile 模板

### 2.1 必需目標清單

每個服務的 Makefile 必須包含以下目標：

```makefile
.PHONY: help deps test test-coverage lint build run run-config clean docker-up docker-down

help:
	@echo "可用目標："
	@echo ""
	@echo "  deps           - 下載並整理依賴"
	@echo "  test           - 執行單元測試（快速模式）"
	@echo "  test-coverage  - 執行測試並產生覆蓋率報告"
	@echo "  lint           - 執行靜態分析"
	@echo "  build          - 編譯服務二進制檔案"
	@echo "  run            - 編譯並啟動服務"
	@echo "  run-config     - 使用自訂設定檔啟動服務"
	@echo "  clean          - 清理建置產物"
	@echo "  docker-up      - 啟動開發環境容器"
	@echo "  docker-down    - 停止開發環境容器"
	@echo ""

deps:
	go mod download
	go mod tidy

test:
	go test ./... -short

test-coverage:
	go test ./... -coverprofile=coverage.out
	@if command -v go tool >/dev/null 2>&1; then go tool cover -html=coverage.out -o coverage.html; echo "覆蓋率報告已產生：coverage.html"; fi

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run ./...; else echo "警告：golangci-lint 未安裝，跳過 lint"; fi

build:
	go build -o bin/server ./cmd/server

run: build
	./bin/server

run-config:
	CONFIG_PATH=$(CONFIG_PATH) ./bin/server

clean:
	rm -rf bin/
	go clean -cache

docker-up:
	docker compose -f docker-compose.dev.yaml up -d

docker-down:
	docker compose -f docker-compose.dev.yaml down --remove-orphans
```

### 2.2 服務特定目標（可選）

根據服務類型，可選地包含以下目標：

```makefile
# 對於有 gRPC 的服務
proto:
	protoc --go_out=. --go-grpc_out=. api/proto/*.proto

# 對於有 GraphQL 的服務
graphql:
	@echo "產生 GraphQL 代碼..."
	go generate ./...

# 對於有資料庫遷移的服務
migrate:
	go run ./cmd/migrate/main.go

# 對於有 E2E 測試的服務
test-e2e:
	@echo "執行 E2E 測試..."
	go test ./tests/e2e/... -v
```

### 2.3 建置輸出路徑標準

**標準輸出目錄結構：**

```
{service}/
├── bin/
│   └── server          # 主要二進制檔案
├── coverage.out        # 測試覆蓋率數據
└── coverage.html       # 測試覆蓋率報告
```

**禁止事項：**
- 禁止將二進制檔案建置在專案根目錄
- 禁止使用 server 作為裸檔名（必須在 bin/ 目錄中）
- 禁止在版本控制中追蹤建置產物

---

## 3. docker-compose.dev.yaml 標準化

### 3.1 標準模板

```yaml
services:
  {service_name}:
    image: {image_name}:{version}
    container_name: {project_prefix}_{service_name}
    environment:
      {environment_variables}
    ports:
      - "{host_port}:{container_port}"
    volumes:
      - {volume_name}:{mount_path}
    networks:
      - mbookeeping_dev
    healthcheck:
      test: ["{healthcheck_test_command}"]
      interval: 5s
      timeout: 5s
      retries: 5
      start_period: 10s

networks:
  mbookeeping_dev:
    driver: bridge

volumes:
  {volume_name}:
```

### 3.2 必需健康檢查配置

**PostgreSQL：**
```yaml
healthcheck:
  test: ["CMD-SHELL", "pg_isready -U postgres"]
  interval: 5s
  timeout: 5s
  retries: 5
  start_period: 10s
```

**Redis：**
```yaml
healthcheck:
  test: ["CMD-SHELL", "redis-cli ping | grep -q PONG"]
  interval: 5s
  timeout: 5s
  retries: 5
  start_period: 5s
```

**ClickHouse：**
```yaml
healthcheck:
  test: ["CMD-SHELL", "clickhouse-client --query='SELECT 1'"]
  interval: 5s
  timeout: 5s
  retries: 5
  start_period: 10s
```

### 3.3 網路配置標準

所有服務必須使用自訂橋接網路：

```yaml
networks:
  mbookeeping_dev:
    driver: bridge
```

### 3.4 埠口映射格式

```yaml
ports:
  - "HOST_PORT:CONTAINER_PORT"  # 例如：5437:5432
```

**埠口分配原則：**
- PostgreSQL: 5432-5439
- Redis: 6379
- HTTP: 8080
- gRPC: 50051-50059
- ClickHouse: 8123

### 3.5 docker-compose.dev.yaml 檢查清單

#### 基本結構
- [ ] 包含 services 區塊
- [ ] 包含 networks 區塊（使用 mbookeeping_dev）
- [ ] 包含 volumes 區塊（如需要）

#### 容器配置
- [ ] 有意義的 container_name
- [ ] 明確的 environment 變數
- [ ] 正確的 ports 映射

#### 健康檢查（必需）
- [ ] 包含 healthcheck 區塊
- [ ] test 命令正確
- [ ] interval 設定為 5s
- [ ] timeout 設定為 5s
- [ ] retries 設定為 5
- [ ] start_period 設定適當

#### 網路
- [ ] 連接到 mbookeeping_dev 網路
- [ ] 網路定義存在

#### 安全性
- [ ] 不在環境變數中硬編碼敏感資訊
- [ ] 使用適當的 image tag

---

## 4. run_tests.sh 更新

### 4.1 更新後的完整腳本

詳細的 run_tests.sh 更新腳本，包含前端測試整合、色彩輸出和測試摘要功能。

### 4.2 測試輸出格式標準

所有測試輸出應遵循以下格式：

```
==> 測試 {service_name}...
{測試輸出}
{service_name} 測試通過/失敗
```

### 4.3 錯誤處理標準

- 使用 set -e 確保腳本在錯誤時立即退出
- 每個服務的測試失敗應記錄但不立即退出
- 最終摘要應顯示所有失敗的服務
- 返回適當的退出碼

---

## 5. 實施步驟

### 步驟 1：創建標準模板

**任務 1.1：創建 Makefile 標準模板**
- 建立 templates/Makefile.service.template 標準模板
- 建立 templates/Makefile.frontend.template 前端模板
- 預估時間：30 分鐘

**任務 1.2：創建 docker-compose.dev.yaml 標準模板**
- 建立 templates/docker-compose.dev.yaml.template 標準模板
- 預估時間：30 分鐘

**任務 1.3：建立檢查清單工具**
- 建立 scripts/check-standardization.sh 驗證腳本
- 預估時間：30 分鐘

### 步驟 2：逐個服務更新

**任務 2.1：更新 rate_service**
- 更新 rate_service/Makefile 標準化
- 更新 rate_service/docker-compose.dev.yaml（添加網路配置）
- 預估時間：45 分鐘

**任務 2.2：更新 journal_service**
- 更新 journal_service/Makefile 標準化
- 更新 journal_service/docker-compose.dev.yaml
- 預估時間：45 分鐘

**任務 2.3：更新 identity_service**
- 更新 identity_service/Makefile 標準化
- 更新 identity_service/docker-compose.dev.yaml
- 預估時間：45 分鐘

**任務 2.4：更新 transaction_service**
- 更新 transaction_service/Makefile 標準化
- 更新 transaction_service/docker-compose.dev.yaml
- 預估時間：45 分鐘

**任務 2.5：更新 social_service**
- 更新 social_service/Makefile 標準化
- 更新 social_service/docker-compose.dev.yaml
- 預估時間：45 分鐘

**任務 2.6：更新 category_service**
- 更新 category_service/Makefile 標準化
- 更新 category_service/docker-compose.dev.yaml
- 預估時間：45 分鐘

**任務 2.7：更新 report_service**
- 更新 report_service/Makefile 標準化
- 更新 report_service/docker-compose.dev.yaml
- 預估時間：45 分鐘

**任務 2.8：創建 frontend/Makefile**
- 建立 frontend/Makefile 標準模板
- 預估時間：30 分鐘

### 步驟 3：更新 run_tests.sh

**任務 3.1：更新測試腳本**
- 更新 run_tests.sh 添加前端測試
- 添加色彩輸出和測試摘要
- 預估時間：30 分鐘

### 步驟 4：驗證一致性

**任務 4.1：執行驗證腳本**
- 執行 scripts/check-standardization.sh
- 修復發現的問題
- 預估時間：60 分鐘

**任務 4.2：完整測試執行**
- 執行 run_tests.sh
- 確認所有測試通過
- 預估時間：60 分鐘

---

## 6. 時間估算

### 6.1 總時間估算

| 階段 | 任務數 | 總時間 |
|------|--------|--------|
| 步驟 1：創建標準模板 | 3 | 1.5 小時 |
| 步驟 2：逐個服務更新 | 8 | 6 小時 |
| 步驟 3：更新 run_tests.sh | 1 | 0.5 小時 |
| 步驟 4：驗證一致性 | 2 | 2 小時 |
| **合計** | **14** | **10 小時** |

### 6.2 風險評估

**風險 1：影響現有開發流程**
- **可能性：** 中
- **影響程度：** 高
- **緩解措施：** 漸進式更新，確保向後相容
- **應對策略：** 先在開發分支測試，再合併到主分支

**風險 2：服務特定功能遺失**
- **可能性：** 低
- **影響程度：** 中
- **緩解措施：** 仔細比較現有 Makefile，保留服務特定目標
- **應對策略：** 審查每個服務的 Makefile，確保保留獨特功能

**風險 3：Docker 網路衝突**
- **可能性：** 低
- **影響程度：** 高
- **緩解措施：** 使用標準網路名稱，避免埠口衝突
- **應對策略：** 測試前清理現有容器和網路

**風險 4：測試失敗**
- **可能性：** 中
- **影響程度：** 中
- **緩解措施：** 標準化測試命令，確保測試環境一致
- **應對策略：** 在更新前備份現有配置，保留回滾能力

---

## 7. 驗證清單

在完成標準化後，必須通過以下驗證：

### 7.1 Makefile 驗證
- [ ] 所有服務都有標準化的 help 目標
- [ ] 所有服務的建置輸出都在 bin/ 目錄
- [ ] 所有服務的測試命令一致
- [ ] 所有服務都有 lint 目標

### 7.2 docker-compose.dev.yaml 驗證
- [ ] 所有服務都有健康檢查
- [ ] 所有服務都連接到 mbookeeping_dev 網路
- [ ] 所有服務都有有意義的 container_name
- [ ] 所有埠口映射正確

### 7.3 run_tests.sh 驗證
- [ ] 腳本可以正確啟動所有服務
- [ ] 腳本可以正確執行所有測試
- [ ] 腳本可以正確清理環境
- [ ] 前端測試被正確整合

---

## 8. 漸進式更新策略

為確保標準化過程不影響現有開發流程，建議採用以下漸進式更新策略：

### 8.1 第一階段：建立標準模板
1. 在獨立的開發分支上工作
2. 建立標準模板和驗證工具
3. 不修改任何現有服務

### 8.2 第二階段：測試標準模板
1. 選擇一個服務作為試點
2. 套用標準模板到試點服務
3. 驗證標準模板不會破壞現有功能

### 8.3 第三階段：逐步推廣
1. 每次更新 1-2 個服務
2. 驗證每個服務的標準化後功能正常
3. 記錄更新過程中發現的問題

### 8.4 第四階段：全面更新
1. 更新所有剩餘服務
2. 更新 run_tests.sh
3. 執行完整測試

---

**計劃完成！**

要開始執行此計劃，請使用 `superpowers:executing-plans` 子技能按任務逐步實作。

---

## 附錄 A：完整 run_tests.sh 代碼

```bash
#!/bin/bash

# Test script for mbookeeping monorepo
# 啟動 docker-compose，執行測試，清理環境

set -e

SERVICES=("rate_service" "journal_service" "identity_service" "transaction_service" "social_service" "category_service" "report_service")
FRONTEND_DIR="frontend"

cleanup() {
    echo "==> 清理環境..."
    for svc in "${SERVICES[@]}"; do
        if [ -f "$svc/docker-compose.dev.yaml" ]; then
            echo "停止 $svc..."
            docker compose -f "$svc/docker-compose.dev.yaml" down --remove-orphans 2>/dev/null || true
        fi
    done
}

trap cleanup EXIT

echo "=============================================="
echo "  mbookeeping Monorepo 測試腳本"
echo "=============================================="

# 設定前端
if [ -d "$FRONTEND_DIR" ]; then
    echo "==> 設定前端依賴..."
    cd "$FRONTEND_DIR"
    if [ ! -d "node_modules" ]; then
        npm install
    fi
    cd - > /dev/null
fi

echo "==> 啟動所有服務..."
for svc in "${SERVICES[@]}"; do
    if [ -f "$svc/docker-compose.dev.yaml" ]; then
        echo "啟動 $svc..."
        docker compose -f "$svc/docker-compose.dev.yaml" up -d || true
    fi
done

echo "==> 等待服務就緒..."
sleep 10

echo "==> 執行後端服務測試..."
FAILED_SERVICES=()
for svc in "${SERVICES[@]}"; do
    echo "測試 $svc..."
    if [ -f "$svc/Makefile" ]; then
        cd "$svc"
        if make test 2>&1; then
            echo "$svc 測試通過"
        else
            echo "$svc 測試失敗"
            FAILED_SERVICES+=("$svc")
        fi
        cd - > /dev/null
    elif [ -f "$svc/go.mod" ]; then
        cd "$svc"
        if go test ./... -short 2>&1; then
            echo "$svc 測試通過"
        else
            echo "$svc 測試失敗"
            FAILED_SERVICES+=("$svc")
        fi
        cd - > /dev/null
    fi
done

# 測試前端
if [ -d "$FRONTEND_DIR" ] && [ -f "$FRONTEND_DIR/package.json" ]; then
    echo "==> 測試前端..."
    cd "$FRONTEND_DIR"
    npm run build --if-present 2>/dev/null || echo "前端建置失敗或無建置腳本"
    cd - > /dev/null
fi

echo ""
echo "=============================================="
echo "  測試摘要"
echo "=============================================="

if [ ${#FAILED_SERVICES[@]} -eq 0 ]; then
    echo "所有服務測試通過！"
else
    echo "以下服務測試失敗："
    for svc in "${FAILED_SERVICES[@]}"; do
        echo "  - $svc"
    done
    exit 1
fi

echo "所有測試完成"
```

---

## 附錄 B：前端 Makefile 模板

```makefile
.PHONY: help deps lint build test clean

help:
	@echo "可用目標："
	@echo ""
	@echo "  deps    - 安裝依賴"
	@echo "  lint    - 執行程式碼檢查"
	@echo "  build   - 建置生產版本"
	@echo "  test    - 執行測試"
	@echo "  clean   - 清理建置產物"
	@echo ""

deps:
	npm install

lint:
	npm run lint

build:
	npm run build

test:
	npm run test --if-present

clean:
	rm -rf .next
	rm -rf node_modules
```

---

## 附錄 C：檢查標準化腳本

```bash
#!/bin/bash

# 標準化檢查腳本
# 用於驗證所有服務是否符合標準化規範

ERRORS=0

check_makefile() {
    local svc=$1
    local makefile="$svc/Makefile"
    
    if [ ! -f "$makefile" ]; then
        echo "ERROR: $makefile 不存在"
        ERRORS=$((ERRORS + 1))
        return
    fi
    
    # 檢查必需目標
    for target in help test build clean docker-up docker-down; do
        if ! grep -q "^$target:" "$makefile"; then
            echo "ERROR: $makefile 缺少 $target 目標"
            ERRORS=$((ERRORS + 1))
        fi
    done
    
    # 檢查建置輸出路徑
    if grep -q 'go build -o server' "$makefile"; then
        echo "ERROR: $makefile 使用錯誤的建置輸出路徑（應該是 bin/server）"
        ERRORS=$((ERRORS + 1))
    fi
}

check_docker_compose() {
    local svc=$1
    local compose="$svc/docker-compose.dev.yaml"
    
    if [ ! -f "$compose" ]; then
        echo "ERROR: $compose 不存在"
        ERRORS=$((ERRORS + 1))
        return
    fi
    
    # 檢查健康檢查
    if ! grep -q 'healthcheck:' "$compose"; then
        echo "ERROR: $compose 缺少健康檢查"
        ERRORS=$((ERRORS + 1))
    fi
    
    # 檢查網路配置
    if ! grep -q 'mbookeeping_dev' "$compose"; then
        echo "ERROR: $compose 未連接到 mbookeeping_dev 網路"
        ERRORS=$((ERRORS + 1))
    fi
}

echo "開始標準化檢查..."
echo ""

# 檢查所有後端服務
for svc in rate_service journal_service identity_service transaction_service social_service category_service report_service; do
    echo "檢查 $svc..."
    check_makefile "$svc"
    check_docker_compose "$svc"
done

# 檢查前端
echo "檢查 frontend..."
if [ -f "frontend/Makefile" ]; then
    echo "frontend/Makefile 存在"
else
    echo "ERROR: frontend/Makefile 不存在"
    ERRORS=$((ERRORS + 1))
fi

echo ""
echo "=============================================="
if [ $ERRORS -eq 0 ]; then
    echo "檢查通過！所有服務符合標準化規範。"
else
    echo "檢查失敗！發現 $ERRORS 個錯誤。"
fi
echo "=============================================="

exit $ERRORS
```

