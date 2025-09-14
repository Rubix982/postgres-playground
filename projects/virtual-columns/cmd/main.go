package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"virtual-columns/internal/handlers"
	"virtual-columns/internal/services"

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
	columnService := services.NewColumnService(db)
	performanceService := services.NewPerformanceService(db)
	storageService := services.NewStorageService(db)
	migrationService := services.NewMigrationService(db)

	// Initialize handlers
	columnHandler := handlers.NewColumnHandler(columnService)
	performanceHandler := handlers.NewPerformanceHandler(performanceService)
	storageHandler := handlers.NewStorageHandler(storageService)
	migrationHandler := handlers.NewMigrationHandler(migrationService)

	// Setup Gin router
	r := gin.Default()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "virtual-columns-explorer",
			"version": "1.0.0",
			"postgresql": "18",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Column Management routes
		columns := api.Group("/columns")
		{
			columns.GET("/virtual", columnHandler.ListVirtualColumns)
			columns.GET("/stored", columnHandler.ListStoredColumns)
			columns.POST("/create", columnHandler.CreateColumn)
			columns.POST("/convert", columnHandler.ConvertColumn)
		}

		// Performance Testing routes
		performance := api.Group("/performance")
		{
			performance.POST("/read", performanceHandler.TestReadPerformance)
			performance.POST("/write", performanceHandler.TestWritePerformance)
			performance.POST("/storage", performanceHandler.CompareStorageRequirements)
			performance.GET("/benchmark", performanceHandler.RunComprehensiveBenchmark)
		}

		// Storage Analysis routes
		storage := api.Group("/storage")
		{
			storage.GET("/usage", storageHandler.GetStorageUsage)
			storage.GET("/compare", storageHandler.CompareVirtualVsStored)
			storage.GET("/savings", storageHandler.CalculateStorageSavings)
			storage.GET("/table/:table", storageHandler.GetTableStorageBreakdown)
		}

		// Migration Tools routes
		migrate := api.Group("/migrate")
		{
			migrate.POST("/to-virtual", migrationHandler.ConvertToVirtual)
			migrate.POST("/to-stored", migrationHandler.ConvertToStored)
			migrate.GET("/analyze", migrationHandler.AnalyzeMigrationImpact)
			migrate.GET("/recommendations", migrationHandler.GetMigrationRecommendations)
			migrate.POST("/preview", migrationHandler.PreviewMigration)
		}
	}

	// Serve dashboard
	r.GET("/dashboard", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(200, dashboardHTML)
	})

	fmt.Println("🔄 Virtual Columns Explorer starting on http://localhost:8085")
	fmt.Println("📊 Dashboard: http://localhost:8085/dashboard")
	fmt.Println("🔍 API: http://localhost:8085/api/v1")
	fmt.Println("❤️  Health: http://localhost:8085/health")

	log.Fatal(http.ListenAndServe(":8085", r))
}

