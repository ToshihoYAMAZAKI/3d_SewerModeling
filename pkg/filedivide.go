package pkg

import (
	"bufio"
	"io"
	"os"
	"strings"

	"log"
)

// DivideLine は下水道管渠データを材質別に分類する
func DivideLine(fn string) error {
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

	wfl1, er := os.Create("data/cera_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer wfl1.Close()

	wfl2, er := os.Create("data/hume_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer wfl2.Close()

	wfl3, er := os.Create("data/vinyl_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer wfl3.Close()

	wfl4, er := os.Create("data/shield_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer wfl4.Close()

	wfl5, er := os.Create("data/concre_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer wfl5.Close()

	wfl6, er := os.Create("data/frp_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer wfl6.Close()

	wfl7, er := os.Create("data/other_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer wfl7.Close()

	wfl8, er := os.Create("data/unknown_list.txt")
	if er != nil {
		log.Fatal(er)
	}
	defer wfl8.Close()

	r := bufio.NewReader(rfl)
	w1 := bufio.NewWriter(wfl1)
	w2 := bufio.NewWriter(wfl2)
	w3 := bufio.NewWriter(wfl3)
	w4 := bufio.NewWriter(wfl4)
	w5 := bufio.NewWriter(wfl5)
	w6 := bufio.NewWriter(wfl6)
	w7 := bufio.NewWriter(wfl7)
	w8 := bufio.NewWriter(wfl8)

	for {
		row, er := r.ReadString('\n')
		if er != nil && er != io.EOF {
			log.Fatal(er)
		}
		if er == io.EOF && len(row) == 0 {
			break
		}
		if strings.Contains(row, "陶管(T)") {
			// log.Println("陶管")
			_, er = w1.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			w1.Flush()
		}
		if strings.Contains(row, "ヒューム管(H)") {
			// log.Println("ヒューム管")
			_, er = w2.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			w2.Flush()
		}
		if strings.Contains(row, "塩化ビニール管(V)") {
			// log.Println("塩化ビニール管")
			_, er = w3.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			w3.Flush()
		}
		if strings.Contains(row, "シールド管(L)") {
			// log.Println("シールド管")
			_, er = w4.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			w4.Flush()
		}
		if strings.Contains(row, "コンクリート管(C)") {
			// log.Println("コンクリート管")
			_, er = w5.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			w5.Flush()
		}
		if strings.Contains(row, "Ｆ．Ｒ．Ｐ．(F)") {
			// log.Println("Ｆ．Ｒ．Ｐ．")
			_, er = w6.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			w6.Flush()
		}
		if strings.Contains(row, "その他") {
			// log.Println("その他")
			_, er = w7.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			w7.Flush()
		}
		if strings.Contains(row, "不明") {
			// log.Println("不明")
			_, er = w8.WriteString(row)
			if er != nil {
				log.Fatal(er)
			}
			w8.Flush()
		}
	}
	if er != nil {
		log.Fatal(er)
	}
	return nil
}
