package main

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

const M = 1000

func reportSecondsPerOp(b *testing.B) {
	elapsed := float64(b.Elapsed().Nanoseconds())
	b.ReportMetric(elapsed/1e9/float64(b.N), "s/op")
	b.ReportMetric(float64(b.N)/elapsed*1e9, "ops/s")
}

func BenchmarkFatorialLoop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		FatorialLoop(N)
	}
	reportSecondsPerOp(b)
}

func BenchmarkFatorialRecursivo(b *testing.B) {
	for i := 0; i < b.N; i++ {
		FatorialRecursivo(N)
	}
	reportSecondsPerOp(b)
}

func BenchmarkSomatoriaLoop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SomatoriaLoop(M)
	}
	reportSecondsPerOp(b)
}

func BenchmarkSomatoriaRecursivo(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SomatoriaRecursivo(30)
	}
	reportSecondsPerOp(b)
}

func BenchmarkSQLQuery(b *testing.B) {
	db := setupDatabase(b)
	defer db.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		countRows(b, db)
	}
	reportSecondsPerOp(b)
}

func setupDatabase(b *testing.B) *sql.DB {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		b.Fatal(err)
	}

	_, err = db.Exec(`CREATE TABLE registros (id INTEGER PRIMARY KEY, campo1 TEXT, campo2 TEXT)`)
	if err != nil {
		b.Fatal(err)
	}

	tx, err := db.Begin()
	if err != nil {
		b.Fatal(err)
	}

	stmt, err := tx.Prepare(`INSERT INTO registros(campo1, campo2) VALUES (?, ?)`)
	if err != nil {
		b.Fatal(err)
	}
	defer stmt.Close()

	for i := 1; i <= M; i++ {
		_, err = stmt.Exec("valor1", "valor2")
		if err != nil {
			b.Fatal(err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatal(err)
	}

	return db
}

func countRows(b *testing.B, db *sql.DB) {
	rows, err := db.Query("SELECT id, campo1, campo2 FROM registros")
	if err != nil {
		b.Fatal(err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id int
		var campo1, campo2 string
		if err := rows.Scan(&id, &campo1, &campo2); err != nil {
			b.Fatal(err)
		}
		count++
	}
	if count != M {
		b.Fatalf("esperado %d registros, recebeu %d", M, count)
	}
}
