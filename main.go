package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"time"
)

type Movie struct {
	ID       string
	Title    string
	Count    int
	Average  float64
}

func partition(a []Movie, left, right int) int {
	pivotIndex := left + rand.Intn(right-left+1)
	a[pivotIndex], a[right] = a[right], a[pivotIndex]
	pivot := a[right].Average
	i := left
	for j := left; j < right; j++ {
		if a[j].Average > pivot { // urutan menurun
			a[i], a[j] = a[j], a[i]
			i++
		}
	}
	a[i], a[right] = a[right], a[i]
	return i
}

// Quickselect iteratif: mencari k elemen dengan Average terbesar.
func quickselectIterative(a []Movie, k int) error {
	if k < 1 || k > len(a) {
		return errors.New("nilai K harus antara 1 dan jumlah data")
	}
	left, right, target := 0, len(a)-1, k-1
	for left <= right {
		p := partition(a, left, right)
		if p == target {
			return nil
		} else if p < target {
			left = p + 1
		} else {
			right = p - 1
		}
	}
	return nil
}

// Quickselect rekursif: mencari k elemen dengan Average terbesar.
func quickselectRecursive(a []Movie, left, right, target int) {
	if left >= right {
		return
	}
	p := partition(a, left, right)
	if p == target {
		return
	}
	if target < p {
		quickselectRecursive(a, left, p-1, target)
	} else {
		quickselectRecursive(a, p+1, right, target)
	}
}

func topK(a []Movie, k int, recursive bool) ([]Movie, error) {
	if k < 1 || k > len(a) {
		return nil, errors.New("nilai K harus antara 1 dan jumlah data")
	}
	work := append([]Movie(nil), a...)
	rand.Seed(42)
	if recursive {
		quickselectRecursive(work, 0, len(work)-1, k-1)
	} else {
		if err := quickselectIterative(work, k); err != nil {
			return nil, err
		}
	}
	result := append([]Movie(nil), work[:k]...)
	sort.Slice(result, func(i, j int) bool {
		return result[i].Average > result[j].Average
	})
	return result, nil
}

func loadMovieLens(ratingsPath, moviesPath string, minRatings int) ([]Movie, error) {
	movieTitles := make(map[string]string)
	mf, err := os.Open(moviesPath)
	if err != nil { return nil, err }
	defer mf.Close()
	mr := csv.NewReader(mf)
	mr.FieldsPerRecord = -1
	_, _ = mr.Read() // header
	for {
		row, e := mr.Read()
		if e != nil { break }
		if len(row) >= 2 { movieTitles[row[0]] = row[1] }
	}

	type Aggregate struct { Sum float64; Count int }
	agg := make(map[string]Aggregate)
	rf, err := os.Open(ratingsPath)
	if err != nil { return nil, err }
	defer rf.Close()
	rr := csv.NewReader(rf)
	rr.FieldsPerRecord = -1
	_, _ = rr.Read() // header
	for {
		row, e := rr.Read()
		if e != nil { break }
		if len(row) < 3 { continue }
		rating, e := strconv.ParseFloat(row[2], 64)
		if e != nil { continue }
		x := agg[row[1]]
		x.Sum += rating
		x.Count++
		agg[row[1]] = x
	}
	movies := make([]Movie, 0, len(agg))
	for id, x := range agg {
		if x.Count >= minRatings {
			movies = append(movies, Movie{
				ID: id, Title: movieTitles[id], Count: x.Count,
				Average: x.Sum / float64(x.Count),
			})
		}
	}
	if len(movies) == 0 {
		return nil, errors.New("tidak ada film yang memenuhi batas minimal rating")
	}
	return movies, nil
}

func syntheticData(n int) []Movie {
	r := rand.New(rand.NewSource(99))
	a := make([]Movie, n)
	for i := range a {
		a[i] = Movie{ID: strconv.Itoa(i+1), Title: "Film-"+strconv.Itoa(i+1),
			Count: 1 + r.Intn(1000), Average: 0.5 + r.Float64()*4.5}
	}
	return a
}

