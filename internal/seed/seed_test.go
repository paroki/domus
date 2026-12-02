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
	kevikepanKode := 10
	indukKode := 100
	statusParoki := "paroki"
	kotaKode := 1
	kecKode := 2
	kelKode := 3

	return &seed.Snapshot{
		Version: 1,
		Kota: []seed.KotaRow{
			{Kode: kotaKode, Slug: "jakarta-selatan", Nama: "Jakarta Selatan"},
		},
		Kecamatan: []seed.KecamatanRow{
			{KotaKode: kotaKode, Kode: kecKode, Slug: "kebayoran-baru", Nama: "Kebayoran Baru"},
		},
		Kelurahan: []seed.KelurahanRow{
			{KecamatanKode: kecKode, Kode: kelKode, Slug: "selong", Nama: "Selong", KodePos: &kodePos},
		},
		Lookups: []seed.LookupRow{
			{Category: "status_paroki", Code: statusParoki, Label: "Paroki", SortOrder: 1},
		},
		Keuskupan: []seed.KeuskupanRow{
			{Kode: 33, Slug: "keuskupan-agung-samarinda", Nama: "Keuskupan Agung Samarinda"},
		},
		Kevikepan: []seed.KevikepanRow{
			{KeuskupanKode: 33, Kode: kevikepanKode, Slug: "kevikepan-sendawar", Nama: "Kevikepan Sendawar"},
		},
		Paroki: []seed.ParokiRow{
			{
				KeuskupanKode: 33,
				KevikepanKode: &kevikepanKode,
				Kode:          indukKode,
				Slug:          "katedral",
				Nama:          "Katedral Santa Maria Diangkat ke Surga",
				KotaKode:      &kotaKode,
				KecamatanKode: &kecKode,
				KelurahanKode: &kelKode,
				StatusParoki:  &statusParoki,
			},
			{
				KeuskupanKode: 33,
				KevikepanKode: &kevikepanKode,
				IndukKode:     &indukKode,
				Kode:          1537,
				Slug:          "barong-tongkok",
				Nama:          "Barong Tongkok",
				StatusParoki:  &statusParoki,
			},
		},
		Wilayah: []seed.WilayahRow{
			{ParokiKode: indukKode, Kode: 201, Slug: "wil-1", Nama: "Wilayah I", Jenis: "wilayah"},
		},
		Lingkungan: []seed.LingkunganRow{
			{ParokiKode: indukKode, WilayahKode: 201, Kode: 301, Slug: "ling-1", Nama: "Lingkungan Petrus"},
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
		Where(keuskupan.KodeEQ(33)).
		SetNama("Custom Admin Name").
		Save(ctx)
	require.NoError(t, err)

	// Re-run insert-only: 0 affected rows and admin edit preserved.
	rep2, err := seed.RunSnapshot(ctx, sqlDB, snap, seed.Options{Update: false})
	require.NoError(t, err)
	require.Equal(t, int64(0), rep2.Keuskupan)
	require.Equal(t, int64(0), rep2.Paroki)

	got, err := client.Keuskupan.Query().Where(keuskupan.KodeEQ(33)).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "Custom Admin Name", got.Nama)

	// Re-run with Update: true restores snapshot name.
	rep3, err := seed.RunSnapshot(ctx, sqlDB, snap, seed.Options{Update: true})
	require.NoError(t, err)
	require.Equal(t, int64(1), rep3.Keuskupan)

	got, err = client.Keuskupan.Query().Where(keuskupan.KodeEQ(33)).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "Keuskupan Agung Samarinda", got.Nama)
}
