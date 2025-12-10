package main

import "fmt"

func main()  {
	var nilaiAkhir = 90
	var nilaiAbsensi = 80

	var lulusNilaiAkhir = nilaiAkhir > 80
	var lulusNilaiAbsensi = nilaiAbsensi > 80

	var lulus = lulusNilaiAkhir && lulusNilaiAbsensi

	fmt.Println(lulus)
}