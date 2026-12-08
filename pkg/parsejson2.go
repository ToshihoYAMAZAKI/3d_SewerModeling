package pkg

import (
	"encoding/json"
	"log"
)

// GeoJSON is Convert JSON to Go struct
type GeoJSON2 struct {
	Type       string `json:"type"`
	Properties struct {
		No    string  `json:"NO"`
		Kata  string  `json:"KATASHIKI"`
		Mate  string  `json:"ZAI"`
		Jiban float64 `json:"JIBANKO"`
		S_Ori float64 `json:"SWP_ORI"`
		DnElv float64 `json:"KO2"`
	} `json:"properties"`
	Geometry struct {
		Type        string    `json:"type"`
		Coordinates []float64 `json:"coordinates"`
	} `json:"geometry"`
}

// ParseJSON はGeoJSONデータの読み込み処理をする
func ParseJSON2(jStr string) (num, katashiki, zaimate string, jibanko, karyuelv float64, cords []float64) {

	// GeoJson構造体の変数stcDataを宣言
	var stcData GeoJSON2

	// エラー処理のためjsonStrを[]byte型に変換？
	// Unmarshalで[]byte型で受け取ったJSON形式のファイルをポインタに保存
	if err := json.Unmarshal([]byte(jStr), &stcData); err != nil {
		log.Println(err)
	}

	// pj := &stcData
	// log.Printf("pointerJSON:%p\n", pj)
	// log.Println("stcData", unsafe.Sizeof(stcData))

	num = stcData.Properties.No
	katashiki = stcData.Properties.Kata
	zaimate = stcData.Properties.Mate
	jibanko = stcData.Properties.Jiban
	karyuelv = stcData.Properties.DnElv
	// nullの場合は0になる
	cords = stcData.Geometry.Coordinates

	return num, katashiki, zaimate, jibanko, karyuelv, cords
}
