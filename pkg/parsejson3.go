package pkg

import (
	"encoding/json"
	"log"
)

// GeoJSON is Convert JSON to Go struct
type GeoJSON3 struct {
	Type       string `json:"type"`
	Properties struct {
		No      string  `json:"NO"`
		Equip   string  `json:"EQUIP"`
		Width   float64 `json:"WIDTH"`
		Height  float64 `json:"HEIGHT"`
		Jibanko float64 `json:"JIBANKO"`
		Bottom  float64 `json:"BOTTOM"`
	} `json:"properties"`
	Geometry struct {
		Type        string      `json:"type"`
		Coordinates [][]float64 `json:"coordinates"`
	} `json:"geometry"`
}

// ParseJSON はGeoJSONデータの読み込み処理をする
func ParseJSON3(jStr string) (num string, width, height, jibanko, bottom float64, cords [][]float64) {

	// GeoJson構造体の変数stcDataを宣言
	var stcData GeoJSON3

	// エラー処理のためjsonStrを[]byte型に変換？
	// Unmarshalで[]byte型で受け取ったJSON形式のファイルをポインタに保存
	if err := json.Unmarshal([]byte(jStr), &stcData); err != nil {
		log.Println(err)
	}

	// pj := &stcData
	// log.Printf("pointerJSON:%p\n", pj)
	// log.Println("stcData", unsafe.Sizeof(stcData))

	num = stcData.Properties.No
	width = stcData.Properties.Width
	height = stcData.Properties.Height
	jibanko = stcData.Properties.Jibanko
	bottom = stcData.Properties.Bottom
	// nullの場合は0になる
	cords = stcData.Geometry.Coordinates

	return num, width, height, jibanko, bottom, cords
}
