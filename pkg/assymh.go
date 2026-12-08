package pkg

import (
	"log"
)

// AssyMHは組立マンホール各部の高さを決める
func AssyMH(katashiki string, diff, hutapai, t1 float64) (pai1, pai2, ecty, ring2, shaw1, tyoku, kutai, shaw2, t2, teiban float64) {
	// if diff == 0 {
	// 	pai1 = 600
	// 	pai2 = 600
	// 	tyoku = 0
	// 	kutai = 0
	// 	ring2 = 0
	// 	shaw1 = 0
	// 	t2 = 0
	// 	teiban = 0
	// 	ecty = 0
	// } else if katashiki == "標準円形0号丸" || katashiki == "標準円形1号丸" {
	if katashiki == "標準円形0号丸" || katashiki == "標準円形1号丸" {
		if katashiki == "標準円形0号丸" {
			pai1 = 900
			pai2 = 900
		} else if katashiki == "標準円形1号丸" {
			pai1 = 900
			pai2 = 900
		}

		if diff < 1670 {
			tyoku = 300
			kutai = 600
		} else if diff >= 1670 && diff < 2170 {
			tyoku = 600
			kutai = 600
		} else if diff >= 2170 && diff < 2270 {
			tyoku = 900
			kutai = 600
		} else if diff >= 2270 && diff < 2770 {
			tyoku = 900
			kutai = 900
		} else if diff >= 2770 && diff < 3070 {
			tyoku = 900
			kutai = 1200
		} else if diff >= 3070 && diff < 3370 {
			tyoku = 1200
			kutai = 1200
		} else if diff >= 3370 && diff < 3670 {
			tyoku = 1200
			kutai = 1500
		} else if diff >= 3670 && diff < 3970 {
			tyoku = 1500
			kutai = 1500
		} else if diff >= 3970 && diff < 4270 {
			tyoku = 1500
			kutai = 1800
		} else if diff >= 4270 && diff < 4570 {
			tyoku = 1800
			kutai = 1800
		}
		top := diff - (110 + 110 + tyoku + kutai)
		if top <= 350 {
			ring2 = 50
			shaw1 = 300
		} else if top > 350 && top <= 450 {
			ring2 = 150
			shaw1 = 300
		} else if top > 450 && top <= 550 {
			ring2 = 100
			shaw1 = 450
		} else if top > 550 && top <= 650 {
			ring2 = 50
			shaw1 = 600
		} else if top > 650 && top <= 750 {
			ring2 = 150
			shaw1 = 600
		}
		if diff > 4570 {
			shaw2 = diff - 4570 // 円形1号丸の場合の処理をどうするか？
			log.Println("円形0号丸・1号丸規格外: ", katashiki, shaw2)
			// lg := math.Ceil(shaw2 / 300)
			// tyoku = 1800
			// kutai = 1800 + 300*lg
			// ring2 = 150
			// shaw1 = 600
		}
		t2 = 250
		teiban = 350
		ecty = (pai1/2 + t2) - (hutapai/2 + t1)
	} else if katashiki == "標準円形2号丸" {
		pai1 = 1200
		pai2 = 1200
		if diff < 2320 {
			tyoku = 600
			kutai = 900
		} else if diff >= 2320 && diff < 2620 {
			tyoku = 600
			kutai = 1200
		} else if diff >= 2620 && diff < 2920 {
			tyoku = 600
			kutai = 1500
		} else if diff >= 2920 && diff < 3220 {
			tyoku = 600
			kutai = 1800
		} else if diff >= 3220 && diff < 3520 {
			tyoku = 600
			kutai = 2100
		} else if diff >= 3520 && diff < 3820 {
			tyoku = 600
			kutai = 2400
		} else if diff >= 3820 && diff < 4120 {
			tyoku = 900
			kutai = 2400
		} else if diff >= 4120 && diff < 4420 {
			tyoku = 1200
			kutai = 2400
		} else if diff >= 4420 && diff < 4720 {
			tyoku = 1500
			kutai = 2400
		} else if diff >= 4720 && diff < 5020 {
			tyoku = 1800
			kutai = 2400
		} else if diff >= 5020 && diff < 5320 {
			tyoku = 2100
			kutai = 2400
		} else if diff >= 5320 && diff < 5770 {
			tyoku = 2400
			kutai = 2400
		}
		top := diff - (110 + 110 + tyoku + kutai)
		if top <= 350 {
			ring2 = 50
			shaw1 = 300
		} else if top > 350 && top <= 400 {
			ring2 = 100
			shaw1 = 300
		} else if top > 400 && top <= 450 {
			ring2 = 150
			shaw1 = 300
		} else if top > 450 && top <= 500 {
			ring2 = 50
			shaw1 = 450
		} else if top > 500 && top <= 550 {
			ring2 = 100
			shaw1 = 450
		} else if top > 550 && top <= 600 {
			ring2 = 150
			shaw1 = 450
		} else if top > 560 && top <= 650 {
			ring2 = 50
			shaw1 = 600
		} else if top > 650 && top <= 700 {
			ring2 = 100
			shaw1 = 600
		} else if top > 700 && top <= 750 {
			ring2 = 150
			shaw1 = 600
		}
		if diff > 5770 {
			shaw2 = diff - 5770 // 円形2号丸の場合の処理をどうするか？
			log.Println("円形2号丸規格外: ", katashiki, shaw2)
			// lg := math.Ceil(shaw2 / 300)
			// tyoku = 2400
			// kutai = 2400 + 300*lg
			// ring2 = 150
			// shaw1 = 600
		}
		t2 = 250
		teiban = 350
		ecty = (pai1/2 + t2) - (hutapai/2 + t1)
	} else if katashiki == "標準円形3号丸" {
		pai1 = 1500
		pai2 = 1500
		if diff < 2620 {
			tyoku = 600
			kutai = 1200
		} else if diff >= 2620 && diff < 2920 {
			tyoku = 600
			kutai = 1500
		} else if diff >= 2920 && diff < 3220 {
			tyoku = 600
			kutai = 1800
		} else if diff >= 3220 && diff < 3520 {
			tyoku = 600
			kutai = 2100
		} else if diff >= 3520 && diff < 3820 {
			tyoku = 600
			kutai = 2400
		} else if diff >= 38250 && diff < 4120 {
			tyoku = 900
			kutai = 2400
		} else if diff >= 4120 && diff < 4420 {
			tyoku = 1200
			kutai = 2400
		} else if diff >= 4420 && diff < 4720 {
			tyoku = 1500
			kutai = 2400
		} else if diff >= 4720 && diff < 5020 {
			tyoku = 1800
			kutai = 2400
		} else if diff >= 5020 && diff < 5320 {
			tyoku = 2100
			kutai = 2400
		} else if diff >= 5320 && diff < 5770 {
			tyoku = 2400
			kutai = 2400
		}
		top := diff - (110 + 110 + tyoku + kutai)
		if top <= 350 {
			ring2 = 50
			shaw1 = 300
		} else if top > 350 && top <= 400 {
			ring2 = 100
			shaw1 = 300
		} else if top > 400 && top <= 450 {
			ring2 = 150
			shaw1 = 300
		} else if top > 450 && top <= 500 {
			ring2 = 50
			shaw1 = 450
		} else if top > 500 && top <= 550 {
			ring2 = 100
			shaw1 = 450
		} else if top > 550 && top <= 600 {
			ring2 = 150
			shaw1 = 450
		} else if top > 560 && top <= 650 {
			ring2 = 50
			shaw1 = 600
		} else if top > 650 && top <= 700 {
			ring2 = 100
			shaw1 = 600
		} else if top > 700 && top <= 750 {
			ring2 = 150
			shaw1 = 600
		}
		if diff > 5770 {
			shaw2 = diff - 5770 // 円形3号丸の場合の処理をどうするか？
			log.Println("円形3号丸規格外: ", katashiki, shaw2)
			// lg := math.Ceil(shaw2 / 300)
			// tyoku = 2400
			// kutai = 2400 + 300*lg
			// ring2 = 150
			// shaw1 = 600
		}
		t2 = 250
		teiban = 350
		ecty = (pai1/2 + t2) - (hutapai/2 + t1)
	} else {
		pai1 = 600
		pai2 = 600

		if diff < 1720 {
			tyoku = 300
			kutai = 600
		} else if diff >= 1720 && diff < 2020 {
			tyoku = 300
			kutai = 900
		} else if diff >= 2020 && diff < 2320 {
			tyoku = 600
			kutai = 900
		} else if diff >= 2320 && diff < 2770 {
			tyoku = 900
			kutai = 900
		}
		top := diff - (110 + 110 + tyoku + kutai)
		if top <= 350 {
			ring2 = 50
			shaw1 = 300
		} else if top > 350 && top <= 400 {
			ring2 = 100
			shaw1 = 300
		} else if top > 400 && top <= 450 {
			ring2 = 150
			shaw1 = 300
		} else if top > 450 && top <= 500 {
			ring2 = 50
			shaw1 = 450
		} else if top > 500 && top <= 550 {
			ring2 = 100
			shaw1 = 450
		} else if top > 550 && top <= 600 {
			ring2 = 150
			shaw1 = 450
		} else if top > 600 && top <= 650 {
			ring2 = 50
			shaw1 = 600
		} else if top > 650 && top <= 700 {
			ring2 = 100
			shaw1 = 600
		} else if top > 700 && top <= 750 {
			ring2 = 150
			shaw1 = 600
		}
		if diff > 2770 {
			shaw2 = diff - 2770 // 特殊の場合の処理をどうするか？
			log.Println("特殊規格外: ", katashiki, shaw2)
			// lg := math.Ceil(shaw2 / 300)
			// tyoku = 900
			// kutai = 900 + 300*lg
			// ring2 = 150
			// shaw1 = 600
		}
		t2 = 100
		teiban = 200
		ecty = (pai1/2 + t2) - (hutapai/2 + t1)
	}

	return pai1, pai2, ecty, ring2, shaw1, tyoku, kutai, shaw2, t2, teiban
}
