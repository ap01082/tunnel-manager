package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"tunnel-manager/internal/autoupdate"
	"tunnel-manager/internal/cfapi"
	"tunnel-manager/internal/database"
	"tunnel-manager/internal/handler"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	// 路径：exe 在 server/ 下，项目根目录是 server/ 的父目录
	exePath, _ := os.Executable()
	projectRoot := filepath.Dir(filepath.Dir(exePath))

	// 数据目录：项目根目录下的 data/
	dataDir := filepath.Join(projectRoot, "data")
	os.MkdirAll(dataDir, 0755)

	db, err := database.Init(filepath.Join(dataDir, "tunnel.db"))
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer db.Close()

	cf := cfapi.NewClient(db)

	// 自动更新服务
	autoUpdateSvc := autoupdate.NewService(db)
	autoUpdateSvc.Start()

	r := chi.NewRouter()

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:*", "http://127.0.0.1:*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "Authorization", "X-Node-Key"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// 静态文件（前端构建产物）
	webDir := filepath.Join(projectRoot, "web", "dist")
	if _, err := os.Stat(webDir); err == nil {
		r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
			// 尝试直接提供静态文件（如 /logo.png, /assets/xxx.js）
			filePath := filepath.Join(webDir, req.URL.Path)
			if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
				http.ServeFile(w, req, filePath)
				return
			}
			// 非文件请求 → SPA 回退到 index.html
			http.ServeFile(w, req, filepath.Join(webDir, "index.html"))
		})
	}

	// API 路由
	r.Route("/api", func(r chi.Router) {
		r.Get("/settings", handler.GetSettings(db))
		r.Put("/settings", handler.PutSettings(db))

		r.Get("/zones", handler.ListZones(cf))

		r.Get("/dns/{zoneID}", handler.ListDNSRecords(cf))
		r.Post("/dns/{zoneID}", handler.CreateDNSRecord(cf, db))
		r.Put("/dns/{zoneID}/{recordID}", handler.UpdateDNSRecord(cf, db))
		r.Delete("/dns/{zoneID}/{recordID}", handler.DeleteDNSRecord(cf, db))

		r.Get("/network/ips", handler.GetLocalIPs())

		r.Get("/dnspod/zones", handler.DNSPodListZones(db))
		r.Get("/dnspod/records/{domain}", handler.DNSPodListRecords(db))
		r.Post("/dnspod/records/{domain}", handler.DNSPodCreateRecord(db))
		r.Put("/dnspod/records/{domain}/{recordID}", handler.DNSPodModifyRecord(db))
		r.Delete("/dnspod/records/{domain}/{recordID}", handler.DNSPodDeleteRecord(db))
		r.Put("/dnspod/records/{domain}/{recordID}/status", handler.DNSPodToggleRecord(db))

		r.Get("/edgeone/zones", handler.EdgeOneListZones(db))
		r.Get("/edgeone/dns/{zoneID}", handler.EdgeOneListDnsRecords(db))
		r.Post("/edgeone/dns/{zoneID}", handler.EdgeOneCreateDnsRecord(db))
		r.Put("/edgeone/dns/{zoneID}/status", handler.EdgeOneToggleDnsRecord(db))
		r.Put("/edgeone/dns/{zoneID}/{recordID}", handler.EdgeOneUpdateDnsRecord(db))
		r.Delete("/edgeone/dns/{zoneID}", handler.EdgeOneDeleteDnsRecords(db))
		r.Get("/edgeone/domains/{zoneID}", handler.EdgeOneListAccelDomains(db))
		r.Get("/edgeone/domains-raw/{zoneID}", handler.EdgeOneListAccelDomainsRaw(db))
		r.Post("/edgeone/domains/{zoneID}", handler.EdgeOneCreateAccelDomain(db))
		r.Delete("/edgeone/domains/{zoneID}", handler.EdgeOneDeleteAccelDomains(db))
		r.Put("/edgeone/domains/{zoneID}/toggle", handler.EdgeOneToggleAccelDomain(db))
		r.Put("/edgeone/domains/{zoneID}/{domainID}", handler.EdgeOneUpdateAccelDomain(db))
		r.Post("/edgeone/cname/{zoneID}", handler.EdgeOneAddCname(db))
		r.Get("/edgeone/nameservers/{zoneID}", handler.EdgeOneCheckNameservers(db))
		r.Post("/edgeone/dns-to-domain/{zoneID}", handler.EdgeOneCreateAccelDomainFromDns(db))
		r.Put("/edgeone/access/{zoneID}", handler.EdgeOneSwitchAccess(db))

		r.Get("/tunnels", handler.ListTunnels(cf))
		r.Post("/tunnels", handler.CreateTunnel(cf, db))
		r.Get("/tunnels/{id}", handler.GetTunnel(cf))
		r.Patch("/tunnels/{id}", handler.RenameTunnel(cf, db))
		r.Delete("/tunnels/{id}", handler.DeleteTunnel(cf, db))
		r.Get("/tunnels/{id}/token", handler.GetTunnelToken(cf))
		r.Post("/tunnels/{id}/rotate-token", handler.RotateTunnelToken(cf, db))

		r.Get("/tunnels/{id}/routes", handler.ListRoutes(cf))
		r.Post("/tunnels/{id}/routes", handler.CreateRoute(cf, db))
		r.Put("/tunnels/{id}/routes/{index}", handler.UpdateRoute(cf, db))
		r.Delete("/tunnels/{id}/routes/{index}", handler.DeleteRoute(cf, db))

		r.Get("/logs", handler.ListLogs(db))
		r.Delete("/logs", handler.ClearLogs(db))

		r.Get("/auto-update", handler.GetAutoUpdateConfig(autoUpdateSvc))
		r.Get("/auto-update/records", handler.ListAutoUpdateRecords(db, cf))
		r.Get("/auto-update/history", handler.ListAutoUpdateHistory(db))
		r.Delete("/auto-update/history", handler.ClearAutoUpdateHistory(db))
		r.Put("/auto-update", handler.PutAutoUpdateConfig(db, autoUpdateSvc))
		r.Post("/auto-update/run", handler.RunAutoUpdateNow(autoUpdateSvc))

		// 节点管理
		r.Post("/nodes/report", handler.NodeReport(db))
		r.Post("/nodes/self-delete", handler.NodeSelfDelete(db))
		r.Get("/nodes", handler.ListNodes(db))
		r.Delete("/nodes/{id}", handler.DeleteNode(db))
		r.Put("/nodes/{id}", handler.UpdateNode(db))
		r.Get("/nodes/{id}/history", handler.NodeHistory(db))
		r.Delete("/nodes/{id}/history", handler.ClearNodeHistory(db))
		r.Get("/nodes/script", handler.GetNodeScript(db))
	})

	addr := ":9080"
	log.Printf("Tunnel Manager 启动在 %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
