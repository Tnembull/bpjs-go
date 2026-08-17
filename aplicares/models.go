package aplicares

// Kamar represents bed availability data in Aplicares.
type Kamar struct {
	KodeKelas          string `json:"kodekelas"`
	KodeRuang          string `json:"koderuang"`
	NamaRuang          string `json:"namaruang"`
	Kapasitas          int    `json:"kapasitas"`
	Tersedia           int    `json:"tersedia"`
	TersediaPria       int    `json:"tersediapria"`
	TersediaWanita     int    `json:"tersediawanita"`
	TersediaPriaWanita int    `json:"tersediapriawanita"`
}

// KamarRequest represents payload to create or update bed availability.
type KamarRequest struct {
	KodeKelas          string `json:"kodekelas"`
	KodeRuang          string `json:"koderuang"`
	NamaRuang          string `json:"namaruang"`
	Kapasitas          int    `json:"kapasitas"`
	Tersedia           int    `json:"tersedia"`
	TersediaPria       int    `json:"tersediapria"`
	TersediaWanita     int    `json:"tersediawanita"`
	TersediaPriaWanita int    `json:"tersediapriawanita"`
}

// KamarDeleteRequest represents payload to delete a room in Aplicares.
type KamarDeleteRequest struct {
	KodeKelas string `json:"kodekelas"`
	KodeRuang string `json:"koderuang"`
}

// ReferensiKamar represents reference class codes for bed management.
type ReferensiKamar struct {
	KodeKelas string `json:"kodekelas"`
	NamaKelas string `json:"namakelas"`
}
