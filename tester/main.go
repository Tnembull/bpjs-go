package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Tnembull/bpjs-go"
	"github.com/Tnembull/bpjs-go/vclaim"
)

//go:embed index.html
var indexHTML []byte

type TestRequest struct {
	ConsumerID string            `json:"consumer_id"`
	SecretKey  string            `json:"secret_key"`
	UserKey    string            `json:"user_key"`
	BaseURL    string            `json:"base_url"`
	Service    string            `json:"service"` // vclaim, antrean, aplicares, pcare
	Action     string            `json:"action"`
	Params     map[string]string `json:"params"`
}

type TestResponse struct {
	Success      bool        `json:"success"`
	LatencyMs    int64       `json:"latency_ms"`
	Timestamp    string      `json:"timestamp"`
	HTTPStatus   int         `json:"http_status,omitempty"`
	BPJSCode     string      `json:"bpjs_code,omitempty"`
	BPJSMessage  string      `json:"bpjs_message,omitempty"`
	Data         interface{} `json:"data,omitempty"`
	RawError     string      `json:"raw_error,omitempty"`
	RequestInfo  RequestMeta `json:"request_info"`
}

type RequestMeta struct {
	Service   string `json:"service"`
	Action    string `json:"action"`
	BaseURL   string `json:"base_url"`
	ConsID    string `json:"cons_id"`
	Timestamp string `json:"timestamp"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	// Serve Frontend Web UI
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})

	// API Handler for Testing
	mux.HandleFunc("/api/test", handleAPITest)

	// API Handler for Health Check
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"version": bpjs.Version,
		})
	})

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	go func() {
		fmt.Println("================================================================")
		fmt.Println("  🏥 BPJS-GO SDK Testing Playground & Web Dashboard")
		fmt.Println("================================================================")
		fmt.Printf("  🚀 Server berjalan di: http://localhost:%s\n", port)
		fmt.Println("  💡 Buka browser Anda untuk mencoba kredensial Staging / Prod")
		fmt.Println("  🛑 Tekan Ctrl+C untuk menghentikan server")
		fmt.Println("================================================================")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nMematikan server playground...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}
	fmt.Println("Server playground berhasil dimatikan.")
}

func handleAPITest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req TestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(TestResponse{
			Success:  false,
			RawError: fmt.Sprintf("Invalid JSON body: %v", err),
		})
		return
	}

	if req.ConsumerID == "" || req.SecretKey == "" || req.UserKey == "" || req.BaseURL == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(TestResponse{
			Success:  false,
			RawError: "Consumer ID, Secret Key, User Key, dan Base URL wajib diisi",
		})
		return
	}

	// Initialize BPJS client
	client, err := bpjs.New(
		bpjs.Config{
			ConsumerID: req.ConsumerID,
			SecretKey:  req.SecretKey,
			UserKey:    req.UserKey,
			BaseURL:    req.BaseURL,
			Timeout:    25 * time.Second,
		},
		bpjs.WithRetry(2, 300*time.Millisecond, 1*time.Second),
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(TestResponse{
			Success:  false,
			RawError: fmt.Sprintf("Gagal inisialisasi client BPJS: %v", err),
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	startTime := time.Now()
	data, bpjsCode, bpjsMsg, execErr := executeAction(ctx, client, req)
	duration := time.Since(startTime).Milliseconds()

	response := TestResponse{
		Success:     execErr == nil,
		LatencyMs:   duration,
		Timestamp:   time.Now().Format("2006-01-02 15:04:05 MST"),
		BPJSCode:    bpjsCode,
		BPJSMessage: bpjsMsg,
		Data:        data,
		RequestInfo: RequestMeta{
			Service:   req.Service,
			Action:    req.Action,
			BaseURL:   req.BaseURL,
			ConsID:    req.ConsumerID,
			Timestamp: strconv.FormatInt(time.Now().Unix(), 10),
		},
	}

	if execErr != nil {
		response.RawError = execErr.Error()
		if apiErr, ok := execErr.(*bpjs.APIError); ok {
			response.HTTPStatus = apiErr.StatusCode
			response.BPJSCode = apiErr.Code
			response.BPJSMessage = apiErr.Message
		}
	} else if response.BPJSCode == "" {
		response.BPJSCode = "200"
		response.BPJSMessage = "OK / Sukses"
	}

	json.NewEncoder(w).Encode(response)
}

func executeAction(ctx context.Context, client *bpjs.Client, req TestRequest) (interface{}, string, string, error) {
	p := req.Params
	if p == nil {
		p = make(map[string]string)
	}

	switch strings.ToLower(req.Service) {
	case "vclaim":
		return executeVClaim(ctx, client, req.Action, p)
	case "antrean":
		return executeAntrean(ctx, client, req.Action, p)
	case "aplicares":
		return executeAplicares(ctx, client, req.Action, p)
	case "pcare":
		return executePCare(ctx, client, req.Action, p)
	default:
		return nil, "", "", fmt.Errorf("service tidak dikenal: %s (pilih: vclaim, antrean, aplicares, atau pcare)", req.Service)
	}
}

func executeVClaim(ctx context.Context, client *bpjs.Client, action string, p map[string]string) (interface{}, string, string, error) {
	today := time.Now().Format("2006-01-02")
	tgl := p["tgl"]
	if tgl == "" {
		tgl = today
	}

	switch action {
	case "peserta_nik":
		nik := p["nik"]
		if nik == "" {
			return nil, "", "", fmt.Errorf("param 'nik' wajib diisi")
		}
		res, err := client.VClaim.Peserta.ByNIK(ctx, nik, tgl)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "peserta_nokartu":
		nokartu := p["nokartu"]
		if nokartu == "" {
			return nil, "", "", fmt.Errorf("param 'nokartu' wajib diisi")
		}
		res, err := client.VClaim.Peserta.ByNoKartu(ctx, nokartu, tgl)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "referensi_diagnosa":
		query := p["query"]
		if query == "" {
			query = "A01"
		}
		res, err := client.VClaim.Referensi.Diagnosa(ctx, query)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "referensi_poli":
		query := p["query"]
		if query == "" {
			query = "INT"
		}
		res, err := client.VClaim.Referensi.Poli(ctx, query)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "referensi_faskes":
		nama := p["nama"]
		if nama == "" {
			nama = "Siloam"
		}
		jenis := p["jenis"]
		if jenis == "" {
			jenis = "2" // RS
		}
		res, err := client.VClaim.Referensi.Faskes(ctx, nama, jenis)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "referensi_dokter":
		query := p["query"]
		if query == "" {
			query = "INT"
		}
		// DokterDPJP(ctx, jnsPelayanan="2", tglPelayanan=today, kodeSpesialis=query)
		res, err := client.VClaim.Referensi.DokterDPJP(ctx, "2", tgl, query)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "referensi_propinsi":
		res, err := client.VClaim.Referensi.Propinsi(ctx)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "sep_detail":
		nosep := p["nosep"]
		if nosep == "" {
			return nil, "", "", fmt.Errorf("param 'nosep' wajib diisi")
		}
		res, err := client.VClaim.SEP.Detail(ctx, nosep)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "rujukan_norujukan":
		norujukan := p["norujukan"]
		if norujukan == "" {
			return nil, "", "", fmt.Errorf("param 'norujukan' wajib diisi")
		}
		isRS := p["is_rs"] == "true" || p["is_rs"] == "1"
		res, err := client.VClaim.Rujukan.ByNoRujukan(ctx, norujukan, isRS)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "rujukan_nokartu":
		nokartu := p["nokartu"]
		if nokartu == "" {
			return nil, "", "", fmt.Errorf("param 'nokartu' wajib diisi")
		}
		isRS := p["is_rs"] == "true" || p["is_rs"] == "1"
		res, err := client.VClaim.Rujukan.ByNoKartu(ctx, nokartu, isRS)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "monitoring_kunjungan":
		jenis := p["jenis"]
		if jenis == "" {
			jenis = "2" // Rawat Jalan
		}
		res, err := client.VClaim.Monitoring.DataKunjungan(ctx, tgl, jenis)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "monitoring_klaim":
		jenis := p["jenis"]
		if jenis == "" {
			jenis = "2"
		}
		status := p["status"]
		if status == "" {
			status = "1"
		}
		res, err := client.VClaim.Monitoring.DataKlaim(ctx, tgl, jenis, status)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "sep_create_dummy":
		req := vclaim.SEPRequest{
			NoKartu:      p["nokartu"],
			TglSep:       tgl,
			PpkPelayanan: p["ppk_pelayanan"],
			JnsPelayanan: "2",
			KlsRawat: vclaim.KlsRawatReq{
				KlsRawatHak: "3",
			},
			NoMR: p["nomr"],
			Rujukan: vclaim.RujukanReq{
				AsalRujukan: "1",
				TglRujukan:  tgl,
				NoRujukan:   p["norujukan"],
				PpkRujukan:  p["ppk_rujukan"],
			},
			Catatan:  "Test Bridging Playground",
			DiagAwal: p["diagnosa"],
			Poli: vclaim.PoliReq{
				Tujuan:    p["poli"],
				Eksekutif: "0",
			},
			User: "Testing Playground",
		}
		res, err := client.VClaim.SEP.Create(ctx, req)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	default:
		return nil, "", "", fmt.Errorf("unknown action for VClaim: %s", action)
	}
}

func executeAntrean(ctx context.Context, client *bpjs.Client, action string, p map[string]string) (interface{}, string, string, error) {
	today := time.Now().Format("2006-01-02")
	tgl := p["tgl"]
	if tgl == "" {
		tgl = today
	}

	switch action {
	case "status_antrean":
		kodePoli := p["kodepoli"]
		if kodePoli == "" {
			kodePoli = "INT"
		}
		kodeDokter := p["kodedokter"]
		if kodeDokter == "" {
			kodeDokter = "12345"
		}
		jamPraktek := p["jampraktek"]
		if jamPraktek == "" {
			jamPraktek = "08:00-12:00"
		}
		res, err := client.Antrean.Antrean.Status(ctx, kodePoli, kodeDokter, tgl, jamPraktek)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "sisa_antrean":
		kodeBooking := p["kodebooking"]
		if kodeBooking == "" {
			return nil, "", "", fmt.Errorf("param 'kodebooking' wajib diisi")
		}
		res, err := client.Antrean.Antrean.Sisa(ctx, kodeBooking)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	default:
		return nil, "", "", fmt.Errorf("unknown action for Antrean: %s", action)
	}
}

func executeAplicares(ctx context.Context, client *bpjs.Client, action string, p map[string]string) (interface{}, string, string, error) {
	switch action {
	case "referensi_kamar":
		res, err := client.Aplicares.Kamar.Referensi(ctx)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "ketersediaan_kamar":
		kodePpk := p["kodeppk"]
		if kodePpk == "" {
			return nil, "", "", fmt.Errorf("param 'kodeppk' wajib diisi")
		}
		start := 1
		limit := 10
		if s, err := strconv.Atoi(p["start"]); err == nil && s > 0 {
			start = s
		}
		if l, err := strconv.Atoi(p["limit"]); err == nil && l > 0 {
			limit = l
		}
		res, err := client.Aplicares.Kamar.List(ctx, kodePpk, start, limit)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	default:
		return nil, "", "", fmt.Errorf("unknown action for Aplicares: %s", action)
	}
}

func executePCare(ctx context.Context, client *bpjs.Client, action string, p map[string]string) (interface{}, string, string, error) {
	switch action {
	case "peserta_nokartu":
		nokartu := p["nokartu"]
		if nokartu == "" {
			return nil, "", "", fmt.Errorf("param 'nokartu' wajib diisi")
		}
		res, err := client.PCare.Peserta.ByNoKartu(ctx, nokartu)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "referensi_diagnosa":
		query := p["query"]
		if query == "" {
			query = "A01"
		}
		res, err := client.PCare.Referensi.Diagnosa(ctx, query, 0, 15)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "referensi_poli":
		res, err := client.PCare.Referensi.Poli(ctx, 0, 15)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	case "referensi_dokter":
		res, err := client.PCare.Referensi.Dokter(ctx)
		if err != nil {
			return nil, "", "", err
		}
		return res, "", "", nil

	default:
		return nil, "", "", fmt.Errorf("unknown action for PCare: %s", action)
	}
}
