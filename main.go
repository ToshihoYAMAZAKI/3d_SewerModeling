package main

import (
	"bufio"
	"encoding/base64"
	"io"
	"log"
	"math"
	"myapp/pkg"
	"os"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/google/uuid"
)

// divegeomはGeoJSONファイルからデータがある行のみを抽出してファイルに書き出す
func divegeom(fn string) error {
	rfl, er := os.Open(fn)
	if er != nil {
		log.Fatal(er)
	}
	defer rfl.Close()

	if f, err := os.Stat("data"); os.IsNotExist(err) || !f.IsDir() {
		os.MkdirAll("data", os.ModePerm)
	} else {
		log.Println("存在します")
	}

	wfl, er := os.Create("data/pipe_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer wfl.Close()

	hfl, er := os.Create("data/manhole_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer hfl.Close()

	bfl, er := os.Create("data/box_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer bfl.Close()

	r := bufio.NewReader(rfl)
	w := bufio.NewWriter(wfl)
	h := bufio.NewWriter(hfl)
	b := bufio.NewWriter(bfl)

	for {
		row, er := r.ReadString('\n')
		if er != nil && er != io.EOF {
			log.Fatal(er)
		}
		if er == io.EOF && len(row) == 0 {
			break
		}
		if strings.Contains(row, "DANMEN") {
			_, er = w.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			// MultiLineStringをLineStringに置換する
			if strings.Contains(row, "[ [ [") {
				row = strings.Replace(row, "[ [ [", "[ [", 1)
				row = strings.Replace(row, "] ] ]", "] ]", 1)
			}
			w.Flush()
		}
		if strings.Contains(row, "KATASHIKI") {
			_, er = h.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			// MultiPointをPointに置換する
			if strings.Contains(row, "[ [") {
				row = strings.Replace(row, "[ [", "[", 1)
				row = strings.Replace(row, "] ]", "]", 1)
			}
			h.Flush()
		}
		if strings.Contains(row, "EQUIP") {
			_, er = b.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			b.Flush()
		}
	}
	if er != nil {
		log.Fatal(er)
	}
	return nil
}

// time2str現在時間を文字列に変換する
func time2str(t time.Time) string {
	// レシーバーtを、"YYYY-MM-DDTHH-MM-SSZZZZ"という形の文字列に変換する
	return t.Format("2006-01-02T15:04:05Z07:00")
}

// tude2strはint型配列の緯度経度を文字型配列に変換する
func tude2str(array [4]int) (result string) {
	strarry := make([]string, len(array))
	for i, num := range array {
		strarry[i] = strconv.Itoa(num)
	}
	result = strings.Join(strarry, ", ")
	return result
}

// mkuuidはbase64によるユニークなUUIDを生成する
func mkuuid() (idstr string) {
	uuid, er := uuid.NewRandom()
	if er != nil {
		panic(er)
	}
	str := base64.StdEncoding.EncodeToString(uuid[:])
	idstr = string([]rune(str)[:22])

	return idstr
}

// distVertsは２頂点間の距離を計算する
func distVerts(x1, y1, x2, y2 float64) (dist float64) {
	dist = math.Sqrt(math.Pow((x1-x2), 2) + math.Pow((y1-y2), 2))
	// log.Println("dist=", dist)
	return dist
}

// mkIfcPipeは下水道管渠のデータからIFCデータを作成する
func mkIfcPipe(fl *os.File, num, danmen, zaimate, year string, hash, pipenum int, lenlist, elvlist []float64, naiW, gaiW, kanatsu, joryuelv float64, cords [][]float64) (strhs, hsend int) {
	var pipehslist []string
	var prosetlist []string

	bs_id := mkuuid()
	storey := "#" + strconv.Itoa(hash+1) + " = IFCBUILDINGSTOREY('" + bs_id + "', #2, '" + num + "', $, $, #" + strconv.Itoa(hash+2) + ", $, '', .ELEMENT., 0);\n"
	fl.WriteString(storey)
	fl.WriteString("#" + strconv.Itoa(hash+2) + " = IFCLOCALPLACEMENT(#31, #" + strconv.Itoa(hash+3) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+3) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+4) + ", #" + strconv.Itoa(hash+5) + ", #" + strconv.Itoa(hash+6) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+4) + " = IFCCARTESIANPOINT((0., 0., 0.));\n")
	fl.WriteString("#" + strconv.Itoa(hash+5) + " = IFCDIRECTION((0., 0., 1.));\n")
	fl.WriteString("#" + strconv.Itoa(hash+6) + " = IFCDIRECTION((1., 0., 0.));\n")
	// stary = append(stary, "#"+strconv.Itoa(hash+1))
	strhs = hash + 1
	stlc := hash + 2
	hash = hash + 6
	// log.Println("stary: ", stary)
	for i := 0; i < pipenum; i++ {
		fs_id := mkuuid()
		fl.WriteString("#" + strconv.Itoa(hash+1) + " = IFCFLOWSEGMENT('" + fs_id + "', #2, $, $, $, #" + strconv.Itoa(hash+2) + ", #" + strconv.Itoa(hash+7) + ", $);\n")
		fl.WriteString("#" + strconv.Itoa(hash+2) + " = IFCLOCALPLACEMENT(#" + strconv.Itoa(stlc) + ", #" + strconv.Itoa(hash+3) + ");\n")

		fl.WriteString("#" + strconv.Itoa(hash+3) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+4) + ", #" + strconv.Itoa(hash+5) + ", #" + strconv.Itoa(hash+6) + ");\n")
		fl.WriteString("#" + strconv.Itoa(hash+4) + " = IFCCARTESIANPOINT((" + strconv.FormatFloat(cords[i][0]*1000, 'E', -1, 64) + ", " + strconv.FormatFloat(cords[i][1]*1000, 'E', -1, 64) + ", " + strconv.FormatFloat(elvlist[i]*1000, 'E', -1, 64) + "));\n")
		fl.WriteString("#" + strconv.Itoa(hash+5) + " = IFCDIRECTION((0., 0., 1.));\n")
		fl.WriteString("#" + strconv.Itoa(hash+6) + " = IFCDIRECTION((1., 0., 0.));\n")

		fl.WriteString("#" + strconv.Itoa(hash+7) + " = IFCPRODUCTDEFINITIONSHAPE($, $, (#" + strconv.Itoa(hash+8) + "));\n")
		fl.WriteString("#" + strconv.Itoa(hash+8) + " = IFCSHAPEREPRESENTATION(#7, 'Body', 'SweptSoild', (#" + strconv.Itoa(hash+9) + "));\n")
		fl.WriteString("#" + strconv.Itoa(hash+9) + " = IFCEXTRUDEDAREASOLID(#" + strconv.Itoa(hash+10) + ", #" + strconv.Itoa(hash+13) + ", #" + strconv.Itoa(hash+16) + ", " + strconv.FormatFloat(lenlist[i]*1000, 'E', -1, 64) + ");\n")
		fl.WriteString("#" + strconv.Itoa(hash+10) + " = IFCCIRCLEHOLLOWPROFILEDEF(.AREA., $, #" + strconv.Itoa(hash+11) + ", " + strconv.FormatFloat(gaiW/2, 'E', -1, 64) + ", " + strconv.FormatFloat(kanatsu, 'E', -1, 64) + ");\n")
		fl.WriteString("#" + strconv.Itoa(hash+11) + " = IFCAXIS2PLACEMENT2D(#" + strconv.Itoa(hash+12) + ", $);\n")
		fl.WriteString("#" + strconv.Itoa(hash+12) + " = IFCCARTESIANPOINT((0.00000000, 0.00000000));\n")
		// fl.WriteString("#" + strconv.Itoa(hash+8) + " = IFCCARTESIANPOINT((" + strconv.FormatFloat(cords[i][0], 'E', -1, 64) + ", " + strconv.FormatFloat(cords[i][1], 'E', -1, 64) + "));\n")
		fl.WriteString("#" + strconv.Itoa(hash+13) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+14) + ", #" + strconv.Itoa(hash+15) + ", #" + strconv.Itoa(hash+16) + ");\n")
		fl.WriteString("#" + strconv.Itoa(hash+14) + " = IFCCARTESIANPOINT((0.00000000, 0.00000000, " + strconv.FormatFloat(naiW, 'E', -1, 64) + "));\n")
		x_dir := (cords[i+1][0] - cords[i][0]) * 1000
		y_dir := (cords[i+1][1] - cords[i][1]) * 1000
		z_dir := (elvlist[i+1] - elvlist[i]) * 1000
		fl.WriteString("#" + strconv.Itoa(hash+15) + " = IFCDIRECTION((" + strconv.FormatFloat(x_dir, 'E', -1, 64) + ", " + strconv.FormatFloat(y_dir, 'E', -1, 64) + ", " + strconv.FormatFloat(z_dir, 'E', -1, 64) + "));\n")
		fl.WriteString("#" + strconv.Itoa(hash+16) + " = IFCDIRECTION((0.00000000, 0.00000000, 1.00000000));\n")
		fl.WriteString("#" + strconv.Itoa(hash+17) + " = IFCSTYLEDITEM(#" + strconv.Itoa(hash+9) + ", (#" + strconv.Itoa(hash+18) + "), 'Pipe Color Style');\n")
		fl.WriteString("#" + strconv.Itoa(hash+18) + " = IFCPRESENTATIONSTYLEASSIGNMENT((#" + strconv.Itoa(hash+19) + "));\n")
		if zaimate == "GAS" {
			fl.WriteString("#" + strconv.Itoa(hash+19) + " = IFCSURFACESTYLE('Color Green', .BOTH., (#" + strconv.Itoa(hash+20) + "));\n")
			fl.WriteString("#" + strconv.Itoa(hash+20) + " = IFCSURFACESTYLESHADING(#" + strconv.Itoa(hash+21) + ");\n")
			fl.WriteString("#" + strconv.Itoa(hash+21) + " = IFCCOLOURRGB('Green 0xFA8072', 0.00000000, 0.50196078, 0.00000000);\n")
		} else if zaimate == "NTT" {
			fl.WriteString("#" + strconv.Itoa(hash+19) + " = IFCSURFACESTYLE('Color Dodger Blue', .BOTH., (#" + strconv.Itoa(hash+20) + "));\n")
			fl.WriteString("#" + strconv.Itoa(hash+20) + " = IFCSURFACESTYLESHADING(#" + strconv.Itoa(hash+21) + ");\n")
			fl.WriteString("#" + strconv.Itoa(hash+21) + " = IFCCOLOURRGB('Dodger Blue 0xFA8072', 0.11764706, 0.56470588, 1.00000000);\n")
		} else if zaimate == "JOUSUI" {
			fl.WriteString("#" + strconv.Itoa(hash+19) + " = IFCSURFACESTYLE('Color Aqua', .BOTH., (#" + strconv.Itoa(hash+20) + "));\n")
			fl.WriteString("#" + strconv.Itoa(hash+20) + " = IFCSURFACESTYLESHADING(#" + strconv.Itoa(hash+21) + ");\n")
			fl.WriteString("#" + strconv.Itoa(hash+21) + " = IFCCOLOURRGB('Aquq 0xFA8072', 0.00000000, 1.00000000, 1.00000000);\n")
		} else {
			fl.WriteString("#" + strconv.Itoa(hash+19) + " = IFCSURFACESTYLE('Color Dark Salmon', .BOTH., (#" + strconv.Itoa(hash+20) + "));\n")
			fl.WriteString("#" + strconv.Itoa(hash+20) + " = IFCSURFACESTYLESHADING(#" + strconv.Itoa(hash+21) + ");\n")
			fl.WriteString("#" + strconv.Itoa(hash+21) + " = IFCCOLOURRGB('Dark Salmon 0xFA8072', 0.91372549, 0.58823529, 0.47843137);\n")
		}
		hashfs := hash + 1
		pipehslist = append(pipehslist, strconv.Itoa(hashfs))
		hash = hash + 21
	}
	ss_id := mkuuid()
	pipehstxt := strings.Join(pipehslist, ", #")
	fl.WriteString("#" + strconv.Itoa(hash+1) + " = IFCRELCONTAINEDINSPATIALSTRUCTURE('" + ss_id + "', #2, 'Relationship to SpatialStructure', 'Relationship to SpatialStructure Test', (#" + pipehstxt + "), #" + strconv.Itoa(strhs) + ");\n")
	ps_id := mkuuid()
	pshs := hash + 3
	for i := 0; i < 7; i++ {
		pshstxt := strconv.Itoa(pshs)
		prosetlist = append(prosetlist, pshstxt)
		pshs = pshs + 1
	}
	prosettxt := strings.Join(prosetlist, ", #")
	fl.WriteString("#" + strconv.Itoa(hash+2) + " = IFCPROPERTYSET('" + ps_id + "', #2, '管渠', $, (#" + prosettxt + "), #" + strconv.Itoa(strhs) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+3) + " = IFCPROPERTYSINGLEVALUE('施設番号', $, num, $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+4) + " = IFCPROPERTYSINGLEVALUE('施工年度', $, " + year + ", $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+5) + " = IFCPROPERTYSINGLEVALUE('断面形状', $, " + danmen + ", $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+6) + " = IFCPROPERTYSINGLEVALUE('管材質', $, " + zaimate + ", $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+7) + " = IFCPROPERTYSINGLEVALUE('内法幅', $, " + strconv.FormatFloat(naiW, 'E', -1, 64) + ", $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+8) + " = IFCPROPERTYSINGLEVALUE('上流側管底高', $, " + strconv.FormatFloat(joryuelv, 'E', -1, 64) + ", 'mm');\n")
	fl.WriteString("#" + strconv.Itoa(hash+9) + " = IFCPROPERTYSINGLEVALUE('下流側管底高', $, " + strconv.FormatFloat(joryuelv, 'E', -1, 64) + ", 'mm');\n")
	hsend = hash + 9

	return strhs, hsend
}

