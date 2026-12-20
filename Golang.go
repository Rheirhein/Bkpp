package main

import (
	"fmt"
)

func main() {
	var waktumasuk, waktukeluar, waktuparkir, i, n, mk, mm int
	var bayarparkir bool
	var biayaparkir float64
	fmt.Print("Masukan Jam Masuk dan Jam Keluar (Contoh : 0800 2200) : ")
	fmt.Scanf("%d %d", &waktumasuk, &waktukeluar)
    mk = waktukeluar % 100
	mm = waktumasuk % 100

	if waktumasuk > 2359 || waktukeluar > 2359 || waktumasuk < 100 || waktukeluar < 100 || mk > 59 || mm > 59{
		fmt.Println("ERORR : Bilangan Input Salah", string('X'))
	} else if waktukeluar < waktumasuk {
		fmt.Println("ERORR : Program Tidak Melayani Parkir Lebih Dari 24 Jam")	
	} else if waktukeluar < 800 || waktumasuk < 800 {
		fmt.Println("Parkir Tutup")	
	} else {
		waktumasuk = waktumasuk * 60
		waktukeluar = waktukeluar * 60
		waktuparkir = waktukeluar - waktumasuk
		bayarparkir = waktuparkir > 6000

		if waktumasuk > 132000 || waktumasuk < 48000 || waktukeluar > 132000 || waktukeluar < 48000 {
			fmt.Println("Parkir Tutup")
		} else if bayarparkir == false {
			biayaparkir = 0
			fmt.Println("(Biaya Parkir : Rp.", biayaparkir, ")")
		} else if bayarparkir == true {
			biayaparkir = 5000
			n = waktuparkir/6000 - 1

			for i = 1; i <= n; i += 1 {
				biayaparkir = biayaparkir + float64(2000)
			}
			fmt.Println("(Biaya Parkir : Rp.", biayaparkir, ")")
		}
	}
}
