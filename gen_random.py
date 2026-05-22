import csv
import uuid
import random
import os

# Tamaño objetivo (4 GB aprox)
TARGET_SIZE_BYTES = 4 * 1024 * 1024 * 1024  # 4 GiB / 21.280.000 filas
OUTPUT_FILE = "storage/financial_data.csv"

# Definimos las columnas
headers = [
    "ClientId",
    "AssetCurrent",
    "LiabCurrent",
    "AssetTotal",
    "UtilCum",
    "EBITDA",
    "MarketPrice",
    "SharesOut",
    "LiabTotal",
    "Sales",
]

# Rango de valores realistas (en millones, por ejemplo)
def random_financials():
    return {
        "AssetCurrent": random.uniform(1e3, 1e7),
        "LiabCurrent": random.uniform(1e3, 1e7),
        "AssetTotal": random.uniform(1e4, 1e8),
        "UtilCum": random.uniform(-1e6, 1e7),
        "EBITDA": random.uniform(-5e5, 1e7),
        "MarketPrices": random.uniform(1.0, 500.0),
        "SharesOut": random.uniform(1e3, 1e8),
        "LiabTotal": random.uniform(1e4, 1e8),
        "Sales": random.uniform(1e3, 1e9),
    }

# Escritura por lotes
BATCH_SIZE = 10_000  # filas por bloque

with open(OUTPUT_FILE, "w", newline="") as f:
    writer = csv.writer(f)
    writer.writerow(headers)

    total_written = f.tell()
    rows_written = 0

    while total_written < TARGET_SIZE_BYTES:
        batch = []
        for _ in range(BATCH_SIZE):
            d = random_financials()
            u = str(uuid.uuid4())
            row = [
                u,
                d["AssetCurrent"],
                d["LiabCurrent"],
                d["AssetTotal"],
                d["UtilCum"],
                d["EBITDA"],
                d["MarketPrices"],
                d["SharesOut"],
                d["LiabTotal"],
                d["Sales"],
            ]
            batch.append(row)

            print(f"UUID: {u}")

        writer.writerows(batch)
        rows_written += BATCH_SIZE
        total_written = f.tell()

        print(f"\rProgreso: {total_written / 1e9:.2f} GB escritos ({rows_written:,} filas)", end="")

print(f"\n✅ Listo: {OUTPUT_FILE} ({total_written / 1e9:.2f} GB, {rows_written:,} filas)")