// mkIfcMHoleは下水道人孔のデータからIFCデータを作成する
func mkIfcMHole(fl *os.File, num, katashiki, zaimate string, hash int, jibanko, karyuelv float64, cords []float64) (strhs, hsend int) {
	var prosetlist []string

	// マンホール蓋の高さ
	huta := 110.0
	// マンホール蓋の直径
	// var hutapai = []float64{300.0, 400.0, 600.0, 900.0}
	hutapai := 600.0
	// 調整リング1の高さ（組立マンホール）
	ring := 110.0
	// 調整リング2の高さ（組立マンホール）
	// var h1 = []float64{50, 100, 150}
	// マンホールの内径（組立マンホール）
	// var pai_list = []float64{900.0, 1200.0, 1500.0, 1800.0, 2200.0}
	// // 斜壁ブロックの高さ（組立マンホール）
	// var h2 = []float64{300, 450, 600}
	// // 直壁ブロックの高さ（組立マンホール）
	// var h3 = []float64{300, 600, 900, 1200, 1500, 1800, 2100, 2400}
	// // 躯体ブロックの高さ（組立マンホール）
	// var h4 = []float64{600, 900, 1200, 1500, 1800, 2100, 2400}
	// // 底板ブロックの高さ（組立マンホール）
	// var h5 = []float64{130, 150}
	// // 調整リングの管厚（組立マンホール）
	// var t1 = []float64{83.0, 100.0, 125.0, 150.0, 190.0}
	t1 := 100.0
	// 躯体ブロックの管厚（組立マンホール）
	// var t2 = []float64{83.0, 100.0, 125.0, 150.0, 190.0}
	// 下流側管底高さと人孔底との差（組立マンホール）
	var h6 = []float64{160, 210}
	// // 砕石基礎の高さ
	// var kiso = []float64{210.0}

	// 地盤の高さ
	// log.Println("地盤の高さ(mm): ", jibanko*1000)

	// 人孔底面の深さ
	var dep float64
	dep = karyuelv*1000 - h6[0]
	// 地盤面から人孔底面までの長さ
	var diff float64
	diff = jibanko*1000 - dep
	// if karyuelv == 0 {
	// 	dep = 0
	// 	diff = 0
	// } else {
	// 	dep = karyuelv*1000 - h6[0]
	// 	diff = jibanko*1000 - dep
	// }
	// log.Println("人孔底面の深さ(mm): ", dep)
	// log.Println("人孔底面からの長さ(mm): ", diff)

	// // マンホール蓋上部から人孔底面までの深さ
	// H := huta(110.0) + ring(110.0) + h1[0] + h2[0] + h3[0] + h4[0]
	// depとHが一致するようにh1，h2，h3，h4を組み合わせる
	var pai1 float64
	var pai2 float64
	var ecty float64
	var ring2 float64
	var shaw1 float64
	var tyoku float64
	var kutai float64
	var shaw2 float64
	var t2 float64
	// 底版ブロックの高さ
	var teiban float64
	// 基礎の高さ
	kiso := 200.0

	pai1, pai2, ecty, ring2, shaw1, tyoku, kutai, shaw2, t2, teiban = pkg.AssyMH(katashiki, diff, hutapai, t1)
	// log.Println("ring2: ", ring2)
	// log.Println("shaw1: ", shaw1)
	// log.Println("tyoku: ", tyoku)
	// log.Println("kutai: ", kutai)
	log.Println("shaw2: ", shaw2)
	// マンホール蓋上面～調整リング下端までの長さ
	// dif1 := huta + ring + ring2
	// log.Println("調整リング下端までの長さ(mm): ", dif1)

	bs_id := mkuuid()
	storey := "#" + strconv.Itoa(hash+1) + " = IFCBUILDINGSTOREY('" + bs_id + "', #2, '" + num + "', '', $, #" + strconv.Itoa(hash+2) + ", $, '', .ELEMENT., 0);\n"
	fl.WriteString(storey)
	fl.WriteString("#" + strconv.Itoa(hash+2) + " = IFCLOCALPLACEMENT(#31, #" + strconv.Itoa(hash+3) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+3) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+4) + ", #" + strconv.Itoa(hash+5) + ", #" + strconv.Itoa(hash+6) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+4) + " = IFCCARTESIANPOINT((" + strconv.FormatFloat(cords[0]*1000, 'E', -1, 64) + ", " + strconv.FormatFloat(cords[1]*1000, 'E', -1, 64) + ", " + strconv.FormatFloat(jibanko*1000, 'E', -1, 64) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+5) + " = IFCDIRECTION((0., 0., 1.));\n")
	fl.WriteString("#" + strconv.Itoa(hash+6) + " = IFCDIRECTION((1., 0., 0.));\n")
	strhs = hash + 1
	stlc := hash + 2
	// log.Println("stary: ", stary)
	hash = hash + 6

	ft_id := mkuuid()
	fl.WriteString("#" + strconv.Itoa(hash+1) + " = IFCFLOWTERMINAL('" + ft_id + "', #2, '', $, $, #" + strconv.Itoa(stlc) + ", #" + strconv.Itoa(hash+2) + ", $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+2) + " = IFCPRODUCTDEFINITIONSHAPE($, $, (#" + strconv.Itoa(hash+3) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+3) + " = IFCSHAPEREPRESENTATION(#7, 'Body', 'SweptSoild', (#" + strconv.Itoa(hash+4) + ", #" + strconv.Itoa(hash+13) + ", #" + strconv.Itoa(hash+20) + ", #" + strconv.Itoa(hash+25) + ", #" + strconv.Itoa(hash+29) + ", #" + strconv.Itoa(hash+34) + "));\n")
	// マンホール蓋
	fl.WriteString("#" + strconv.Itoa(hash+4) + " = IFCEXTRUDEDAREASOLID(#" + strconv.Itoa(hash+7) + ", #" + strconv.Itoa(hash+5) + ", #" + strconv.Itoa(hash+9) + ", " + strconv.FormatFloat(float64(huta), 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+5) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+6) + ", $, $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+6) + " = IFCCARTESIANPOINT((" + strconv.FormatFloat(-ecty/2, 'E', -1, 64) + ", 0., 0.));\n")
	fl.WriteString("#" + strconv.Itoa(hash+7) + " = IFCCIRCLEPROFILEDEF(.AREA., $, #" + strconv.Itoa(hash+11) + ", " + strconv.FormatFloat(float64(hutapai)/2, 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+8) + " = IFCSTYLEDITEM(#" + strconv.Itoa(hash+13) + ", (#" + strconv.Itoa(hash+16) + "), 'Manhole Color Style');\n")
	fl.WriteString("#" + strconv.Itoa(hash+9) + " = IFCDIRECTION((0.00000000, 0.00000000, 1.00000000));\n")
	fl.WriteString("#" + strconv.Itoa(hash+10) + " = IFCDIRECTION((0.00000000, 0.00000000, -1.00000000));\n")
	fl.WriteString("#" + strconv.Itoa(hash+11) + " = IFCAXIS2PLACEMENT2D(#" + strconv.Itoa(hash+12) + ", $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+12) + " = IFCCARTESIANPOINT((0.00000000, 0.00000000));\n")
	// リング部
	fl.WriteString("#" + strconv.Itoa(hash+13) + " = IFCEXTRUDEDAREASOLID(#" + strconv.Itoa(hash+14) + ", #" + strconv.Itoa(hash+5) + ", #" + strconv.Itoa(hash+10) + ", " + strconv.FormatFloat(float64(ring+ring2), 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+14) + " = IFCCIRCLEHOLLOWPROFILEDEF(.AREA., $, #" + strconv.Itoa(hash+11) + ", " + strconv.FormatFloat(float64((hutapai)/2+t1), 'E', -1, 64) + ", " + strconv.FormatFloat(float64(t1), 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+15) + " = IFCSTYLEDITEM(#" + strconv.Itoa(hash+13) + ", (#" + strconv.Itoa(hash+16) + "), 'Manhole Color Style');\n")
	fl.WriteString("#" + strconv.Itoa(hash+16) + " = IFCPRESENTATIONSTYLEASSIGNMENT((#" + strconv.Itoa(hash+17) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+17) + " = IFCSURFACESTYLE('Color Lightblue', .BOTH., (#" + strconv.Itoa(hash+18) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+18) + " = IFCSURFACESTYLESHADING(#" + strconv.Itoa(hash+19) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+19) + " = IFCCOLOURRGB('Lightblue 0xADD8E6', 0.67843137, 0.84705882, 0.90196078);\n")
	// 斜壁ブロック
	fl.WriteString("#" + strconv.Itoa(hash+20) + " = IFCEXTRUDEDAREASOLID(#" + strconv.Itoa(hash+21) + ", #" + strconv.Itoa(hash+22) + ", #" + strconv.Itoa(hash+10) + ", " + strconv.FormatFloat(float64(shaw1), 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+21) + " = IFCCIRCLEHOLLOWPROFILEDEF(.AREA., $, #" + strconv.Itoa(hash+11) + ", " + strconv.FormatFloat(float64((hutapai)/2+t2), 'E', -1, 64) + ", " + strconv.FormatFloat(float64(t2), 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+22) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+23) + ", $, $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+23) + " = IFCCARTESIANPOINT((0., 0., " + strconv.FormatFloat(-(ring+ring2), 'E', -1, 64) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+24) + " = IFCSTYLEDITEM(#" + strconv.Itoa(hash+20) + ", (#" + strconv.Itoa(hash+16) + "), 'Manhole Color Style');\n")

	fl.WriteString("#" + strconv.Itoa(hash+25) + " = IFCEXTRUDEDAREASOLID(#" + strconv.Itoa(hash+26) + ", #" + strconv.Itoa(hash+27) + ", #" + strconv.Itoa(hash+10) + ", " + strconv.FormatFloat(float64(huta), 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+26) + " = IFCCIRCLEPROFILEDEF(.AREA., $, #" + strconv.Itoa(hash+11) + ", " + strconv.FormatFloat(float64(pai1)/2, 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+27) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+28) + ", $, $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+28) + " = IFCCARTESIANPOINT((0., 0., " + strconv.FormatFloat(-(ring+ring2), 'E', -1, 64) + "));\n")

	// 直壁ブロック・躯体ブロック
	fl.WriteString("#" + strconv.Itoa(hash+29) + " = IFCEXTRUDEDAREASOLID(#" + strconv.Itoa(hash+30) + ", #" + strconv.Itoa(hash+31) + ", #" + strconv.Itoa(hash+10) + ", " + strconv.FormatFloat(float64(tyoku+kutai), 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+30) + " = IFCCIRCLEHOLLOWPROFILEDEF(.AREA., $, #" + strconv.Itoa(hash+11) + ", " + strconv.FormatFloat(float64((pai2)/2+t2), 'E', -1, 64) + ", " + strconv.FormatFloat(float64(t2), 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+31) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+32) + ", $, $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+32) + " = IFCCARTESIANPOINT((0., 0., " + strconv.FormatFloat(-(ring+ring2+shaw1), 'E', -1, 64) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+33) + " = IFCSTYLEDITEM(#" + strconv.Itoa(hash+29) + ", (#" + strconv.Itoa(hash+16) + "), 'Manhole Color Style');\n")
	// 底版ブロック・基礎
	fl.WriteString("#" + strconv.Itoa(hash+34) + " = IFCEXTRUDEDAREASOLID(#" + strconv.Itoa(hash+35) + ", #" + strconv.Itoa(hash+36) + ", #" + strconv.Itoa(hash+10) + ", " + strconv.FormatFloat(float64(teiban+kiso), 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+35) + " = IFCCIRCLEPROFILEDEF(.AREA., $, #" + strconv.Itoa(hash+11) + ", " + strconv.FormatFloat(float64((pai2)/2+t2+75), 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+36) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+37) + ", $, $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+37) + " = IFCCARTESIANPOINT((0., 0., " + strconv.FormatFloat(-(ring+ring2+shaw1+tyoku+kutai), 'E', -1, 64) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+38) + " = IFCSTYLEDITEM(#" + strconv.Itoa(hash+28) + ", (#" + strconv.Itoa(hash+16) + "), 'Manhole Color Style');\n")

	ss_id := mkuuid()
	fl.WriteString("#" + strconv.Itoa(hash+39) + " = IFCRELCONTAINEDINSPATIALSTRUCTURE('" + ss_id + "', #2, '', '', (#" + strconv.Itoa(hash+1) + "), #" + strconv.Itoa(strhs) + ");\n")

	mh_id := mkuuid()
	pshs := hash + 1
	for i := 0; i < 4; i++ {
		pshstxt := strconv.Itoa(pshs)
		prosetlist = append(prosetlist, pshstxt)
		pshs = pshs + 1
	}
	prosettxt := strings.Join(prosetlist, ", #")
	fl.WriteString("#" + strconv.Itoa(hash+40) + " = IFCPROPERTYSET('" + mh_id + "', #2, '人孔', $, (#" + prosettxt + "), #" + strconv.Itoa(strhs) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+41) + " = IFCPROPERTYSINGLEVALUE('施設番号', $, num, $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+42) + " = IFCPROPERTYSINGLEVALUE('型式', $, " + katashiki + ", $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+43) + " = IFCPROPERTYSINGLEVALUE('材質', $, " + zaimate + ", $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+44) + " = IFCPROPERTYSINGLEVALUE('地盤高', $, " + strconv.FormatFloat(jibanko, 'E', -1, 64) + ", 'm');\n")
	hsend = hash + 44

	return strhs, hsend
}

// mkIfcBoxは各種管路の地上機器・ハンドホールのデータからIFCデータを作成する
func mkIfcBox(fl *os.File, num string, hash int, width, height, jibanko, bottom float64, cords [][]float64) (strhs, hsend int) {
	// 地盤面（ハンドホール蓋）の高さ
	log.Println("jibanko= ", jibanko)
	// ボックス上面（蓋）の横幅
	log.Println("width= ", width)
	// ボックス上面（蓋）のタテ幅
	log.Println("height= ", height)
	// ボックス上面（蓋）からの深さ
	depth := (jibanko - bottom) * 1000
	log.Println("depth= ", depth)
	// ボックス（蓋）の中心座標を求める
	// ボックス（蓋）の頂点数
	len_num := len(cords)
	// ✕座標の平均値
	var x_sum = 0.0
	for i := 0; i < len_num; i++ {
		x_sum = x_sum + cords[i][0]
	}
	x_cen := x_sum / float64(len_num)
	log.Println("✕中心座標= ", x_cen)
	// Ｙ座標の平均値
	var y_sum = 0.0
	for i := 0; i < len_num; i++ {
		y_sum = y_sum + cords[i][1]
	}
	y_cen := y_sum / float64(len_num)
	log.Println("Ｙ中心座標= ", y_cen)
	// ボックス（蓋）の回転角度を求める
	// 隣り合う２辺の角度を求める
	var x_dir float64
	var y_dir float64
	for i := 0; i < len_num-1; i++ {
		ax := cords[i+1][0] - cords[i][0]
		ay := cords[i+1][1] - cords[i][1]
		bx := cords[(i-1+len_num)%len_num][0] - cords[i][0]
		by := cords[(i-1+len_num)%len_num][1] - cords[i][1]
		deg := pkg.CrossAngl(ax, ay, bx, by)
		if 85.0 < deg && deg < 95.0 {
			x_dir = math.Pow(ax, 2) / (math.Pow(ax, 2) + math.Pow(ay, 2))
			log.Println("x_dir= ", x_dir)
			y_dir = math.Pow(ay, 2) / (math.Pow(ax, 2) + math.Pow(ay, 2))
			log.Println("y_dir= ", y_dir)
		}
	}

	bs_id := mkuuid()
	storey := "#" + strconv.Itoa(hash+1) + " = IFCBUILDINGSTOREY('" + bs_id + "', #2, '" + num + "', '', $, #" + strconv.Itoa(hash+2) + ", $, '', .ELEMENT., 0);\n"
	fl.WriteString(storey)
	fl.WriteString("#" + strconv.Itoa(hash+2) + " = IFCLOCALPLACEMENT(#31, #" + strconv.Itoa(hash+3) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+3) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+4) + ", #" + strconv.Itoa(hash+5) + ", #" + strconv.Itoa(hash+6) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+4) + " = IFCCARTESIANPOINT((0., 0., 0.));\n")
	fl.WriteString("#" + strconv.Itoa(hash+5) + " = IFCDIRECTION((0., 0., 1.));\n")
	fl.WriteString("#" + strconv.Itoa(hash+6) + " = IFCDIRECTION((1., 0., 0.));\n")
	strhs = hash + 1
	hash = hash + 6

	fu_id := mkuuid()
	stryele := "#" + strconv.Itoa(hash+1) + " = IFCBUILDINGELEMENTPROXY('" + fu_id + "', #2, '" + num + "', '', $, #" + strconv.Itoa(hash+2) + ", #" + strconv.Itoa(hash+9) + ", $, $);\n"
	fl.WriteString(stryele)
	fl.WriteString("#" + strconv.Itoa(hash+2) + " = IFCLOCALPLACEMENT(#31, #" + strconv.Itoa(hash+3) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+3) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+4) + ", #" + strconv.Itoa(hash+7) + ", #" + strconv.Itoa(hash+8) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+4) + " = IFCCARTESIANPOINT((" + strconv.FormatFloat(x_cen*1000, 'E', -1, 64) + ", " + strconv.FormatFloat(y_cen*1000, 'E', -1, 64) + ", " + strconv.FormatFloat(bottom*1000, 'E', -1, 64) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+5) + " = IFCAXIS2PLACEMENT3D(#" + strconv.Itoa(hash+6) + ", #" + strconv.Itoa(hash+7) + ", #" + strconv.Itoa(hash+8) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+6) + " = IFCCARTESIANPOINT((0., -0., 0.));\n")
	fl.WriteString("#" + strconv.Itoa(hash+7) + " = IFCDIRECTION((0., 0., 1.));\n")
	fl.WriteString("#" + strconv.Itoa(hash+8) + " = IFCDIRECTION((" + strconv.FormatFloat(x_dir, 'E', -1, 64) + ", " + strconv.FormatFloat(y_dir, 'E', -1, 64) + ", 0.));\n")
	fl.WriteString("#" + strconv.Itoa(hash+9) + " = IFCPRODUCTDEFINITIONSHAPE('', '', (#" + strconv.Itoa(hash+10) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+10) + " = IFCSHAPEREPRESENTATION(#7, 'Body', 'MappedRepresentation', (#" + strconv.Itoa(hash+11) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+11) + " = IFCMAPPEDITEM(#" + strconv.Itoa(hash+12) + ", #" + strconv.Itoa(hash+13) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+12) + " = IFCREPRESENTATIONMAP(#" + strconv.Itoa(hash+5) + ", #" + strconv.Itoa(hash+14) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+13) + " = IFCCARTESIANTRANSFORMATIONOPERATOR3D($, $, #" + strconv.Itoa(hash+6) + ", $, $);\n")
	fl.WriteString("#" + strconv.Itoa(hash+14) + " = IFCSHAPEREPRESENTATION(#7, 'Body', 'SweptSolid', (#" + strconv.Itoa(hash+15) + "));\n")
	fl.WriteString("#" + strconv.Itoa(hash+15) + " = IFCEXTRUDEDAREASOLID(#" + strconv.Itoa(hash+16) + ", #" + strconv.Itoa(hash+5) + ", #" + strconv.Itoa(hash+7) + ", " + strconv.FormatFloat(depth, 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+16) + " = IFCRECTANGLEPROFILEDEF(.AREA., $, #" + strconv.Itoa(hash+17) + ", " + strconv.FormatFloat(width/2*1000, 'E', -1, 64) + ", " + strconv.FormatFloat(height/2*1000, 'E', -1, 64) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+17) + " = IFCAXIS2PLACEMENT2D(#" + strconv.Itoa(hash+18) + ", #" + strconv.Itoa(hash+19) + ");\n")
	fl.WriteString("#" + strconv.Itoa(hash+18) + " = IFCCARTESIANPOINT((0., 0.));\n")
	fl.WriteString("#" + strconv.Itoa(hash+19) + " = IFCDIRECTION((1., 0.));\n")

	ss_id := mkuuid()
	fl.WriteString("#" + strconv.Itoa(hash+20) + " = IFCRELCONTAINEDINSPATIALSTRUCTURE('" + ss_id + "', #2, '', '', (#" + strconv.Itoa(hash+1) + "), #" + strconv.Itoa(strhs) + ");\n")
	hsend = hash + 20

	return strhs, hsend
}

