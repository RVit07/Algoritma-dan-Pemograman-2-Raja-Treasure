package main

import ( //penggunaan bufio utk penambahan spasi pada output dipadukan dengan string
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Kandidat struct {
	NomorUrut int
	Nama      string
	VisiMisi  string
	Suara     int
}

var daftarKandidat []Kandidat
var totalSuaraMasuk int

func tambahKandidat(nomor int, nama string, visiMisi string) {
	for i := 0; i < len(daftarKandidat); i++ {
		if daftarKandidat[i].NomorUrut == nomor {
			fmt.Println("Gagal: Kandidat dengan nomor urut tersebut sudah ada.")
			return
		}
	}
	kandidatBaru := Kandidat{
		NomorUrut: nomor,
		Nama:      nama,
		VisiMisi:  visiMisi,
		Suara:     0,
	}
	daftarKandidat = append(daftarKandidat, kandidatBaru)
	fmt.Println("*Sukses menambah*")
}

func ubahKandidat(nomor int, namaBaru string, visiMisiBaru string) {
	idx := sequentialSearchIndex(nomor)
	if idx == -1 {
		fmt.Println("Tidak ada kandidat")
		return
	}
	daftarKandidat[idx].Nama = namaBaru
	daftarKandidat[idx].VisiMisi = visiMisiBaru
	fmt.Println("*Sukses mengubah*")
}

func hapusKandidat(nomor int) {
	idx := sequentialSearchIndex(nomor)
	if idx == -1 {
		fmt.Println("Tidak ada kandidat")
		return
	}
	totalSuaraMasuk -= daftarKandidat[idx].Suara
	daftarKandidat = append(daftarKandidat[:idx], daftarKandidat[idx+1:]...)
	fmt.Println("*Sukses menghapus kandidat*")
}

func tambahSuara(nomor int, jumlah int) {
	idx := sequentialSearchIndex(nomor)
	if idx == -1 {
		fmt.Println("Tidak ada kandidat")
		return
	}
	daftarKandidat[idx].Suara += jumlah
	totalSuaraMasuk += jumlah
	fmt.Println("*Sukses mengaspirasikan suara*")
}

func sequentialSearchIndex(nomor int) int {
	for i := 0; i < len(daftarKandidat); i++ {
		if daftarKandidat[i].NomorUrut == nomor {
			return i
		}
	}
	return -1
}

func Sequential(nomor int) {
	idx := sequentialSearchIndex(nomor)
	if idx != -1 {
		k := daftarKandidat[idx]
		fmt.Printf("Nomor Urut: %d\nNama: %s\nVisi-Misi: %s\nJumlah Suara: %d\n", k.NomorUrut, k.Nama, k.VisiMisi, k.Suara)
	} else {
		fmt.Println("Kandidat tidak bisa ditemukan")
	}
}

func Binary(nomor int) {
	urutkanNomorInsertion()
	low := 0
	high := len(daftarKandidat) - 1
	for low <= high {
		mid := low + (high-low)/2
		if daftarKandidat[mid].NomorUrut == nomor {
			k := daftarKandidat[mid]
			fmt.Printf("Nomor Urut: %d\nNama: %s\nVisi-Misi: %s\nJumlah Suara: %d\n", k.NomorUrut, k.Nama, k.VisiMisi, k.Suara)
			return
		} else if daftarKandidat[mid].NomorUrut < nomor {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	fmt.Println("Kandidat tidak bisa ditemukan")
}

func urutkanSuaraSelection() {
	n := len(daftarKandidat)
	for i := 0; i < n-1; i++ {
		maxIdx := i
		for j := i + 1; j < n; j++ {
			if daftarKandidat[j].Suara > daftarKandidat[maxIdx].Suara {
				maxIdx = j
			}
		}
		daftarKandidat[i], daftarKandidat[maxIdx] = daftarKandidat[maxIdx], daftarKandidat[i]
	}
}

func urutkanNomorInsertion() {
	n := len(daftarKandidat)
	for i := 1; i < n; i++ {
		key := daftarKandidat[i]
		j := i - 1
		for j >= 0 && daftarKandidat[j].NomorUrut > key.NomorUrut {
			daftarKandidat[j+1] = daftarKandidat[j]
			j = j - 1
		}
		daftarKandidat[j+1] = key
	}
}

func Statistik() {
	fmt.Printf("Total Suara Masuk: %d\n", totalSuaraMasuk)
	if totalSuaraMasuk == 0 {
		for i := 0; i < len(daftarKandidat); i++ {
			fmt.Printf("Nomor %d - %s: 0.00%%\n", daftarKandidat[i].NomorUrut, daftarKandidat[i].Nama)
		}
		return
	}
	for i := 0; i < len(daftarKandidat); i++ {
		k := daftarKandidat[i]
		persentase := (float64(k.Suara) / float64(totalSuaraMasuk)) * 100
		fmt.Printf("Nomor %d - %s: %.2f%% (%d suara)\n", k.NomorUrut, k.Nama, persentase, k.Suara)
	}
}

func tampilkanSemuaKandidat() {
	if len(daftarKandidat) == 0 {
		fmt.Println("Tidak ada data kandidat")
		return
	}
	for i := 0; i < len(daftarKandidat); i++ {
		k := daftarKandidat[i]
		fmt.Printf("Nomor urut %d (%s)\n Suara: %d\n Visi-Misi: %s\n", k.NomorUrut, k.Nama, k.Suara, k.VisiMisi)
		fmt.Println()
	}
}

func main() {
	var pilihan int
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println()
		fmt.Println("-------------------------------------------------")
		fmt.Println("1. Tambah Profil Kandidat")
		fmt.Println("2. Ubah Profil Kandidat")
		fmt.Println("3. Hapus Profil Kandidat")
		fmt.Println("4. Catat Akumulasi Suara Masuk")
		fmt.Println("5. Cari Kandidat (Sequential Search)")
		fmt.Println("6. Cari Kandidat (Binary Search)")
		fmt.Println("7. Urutkan Kandidat Berdasarkan Suara Terbanyak (Selection Sort)")
		fmt.Println("8. Urutkan Kandidat Berdasarkan Nomor Urut (Insertion Sort)")
		fmt.Println("9. Tampilkan Statistik & Total Suara")
		fmt.Println("10. Tampilkan Semua Data Kandidat")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilihan)
		fmt.Println("-------------------------------------------------")
		fmt.Println()

		if pilihan == 0 {
			break
		}

		reader.ReadString('\n') // menghapus karakter newline (\n) dari fmt.Scan sebelumnya agar input text selanjutnya tidak terlewat secara otomatis

		switch pilihan {
		case 1:
			var nomor int
			var nama, visiMisi string

			fmt.Print("Masukkan Nomor Urut: ")
			fmt.Scan(&nomor)
			reader.ReadString('\n')

			fmt.Print("Masukkan Nama: ")
			nama, _ = reader.ReadString('\n')
			nama = strings.TrimSpace(nama)

			fmt.Print("Masukkan Visi-Misi: ")
			visiMisi, _ = reader.ReadString('\n')
			visiMisi = strings.TrimSpace(visiMisi)

			tambahKandidat(nomor, nama, visiMisi)
            
		case 2:
			var nomor int
			var namaBaru, visiMisiBaru string
            
			fmt.Print("Masukkan nomor kandidat yang ingin diubah: ")
			fmt.Scan(&nomor)
			reader.ReadString('\n')

			fmt.Print("Masukkan Nama Baru: ")
			namaBaru, _ = reader.ReadString('\n')
			namaBaru = strings.TrimSpace(namaBaru)

			fmt.Print("Masukkan Visi-Misi Baru: ")
			visiMisiBaru, _ = reader.ReadString('\n')
			visiMisiBaru = strings.TrimSpace(visiMisiBaru)
            
			ubahKandidat(nomor, namaBaru, visiMisiBaru)
            
		case 3:
			var nomor int
			fmt.Print("Masukkan nomor kandidat yang ingin dihapus: ")
			fmt.Scan(&nomor)
			hapusKandidat(nomor)
            
		case 4:
			var nomor, suara int
			fmt.Print("Masukkan nomor urut kandidat: ")
			fmt.Scan(&nomor)
			fmt.Print("Masukkan Jumlah Suara Tambahan: ")
			fmt.Scan(&suara)
			tambahSuara(nomor, suara)
            
		case 5:
			var nomor int
			fmt.Print("Masukkan nomor urut yang dicari: ")
			fmt.Scan(&nomor)
			Sequential(nomor)
            
		case 6:
			var nomor int
			fmt.Print("Masukkan nomor urut yang dicari: ")
			fmt.Scan(&nomor)
			Binary(nomor)
            
		case 7:
			urutkanSuaraSelection()
			fmt.Println("Kandidat urut berdasarkan perolehan suara terbanyak")
			tampilkanSemuaKandidat()
            
		case 8:
			urutkanNomorInsertion()
			fmt.Println("Kandidat berdasarkan nomor urut")
			tampilkanSemuaKandidat()
            
		case 9:
			Statistik()
            
		case 10:
			tampilkanSemuaKandidat()
            
		default:
			fmt.Println("Pilihan menu tidak ada")
		}
	}
}