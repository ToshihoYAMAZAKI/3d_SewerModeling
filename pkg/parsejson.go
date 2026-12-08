package pkg

import (
	"encoding/json"
	"log"
)

// GeoJSON is Convert JSON to Go struct
type GeoJSON struct {
	Type       string `json:"type"`
	Properties struct {
		No    string  `json:"NO"`
		CompY string  `json:"SHUNKOU_NE"`
		CSect string  `json:"DANMEN"`
		Mate  string  `json:"ZAI"`
		InnW  float64 `json:"NAIHOU_HAB"`
		InnH  float64 `json:"NAIHOU_TAK"`
		OutW  float64 `json:"GAIHOU_HAB"`
		OutH  float64 `json:"GAIHOU_TAK"`
		UpElv float64 `json:"KO1"`
		DnElv float64 `json:"KO2"`
		Thick float64 `json:"KANATSU"`
	} `json:"properties"`
	Geometry struct {
		Type        string      `json:"type"`
		Coordinates [][]float64 `json:"coordinates"`
	} `json:"geometry"`
}

// ParseJSON はGeoJSONデータの読み込み処理をする
func ParseJSON(jStr string) (num, danmen, zaimate, year string, naiW, naiH, gaiW, gaiH, joryuelv, karyuelv, kanatsu float64, cords [][]float64) {

	// GeoJson構造体の変数stcDataを宣言
	var stcData GeoJSON

	// エラー処理のためjsonStrを[]byte型に変換？
	// Unmarshalで[]byte型で受け取ったJSON形式のファイルをポインタに保存
	if err := json.Unmarshal([]byte(jStr), &stcData); err != nil {
		log.Println(err)
	}

	// pj := &stcData
	// log.Printf("pointerJSON:%p\n", pj)
	// log.Println("stcData", unsafe.Sizeof(stcData))

	num = stcData.Properties.No
	year = stcData.Properties.CompY
	danmen = stcData.Properties.CSect
	zaimate = stcData.Properties.Mate
	naiW = stcData.Properties.InnW
	naiH = stcData.Properties.InnH
	gaiW = stcData.Properties.OutW
	gaiH = stcData.Properties.OutH
	joryuelv = stcData.Properties.UpElv
	karyuelv = stcData.Properties.DnElv
	kanatsu = stcData.Properties.Thick
	// nullの場合は0になる
	cords = stcData.Geometry.Coordinates

	return num, danmen, zaimate, year, naiW, naiH, gaiW, gaiH, joryuelv, karyuelv, kanatsu, cords
}
