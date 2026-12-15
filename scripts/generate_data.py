import random
import time
from datetime import datetime, timedelta

import mysql.connector

DB_CONFIG = {
    "host": "127.0.0.1",
    "port": 3307,
    "user": "root",
    "password": "yes",
    "database": "db_rental_kendaraan",
}

TOTAL_ROWS = 1_500_000
BATCH_SIZE = 50_000


def main():
    conn = mysql.connector.connect(**DB_CONFIG)
    cursor = conn.cursor()

    # 1. Fetch valid Foreign Key IDs from existing tables
    cursor.execute("SELECT id_pelanggan FROM pelanggan")
    pelanggan_ids = [row[0] for row in cursor.fetchall()]

    cursor.execute("SELECT id_kendaraan, harga_per_hari FROM kendaraan")
    kendaraan_list = cursor.fetchall()  # [(id, harga_per_hari), ...]

    cursor.execute("SELECT id_karyawan FROM karyawan")
    karyawan_ids = [row[0] for row in cursor.fetchall()]

    # Get starting IDs so we don't collide with existing rows
    cursor.execute("SELECT COALESCE(MAX(id_rental), 0) FROM rental")
    start_rental_id = cursor.fetchone()[0] + 1

    cursor.execute("SELECT COALESCE(MAX(id_pembayaran), 0) FROM pembayaran")
    start_bayar_id = cursor.fetchone()[0] + 1

    print(
        f"Loaded {len(pelanggan_ids)} pelanggan, {len(kendaraan_list)} kendaraan, {len(karyawan_ids)} karyawan."
    )
    print(f"Starting rental_id={start_rental_id}, pembayaran_id={start_bayar_id}...")

    # Optimize session for fast bulk insert
    cursor.execute("SET autocommit = 0;")
    cursor.execute("SET unique_checks = 0;")
    cursor.execute("SET foreign_key_checks = 0;")

    sql_rental = """
        INSERT INTO rental (id_rental, id_pelanggan, id_kendaraan, id_karyawan, tgl_sewa, tgl_kembali, total_biaya, status)
        VALUES (%s, %s, %s, %s, %s, %s, %s, %s)
    """
    sql_pembayaran = """
        INSERT INTO pembayaran (id_pembayaran, id_rental, tgl_bayar, metode, jumlah)
        VALUES (%s, %s, %s, %s, %s)
    """

    base_date = datetime(2021, 1, 1)
    metode_list = ["Tunai", "Transfer", "QRIS"]
    status_list = [
        "Selesai",
        "Selesai",
        "Selesai",
        "Berjalan",
    ]  # 75% Selesai, 25% Berjalan

    rental_batch = []
    bayar_batch = []
    start_time = time.time()

    for i in range(TOTAL_ROWS):
        r_id = start_rental_id + i
        b_id = start_bayar_id + i

        p_id = random.choice(pelanggan_ids)
        k_id, harga = random.choice(kendaraan_list)
        kar_id = random.choice(karyawan_ids)

        durasi = random.randint(1, 7)
        tgl_sewa = base_date + timedelta(days=random.randint(0, 2000))
        tgl_kembali = tgl_sewa + timedelta(days=durasi)
        total = float(harga) * durasi

        rental_batch.append(
            (
                r_id,
                p_id,
                k_id,
                kar_id,
                tgl_sewa.strftime("%Y-%m-%d"),
                tgl_kembali.strftime("%Y-%m-%d"),
                total,
                random.choice(status_list),
            )
        )

        bayar_batch.append(
            (
                b_id,
                r_id,
                tgl_sewa.strftime("%Y-%m-%d"),
                random.choice(metode_list),
                total,
            )
        )

        if len(rental_batch) >= BATCH_SIZE:
            cursor.executemany(sql_rental, rental_batch)
            cursor.executemany(sql_pembayaran, bayar_batch)
            conn.commit()
            rental_batch.clear()
            bayar_batch.clear()
            print(
                f"Inserted {i + 1:,} / {TOTAL_ROWS:,} rows ({time.time() - start_time:.1f}s)"
            )

    if rental_batch:
        cursor.executemany(sql_rental, rental_batch)
        cursor.executemany(sql_pembayaran, bayar_batch)
        conn.commit()

    cursor.execute("SET unique_checks = 1;")
    cursor.execute("SET foreign_key_checks = 1;")
    conn.commit()

    # Verify final row counts
    cursor.execute("SELECT COUNT(*) FROM rental")
    total_rental = cursor.fetchone()[0]
    cursor.execute("SELECT COUNT(*) FROM pembayaran")
    total_bayar = cursor.fetchone()[0]

    cursor.close()
    conn.close()
    print(
        f"\nDone in {time.time() - start_time:.2f}s! Total rows -> rental: {total_rental:,}, pembayaran: {total_bayar:,}"
    )


if __name__ == "__main__":
    main()
