package vclaim

// --- Peserta Models ---

// Peserta represents BPJS participant data.
type Peserta struct {
	NoKartu       string        `json:"noKartu"`
	Nama          string        `json:"nama"`
	NIK           string        `json:"nik"`
	NoMR          string        `json:"noMr"`
	Pisa          string        `json:"pisa"`
	Sex           string        `json:"sex"`
	TglLahir      string        `json:"tglLahir"`
	TglCetakKartu string        `json:"tglCetakKartu"`
	TglTAT        string        `json:"tglTAT"`
	TglTMT        string        `json:"tglTMT"`
	Umur          Umur          `json:"umur"`
	StatusPeserta StatusPeserta `json:"statusPeserta"`
	JenisPeserta  JenisPeserta  `json:"jenisPeserta"`
	HakKelas      HakKelas      `json:"hakKelas"`
	ProvUmum      ProvUmum      `json:"provUmum"`
	Informasi     Informasi     `json:"informasi"`
	COB           COB           `json:"cob"`
}

// Umur represents participant age breakdown.
type Umur struct {
	UmurSekarang      string `json:"umurSekarang"`
	UmurSaatPelayanan string `json:"umurSaatPelayanan"`
}

// StatusPeserta represents membership status.
type StatusPeserta struct {
	Kode       string `json:"kode"`
	Keterangan string `json:"keterangan"`
}

// JenisPeserta represents participant classification.
type JenisPeserta struct {
	Kode       string `json:"kode"`
	Keterangan string `json:"keterangan"`
}

// HakKelas represents healthcare class entitlement.
type HakKelas struct {
	Kode       string `json:"kode"`
	Keterangan string `json:"keterangan"`
}

// ProvUmum represents primary healthcare facility.
type ProvUmum struct {
	KdProvider string `json:"kdProvider"`
	NmProvider string `json:"nmProvider"`
}

// Informasi represents additional participant information.
type Informasi struct {
	Dinsos      string `json:"dinsos"`
	NoSKTM      string `json:"noSKTM"`
	ProlanisPRB string `json:"prolanisPRB"`
}

// COB represents coordination of benefits data.
type COB struct {
	NoAsuransi string `json:"noAsuransi"`
	NmAsuransi string `json:"nmAsuransi"`
	TglTAT     string `json:"tglTAT"`
	TglTMT     string `json:"tglTMT"`
}

// PesertaResponse represents response payload for Peserta queries.
type PesertaResponse struct {
	Peserta Peserta `json:"peserta"`
}

// --- SEP Models ---

// SEPRequest represents the request payload to create a new SEP (Surat Eligibilitas Peserta).
type SEPRequest struct {
	NoKartu       string      `json:"noKartu"`
	TglSep        string      `json:"tglSep"`
	PpkPelayanan  string      `json:"ppkPelayanan"`
	JnsPelayanan  string      `json:"jnsPelayanan"` // 1: Inap, 2: Jalan
	KlsRawat      KlsRawatReq `json:"klsRawat"`
	NoMR          string      `json:"noMR"`
	Rujukan       RujukanReq  `json:"rujukan"`
	Catatan       string      `json:"catatan"`
	DiagAwal      string      `json:"diagAwal"`
	Poli          PoliReq     `json:"poli"`
	Cob           CobReq      `json:"cob"`
	Katarak       KatarakReq  `json:"katarak"`
	Jaminan       JaminanReq  `json:"jaminan"`
	TujuanKunj    string      `json:"tujuanKunj"`    // 0: Normal, 1: Prosedur, 2: Konsul
	FlagProcedure string      `json:"flagProcedure"` // 0: Berkelanjutan, 1: Tidak berkelanjutan
	KdPenunjang   string      `json:"kdPenunjang"`   // 1-12 (Lab, Rad, etc.)
	AssesmentPel  string      `json:"assesmentPel"`  // 1: Poli spesialis tdk tersedia, 2: Jadwal spesialis, etc.
	Skdp          SkdpReq     `json:"skdp"`
	DpjpLayan     string      `json:"dpjpLayan"`
	NoTelp        string      `json:"noTelp"`
	User          string      `json:"user"`
}

type KlsRawatReq struct {
	KlsRawatHak     string `json:"klsRawatHak"`
	KlsRawatNaik    string `json:"klsRawatNaik"`
	Pembiayaan      string `json:"pembiayaan"`
	PenanggungJawab string `json:"penanggungJawab"`
}

