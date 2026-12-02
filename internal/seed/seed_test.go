package seed_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"testing"

	"github.com/paroki/domus/ent/keuskupan"
	"github.com/paroki/domus/ent/paroki"
	"github.com/paroki/domus/internal/seed"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/require"
)

func sampleSnapshot() *seed.Snapshot {
	kodePos := "12160"
	kevikepanKode := "jaksel"
	indukKode := "katedral"
	statusParoki := "paroki"
	kotaKode := "jaksel"
	kecKode := "kebayoran-baru"
	kelKode := "selong"

	return &seed.Snapshot{
		Version: 1,
		Kota: []seed.KotaRow{
			{Kode: kotaKode, Nama: "Jakarta Selatan"},
		},
		Kecamatan: []seed.KecamatanRow{
			{KotaKode: kotaKode, Kode: kecKode, Nama: "Kebayoran Baru"},
		},
		Kelurahan: []seed.KelurahanRow{
			{KecamatanKode: kecKode, Kode: kelKode, Nama: "Selong", KodePos: &kodePos},
		},
		Lookups: []seed.LookupRow{
			{Category: "status_paroki", Code: statusParoki, Label: "Paroki", SortOrder: 1},
		},
		Keuskupan: []seed.KeuskupanRow{
			{Kode: "kaj", Nama: "Keuskupan Agung Jakarta"},
		},
		Kevikepan: []seed.KevikepanRow{
			{KeuskupanKode: "kaj", Kode: kevikepanKode, Nama: "Kevikepan Jakarta Selatan"},
		},
		Paroki: []seed.ParokiRow{
			{
				KeuskupanKode: "kaj",
				KevikepanKode: &kevikepanKode,
				Kode:          indukKode,
				Nama:          "Katedral Santa Maria Diangkat ke Surga",
				KotaKode:      &kotaKode,
				KecamatanKode: &kecKode,
				KelurahanKode: &kelKode,
				StatusParoki:  &statusParoki,
				Active:        true,
			},
			{
				KeuskupanKode: "kaj",
				KevikepanKode: &kevikepanKode,
				IndukKode:     &indukKode,
				Kode:          "stasi-selong",
				Nama:          "Stasi Selong",
				StatusParoki:  &statusParoki,
				Active:        true,
			},
		},
		Wilayah: []seed.WilayahRow{
			{ParokiKode: indukKode, Kode: "wil-1", Nama: "Wilayah I", Jenis: "wilayah"},
		},
		Lingkungan: []seed.LingkunganRow{
			{ParokiKode: indukKode, WilayahKode: "wil-1", Kode: "ling-1", Nama: "Lingkungan Petrus"},
		},
		UmatReferensi: []seed.UmatReferensiRow{
			{Category: "golongan_darah", Code: "o", Label: "O", SortOrder: 1},
		},
	}
}

func encodeSnapshotGzip(t *testing.T, snap *seed.Snapshot) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	require.NoError(t, json.NewEncoder(gz).Encode(snap))
	require.NoError(t, gz.Close())
	return buf.Bytes()
}

func TestDecodeAuto_GzipAndPlainJSON(t *testing.T) {
	snap := sampleSnapshot()

	// Gzipped JSON
	gzBytes := encodeSnapshotGzip(t, snap)
	gotGZ, err := seed.DecodeAuto(bytes.NewReader(gzBytes))
	require.NoError(t, err)
	require.Equal(t, 1, gotGZ.Version)
	require.Len(t, gotGZ.Paroki, 2)

	// Plain JSON
	raw, err := json.Marshal(snap)
	require.NoError(t, err)
	gotJSON, err := seed.DecodeAuto(bytes.NewReader(raw))
	require.NoError(t, err)
	require.Equal(t, 1, gotJSON.Version)
	require.Len(t, gotJSON.Kota, 1)
}

func TestRunSnapshot_IdempotentAndUpdateFlag(t *testing.T) {
	ctx := context.Background()
	client, sqlDB, _ := testutil.NewEntClientWithDB(t)
	snap := sampleSnapshot()

	var steps []seed.Progress
	rep1, err := seed.RunSnapshot(ctx, sqlDB, snap, seed.Options{
		OnProgress: func(p seed.Progress) { steps = append(steps, p) },
	})
	require.NoError(t, err)
	require.Len(t, steps, 10)
	require.Equal(t, 1, steps[0].Step)
	require.Equal(t, 10, steps[9].Step)
	require.Equal(t, int64(1), rep1.Kota)
	require.Equal(t, int64(2), rep1.Paroki)
	require.Equal(t, int64(1), rep1.Wilayah)
	require.Equal(t, int64(1), rep1.Lingkungan)
	require.Equal(t, int64(1), rep1.UmatReferensi)

	linkedCount, err := client.Paroki.Query().Where(paroki.IndukIDNotNil()).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, linkedCount)

	// Simulate an admin edit on an existing Keuskupan.
	_, err = client.Keuskupan.Update().
		Where(keuskupan.KodeEQ("kaj")).
		SetNama("Custom Admin Name").
		Save(ctx)
	require.NoError(t, err)

	// Re-run insert-only: 0 affected rows and admin edit preserved.
	rep2, err := seed.RunSnapshot(ctx, sqlDB, snap, seed.Options{Update: false})
	require.NoError(t, err)
	require.Equal(t, int64(0), rep2.Keuskupan)
	require.Equal(t, int64(0), rep2.Paroki)

	got, err := client.Keuskupan.Query().Where(keuskupan.KodeEQ("kaj")).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "Custom Admin Name", got.Nama)

	// Re-run with Update: true restores snapshot name.
	rep3, err := seed.RunSnapshot(ctx, sqlDB, snap, seed.Options{Update: true})
	require.NoError(t, err)
	require.Equal(t, int64(1), rep3.Keuskupan)

	got, err = client.Keuskupan.Query().Where(keuskupan.KodeEQ("kaj")).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "Keuskupan Agung Jakarta", got.Nama)
}
