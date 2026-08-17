package pcare

// Peserta represents PCare (FKTP) participant data.
type Peserta struct {
	NoKartu         string `json:"noKartu"`
	Nama            string `json:"nama"`
	NIK             string `json:"nik"`
	Sex             string `json:"sex"`
	TglLahir        string `json:"tglLahir"`
	TglMulaiAktif   string `json:"tglMulaiAktif"`
	TglAkhirBerlaku string `json:"tglAkhirBerlaku"`
	NoKunjungan     string `json:"noKunjungan"`
	NoHP            string `json:"noHP"`
	NoMR            string `json:"noMR"`
	Pisa            string `json:"pisa"`
	StatusPeserta   string `json:"statusPeserta"`
	GolDarah        string `json:"golDarah"`
	KdProviderPst   string `json:"kdProviderPst"`
	KdProviderGigi  string `json:"kdProviderGigi"`
	JnsPeserta      string `json:"jnsPeserta"`
	JnsKelas        string `json:"jnsKelas"`
}

// PesertaResponse represents response for PCare peserta query.
type PesertaResponse struct {
	Peserta Peserta `json:"peserta"`
}

// PendaftaranRequest represents payload to register patient visit in PCare.
type PendaftaranRequest struct {
	KdProviderPeserta string `json:"kdProviderPeserta"`
	TglDaftar         string `json:"tglDaftar"`
	NoKartu           string `json:"noKartu"`
	KdPoli            string `json:"kdPoli"`
	Keluhan           string `json:"keluhan"`
	KunjSakit         bool   `json:"kunjSakit"`
	Sistole           int    `json:"sistole"`
	Diastole          int    `json:"diastole"`
	BeratBadan        int    `json:"beratBadan"`
	TinggiBadan       int    `json:"tinggiBadan"`
	RespRate          int    `json:"respRate"`
	HeartRate         int    `json:"heartRate"`
	LingkarPerut      int    `json:"lingkarPerut"`
	KdTkp             string `json:"kdTkp"` // 10: RJTP, 20: RITP, 50: Promotif
}

// PendaftaranResponse represents registration result.
type PendaftaranResponse struct {
	NoUrut string `json:"noUrut"`
}

// PelayananRequest represents medical encounter / service record in PCare.
type PelayananRequest struct {
	NoKunjungan    string `json:"noKunjungan"`
	NoKartu        string `json:"noKartu"`
	TglDaftar      string `json:"tglDaftar"`
	KdPoli         string `json:"kdPoli"`
	Keluhan        string `json:"keluhan"`
	KdSadar        string `json:"kdSadar"`
	Sistole        int    `json:"sistole"`
	Diastole       int    `json:"diastole"`
	BeratBadan     int    `json:"beratBadan"`
	TinggiBadan    int    `json:"tinggiBadan"`
	RespRate       int    `json:"respRate"`
	HeartRate      int    `json:"heartRate"`
	LingkarPerut   int    `json:"lingkarPerut"`
	KdStatusPulang string `json:"kdStatusPulang"`
	TglPulang      string `json:"tglPulang"`
	KdDokter       string `json:"kdDokter"`
	KdDiag1        string `json:"kdDiag1"`
	KdDiag2        string `json:"kdDiag2"`
	KdDiag3        string `json:"kdDiag3"`
	Catatan        string `json:"catatan"`
}

// PelayananResponse represents response after saving encounter.
type PelayananResponse struct {
	NoKunjungan string `json:"noKunjungan"`
}

// ReferensiDiagnosa represents PCare ICD-10 item.
type ReferensiDiagnosa struct {
	KdDiag  string `json:"kdDiag"`
	NmDiag  string `json:"nmDiag"`
	NonSpes bool   `json:"nonSpesialis"`
}

// ReferensiPoli represents PCare clinic room.
type ReferensiPoli struct {
	KdPoli    string `json:"kdPoli"`
	NmPoli    string `json:"nmPoli"`
	PoliSakit bool   `json:"poliSakit"`
}

// ReferensiDokter represents PCare doctor.
type ReferensiDokter struct {
	KdDokter string `json:"kdDokter"`
	NmDokter string `json:"nmDokter"`
}

// ReferensiTindakan represents medical procedure item in PCare.
type ReferensiTindakan struct {
	KdTindakan string `json:"kdTindakan"`
	NmTindakan string `json:"nmTindakan"`
	MaxTarif   int    `json:"maxTarif"`
}
