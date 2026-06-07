package main 
import "fmt"

const NMAX = 999
var user string

type tagihan struct {
	Bulan, jenisTagihan, status string 
	tanggal, tahun int 
	nominal, sisaTagihan int 
}

type arrint [NMAX]tagihan

func main(){ 
	var n,jumlahdata int 
	var A arrint
	
	fmt.Println("Silahkan Login ^^ ")
	fmt.Print("Username : ")
	fmt.Scan(&user) 
	fmt.Println(" ")
	fmt.Println("Selamat Datang", user )
	fmt.Println(" ")
	
	n = -1
	
	for n != 0 {
	fmt.Println("----- SUBMENU -----")
	fmt.Println("1. Kelola Daftar Tagihan ")
	fmt.Println("2. Bayar Tagihan ")
	fmt.Println("3. Daftar Jatuh Tempo Tagihan")
	fmt.Println("4. Statistik Tagihan ")
	fmt.Println("0. Exit ")
	fmt.Println(" ")
	fmt.Print("Pilihan : ")
	fmt.Scan(&n)
	
	if n == 1 {
		catatanTagihan(&A, &jumlahdata)
	}else if n == 2{
		bayarTagihan(&A, jumlahdata)
	}else if n == 3{ 
		urutanTagihan(&A, jumlahdata)
	}else if n == 4 {
		//statistik(..) 
		fmt.Println("Pilihan 4")
	}else if n == 0{
		fmt.Println(" ")
		fmt.Println("Keluar dari submenu")
		fmt.Println("Terimakasih , Sampai Jumpa Kembali ", user )
	}else {	
		fmt.Println("Pilihan tidak valid")
	}
}
}

func catatanTagihan(A *arrint, jumlahdata *int ){  
	var pilihan, i, banyakD, hapus int 
	
	pilihan = -1
	
	for pilihan != 5 {
		fmt.Println(" ")
		fmt.Printf("Apa Yang %s Ingin Lakukan ?? \n", user)
		fmt.Println(" ")
		fmt.Println("1. Mau Menambahkan Catatan ")
		fmt.Println("2. Mau Mengubah Dari Awal Catatan  ")
		fmt.Println("3. Mau Menghapus Catatan ")
		fmt.Println("4. Melihat Data Sekarang ")
		fmt.Println("5. Kembali Ke Menu ")
		fmt.Println(" ")
		fmt.Print("Pilihan : ")
		fmt.Scan(&pilihan)
	
		if pilihan == 1 {
		fmt.Println("Berapa Banyak Data Yang  Mau di Masukan ?? ")
		fmt.Println(" ")
		fmt.Print("Jawaban : ")
		fmt.Scan(&banyakD) 
		fmt.Println(" ")
		fmt.Println("Masukan Data : ")
		fmt.Println("Jenis | Bulan | Tanggal | Tahun | Nominal")
		 
		
		for i = *jumlahdata ; i < *jumlahdata+banyakD ; i++ {
			fmt.Scan(&(*A)[i].jenisTagihan,&(*A)[i].Bulan,&(*A)[i].tanggal,&(*A)[i].tahun,&(*A)[i].nominal)
		
			(*A)[i].status = "Belum Lunas"
			(*A)[i].sisaTagihan = (*A)[i].nominal
		}
		
		*jumlahdata = *jumlahdata + banyakD
		
		fmt.Println(" ")
		fmt.Printf("Data %s Sudah Berhasil Tersimpan \n",user )
		fmt.Println(" ")
		
		fmt.Printf("Apa Yang %s Ingin Lakukan Selanjut nya ?? \n", user)
		fmt.Println("2. Mau Mengubah Dari Awal Catatan  ")
		fmt.Println("3. Mau Menghapus Catatan ")
		fmt.Println("4. Melihat Data Sekarang ")
		fmt.Println("5. Kembali Ke Menu ")
		fmt.Print("Pilihan : ")
		fmt.Scan(&pilihan)

		}else if  pilihan == 2 {
			fmt.Print("Berapa Banyak Data Yang  Mau di Masukan ?? ")
			fmt.Println(" ")
			fmt.Scan(&banyakD)
			fmt.Println("Masukan Data Baru")
			fmt.Println("Jenis | Bulan | Tanggal | Tahun | Nominal")
		
			for i = 0 ; i < banyakD ; i++ {
				fmt.Scan(&(*A)[i].jenisTagihan, &(*A)[i].Bulan, &(*A)[i].tanggal, &(*A)[i].tahun, &(*A)[i].nominal)
				(*A)[i].status = "Belum Lunas"
				(*A)[i].sisaTagihan = (*A)[i].nominal
			}
		
			*jumlahdata = banyakD
			fmt.Println("Data berhasil diubah!")
		
			fmt.Printf("Apa Yang %s Ingin Lakukan Selanjut nya ?? \n", user)
			fmt.Println("1. Mau Menambahkan Catatan ")
			fmt.Println("3. Mau Menghapus Catatan ")
			fmt.Println("4. Melihat Data Sekarang ")
			fmt.Println("5. Kembali Ke Menu ")
			fmt.Print("Pilihan : ")
			fmt.Scan(&pilihan)
		
		} else if pilihan == 3 {
			if *jumlahdata == 0 {
				fmt.Println("Anda tidak punya data. Silahkan isi data terlebih dahulu.")
			} else {
				fmt.Println("Pilih data yang akan dihapus")
				for i = 0 ; i < *jumlahdata; i++ {
					fmt.Println(i+1, (*A)[i].jenisTagihan, (*A)[i].Bulan, (*A)[i].tanggal, (*A)[i].tahun, (*A)[i].nominal, (*A)[i].sisaTagihan)
				}
				fmt.Println("Pilihan : ")
				fmt.Scan(&hapus)
				hapus =  hapus - 1
		
				if hapus < 0 || hapus >= *jumlahdata{
				fmt.Println("Data tidak valid untuk dihapus")
				} else {
					for i = hapus ; i < *jumlahdata-1 ; i++ {
						(*A)[i] = (*A)[i+1]
					}
			
					*jumlahdata = *jumlahdata - 1
				fmt.Println("Data berhasil dihapus!")
				}
			}
		} else if pilihan == 4 {
			if *jumlahdata == 0 {
				fmt.Println("Anda tidak punya data. Silahkan isi data terlebih dahulu.")
			}else{
				fmt.Printf("Berikut data catatan tagihan %s saat ini \n", user)
				for i = 0 ; i < *jumlahdata; i++ {
					fmt.Println((*A)[i].jenisTagihan, (*A)[i].Bulan, (*A)[i].tanggal, (*A)[i].tahun, (*A)[i].nominal, (*A)[i].sisaTagihan)
				}
			}
		} else if pilihan == 5 {
			fmt.Println("Kembali ke Submenu...")
		}else {	
			fmt.Println("Pilihan tidak valid")
		}
	}
}

