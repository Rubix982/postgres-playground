package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"async-io-explorer/internal/handlers"
	"async-io-explorer/internal/services"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	// Database connection for PostgreSQL 18
	dbURL := "postgres://playground:playground123@localhost:5432/postgres_playground?sslmode=disable"
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL 18:", err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping PostgreSQL 18:", err)
	}

	fmt.Println("🐘 Connected to PostgreSQL 18!")

	// Initialize services
	ioService := services.NewIOService(db)
	scanService := services.NewScanService(db)
	bulkService := services.NewBulkService(db)
	configService := services.NewConfigService(db)

	// Initialize handlers
	ioHandler := handlers.NewIOHandler(ioService)
	scanHandler := handlers.NewScanHandler(scanService)
	bulkHandler := handlers.NewBulkHandler(bulkService)
	configHandler := handlers.NewConfigHandler(configService)

	// Setup Gin router
	r := gin.Default()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "async-io-explorer",
			"version": "1.0.0",
			"postgresql": "18",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// I/O Performance routes
		io := api.Group("/io")
		{
			io.GET("/status", ioHandler.GetIOStatus)
			io.GET("/stats", ioHandler.GetIOStats)
			io.POST("/benchmark", ioHandler.RunIOBenchmark)
		}

		// Scan Performance routes
		scans := api.Group("/scans")
		{
			scans.POST("/sequential", scanHandler.TestSequentialScan)
			scans.POST("/bitmap", scanHandler.TestBitmapScan)
			scans.GET("/compare", scanHandler.CompareScanMethods)
		}

		// Bulk Operations routes
		bulk := api.Group("/bulk")
		{
			bulk.POST("/insert", bulkHandler.TestBulkInsert)
			bulk.POST("/update", bulkHandler.TestBulkUpdate)
			bulk.POST("/vacuum", bulkHandler.TestVacuumAnalyze)
		}

		// Configuration routes
		config := api.Group("/config")
		{
			config.GET("/io", configHandler.GetIOConfig)
			config.POST("/io", configHandler.UpdateIOConfig)
			config.GET("/optimize", configHandler.GetOptimizationRecommendations)
		}
	}

	// Serve static files for dashboard
	r.Static("/static", "./web/static")
	r.GET("/dashboard", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(200, dashboardHTML)
	})

	fmt.Println("🚀 Async I/O Explorer starting on http://localhost:8084")
	fmt.Println("📊 Dashboard: http://localhost:8084/dashboard")
	fmt.Println("🔍 API: http://localhost:8084/api/v1")
	fmt.Println("❤️  Health: http://localhost:8084/health")

	log.Fatal(http.ListenAndServe(":8084", r))
}

