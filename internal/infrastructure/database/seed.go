package database

import "database/sql"

type indicatorSeed struct {
	key       string
	label     string
	text      string
	sortOrder int
}

var defaultIndicatorDocs = []indicatorSeed{
	{
		key:       "rsi",
		label:     "📊 RSI",
		sortOrder: 1,
		text: `📊 *RSI — Relative Strength Index*

*Apa itu?*
Mengukur momentum harga: seberapa cepat dan besar pergerakan naik vs turun dalam 14 hari terakhir. Range 0–100.

*Rumus:*
RSI = 100 − (100 / (1 + RS))
RS = rata-rata kenaikan 14 hari ÷ rata-rata penurunan 14 hari
_(menggunakan Wilder's Smoothing, bukan SMA biasa)_

*Threshold & skor:*
• RSI < 40 → +1 poin — Momentum melemah, mulai waspada
• RSI < 30 → +2 poin — Oversold standar industri. Hanya terjadi ~15% waktu, sering diikuti reversal
• RSI < 20 → +3 poin — Oversold ekstrem, panic selling masif

*Kenapa 30?*
J. Welles Wilder (1978) menetapkan 30/70 setelah backtesting ekstensif. Secara empiris, RSI < 30 adalah kondisi "abnormal" yang tidak sustainable — pasar cenderung kembali ke keseimbangan.`,
	},
	{
		key:       "bb",
		label:     "📉 Bollinger Bands",
		sortOrder: 2,
		text: `📉 *Bollinger Bands (BB)*

*Apa itu?*
Tiga garis di sekitar harga:
• Mid = MA20 (rata-rata 20 hari)
• Upper = MA20 + 2× standar deviasi
• Lower = MA20 − 2× standar deviasi

*Makna statistik:*
Pada distribusi normal, ~95% nilai berada dalam ±2σ. Ketika harga menembus Lower Band, itu adalah kejadian "langka" secara statistik.

*Threshold & skor:*
• Harga dalam 10% dari bawah band (%B < 10%) → +1 poin — Mendekati zona tekanan jual ekstrem
• Harga di bawah Lower Band → +2 poin — Harga >2σ dari rata-rata. Kondisi abnormal yang sering diikuti mean reversion

*Kenapa 2σ?*
±2σ adalah ambang "kejadian jarang" paling umum dalam statistik. John Bollinger memilih multiplier ini setelah pengujian di ratusan instrumen berbeda.

*Formula %B:*
%B = (Harga − Lower) ÷ (Upper − Lower) × 100`,
	},
	{
		key:       "ma50",
		label:     "📈 MA50",
		sortOrder: 3,
		text: `📈 *MA50 — Moving Average 50 Hari*

*Apa itu?*
Rata-rata harga penutupan 50 hari terakhir (~10 minggu trading). Merepresentasikan tren jangka menengah dan sering dijadikan acuan wajib fund manager.

*Threshold & skor:*
• Harga < MA50 − 5% → +1 poin — Mulai diskon dari tren menengah
• Harga < MA50 − 10% → +2 poin — Diskon moderat, sering jadi support kuat
• Harga < MA50 − 20% → +3 poin — Diskon besar, zona value buying historis yang powerful

*Kenapa 50 hari?*
50 hari ≈ 2.5 bulan trading — cukup panjang untuk menyaring noise harian, tapi cukup responsif untuk menangkap tren jangka menengah. Ini sweet spot yang dipakai mayoritas analis teknikal.

*Konteks buy on weakness:*
Ketika harga jauh di bawah MA50, ada ketidakseimbangan sementara antara harga dan "nilai normal". Ini kesempatan bagi investor sabar untuk akumulasi sebelum harga kembali ke MA.`,
	},
	{
		key:       "ma200",
		label:     "📈 MA200",
		sortOrder: 4,
		text: `📈 *MA200 — Moving Average 200 Hari*

*Apa itu?*
Rata-rata harga penutupan 200 hari (~1 tahun trading). Disebut "the golden line" — indikator tren jangka panjang paling diikuti institusi global.

*Threshold & skor:*
• Harga < MA200 − 10% → +1 poin — Diskon signifikan dari nilai jangka panjang
• Harga < MA200 − 20% → +2 poin — Deep value zone. Sangat jarang terjadi pada saham fundamental kuat

*Kenapa 200 hari?*
200 hari ≈ 1 tahun penuh trading. Merepresentasikan satu siklus bisnis lengkap. MA200 naik = tren bullish jangka panjang sehat. Harga jauh di bawahnya = anomali yang menarik value investor.

*Peringatan:*
Jika harga turun karena alasan fundamental (bukan teknikal semata), ini bisa menjadi _value trap_. Selalu validasi fundamental perusahaan sebelum aksi.`,
	},
	{
		key:       "stoch",
		label:     "🔀 Stochastic",
		sortOrder: 5,
		text: `🔀 *Stochastic Oscillator*

*Apa itu?*
Mengukur *posisi* harga relatif terhadap range High-Low 14 hari. Berbeda dari RSI yang mengukur momentum, Stochastic mengukur _di mana_ harga berada dalam rentang harganya.

*Rumus:*
%K = (Close − LowestLow14) ÷ (HighestHigh14 − LowestLow14) × 100
%D = SMA(3) dari %K (signal line)

*Threshold & skor:*
• %K < 30 → +1 poin — Harga mendekati batas bawah range 14 hari
• %K < 20 → +2 poin — Harga sangat dekat level terendah 14 hari. Oversold.

*Kenapa 20, bukan 30 seperti RSI?*
Stochastic lebih volatile dari RSI — lebih sering masuk zona rendah. Threshold 20 yang lebih ketat menyaring hanya kondisi yang benar-benar ekstrem.

*Kekuatan uniknya:*
Sangat baik mendeteksi divergence: harga cetak low baru tapi %K tidak → potensi reversal kuat. Stochastic melengkapi RSI yang berbasis momentum.`,
	},
	{
		key:       "volume",
		label:     "📦 Volume Surge",
		sortOrder: 6,
		text: `📦 *Volume Surge*

*Apa itu?*
Perbandingan volume hari ini terhadap rata-rata volume 20 hari (VolMA20). Mengukur intensitas aktivitas pasar di luar kebiasaan.

*Threshold & skor:*
• Volume > 1.5× VolMA20 → +1 poin — Volume elevated, ada tekanan di atas normal
• Volume > 2.5× VolMA20 → +2 poin — Capitulation volume. Penjualan panik masif

*Kenapa volume penting untuk buy on weakness?*
Volume adalah "suara" pasar. Penurunan harga + volume tinggi = panic selling. Ketika sellers sudah "kehabisan amunisi" (volume spike lalu surut), reversal sering menyusul.

*Kenapa 2.5× untuk capitulation?*
Secara statistik, volume 2.5× rata-rata adalah outlier signifikan. Di IDX, ini sering terjadi saat _forced selling_ atau _margin call_ massal — titik di mana tekanan jual mencapai puncaknya dan potensi reversal paling tinggi.

*Prinsip Dow Theory:*
"Volume mengkonfirmasi tren." Reversal dengan volume spike lebih reliable daripada reversal dengan volume rendah.`,
	},
	{
		key:       "52wlow",
		label:     "🎯 52-Week Low",
		sortOrder: 7,
		text: `🎯 *52-Week Low Proximity*

*Apa itu?*
Mengukur jarak harga saat ini dari harga terendah 52 minggu (~1 tahun) terakhir.

*Threshold & skor:*
• Harga dalam 10% di atas 52W Low → +1 poin — Harga berada di zona terendah setahun

*Kenapa ini penting secara psikologis?*
Banyak fund manager dan value investor punya rule: _"akumulasi saat harga mendekati 52W low pada saham fundamental kuat."_ Level ini menjadi self-fulfilling — banyak buyer muncul di zona ini sekaligus.

*Kenapa hanya +1 poin?*
52W low adalah *konteks*, bukan sinyal teknikal murni. Harga dekat 52W low bisa berarti:
✅ Peluang akumulasi terbaik (jika oversold secara teknikal)
❌ Tanda tren bearish berlanjut (value trap)

*Cara terbaik menggunakannya:*
Sinyal paling powerful saat dikombinasikan: RSI < 30 + BB Lower + volume spike + dekat 52W Low = overselling teknikal yang hampir pasti sementara, bukan deteriorasi fundamental.`,
	},
}

// seedIndicatorDocs inserts default indicator documentation using INSERT OR IGNORE
// so existing user-edited rows are never overwritten.
func seedIndicatorDocs(db *sql.DB) error {
	stmt, err := db.Prepare(`
		INSERT OR IGNORE INTO indicator_docs (key, label, text, sort_order)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, d := range defaultIndicatorDocs {
		if _, err := stmt.Exec(d.key, d.label, d.text, d.sortOrder); err != nil {
			return err
		}
	}
	return nil
}