func benchmark(n, k, repeats int) (time.Duration, time.Duration, error) {
	data := syntheticData(n)
	var iterTotal, recTotal time.Duration
	for i := 0; i < repeats; i++ {
        iterData := append([]Movie(nil), data...) // salin data di luar pengukuran
        rand.Seed(42)
        start := time.Now()
        err := quickselectIterative(iterData, k)
        iterTotal += time.Since(start)
        if err != nil { return 0, 0, err }

        recData := append([]Movie(nil), data...) // salin data di luar pengukuran
        rand.Seed(42)
        start = time.Now()
        quickselectRecursive(recData, 0, len(recData)-1, k-1)
        recTotal += time.Since(start)
	}
	return iterTotal / time.Duration(repeats), recTotal / time.Duration(repeats), nil
}

func printTop(movies []Movie) {
	fmt.Printf("\n%-5s %-12s %-45s %-12s %-10s\n", "Rank", "MovieID", "Judul Film", "Jumlah", "Average")
	for i, m := range movies {
		fmt.Printf("%-5d %-12s %-45s %-12d %-10.3f\n",
			i+1, m.ID, truncate(m.Title, 44), m.Count, m.Average)
	}
}
func truncate(s string, n int) string {
	if len(s) <= n { return s }
	return s[:n-3] + "..."
}

func main() {
	fmt.Println("==============================================")
	fmt.Println(" SISTEM TOP-K FILM DENGAN QUICKSELECT")
	fmt.Println(" MovieLens 20M - Iteratif vs Rekursif")
	fmt.Println("==============================================")
	fmt.Println("1. Cari Top-K dari file MovieLens CSV")
	fmt.Println("2. Bandingkan running time untuk berbagai input size")
	fmt.Print("Pilih menu (1/2): ")
	var menu int
	fmt.Scan(&menu)

	switch menu {
	case 1:
		var ratings, movies string
		var minRatings, k, method int
		fmt.Print("Path ratings.csv: "); fmt.Scan(&ratings)
		fmt.Print("Path movies.csv: "); fmt.Scan(&movies)
		fmt.Print("Minimal jumlah rating per film: "); fmt.Scan(&minRatings)
		data, err := loadMovieLens(ratings, movies, minRatings)
		if err != nil { fmt.Println("Error:", err); return }
		fmt.Printf("Jumlah film setelah filter: %d\n", len(data))
		fmt.Print("Nilai K (Top-K): "); fmt.Scan(&k)
		fmt.Print("Pilih algoritma (1=Iteratif, 2=Rekursif): "); fmt.Scan(&method)
		result, err := topK(data, k, method == 2)
		if err != nil { fmt.Println("Error:", err); return }
		if method != 1 && method != 2 { fmt.Println("Pilihan algoritma tidak valid"); return }
		printTop(result)
	case 2:
		var k, repeats int
		fmt.Print("Nilai K (misalnya 10): "); fmt.Scan(&k)
		fmt.Print("Jumlah pengulangan (misalnya 5): "); fmt.Scan(&repeats)
		if repeats < 1 { repeats = 5 }
		sizes := []int{100, 500, 1000, 5000, 10000, 50000, 100000}
		file, err := os.Create("hasil_benchmark.csv")
		if err != nil { fmt.Println("Error:", err); return }
		defer file.Close()
		w := csv.NewWriter(file)
		_ = w.Write([]string{"InputSize", "K", "Iteratif_ns", "Rekursif_ns"})
		fmt.Printf("\n%-12s %-18s %-18s\n", "Input Size", "Iteratif (ms)", "Rekursif (ms)")
		for _, n := range sizes {
			currentK := k
			if currentK > n { currentK = n }
			it, rec, e := benchmark(n, currentK, repeats)
			if e != nil { fmt.Println("Error:", e); return }
			_ = w.Write([]string{strconv.Itoa(n), strconv.Itoa(currentK),
				strconv.FormatInt(it.Nanoseconds(), 10), strconv.FormatInt(rec.Nanoseconds(), 10)})
			fmt.Printf("%-12d %-18.4f %-18.4f\n", n,
				float64(it.Nanoseconds())/1e6, float64(rec.Nanoseconds())/1e6)
		}
		w.Flush()
		fmt.Println("\nData benchmark tersimpan di hasil_benchmark.csv.")
		fmt.Println("Gunakan file ini untuk membuat grafik di Excel.")
	default:
		fmt.Println("Pilihan menu tidak valid.")
	}
}