const dashboardHTML = `
<!DOCTYPE html>
<html>
<head>
    <title>PostgreSQL 18 Async I/O Explorer</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; margin: 0; padding: 20px; background: #f5f5f5; }
        .container { max-width: 1200px; margin: 0 auto; }
        .header { background: white; padding: 20px; border-radius: 8px; margin-bottom: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .card { background: white; padding: 20px; border-radius: 8px; margin-bottom: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 20px; }
        .metric { text-align: center; padding: 15px; background: #f8f9fa; border-radius: 6px; margin: 10px 0; }
        .metric-value { font-size: 2em; font-weight: bold; color: #007bff; }
        .metric-label { color: #666; margin-top: 5px; }
        button { background: #007bff; color: white; border: none; padding: 10px 20px; border-radius: 4px; cursor: pointer; margin: 5px; }
        button:hover { background: #0056b3; }
        .status-good { color: #28a745; }
        .status-warning { color: #ffc107; }
        .status-error { color: #dc3545; }
        pre { background: #f8f9fa; padding: 15px; border-radius: 4px; overflow-x: auto; }
        .loading { text-align: center; padding: 40px; color: #666; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🚀 PostgreSQL 18 Async I/O Explorer</h1>
            <p>Real-time monitoring and benchmarking of PostgreSQL 18's asynchronous I/O capabilities</p>
        </div>

        <div class="grid">
            <div class="card">
                <h3>🔧 I/O Configuration</h3>
                <div id="io-config" class="loading">Loading...</div>
                <button onclick="loadIOConfig()">Refresh Config</button>
            </div>

            <div class="card">
                <h3>📊 I/O Statistics</h3>
                <div id="io-stats" class="loading">Loading...</div>
                <button onclick="loadIOStats()">Refresh Stats</button>
            </div>
        </div>

        <div class="card">
            <h3>⚡ Performance Benchmarks</h3>
            <div style="margin-bottom: 20px;">
                <button onclick="runSequentialScan()">Sequential Scan Test</button>
                <button onclick="runBitmapScan()">Bitmap Scan Test</button>
                <button onclick="runBulkInsert()">Bulk Insert Test</button>
                <button onclick="runIOBenchmark()">I/O Benchmark</button>
            </div>
            <div id="benchmark-results"></div>
        </div>

        <div class="card">
            <h3>📈 Real-time Metrics</h3>
            <div class="grid">
                <div class="metric">
                    <div class="metric-value" id="reads-per-sec">-</div>
                    <div class="metric-label">Reads/sec</div>
                </div>
                <div class="metric">
                    <div class="metric-value" id="writes-per-sec">-</div>
                    <div class="metric-label">Writes/sec</div>
                </div>
                <div class="metric">
                    <div class="metric-value" id="read-bytes">-</div>
                    <div class="metric-label">Read MB/s</div>
                </div>
                <div class="metric">
                    <div class="metric-value" id="write-bytes">-</div>
                    <div class="metric-label">Write MB/s</div>
                </div>
            </div>
        </div>
    </div>

    <script>
        // Load I/O configuration
        async function loadIOConfig() {
            try {
                const response = await fetch('/api/v1/config/io');
                const data = await response.json();
                document.getElementById('io-config').innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
            } catch (error) {
                document.getElementById('io-config').innerHTML = '<span class="status-error">Error loading config</span>';
            }
        }

        // Load I/O statistics
        async function loadIOStats() {
            try {
                const response = await fetch('/api/v1/io/stats');
                const data = await response.json();
                document.getElementById('io-stats').innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
                
                // Update metrics
                if (data.stats) {
                    document.getElementById('reads-per-sec').textContent = data.stats.reads || '-';
                    document.getElementById('writes-per-sec').textContent = data.stats.writes || '-';
                    document.getElementById('read-bytes').textContent = ((data.stats.read_bytes || 0) / 1024 / 1024).toFixed(2);
                    document.getElementById('write-bytes').textContent = ((data.stats.write_bytes || 0) / 1024 / 1024).toFixed(2);
                }
            } catch (error) {
                document.getElementById('io-stats').innerHTML = '<span class="status-error">Error loading stats</span>';
            }
        }

        // Run benchmarks
        async function runSequentialScan() {
            showBenchmarkResult('Running sequential scan test...', 'info');
            try {
                const response = await fetch('/api/v1/scans/sequential', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ table_size: 100000, test_name: 'dashboard_test' })
                });
                const data = await response.json();
                showBenchmarkResult('Sequential Scan Results: ' + JSON.stringify(data, null, 2), 'success');
            } catch (error) {
                showBenchmarkResult('Sequential scan test failed: ' + error.message, 'error');
            }
        }

        async function runBitmapScan() {
            showBenchmarkResult('Running bitmap scan test...', 'info');
            try {
                const response = await fetch('/api/v1/scans/bitmap', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ table_size: 100000, selectivity: 0.1 })
                });
                const data = await response.json();
                showBenchmarkResult('Bitmap Scan Results: ' + JSON.stringify(data, null, 2), 'success');
            } catch (error) {
                showBenchmarkResult('Bitmap scan test failed: ' + error.message, 'error');
            }
        }

        async function runBulkInsert() {
            showBenchmarkResult('Running bulk insert test...', 'info');
            try {
                const response = await fetch('/api/v1/bulk/insert', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ row_count: 10000, batch_size: 1000 })
                });
                const data = await response.json();
                showBenchmarkResult('Bulk Insert Results: ' + JSON.stringify(data, null, 2), 'success');
            } catch (error) {
                showBenchmarkResult('Bulk insert test failed: ' + error.message, 'error');
            }
        }

        async function runIOBenchmark() {
            showBenchmarkResult('Running I/O benchmark...', 'info');
            try {
                const response = await fetch('/api/v1/io/benchmark', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ test_type: 'sequential_read', data_size_mb: 100 })
                });
                const data = await response.json();
                showBenchmarkResult('I/O Benchmark Results: ' + JSON.stringify(data, null, 2), 'success');
            } catch (error) {
                showBenchmarkResult('I/O benchmark failed: ' + error.message, 'error');
            }
        }

        function showBenchmarkResult(message, type) {
            const results = document.getElementById('benchmark-results');
            const className = type === 'success' ? 'status-good' : type === 'error' ? 'status-error' : '';
            results.innerHTML = '<pre class="' + className + '">' + message + '</pre>';
        }

        // Auto-refresh stats every 30 seconds
        setInterval(() => {
            loadIOStats();
        }, 30000);

        // Initial load
        loadIOConfig();
        loadIOStats();
    </script>
</body>
</html>
`