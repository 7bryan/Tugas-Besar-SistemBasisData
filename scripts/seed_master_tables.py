import random

import mysql.connector
from faker import Faker
from faker.providers import automotive

DB_CONFIG = {
    "host": "127.0.0.1",
    "port": 3307,
    "user": "root",
    "password": "yes",
    "database": "db_rental_kendaraan",
}

TARGET_MASTER_ROWS = 3_000


def get_count(cursor, table: str) -> int:
    cursor.execute(f"SELECT COUNT(*) FROM {table}")
    return cursor.fetchone()[0]


def seed_karyawan(cursor, fake: Faker, needed: int):
    if needed <= 0:
        print("[karyawan] Already >= 3,000 rows. Skipping.")
        return

    rows = []
    for _ in range(needed):
        nama = fake.name()[:100]
        jabatan = fake.job()[:30]
        rows.append((nama, jabatan))

    cursor.executemany(
        "INSERT INTO karyawan (nama, jabatan) VALUES (%s, %s)",
        rows,
    )
    print(f"[karyawan] Inserted {needed} rows.")


def seed_kendaraan(cursor, fake: Faker, needed: int):
    if needed <= 0:
        print("[kendaraan] Already >= 3,000 rows. Skipping.")
        return

    # Fetch existing plat_nomor to guarantee uniqueness
    cursor.execute("SELECT plat_nomor FROM kendaraan")
    used_plates = {row[0] for row in cursor.fetchall()}

    rows = []
    while len(rows) < needed:
        # Faker automotive license_plate() + uniqueness check
        plat = fake.unique.license_plate()[:12]
        if plat in used_plates:
            continue
        used_plates.add(plat)

        # Faker providers for vehicle make/model without hardcoded lists
        merk = fake.company().split()[0].strip(",")[:30]
        model = f"{fake.word().capitalize()} {fake.bothify(text='?#')}".strip()[:40]
        harga_per_hari = round(random.uniform(200_000, 1_500_000), -3)
        status = fake.random_element(elements=("Tersedia", "Disewa"))

        rows.append((plat, merk, model, harga_per_hari, status))

    cursor.executemany(
        """
        INSERT INTO kendaraan (plat_nomor, merk, model, harga_per_hari, status)
        VALUES (%s, %s, %s, %s, %s)
        """,
        rows,
    )
    print(f"[kendaraan] Inserted {needed} rows.")


def seed_pelanggan(cursor, fake: Faker, needed: int):
    if needed <= 0:
        print("[pelanggan] Already >= 3,000 rows. Skipping.")
        return

    cursor.execute("SELECT nik FROM pelanggan")
    used_niks = {row[0] for row in cursor.fetchall()}

    rows = []
    while len(rows) < needed:
        nik = fake.unique.numerify(text="################")  # 16-digit CHAR(16)
        if nik in used_niks:
            continue
        used_niks.add(nik)

        nama = fake.name()[:100]
        no_hp = fake.phone_number()[:20]
        alamat = fake.address().replace("\n", ", ")[:255]

        rows.append((nama, nik, no_hp, alamat))

    cursor.executemany(
        """
        INSERT INTO pelanggan (nama, nik, no_hp, alamat)
        VALUES (%s, %s, %s, %s)
        """,
        rows,
    )
    print(f"[pelanggan] Inserted {needed} rows.")


def main():
    fake = Faker("id_ID")
    fake.add_provider(automotive)

    conn = mysql.connector.connect(**DB_CONFIG)
    cursor = conn.cursor()

    try:
        karyawan_needed = TARGET_MASTER_ROWS - get_count(cursor, "karyawan")
        kendaraan_needed = TARGET_MASTER_ROWS - get_count(cursor, "kendaraan")
        pelanggan_needed = TARGET_MASTER_ROWS - get_count(cursor, "pelanggan")

        seed_karyawan(cursor, fake, karyawan_needed)
        seed_kendaraan(cursor, fake, kendaraan_needed)
        seed_pelanggan(cursor, fake, pelanggan_needed)

        conn.commit()
        print("Done! All master tables now have at least 3,000 rows.")
    except Exception as e:
        conn.rollback()
        raise e
    finally:
        cursor.close()
        conn.close()


if __name__ == "__main__":
    main()