type TextStyle struct {
	Bold      bool
	Italic    bool
	Monospace bool
}

func main() {
	// ログファイルを新規作成、追記、書き込み専用、パーミッションは読むだけ
	file, err := os.OpenFile("main.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	// ログの出力先を変更
	log.SetOutput(file)

	// creating app with an ID allows fyne to save preferences for the file dialog.
	myApp := app.NewWithID("NGO_SEWER")
	myWindow := myApp.NewWindow("名古屋市下水道３次元化プログラム")

	windowSize := fyne.NewSize(640, 480)
	myWindow.Resize(windowSize)

	myWindow.Show()
	myWindow.SetMaster()

	openf := widget.NewLabel("Select File")
	openf.TextStyle = fyne.TextStyle{Bold: true}
	mkifc := widget.NewLabel("Export File")
	mkifc.TextStyle = fyne.TextStyle{Bold: true}

	fnentry := widget.NewEntry()
	fnentry.SetPlaceHolder("Name of Selected GeoJSON File")

	dname := widget.NewLabel("File description")
	dname.Alignment = fyne.TextAlignCenter
	input1 := widget.NewEntry()
	input1.SetPlaceHolder("Sample Data")
	input1.OnChanged = func(string) {
		input1.SetText(input1.Text)
	}

	name := widget.NewLabel("Sample File")
	name.Alignment = fyne.TextAlignCenter
	input2 := widget.NewEntry()
	input2.SetPlaceHolder("The User")
	input2.OnChanged = func(string) {
		input2.SetText(input2.Text)
	}

	auth := widget.NewLabel("File author")
	auth.Alignment = fyne.TextAlignCenter
	input3 := widget.NewEntry()
	input3.SetPlaceHolder("The author")
	input3.OnChanged = func(string) {
		input3.SetText(input3.Text)
	}

	organ := widget.NewLabel("File organization")
	organ.Alignment = fyne.TextAlignCenter
	input4 := widget.NewEntry()
	input4.SetPlaceHolder("The company")
	input4.OnChanged = func(string) {
		input4.SetText(input4.Text)
	}

	pname := widget.NewLabel("Project name")
	pname.Alignment = fyne.TextAlignCenter
	input5 := widget.NewEntry()
	input5.SetPlaceHolder("Default Project")
	input5.OnChanged = func(string) {
		input5.SetText(input5.Text)
	}

	pdescript := widget.NewLabel("Project description")
	pdescript.Alignment = fyne.TextAlignCenter
	input6 := widget.NewEntry()
	input6.SetPlaceHolder("Description of Default Project")
	input6.OnChanged = func(string) {
		input6.SetText(input6.Text)
	}

	prcs := widget.NewLabel("Plane Rectangular Coordinate System")
	prcs.Alignment = fyne.TextAlignCenter

	var lati [4]int
	var longi [4]int
	var cooridx int
	combo := widget.NewSelect([]string{"1 system", "2 system", "3 system", "4 system", "5 system", "6 system", "7 system", "8 system", "9 system", "10 system", "11 system", "12 system", "13 system", "14 system", "15 system", "16 system", "17 system", "18 system", "19 system"}, func(value string) {
		log.Println("", value)
	})
	combo.OnChanged = func(string) {
		if combo.Selected == "1 system" {
			cooridx = 0
		} else if combo.Selected == "2 system" {
			cooridx = 1
		} else if combo.Selected == "3 system" {
			cooridx = 2
		} else if combo.Selected == "4 system" {
			cooridx = 3
		} else if combo.Selected == "5 system" {
			cooridx = 4
		} else if combo.Selected == "6 system" {
			cooridx = 5
		} else if combo.Selected == "7 system" {
			cooridx = 6
		} else if combo.Selected == "8 system" {
			cooridx = 7
		} else if combo.Selected == "9 system" {
			cooridx = 8
		} else if combo.Selected == "10 system" {
			cooridx = 9
		} else if combo.Selected == "11 system" {
			cooridx = 10
		} else if combo.Selected == "12 system" {
			cooridx = 11
		} else if combo.Selected == "13 system" {
			cooridx = 12
		} else if combo.Selected == "14 system" {
			cooridx = 13
		} else if combo.Selected == "15 system" {
			cooridx = 14
		} else if combo.Selected == "16 system" {
			cooridx = 15
		} else if combo.Selected == "17 system" {
			cooridx = 16
		} else if combo.Selected == "18 system" {
			cooridx = 17
		} else if combo.Selected == "19 system" {
			cooridx = 18
		}
	}

	myWindow.SetContent(container.NewVBox(
		openf,
		container.NewVBox(
			container.NewGridWithColumns(
				2, widget.NewButton("OPen File", func() {
					// var fn string
					filedialog := dialog.NewFileOpen(func(file fyne.URIReadCloser, err error) {
						if err != nil {
							log.Println("Error:", err)
							myApp.Quit()
							return
						}
						if file == nil {
							log.Println("No file selected")
							myApp.Quit()
							return
						}

						// pkg.DivideLine(file.URI().Path())
						divegeom(file.URI().Path())
						log.Println("File path: ", file.URI().Path())
						fnentry.SetText(file.URI().Path())
						defer file.Close()
					}, myWindow)
					filedialog.Show()
					filedialog.Resize(windowSize)

					openf.SetText("File is Selected!")
				}), fnentry,
			),
		),

		widget.NewSeparator(),
		mkifc,
		container.NewGridWithColumns(
			2, dname, input1,
		),
		container.NewGridWithColumns(
			2, name, input2,
		),
		container.NewGridWithColumns(
			2, auth, input3,
		),
		container.NewGridWithColumns(
			2, organ, input4,
		),
		container.NewGridWithColumns(
			2, pname, input5,
		),
		container.NewGridWithColumns(
			2, pdescript, input6,
		),
		container.NewGridWithColumns(
			2, prcs, combo,
		),
		container.NewHBox(
			container.NewVBox(
			// combo,
			),
			container.NewVBox(),
		),

		widget.NewButton("Make IFC file", func() {
			// NgoSw3d.ifcというファイル名で書き込み用のファイルを開く
			if f, err := os.Stat("data"); os.IsNotExist(err) || !f.IsDir() {
				os.MkdirAll("data", os.ModePerm)
			} else {
				log.Println("存在します")
			}
			fl, er := os.Create("data/NgoSw3d.ifc")
			if er != nil {
				log.Fatal(er)
			}
			defer fl.Close()

			// HEADERセクションの書き込み
			fl.WriteString("ISO-10303-21;\n")
			fl.WriteString("HEADER;\n")
			f_des := "FILE_DESCRIPTION (('" + input1.Text + "'), '2;1');\n"
			fl.WriteString(f_des)
			tstamp := time2str(time.Now())
			f_nam := "FILE_NAME ('" + input2.Text + "', '" + tstamp + "', ('" + input3.Text + "'), ('" + input4.Text + "'), '', '', '');\n"
			fl.WriteString(f_nam)
			// fl.WriteString("'The name and version of the IFC preprocessor', ")
			// fl.WriteString("'The name of the originating software system', ")
			// fl.WriteString("'The name of the authorizing person');\n")
			fl.WriteString("FILE_SCHEMA (('IFC2x3'));\n")
			fl.WriteString("ENDSEC;\n")
			fl.WriteString("DATA;\n")

			// IfcProjectの出力
			p_id := mkuuid()
			// log.Println("p_id: ", p_id)

			// 現在日時を取得
			dt := time.Now()
			// Unix 時刻を取得
			ut := dt.Unix()
			epoch := strconv.FormatInt(ut, 10)
			// log.Println("epoch: ", epoch)

			proj := "#1 = IFCPROJECT('" + p_id + "', #2, '" + input4.Text + "', '" + input5.Text + "', $, $, $, (#7), #11);\n"
			fl.WriteString(proj)
			ownr := "#2 = IFCOWNERHISTORY(#3, #6, $, .ADDED., $, $, $, " + epoch + ");\n"
			fl.WriteString(ownr)
			fl.WriteString("#3 = IFCPERSONANDORGANIZATION(#4, #5, $);\n")
			fl.WriteString("#4 = IFCPERSON($, '', '', $, $, $, $, $);\n")
			fl.WriteString("#5 = IFCORGANIZATION($, '', '', $, $);\n")
			fl.WriteString("#6 = IFCAPPLICATION(#5, '', '', '');\n")
			fl.WriteString("#7 = IFCGEOMETRICREPRESENTATIONCONTEXT($, 'Model', 3, 1.E-5, #8, #10);\n")
			fl.WriteString("#8 = IFCAXIS2PLACEMENT3D(#9, $, $);\n")
			fl.WriteString("#9 = IFCCARTESIANPOINT((0., 0., 0.));\n")
			fl.WriteString("#10 = IFCDIRECTION(0., 1., 0.);\n")

			// IfcUnitの出力
			fl.WriteString("#11 = IFCUNITASSIGNMENT((#12, #13, #14, #15, #18, #19, #20, #21, #22, #23));\n")
			fl.WriteString("#12 = IFCSIUNIT(*, .LENGTHUNIT., .MILLI., .METRE.);\n")
			fl.WriteString("#13 = IFCSIUNIT(*, .AREAUNIT., $, .SQUARE_METRE.);\n")
			fl.WriteString("#14 = IFCSIUNIT(*, .VOLUMEUNIT., $, .CUBIC_METRE.);\n")
			fl.WriteString("#15 = IFCCONVERSIONBASEDUNIT(#16, .PLANEANGLEUNIT., 'DEGREE', #17);\n")
			fl.WriteString("#16 = IFCDIMENSIONALEXPONENTS(0, 0, 0, 0, 0, 0, 0);\n")
			fl.WriteString("#17 = IFCMEASUREWITHUNIT(IFCPLANEANGLEMEASURE(1.745E-2), #18);\n")
			fl.WriteString("#18 = IFCSIUNIT(*, .PLANEANGLEUNIT., $, .RADIAN.);\n")
			fl.WriteString("#19 = IFCSIUNIT(*, .SOLIDANGLEUNIT., $, .STERADIAN.);\n")
			fl.WriteString("#20 = IFCSIUNIT(*, .MASSUNIT., $, .GRAM.);\n")
			fl.WriteString("#21 = IFCSIUNIT(*, .TIMEUNIT., $, .SECOND.);\n")
			fl.WriteString("#22 = IFCSIUNIT(*, .THERMODYNAMICTEMPERATUREUNIT., $, .DEGREE_CELSIUS.);\n")
			fl.WriteString("#23 = IFCSIUNIT(*, .LUMINOUSINTENSITYUNIT., $, .LUMEN.);\n")

			// IfcSiteの出力
			lati, longi = pkg.LatiLongi(cooridx)
			// log.Println("lati: ", lati)
			// log.Println("longi: ", longi)

			s_id := mkuuid()
			latistr := tude2str(lati)
			longistr := tude2str(longi)
			site := "#24 = IFCSITE('" + s_id + "', #2, 'Default Site', 'Description of Default Site', $, #25, $, $, .ELEMENT., (" + latistr + "), (" + longistr + "), 10., $, $);\n"
			fl.WriteString(site)
			fl.WriteString("#25 = IFCLOCALPLACEMENT($, #26);\n")
			fl.WriteString("#26 = IFCAXIS2PLACEMENT3D(#27, #28, #29);\n")
			fl.WriteString("#27 = IFCCARTESIANPOINT((0., 0., 0.));\n")
			fl.WriteString("#28 = IFCDIRECTION((0., 0., 1.));\n")
			fl.WriteString("#29 = IFCDIRECTION((1., 0., 0.));\n")

			// IfcBuildingの出力
			b_id := mkuuid()
			build := "#30 = IFCBUILDING('" + b_id + "', #2, '', $, $, #31, $, '', .ELEMENT., $, $, $);\n"
			fl.WriteString(build)
			fl.WriteString("#31 = IFCLOCALPLACEMENT(#25, #32);\n")
			fl.WriteString("#32 = IFCAXIS2PLACEMENT3D(#33, #34, #35);\n")
			fl.WriteString("#33 = IFCCARTESIANPOINT((0., 0., 0.));\n")
			fl.WriteString("#34 = IFCDIRECTION((0., 0., 1.));\n")
			fl.WriteString("#35 = IFCDIRECTION((1., 0., 0.));\n")

			// 管路のIfcデータの行番号の初期値の設定
			hash := 100
			// IfcBuildingStoreyの行番号を格納するスライスの定義
			var stary []string

			// 管路のファイルを開く
			fp, er := os.Open("data/pipe_list.txt")
			if er != nil {
				log.Fatal(er)
			}
			defer fp.Close()

			// 管路のデータを１行ずつ読み込んで処理する
			scanner := bufio.NewScanner(fp)
			for scanner.Scan() {
				// ここで一行ずつ処理
				jStr := scanner.Text()
				// 右端の「,」を削除，「,」がない行末でもエラーにならない
				jStr = strings.TrimRight(jStr, ",")

				// MultiLineStringをLineStringに置換する
				if strings.Contains(jStr, "[ [ [") {
					jStr = strings.Replace(jStr, "[ [ [", "[ [", 1)
					jStr = strings.Replace(jStr, "] ] ]", "] ]", 1)
				}

				num, danmen, zaimate, year, naiW, naiH, gaiW, gaiH, joryuelv, karyuelv, kanatsu, cords := pkg.ParseJSON(jStr)
				// log.Println("num: ", num)
				// log.Println("danmen: ", danmen)
				// log.Println("zaimate: ", zaimate)
				// log.Println("year: ", year)
				// log.Println("naiW: ", naiW)
				log.Println("naiH: ", naiH)
				// log.Println("gaiW: ", gaiW)
				log.Println("gaiH: ", gaiH)
				// log.Println("kanatsu: ", kanatsu)
				// log.Println("cords: ", cords)

				// 管路の分割数
				verlen := len(cords)
				pipenum := verlen - 1
				// log.Println("管路の分割数: ", pipenum)
				// 管路の上流側の高さ
				// log.Println("管路の上流側の高さ: ", joryuelv)
				// 管路の下流側の高さ
				// log.Println("管路の下流側の高さ: ", karyuelv)
				// 分割される各管路の長さを求める
				var lenlist []float64
				for i := 0; i < pipenum; i++ {
					dist := distVerts(cords[i][0], cords[i][1], cords[i+1][0], cords[i+1][1])
					lenlist = append(lenlist, dist)
				}
				// log.Println("各管路の長さ: ", lenlist)
				// 分節点の数
				divnum := len(lenlist) - 1
				// log.Println("分節点の数: ", divnum)

				// 管路の延長
				var distall float64
				for i := 0; i < pipenum; i++ {
					distall = distall + lenlist[i]
				}
				// log.Println("管路の延長: ", distall)
				// 各分節点の高さ
				var elvlist []float64
				elvlist = append(elvlist, joryuelv)
				divelv := joryuelv
				for i := 0; i < divnum; i++ {
					divelv = divelv - (joryuelv-karyuelv)*lenlist[i]/distall
					elvlist = append(elvlist, divelv)
				}
				elvlist = append(elvlist, karyuelv)
				// log.Println("各分節点の高さ: ", elvlist)
				// 管路のIFCデータを作成する
				strhs, hsend := mkIfcPipe(fl, num, danmen, zaimate, year, hash, pipenum, lenlist, elvlist, naiW, gaiW, kanatsu, joryuelv, cords)
				// log.Println("strhs: ", strhs)
				hash = hsend
				// log.Println("hash: ", hash)
				stary = append(stary, "#"+strconv.Itoa(strhs))
				// log.Println("stary: ", stary)
			}

			// 人孔のファイルを開く
			fp2, er := os.Open("data/manhole_list.txt")
			if er != nil {
				log.Fatal(er)
			}
			defer fp2.Close()

			// 人孔のデータを１行ずつ読み込んで処理する
			scanner2 := bufio.NewScanner(fp2)
			for scanner2.Scan() {
				// ここで一行ずつ処理
				jStr := scanner2.Text()
				// 右端の「,」を削除，「,」がない行末でもエラーにならない
				jStr = strings.TrimRight(jStr, ",")

				num, katashiki, zaimate, jibanko, karyuelv, cords := pkg.ParseJSON2(jStr)
				// log.Println("num: ", num)
				// log.Println("katashiki: ", katashiki)
				// log.Println("zaimate: ", zaimate)
				// log.Println("jibanko: ", jibanko)
				// log.Println("swp_ori: ", swp_ori)
				// log.Println("karyuelv: ", karyuelv)
				// log.Println("cords: ", cords)

				// 人孔の下流側の高さ
				// log.Println("管路の下流側の高さ(mm): ", karyuelv*1000)
				// 人孔のIFCデータを作成する
				strhs, hsend := mkIfcMHole(fl, num, katashiki, zaimate, hash, jibanko, karyuelv, cords)
				// log.Println("strhs: ", strhs)
				hash = hsend
				// log.Println("hash: ", hash)
				stary = append(stary, "#"+strconv.Itoa(strhs))
				// log.Println("stary: ", stary)
			}

			// ボックス（ハンドホール）のファイルを開く
			fp3, er := os.Open("data/box_list.txt")
			if er != nil {
				log.Fatal(er)
			}
			defer fp3.Close()

			// ボックスのデータを１行ずつ読み込んで処理する
			scanner3 := bufio.NewScanner(fp3)
			for scanner3.Scan() {
				// ここで一行ずつ処理
				jStr := scanner3.Text()
				// 右端の「,」を削除，「,」がない行末でもエラーにならない
				jStr = strings.TrimRight(jStr, ",")

				num, width, height, jibanko, bottom, cords := pkg.ParseJSON3(jStr)
				// log.Println("num: ", num)
				// log.Println("equipment: ", equipment)
				// log.Println("width: ", width)
				// log.Println("height: ", height)
				// log.Println("jiban_ko: ", jibanko)
				// log.Println("bottom: ", bottom)

				// ボックスのIFCデータを作成する
				strhs, hsend := mkIfcBox(fl, num, hash, width, height, jibanko, bottom, cords)
				// log.Println("strhs: ", strhs)
				hash = hsend
				// log.Println("hash: ", hash)
				stary = append(stary, "#"+strconv.Itoa(strhs))
				// log.Println("stary: ", stary)
			}

			// IfcRelAggregatesの出力
			// IFCBUILDINGSTOREYの行番号を列記
			rel1_id := mkuuid()
			starytxt := strings.Join(stary, ", ")
			relag_1 := "#" + strconv.Itoa(hash+1) + " = IFCRELAGGREGATES('" + rel1_id + "', #2, '', '', #30, (" + starytxt + "));\n"
			fl.WriteString(relag_1)
			// IFCBUILDINGの行番号を列記
			rel2_id := mkuuid()
			relag_2 := "#" + strconv.Itoa(hash+2) + " = IFCRELAGGREGATES('" + rel2_id + "', #2, '', '', #24, (#30));\n"
			fl.WriteString(relag_2)
			// IFCSITEの行番号を列記
			rel3_id := mkuuid()
			relag_3 := "#" + strconv.Itoa(hash+3) + " = IFCRELAGGREGATES('" + rel3_id + "', #2, '', '', #1, (#24));\n"
			fl.WriteString(relag_3)

			// FOOTERセクションの書き込み
			fl.WriteString("ENDSEC;\n")
			fl.WriteString("END-10303-21;\n")

		}),
	))

	myApp.Run()

	// dialog.ShowFileSave(func(file fyne.URIWriteCloser, err error) {
	// 	log.Println("File path: ", file.URI().Path())
	// }, myWindow)
}