func konversiBulan(bulan string) int {
	switch bulan {
		case "Januari":
			return 1
		case "Februari":
			return 2
		case "Maret":
			return 3
		case "April":
			return 4
		case "Mei":
			return 5
		case "Juni":
			return 6
		case "Juli":
			return 7
		case "Agustus":
			return 8
		case "September":
			return 9
		case "Oktober":
			return 10
		case "November":
			return 11
		case "Desember":
			return 12
		default:
			return 0
	}
}

func bandingkanJatuhTempo(t1, t2 tagihan) bool {
	var bulan1, bulan2 int
	
	if t1.tahun != t2.tahun {
		return t1.tahun < t2.tahun
	}
	
	bulan1 = konversiBulan(t1.Bulan)
	bulan2 = konversiBulan(t2.Bulan)
	if bulan1 != bulan2 {
		return bulan1 < bulan2
	}
	
	return t1.tanggal != t2.tanggal
}

func urutanTagihan(A *arrint, jumlahdata int) {
	var i, j int
	var key tagihan
	
	if jumlahdata == 0 {
		fmt.Println("Anda tidak punya data. Silahkan isi data terlebih dahulu.")
	} else {
		for i = 1; i < jumlahdata; i++ {
			key = (*A)[i]
			j = i - 1
			for j >= 0 && !bandingkanJatuhTempo((*A)[j], key) {
				(*A)[j+1] = (*A)[j]
				j--
			}
			(*A)[j+1] = key
		}
		fmt.Println(" ")
		fmt.Println("Daftar tagihan berdasarkan tenggat jatuh tempo terdekat")
		fmt.Printf("%-3s | %-10s | %-8s | %-8s | %-8s | %-10s | %-15s | %-12s\n","No", "Jenis", "Bulan", "Tanggal", "Tahun", "Nominal", "Status", "Sisa")
		fmt.Println("------------------------------------------------------------------------------------------------------------------------------------")
		
		for i = 0; i < jumlahdata; i++ {
			fmt.Printf("%-3d | %-10s | %-8s | %-8d | %-8d | %-10d | %-15s | %-12d\n", i+1,(*A)[i].jenisTagihan,(*A)[i].Bulan,(*A)[i].tanggal,(*A)[i].tahun,(*A)[i].nominal,(*A)[i].status,(*A)[i].sisaTagihan)
		}
	}
}
func bayarTagihan(A *arrint, jumlahdata int  ){
	var i, jumlahbayar int 
	
	urutanTagihan(A,jumlahdata)
	
	fmt.Println(" ")
	fmt.Scan(&i)
	fmt.Println("Masukan Jumlah Bayar : ")
	fmt.Scan(&jumlahbayar) 
	(*A)[i-1].sisaTagihan = (*A)[i-1].nominal - jumlahbayar 
	if (*A)[i-1].sisaTagihan == 0 {
		(*A)[i-1].status = "Selamat Sudah Lunas" 
	}
}