const dashboardHTML = `
<!DOCTYPE html>
<html>
<head>
    <title>PostgreSQL 18 Virtual Columns Explorer</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; margin: 0; padding: 20px; background: #f5f5f5; }
        .container { max-width: 1200px; margin: 0 auto; }
        .header { background: white; padding: 20px; border-radius: 8px; margin-bottom: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .card { background: white; padding: 20px; border-radius: 8px; margin-bottom: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 20px; }
        .metric { text-align: center; padding: 15px; background: #f8f9fa; border-radius: 6px; margin: 10px 0; }
        .metric-value { font-size: 2em; font-weight: bold; color: #28a745; }
        .metric-label { color: #666; margin-top: 5px; }
        .virtual { color: #007bff; }
        .stored { color: #fd7e14; }
        button { background: #007bff; color: white; border: none; padding: 10px 20px; border-radius: 4px; cursor: pointer; margin: 5px; }
        button:hover { background: #0056b3; }
        button.secondary { background: #6c757d; }
        button.secondary:hover { background: #545b62; }
        pre { background: #f8f9fa; padding: 15px; border-radius: 4px; overflow-x: auto; font-size: 12px; }
        .loading { text-align: center; padding: 40px; color: #666; }
        .comparison-table { width: 100%; border-collapse: collapse; }
        .comparison-table th, .comparison-table td { padding: 10px; text-align: left; border-bottom: 1px solid #ddd; }
        .comparison-table th { background: #f8f9fa; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔄 PostgreSQL 18 Virtual Columns Explorer</h1>
            <p>Compare virtual vs stored generated columns performance and explore the new PostgreSQL 18 default behavior</p>
        </div>

        <div class="grid">
            <div class="card">
                <h3>📊 Column Types Overview</h3>
                <div id="column-overview" class="loading">Loading...</div>
                <button onclick="loadColumnOverview()">Refresh</button>
            </div>

            <div class="card">
                <h3>💾 Storage Analysis</h3>
                <div id="storage-analysis" class="loading">Loading...</div>
                <button onclick="loadStorageAnalysis()">Refresh</button>
            </div>
        </div>

        <div class="card">
            <h3>⚡ Performance Testing</h3>
            <div style="margin-bottom: 20px;">
                <button onclick="testReadPerformance()">Read Performance Test</button>
                <button onclick="testWritePerformance()">Write Performance Test</button>
                <button onclick="runBenchmark()">Full Benchmark</button>
                <button class="secondary" onclick="compareStorage()">Storage Comparison</button>
            </div>
            <div id="performance-results"></div>
        </div>

        <div class="card">
            <h3>🔄 Migration Tools</h3>
            <div style="margin-bottom: 20px;">
                <button onclick="analyzeMigration()">Analyze Migration Impact</button>
                <button onclick="showConversionExample()">Show Conversion Example</button>
            </div>
            <div id="migration-results"></div>
        </div>

        <div class="card">
            <h3>📈 Real-time Metrics</h3>
            <div class="grid">
                <div class="metric">
                    <div class="metric-value virtual" id="virtual-columns-count">-</div>
                    <div class="metric-label">Virtual Columns</div>
                </div>
                <div class="metric">
                    <div class="metric-value stored" id="stored-columns-count">-</div>
                    <div class="metric-label">Stored Columns</div>
                </div>
                <div class="metric">
                    <div class="metric-value" id="storage-saved">-</div>
                    <div class="metric-label">Storage Saved (%)</div>
                </div>
                <div class="metric">
                    <div class="metric-value" id="performance-ratio">-</div>
                    <div class="metric-label">Performance Ratio</div>
                </div>
            </div>
        </div>
    </div>

    <script>
        // Load column overview
        async function loadColumnOverview() {
            try {
                const [virtualResp, storedResp] = await Promise.all([
                    fetch('/api/v1/columns/virtual'),
                    fetch('/api/v1/columns/stored')
                ]);
                
                const virtualData = await virtualResp.json();
                const storedData = await storedResp.json();
                
                const virtualCount = virtualData.data ? virtualData.data.length : 0;
                const storedCount = storedData.data ? storedData.data.length : 0;
                
                document.getElementById('virtual-columns-count').textContent = virtualCount;
                document.getElementById('stored-columns-count').textContent = storedCount;
                
                const overview = '<table class="comparison-table">' +
                    '<tr><th>Type</th><th>Count</th><th>Default in PG18</th></tr>' +
                    '<tr><td class="virtual">Virtual</td><td>' + virtualCount + '</td><td>✅ Yes</td></tr>' +
                    '<tr><td class="stored">Stored</td><td>' + storedCount + '</td><td>❌ Explicit only</td></tr>' +
                    '</table>';
                
                document.getElementById('column-overview').innerHTML = overview;
            } catch (error) {
                document.getElementById('column-overview').innerHTML = '<span style="color: red;">Error loading overview</span>';
            }
        }

        // Load storage analysis
        async function loadStorageAnalysis() {
            try {
                const response = await fetch('/api/v1/storage/compare');
                const data = await response.json();
                
                if (data.data && data.data.storage_analysis) {
                    const analysis = data.data.storage_analysis;
                    const savedPercent = analysis.savings ? analysis.savings.percentage_saved : 0;
                    
                    document.getElementById('storage-saved').textContent = savedPercent + '%';
                    
                    const analysisHtml = '<pre>' + JSON.stringify(analysis, null, 2) + '</pre>';
                    document.getElementById('storage-analysis').innerHTML = analysisHtml;
                } else {
                    document.getElementById('storage-analysis').innerHTML = '<p>No storage data available</p>';
                }
            } catch (error) {
                document.getElementById('storage-analysis').innerHTML = '<span style="color: red;">Error loading storage analysis</span>';
            }
        }

        // Test read performance
        async function testReadPerformance() {
            showResult('Running read performance test...', 'info');
            try {
                const response = await fetch('/api/v1/performance/read', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        table_name: 'products',
                        virtual_column: 'price_with_tax',
                        stored_column: 'price_with_tax_stored',
                        iterations: 100,
                        row_count: 10000
                    })
                });
                const data = await response.json();
                
                if (data.data && data.data.test_results) {
                    const results = data.data.test_results;
                    const ratio = results.performance_ratio || 'N/A';
                    document.getElementById('performance-ratio').textContent = ratio;
                }
                
                showResult('Read Performance Results:\\n' + JSON.stringify(data, null, 2), 'success');
            } catch (error) {
                showResult('Read performance test failed: ' + error.message, 'error');
            }
        }

        // Test write performance
        async function testWritePerformance() {
            showResult('Running write performance test...', 'info');
            try {
                const response = await fetch('/api/v1/performance/write', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        row_count: 10000,
                        test_virtual: true,
                        test_stored: true
                    })
                });
                const data = await response.json();
                showResult('Write Performance Results:\\n' + JSON.stringify(data, null, 2), 'success');
            } catch (error) {
                showResult('Write performance test failed: ' + error.message, 'error');
            }
        }

        // Run comprehensive benchmark
        async function runBenchmark() {
            showResult('Running comprehensive benchmark...', 'info');
            try {
                const response = await fetch('/api/v1/performance/benchmark');
                const data = await response.json();
                showResult('Benchmark Results:\\n' + JSON.stringify(data, null, 2), 'success');
            } catch (error) {
                showResult('Benchmark failed: ' + error.message, 'error');
            }
        }

        // Compare storage
        async function compareStorage() {
            showResult('Analyzing storage comparison...', 'info');
            try {
                const response = await fetch('/api/v1/storage/compare');
                const data = await response.json();
                showResult('Storage Comparison:\\n' + JSON.stringify(data, null, 2), 'success');
            } catch (error) {
                showResult('Storage comparison failed: ' + error.message, 'error');
            }
        }

        // Analyze migration
        async function analyzeMigration() {
            showResult('Analyzing migration impact...', 'info');
            try {
                const response = await fetch('/api/v1/migrate/analyze');
                const data = await response.json();
                
                const resultHtml = '<h4>Migration Analysis</h4><pre>' + JSON.stringify(data, null, 2) + '</pre>';
                document.getElementById('migration-results').innerHTML = resultHtml;
            } catch (error) {
                document.getElementById('migration-results').innerHTML = '<span style="color: red;">Migration analysis failed</span>';
            }
        }

        // Show conversion example
        async function showConversionExample() {
            const example = 
                'PostgreSQL 18 Virtual Columns (Default):\\n\\n' +
                'CREATE TABLE products (\\n' +
                '    id SERIAL PRIMARY KEY,\\n' +
                '    price DECIMAL(10,2),\\n' +
                '    tax_rate DECIMAL(5,4),\\n' +
                '    \\n' +
                '    -- Virtual (PG18 default) - computed on read\\n' +
                '    price_with_tax GENERATED ALWAYS AS (price * (1 + tax_rate)),\\n' +
                '    \\n' +
                '    -- Stored (explicit) - computed on write\\n' +
                '    price_with_tax_stored GENERATED ALWAYS AS (price * (1 + tax_rate)) STORED\\n' +
                ');\\n\\n' +
                'Key Differences:\\n' +
                '• Virtual: No storage cost, computed during SELECT\\n' +
                '• Stored: Storage cost, faster SELECT, slower INSERT/UPDATE\\n' +
                '• PG18: Virtual is now the default (no VIRTUAL keyword needed)';
            
            document.getElementById('migration-results').innerHTML = '<h4>PostgreSQL 18 Generated Columns</h4><pre>' + example + '</pre>';
        }

        function showResult(message, type) {
            const results = document.getElementById('performance-results');
            const className = type === 'success' ? 'color: green;' : type === 'error' ? 'color: red;' : 'color: blue;';
            results.innerHTML = '<pre style="' + className + '">' + message + '</pre>';
        }

        // Auto-refresh every 30 seconds
        setInterval(() => {
            loadColumnOverview();
            loadStorageAnalysis();
        }, 30000);

        // Initial load
        loadColumnOverview();
        loadStorageAnalysis();
    </script>
</body>
</html>
`