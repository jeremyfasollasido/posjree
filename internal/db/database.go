package db

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"posjree/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dsn := "host=127.0.0.1 user=admin password=J3r3my4@24 dbname=posjree port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto-migrate models
	err = db.AutoMigrate(
		&model.MasterLocation{},
		&model.Store{},
		&model.Branch{},
		&model.BusinessType{},
		&model.Role{},
		&model.User{},
		&model.VerificationOTP{})
	if err != nil {
		log.Fatal("Failed to auto-migrate models:", err)
	}

	var count int64
	db.Model(&model.MasterLocation{}).Count(&count)
	if count == 0 {
		err := SeedFromGithub(db)
		if err != nil {
			log.Fatal("Failed to seed master locations:", err)
		}
	}

	SeedRoles(db)
	SeedBusinessTypes(db)

	return db
}

func SeedRoles(db *gorm.DB) {
	roles := []model.Role{
		{Name: "Super Admin", RoleCode: "SA", Description: "Full access"},
		{Name: "Admin", RoleCode: "ADM", Description: "Access to all"},
		{Name: "Franchise Owner", RoleCode: "OWN", Description: "Owner access"},
		{Name: "Regional Manager", RoleCode: "RM", Description: "Regional access"},
		{Name: "Area Manager", RoleCode: "AM", Description: "Area access"},
		{Name: "Store Manager", RoleCode: "SM", Description: "Store access"},
		{Name: "Cashier", RoleCode: "CSH", Description: "Sales access"},
		{Name: "Inventory Clerk", RoleCode: "INV", Description: "Inventory access"},
	}
	for _, r := range roles {
		var existing model.Role
		if err := db.Where("name = ?", r.Name).First(&existing).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				db.Create(&r)
			} else {
				log.Println("Error seeding roles:", err)
			}
		}
	}
}

