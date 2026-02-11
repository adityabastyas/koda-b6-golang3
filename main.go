package main

import (
	"fmt"
	"koda-b6-golang3/lib"
)




func main() {

	nama := []string {
		"Adit", "Anton", "Wildan", "Aska", "Ghifar", "Hilmy", "Jaka" , "Hilal", "Vincent", "Arif", "Reza",
	}

	fmt.Println("daftar nama")
	fmt.Println(nama)

	var fromUser string
	fmt.Print("Cari nama :")
	fmt.Scan(&fromUser)

	hasil := lib.SearchPerson(nama, fromUser)

	if len(hasil) == 0 {
		fmt.Println("nama tidak ketemu")
	} else {
		fmt.Println("Hasil pencarian nama :", hasil)
	}


}