type RujukanReq struct {
	AsalRujukan string `json:"asalRujukan"` // 1: Faskes 1, 2: Faskes 2 (RS)
	TglRujukan  string `json:"tglRujukan"`
	NoRujukan   string `json:"noRujukan"`
	PpkRujukan  string `json:"ppkRujukan"`
}

type PoliReq struct {
	Tujuan    string `json:"tujuan"`
	Eksekutif string `json:"eksekutif"` // 0: Reguler, 1: Eksekutif
}

type CobReq struct {
	Cob string `json:"cob"` // 0: Tidak, 1: Ya
}

type KatarakReq struct {
	Katarak string `json:"katarak"` // 0: Tidak, 1: Ya
}

type JaminanReq struct {
	LakaLantas  string        `json:"lakaLantas"` // 0: Bukan laka, 1: Laka lantas PT JR, 2: Laka tdk dijamin, 3: Laka kerja
	Penjamin    PenjaminReq   `json:"penjamin"`
	TglKejadian string        `json:"tglKejadian"`
	Keterangan  string        `json:"keterangan"`
	Suplesi     SuplesiReq    `json:"suplesi"`
	LokasiLaka  LokasiLakaReq `json:"lokasiLaka"`
}

type PenjaminReq struct {
	TglKejadian  string `json:"tglKejadian"`
	Keterangan   string `json:"keterangan"`
	Suplesi      string `json:"suplesi"`
	NoSepSuplesi string `json:"noSepSuplesi"`
	KdPropinsi   string `json:"kdPropinsi"`
	KdKabupaten  string `json:"kdKabupaten"`
	KdKecamatan  string `json:"kdKecamatan"`
}

type SuplesiReq struct {
	Suplesi      string `json:"suplesi"`
	NoSepSuplesi string `json:"noSepSuplesi"`
	LokasiLaka   string `json:"lokasiLaka"`
}

type LokasiLakaReq struct {
	KdPropinsi  string `json:"kdPropinsi"`
	KdKabupaten string `json:"kdKabupaten"`
	KdKecamatan string `json:"kdKecamatan"`
}

type SkdpReq struct {
	NoSurat  string `json:"noSurat"`
	KodeDPJP string `json:"kodeDPJP"`
}

// SEPResponse represents response data after SEP creation or detail lookup.
type SEPResponse struct {
	Sep SepDetail `json:"sep"`
}

// SepDetail represents detailed SEP record.
type SepDetail struct {
	NoSep              string        `json:"noSep"`
	TglSep             string        `json:"tglSep"`
	JnsPelayanan       string        `json:"jnsPelayanan"`
	KelasRawat         string        `json:"kelasRawat"`
	Diagnosa           string        `json:"diagnosa"`
	NoRujukan          string        `json:"noRujukan"`
	Poli               string        `json:"poli"`
	PoliEksekutif      string        `json:"poliEksekutif"`
	Catatan            string        `json:"catatan"`
	Penjamin           string        `json:"penjamin"`
	Peserta            Peserta       `json:"peserta"`
	Informasi          InformasiSEP  `json:"informasi"`
	KdStatusKecelakaan string        `json:"kdStatusKecelakaan"`
	NmstatusKecelakaan string        `json:"nmstatusKecelakaan"`
	Dpjp               DpjpDetail    `json:"dpjp"`
	Kontrol            KontrolDetail `json:"kontrol"`
}

type InformasiSEP struct {
	Dinsos      string `json:"dinsos"`
	NoSKTM      string `json:"noSKTM"`
	ProlanisPRB string `json:"prolanisPRB"`
}

type DpjpDetail struct {
	KdDPJP string `json:"kdDPJP"`
	NmDPJP string `json:"nmDPJP"`
}

type KontrolDetail struct {
	NoSurat  string `json:"noSurat"`
	KdDokter string `json:"kdDokter"`
	NmDokter string `json:"nmDokter"`
}

// SEPUpdateRequest represents payload for updating an existing SEP.
type SEPUpdateRequest struct {
	NoSep     string      `json:"noSep"`
	KlsRawat  KlsRawatReq `json:"klsRawat"`
	NoMR      string      `json:"noMR"`
	Catatan   string      `json:"catatan"`
	DiagAwal  string      `json:"diagAwal"`
	Poli      PoliReq     `json:"poli"`
	Cob       CobReq      `json:"cob"`
	Katarak   KatarakReq  `json:"katarak"`
	Jaminan   JaminanReq  `json:"jaminan"`
	DpjpLayan string      `json:"dpjpLayan"`
	NoTelp    string      `json:"noTelp"`
	User      string      `json:"user"`
}

