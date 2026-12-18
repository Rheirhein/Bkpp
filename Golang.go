package main

import ("fmt")

func main() {
	var waktumasuk, waktukeluar, waktuparkir, i, n int
	var bayarparkir bool
	var biayaparkir float64
	fmt.Print("Masukan Jam Masuk dan Jam Keluar (Contoh : 0800 2200) : ")
	fmt.Scanf("%d %d", &waktumasuk, &waktukeluar)
	
	if waktumasuk > 2400 || waktukeluar > 2400 || waktumasuk < 800 || waktukeluar < 800{
		fmt.Println("ERORR : Bilangan Input Salah")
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