func SeedBusinessTypes(db *gorm.DB) {
	businessTypes := []model.BusinessType{
		//Food & Beverage
		{TypeName: "Coffee Shop & Cafe", Code: "CSC", Sector: "Food & Beverage", Description: "Usaha yang menyediakan kopi dan makanan ringan"},
		{TypeName: "Restaurant", Code: "RST", Sector: "Food & Beverage", Description: "Usaha yang menyediakan makanan lengkap"},
		{TypeName: "Bakery and Pastry", Code: "BKP", Sector: "Food & Beverage", Description: "Usaha yang menyediakan roti dan kue"},
		{TypeName: "Food Truck", Code: "FTK", Sector: "Food & Beverage", Description: "Usaha makanan yang beroperasi dari kendaraan"},
		{TypeName: "Catering Service", Code: "CTS", Sector: "Food & Beverage", Description: "Usaha yang menyediakan layanan katering untuk acara"},
		{TypeName: "Bar and Pub", Code: "BAP", Sector: "Food & Beverage", Description: "Usaha yang menyediakan minuman beralkohol dan hiburan"},
		{TypeName: "Juice Bar", Code: "JUB", Sector: "Food & Beverage", Description: "Usaha yang menyediakan jus dan minuman sehat"},

		//Fashion & Apparel
		{TypeName: "Clothing Store", Code: "CLS", Sector: "Fashion & Apparel", Description: "Usaha yang menjual pakaian"},
		{TypeName: "Shoes Store", Code: "SHS", Sector: "Fashion & Apparel", Description: "Usaha yang menjual sepatu"},
		{TypeName: "Bag and Accessories Store", Code: "BAS", Sector: "Fashion & Apparel", Description: "Usaha yang menjual tas dan aksesoris"},
		{TypeName: "Jewelry Store", Code: "JWL", Sector: "Fashion & Apparel", Description: "Usaha yang menjual perhiasan"},
		{TypeName: "Watch Store", Code: "WTS", Sector: "Fashion & Apparel", Description: "Usaha yang menjual jam tangan"},

		//Electronics & Technology
		{TypeName: "Electronics Store", Code: "ELS", Sector: "Electronics & Technology", Description: "Usaha yang menjual produk elektronik"},
		{TypeName: "Computer Store", Code: "CMP", Sector: "Electronics & Technology", Description: "Usaha yang menjual komputer dan aksesoris"},
		{TypeName: "Mobile Phone Store", Code: "MOB", Sector: "Electronics & Technology", Description: "Usaha yang menjual ponsel dan aksesoris"},
		{TypeName: "CCTV and Security", Code: "CCT", Sector: "Electronics & Technology", Description: "Usaha yang menjual kamera keamanan"},
		{TypeName: "Smart Home Store", Code: "SMH", Sector: "Electronics & Technology", Description: "Usaha yang menjual produk rumah pintar"},

		//Grocery & Daily Needs
		{TypeName: "Grocery Store", Code: "GRS", Sector: "Grocery & Daily Needs", Description: "Usaha yang menjual bahan makanan dan kebutuhan sehari-hari"},
		{TypeName: "Mini Market", Code: "MMT", Sector: "Grocery & Daily Needs", Description: "Usaha yang menjual kebutuhan sehari-hari dengan skala kecil"},
		{TypeName: "Convenience Store", Code: "CNV", Sector: "Grocery & Daily Needs", Description: "Usaha yang menyediakan kebutuhan cepat saji"},
		{TypeName: "Wholesale Store", Code: "WHS", Sector: "Grocery & Daily Needs", Description: "Usaha yang menjual produk secara grosir"},

		//Furniture & Home
		{TypeName: "Furniture Store", Code: "FNS", Sector: "Furniture & Home", Description: "Usaha yang menjual perabotan rumah"},
		{TypeName: "Home Decor Store", Code: "HDC", Sector: "Furniture & Home", Description: "Usaha yang menjual dekorasi rumah"},
		{TypeName: "Kitchenware Store", Code: "KWS", Sector: "Furniture & Home", Description: "Usaha yang menjual peralatan dapur"},
		{TypeName: "Bedding and Mattress", Code: "BDM", Sector: "Furniture & Home", Description: "Usaha yang menjual tempat tidur dan kasur"},

		//Books & Stationery
		{TypeName: "Bookstore", Code: "BKS", Sector: "Books & Stationery", Description: "Usaha yang menjual buku"},
		{TypeName: "Stationery Store", Code: "STA", Sector: "Books & Stationery", Description: "Usaha yang menjual alat tulis"},
		{TypeName: "Office Supplies", Code: "OFS", Sector: "Books & Stationery", Description: "Usaha yang menjual kebutuhan kantor"},

		//Toys & Hobbies
		{TypeName: "Toy Store", Code: "TYS", Sector: "Toys & Hobbies", Description: "Usaha yang menjual mainan"},
		{TypeName: "Hobby Store", Code: "HBY", Sector: "Toys & Hobbies", Description: "Usaha yang menjual barang hobi"},
		{TypeName: "Gaming Store", Code: "GMG", Sector: "Toys & Hobbies", Description: "Usaha yang menjual permainan dan konsol"},

		//Sports & Outdoors
		{TypeName: "Sporting Goods Store", Code: "SGS", Sector: "Sports & Outdoors", Description: "Usaha yang menjual perlengkapan olahraga"},
		{TypeName: "Bike Shop", Code: "BIK", Sector: "Sports & Outdoors", Description: "Usaha yang menjual sepeda dan aksesoris"},
		{TypeName: "Camping Gear Store", Code: "CMG", Sector: "Sports & Outdoors", Description: "Usaha yang menjual peralatan berkemah"},
		{TypeName: "Fitness Equipment", Code: "FTE", Sector: "Sports & Outdoors", Description: "Usaha yang menjual peralatan kebugaran"},

		//Health & Beauty
		{TypeName: "Pharmacy", Code: "PHR", Sector: "Health & Beauty", Description: "Usaha yang menjual obat-obatan dan kesehatan"},
		{TypeName: "Beauty Store", Code: "BTS", Sector: "Health & Beauty", Description: "Usaha yang menjual produk kecantikan"},
		{TypeName: "Skin Care Clinic", Code: "SCC", Sector: "Health & Beauty", Description: "Usaha yang menyediakan layanan perawatan kulit"},
		{TypeName: "Wellness Center", Code: "WLC", Sector: "Health & Beauty", Description: "Usaha yang menyediakan layanan kesehatan dan kesejahteraan"},
		{TypeName: "Optical Store", Code: "OPT", Sector: "Health & Beauty", Description: "Usaha yang menjual kacamata dan lensa"},

		//Vape & Smoke
		{TypeName: "Vape Store", Code: "VPS", Sector: "Vape & Smoke", Description: "Usaha yang menjual produk vape"},
		{TypeName: "Tobacco Shop", Code: "TBC", Sector: "Vape & Smoke", Description: "Usaha yang menjual produk tembakau"},

		//Pets & Animals
		{TypeName: "Pet Shop", Code: "PTS", Sector: "Pets & Animals", Description: "Usaha yang menjual produk untuk hewan peliharaan"},
		{TypeName: "Pet Clinic", Code: "PTC", Sector: "Pets & Animals", Description: "Usaha yang menyediakan layanan kesehatan hewan"},
		{TypeName: "Pet Grooming", Code: "PTG", Sector: "Pets & Animals", Description: "Usaha yang menyediakan layanan grooming hewan"},

		//Automotive
		{TypeName: "Car Dealership", Code: "CRD", Sector: "Automotive", Description: "Usaha yang menjual mobil"},
		{TypeName: "Motorcycle Dealership", Code: "MCD", Sector: "Automotive", Description: "Usaha yang menjual motor"},
		{TypeName: "Auto Parts Store", Code: "APS", Sector: "Automotive", Description: "Usaha yang menjual suku cadang mobil"},
		{TypeName: "Car Wash", Code: "CWS", Sector: "Automotive", Description: "Usaha yang menyediakan layanan Cuci mobil"},
		{TypeName: "Vehicle Rental", Code: "VHR", Sector: "Automotive", Description: "Usaha yang menyediakan layanan sewa kendaraan"},

		//Repair & Maintenance
		{TypeName: "Auto Repair Shop", Code: "ARS", Sector: "Repair & Maintenance", Description: "Usaha yang menyediakan layanan perbaikan kendaraan"},
		{TypeName: "Electronics Repair", Code: "ELR", Sector: "Repair & Maintenance", Description: "Usaha yang menyediakan layanan perbaikan elektronik"},
		{TypeName: "Phone Repair", Code: "PHR", Sector: "Repair & Maintenance", Description: "Usaha yang menyediakan layanan perbaikan ponsel"},
		{TypeName: "Furniture Repair", Code: "FNR", Sector: "Repair & Maintenance", Description: "Usaha yang menyediakan layanan perbaikan furnitur"},
		{TypeName: "Watch Repair", Code: "WTR", Sector: "Repair & Maintenance", Description: "Usaha yang menyediakan layanan perbaikan jam"},

		//Salon & Beauty Services
		{TypeName: "Salon", Code: "SAL", Sector: "Salon & Beauty Services", Description: "Usaha yang menyediakan layanan salon"},
		{TypeName: "Barbershop", Code: "BAR", Sector: "Salon & Beauty Services", Description: "Usaha yang menyediakan layanan potong rambut pria"},
		{TypeName: "Nail Salon", Code: "NLS", Sector: "Salon & Beauty Services", Description: "Usaha yang menyediakan layanan perawatan kuku"},
		{TypeName: "Spa", Code: "SPA", Sector: "Salon & Beauty Services", Description: "Usaha yang menyediakan layanan spa dan relaksasi"},

		//Cleaning Services
		{TypeName: "Cleaning Service", Code: "CLN", Sector: "Cleaning Services", Description: "Usaha yang menyediakan layanan kebersihan"},
		{TypeName: "Laundry Service", Code: "LND", Sector: "Cleaning Services", Description: "Usaha yang menyediakan layanan laundry"},
		{TypeName: "Dry Cleaning", Code: "DRY", Sector: "Cleaning Services", Description: "Usaha yang menyediakan layanan dry cleaning"},
		{TypeName: "Carpet Cleaning", Code: "CPC", Sector: "Cleaning Services", Description: "Usaha yang menyediakan layanan pembersihan karpet"},

		//IT & Professional Services
		{TypeName: "IT Services", Code: "ITS", Sector: "IT & Professional Services", Description: "Usaha yang menyediakan layanan teknologi informasi"},
		{TypeName: "Software Development", Code: "SWD", Sector: "IT & Professional Services", Description: "Usaha yang menyediakan layanan pengembangan perangkat lunak"},
		{TypeName: "Consulting Firm", Code: "CSF", Sector: "IT & Professional Services", Description: "Usaha yang menyediakan layanan konsultasi bisnis"},
		{TypeName: "Accounting Firm", Code: "ACF", Sector: "IT & Professional Services", Description: "Usaha yang menyediakan layanan akuntansi"},
		{TypeName: "Legal Services", Code: "LGS", Sector: "IT & Professional Services", Description: "Usaha yang menyediakan layanan hukum"},
		{TypeName: "Marketing Agency", Code: "MKA", Sector: "IT & Professional Services", Description: "Usaha yang menyediakan layanan pemasaran"},

		//Education & Training
		{TypeName: "Private School", Code: "PRS", Sector: "Education & Training", Description: "Usaha yang menyediakan pendidikan formal"},
		{TypeName: "Tutoring Center", Code: "TUT", Sector: "Education & Training", Description: "Usaha yang menyediakan layanan les privat"},
		{TypeName: "Language Center", Code: "LGC", Sector: "Education & Training", Description: "Usaha yang menyediakan pembelajaran bahasa"},
		{TypeName: "Music School", Code: "MUS", Sector: "Education & Training", Description: "Usaha yang menyediakan pembelajaran musik"},
		{TypeName: "Driving School", Code: "DRS", Sector: "Education & Training", Description: "Usaha yang menyediakan pembelajaran mengemudi"},
		{TypeName: "Computer Training", Code: "CTT", Sector: "Education & Training", Description: "Usaha yang menyediakan pelatihan komputer"},

		//Events & Entertainment
		{TypeName: "Event Planning", Code: "EVP", Sector: "Events & Entertainment", Description: "Usaha yang menyediakan layanan perencanaan acara"},
		{TypeName: "Photography Studio", Code: "PHO", Sector: "Events & Entertainment", Description: "Usaha yang menyediakan layanan fotografi"},
		{TypeName: "Videography", Code: "VID", Sector: "Events & Entertainment", Description: "Usaha yang menyediakan layanan videografi"},
		{TypeName: "Karaoke", Code: "KRK", Sector: "Events & Entertainment", Description: "Usaha yang menyediakan layanan karaoke"},
		{TypeName: "Game Center", Code: "GMC", Sector: "Events & Entertainment", Description: "Usaha yang menyediakan arena permainan"},
		{TypeName: "Bowling Alley", Code: "BWL", Sector: "Events & Entertainment", Description: "Usaha yang menyediakan fasilitas bowling"},
		{TypeName: "Cinema", Code: "CNM", Sector: "Events & Entertainment", Description: "Usaha yang menyediakan layanan bioskop"},
		{TypeName: "Concert Hall", Code: "CCH", Sector: "Events & Entertainment", Description: "Usaha yang menyediakan venue konser"},

		//Travel & Tourism
		{TypeName: "Travel Agency", Code: "TRA", Sector: "Travel & Tourism", Description: "Usaha yang menyediakan layanan perjalanan"},
		{TypeName: "Tour Guide Service", Code: "TGS", Sector: "Travel & Tourism", Description: "Usaha yang menyediakan layanan pemandu wisata"},
		{TypeName: "Hotel", Code: "HTL", Sector: "Travel & Tourism", Description: "Usaha yang menyediakan layanan penginapan"},
		{TypeName: "Homestay", Code: "HST", Sector: "Travel & Tourism", Description: "Usaha yang menyediakan penginapan rumahan"},
		{TypeName: "Guesthouse", Code: "GST", Sector: "Travel & Tourism", Description: "Usaha yang menyediakan penginapan sederhana"},
		{TypeName: "Car Rental", Code: "CAR", Sector: "Travel & Tourism", Description: "Usaha yang menyediakan sewa mobil"},

		//Real Estate
		{TypeName: "Real Estate Agent", Code: "REA", Sector: "Real Estate", Description: "Usaha yang menyediakan layanan agen properti"},
		{TypeName: "Property Management", Code: "PRM", Sector: "Real Estate", Description: "Usaha yang mengelola properti"},
		{TypeName: "Interior Design", Code: "IDR", Sector: "Real Estate", Description: "Usaha yang menyediakan layanan desain interior"},
		{TypeName: "Architectural Services", Code: "ARC", Sector: "Real Estate", Description: "Usaha yang menyediakan layanan arsitektur"},

		//Financial Services
		{TypeName: "Bank", Code: "BNK", Sector: "Financial Services", Description: "Usaha yang menyediakan layanan perbankan"},
		{TypeName: "Insurance", Code: "INS", Sector: "Financial Services", Description: "Usaha yang menyediakan layanan asuransi"},
		{TypeName: "Investment Firm", Code: "INV", Sector: "Financial Services", Description: "Usaha yang menyediakan layanan investasi"},
		{TypeName: "Pawn Shop", Code: "PAW", Sector: "Financial Services", Description: "Usaha yang menyediakan layanan gadai"},
		{TypeName: "Money Changer", Code: "MNC", Sector: "Financial Services", Description: "Usaha yang menyediakan layanan penukaran mata uang"},

		//Manufacturing - Food
		{TypeName: "Food Manufacturing", Code: "FDM", Sector: "Manufacturing - Food", Description: "Usaha yang memproduksi makanan dan minuman"},
		{TypeName: "Beverage Manufacturing", Code: "BVM", Sector: "Manufacturing - Food", Description: "Usaha yang memproduksi minuman"},
		{TypeName: "Snack Manufacturing", Code: "SNM", Sector: "Manufacturing - Food", Description: "Usaha yang memproduksi makanan ringan"},

		//Manufacturing - Textiles & Apparel
		{TypeName: "Textile Manufacturing", Code: "TXM", Sector: "Manufacturing - Textiles", Description: "Usaha yang memproduksi tekstil"},
		{TypeName: "Garment Manufacturing", Code: "GRM", Sector: "Manufacturing - Textiles", Description: "Usaha yang memproduksi pakaian jadi"},
		{TypeName: "Shoe Manufacturing", Code: "SHM", Sector: "Manufacturing - Textiles", Description: "Usaha yang memproduksi sepatu"},

		//Manufacturing - Electronics
		{TypeName: "Electronics Manufacturing", Code: "ELM", Sector: "Manufacturing - Electronics", Description: "Usaha yang memproduksi produk elektronik"},
		{TypeName: "Circuit Board Manufacturing", Code: "CBM", Sector: "Manufacturing - Electronics", Description: "Usaha yang memproduksi papan sirkuit"},
		{TypeName: "Semiconductor Manufacturing", Code: "SCM", Sector: "Manufacturing - Electronics", Description: "Usaha yang memproduksi semikonduktor"},

		//Manufacturing - Furniture & Wood
		{TypeName: "Furniture Manufacturing", Code: "FNM", Sector: "Manufacturing - Furniture", Description: "Usaha yang memproduksi perabotan rumah"},
		{TypeName: "Woodworking", Code: "WDW", Sector: "Manufacturing - Furniture", Description: "Usaha yang mengerjakan produk kayu"},
		{TypeName: "Mattress Manufacturing", Code: "MTM", Sector: "Manufacturing - Furniture", Description: "Usaha yang memproduksi kasur"},

		//Manufacturing - Automotive & Machinery
		{TypeName: "Automotive Manufacturing", Code: "ATM", Sector: "Manufacturing - Automotive", Description: "Usaha yang memproduksi kendaraan bermotor"},
		{TypeName: "Auto Parts Manufacturing", Code: "APM", Sector: "Manufacturing - Automotive", Description: "Usaha yang memproduksi suku cadang kendaraan"},
		{TypeName: "Machinery Manufacturing", Code: "MCM", Sector: "Manufacturing - Automotive", Description: "Usaha yang memproduksi mesin"},
		{TypeName: "Metal Fabrication", Code: "MTF", Sector: "Manufacturing - Automotive", Description: "Usaha yang memproduksi produk logam"},

		//Manufacturing - Chemical & Pharmaceutical
		{TypeName: "Chemical Manufacturing", Code: "CHM", Sector: "Manufacturing - Chemical", Description: "Usaha yang memproduksi bahan kimia"},
		{TypeName: "Pharmaceutical Manufacturing", Code: "PHM", Sector: "Manufacturing - Chemical", Description: "Usaha yang memproduksi obat-obatan"},
		{TypeName: "Cosmetics Manufacturing", Code: "CSM", Sector: "Manufacturing - Chemical", Description: "Usaha yang memproduksi kosmetik"},
		{TypeName: "Soap and Detergent Manufacturing", Code: "SDM", Sector: "Manufacturing - Chemical", Description: "Usaha yang memproduksi sabun dan deterjen"},

		//Non-Profit
		{TypeName: "Non-Profit Organization", Code: "NPO", Sector: "Non-Profit", Description: "Organisasi yang berfokus pada tujuan sosial"},
		{TypeName: "Foundation", Code: "FND", Sector: "Non-Profit", Description: "Organisasi nirlaba untuk tujuan tertentu"},

		//Others
		{TypeName: "Others", Code: "OTH", Sector: "Others", Description: "Usaha yang tidak termasuk dalam kategori lain"},
	}
	for _, bt := range businessTypes {
		db.FirstOrCreate(&bt, model.BusinessType{Code: bt.Code})
	}
}