// SEPDeleteRequest represents payload to delete an SEP.
type SEPDeleteRequest struct {
	NoSep string `json:"noSep"`
	User  string `json:"user"`
}

// --- Rujukan Models ---

// Rujukan represents a single referral record.
type Rujukan struct {
	NoKunjungan  string         `json:"noKunjungan"`
	TglKunjungan string         `json:"tglKunjungan"`
	ProvPerujuk  ProvPerujuk    `json:"provPerujuk"`
	Peserta      Peserta        `json:"peserta"`
	Diagnosa     DiagnosaRujuk  `json:"diagnosa"`
	Keluhan      string         `json:"keluhan"`
	PoliRujukan  PoliRujukan    `json:"poliRujukan"`
	Pelayanan    PelayananRujuk `json:"pelayanan"`
}

type ProvPerujuk struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

type DiagnosaRujuk struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

type PoliRujukan struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

type PelayananRujuk struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

// RujukanResponse wraps a single rujukan response.
type RujukanResponse struct {
	Rujukan Rujukan `json:"rujukan"`
}

// RujukanListResponse wraps a list of rujukan records.
type RujukanListResponse struct {
	Rujukan []Rujukan `json:"rujukan"`
}

// JumlahSEPResponse represents number of SEP created for a rujukan.
type JumlahSEPResponse struct {
	JumlahSEP string `json:"jumlahSEP"`
}

// --- Monitoring Models ---

// MonitoringKunjungan represents visit monitoring data.
type MonitoringKunjungan struct {
	NoSep        string `json:"noSep"`
	TglSep       string `json:"tglSep"`
	TglPlgSep    string `json:"tglPlgSep"`
	JnsPelayanan string `json:"jnsPelayanan"`
	NoKartu      string `json:"noKartu"`
	Nama         string `json:"nama"`
	Poli         string `json:"poli"`
	Diagnosa     string `json:"diagnosa"`
	NoRujukan    string `json:"noRujukan"`
}

// MonitoringKlaim represents claim monitoring data.
type MonitoringKlaim struct {
	Inacbg    InacbgDetail `json:"inacbg"`
	Biaya     BiayaDetail  `json:"biaya"`
	NoSep     string       `json:"noSEP"`
	NoFPK     string       `json:"noFPK"`
	TglSep    string       `json:"tglSep"`
	TglPulang string       `json:"tglPulang"`
	Status    string       `json:"status"`
}

type InacbgDetail struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

type BiayaDetail struct {
	BiayaPengajuan   string `json:"biayaPengajuan"`
	BiayaSetujui     string `json:"biayaSetujui"`
	BiayaTarifGruper string `json:"biayaTarifGruper"`
	BiayaTarifRS     string `json:"biayaTarifRS"`
	BiayaTopup       string `json:"biayaTopup"`
}

// MonitoringHistori represents patient service history.
type MonitoringHistori struct {
	NoSep        string `json:"noSep"`
	TglSep       string `json:"tglSep"`
	TglPlgSep    string `json:"tglPlgSep"`
	JnsPelayanan string `json:"jnsPelayanan"`
	NoKartu      string `json:"noKartu"`
	NamaPeserta  string `json:"namaPeserta"`
	Poli         string `json:"poli"`
	Diagnosa     string `json:"diagnosa"`
	NoRujukan    string `json:"noRujukan"`
	PpkPelayanan string `json:"ppkPelayanan"`
}

// --- Referensi Models ---

// ReferensiDiagnosa represents ICD-10 diagnosis reference.
type ReferensiDiagnosa struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

// ReferensiPoli represents clinic/polyclinic reference.
type ReferensiPoli struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

// ReferensiFaskes represents healthcare facility reference.
type ReferensiFaskes struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

// ReferensiDokter represents doctor / DPJP reference.
type ReferensiDokter struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

// ReferensiWilayah represents province/district/subdistrict reference.
type ReferensiWilayah struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

// ReferensiRuangRawat represents hospital ward reference.
type ReferensiRuangRawat struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

// ReferensiKelasRawat represents class reference.
type ReferensiKelasRawat struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

// ReferensiCaraKeluar represents discharge reason reference.
type ReferensiCaraKeluar struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

// ReferensiPascaPulang represents post-discharge reference.
type ReferensiPascaPulang struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}