func SeedFromGithub(db *gorm.DB) error {
	log.Println("Sedang mengunduh data wilayah dari GitHub...")

	baseURL := "https://raw.githubusercontent.com/ridwaanhall/wilayah-indonesia/refs/heads/main/data/"

	// 1. Helper untuk Fetch JSON
	fetch := func(endpoint string) []map[string]interface{} {
		resp, err := http.Get(baseURL + endpoint)
		if err != nil {
			log.Fatalf("Gagal mengambil %s: %v", endpoint, err)
		}
		defer resp.Body.Close()
		var data []map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&data)
		return data
	}

	//Take all the data from github
	provData := fetch("provinsi.json")
	cityData := fetch("kabupaten.json")
	distData := fetch("kecamatan.json")
	villData := fetch("desa.json")

	// 3. Mapping ID -> Nama agar proses gabung cepat
	provMap := make(map[int]string)
	for _, p := range provData {
		provMap[int(p["kode"].(float64))] = p["nama"].(string)
	}

	cityMap := make(map[int]map[string]interface{})
	for _, c := range cityData {
		cityMap[int(c["kode"].(float64))] = c
	}

	distMap := make(map[int]map[string]interface{})
	for _, d := range distData {
		distMap[int(d["kode"].(float64))] = d
	}

	// 4. Flattening ke satu struktur tabel MasterLocation
	var finalBatch []model.MasterLocation
	log.Println("Memproses penggabungan data (Flattening)...")

	for _, v := range villData {
		vKode := int(v["kode"].(float64))
		vNama := v["nama"].(string)

		// Ambil info Kecamatan dari parent desa
		parentDist := v["parent"].(map[string]interface{})
		distID := int(parentDist["kode"].(float64))

		// Ambil info Kota dari distMap
		dInfo := distMap[distID]
		parentCity := dInfo["parent"].(map[string]interface{})
		cityID := int(parentCity["kode"].(float64))

		// Ambil info Provinsi dari cityMap
		cInfo := cityMap[cityID]
		parentProv := cInfo["parent"].(map[string]interface{})
		provID := int(parentProv["kode"].(float64))

		// Gabungkan jadi satu baris
		finalBatch = append(finalBatch, model.MasterLocation{
			VillageCode:  fmt.Sprintf("%d", vKode),
			VillageName:  vNama,
			DistrictName: dInfo["nama"].(string),
			CityName:     cInfo["nama"].(string),
			ProvinceName: provMap[provID],
			FullAddress:  fmt.Sprintf("%s, %s, %s, %s", vNama, dInfo["nama"].(string), cInfo["nama"].(string), provMap[provID]),
		})
	}

	// 5. Simpan ke PostgreSQL
	log.Printf("Menyimpan %d baris data ke database...", len(finalBatch))
	return db.CreateInBatches(finalBatch, 1000).Error
}
