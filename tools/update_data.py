"""Refresh public data. Needs: pip install openpyxl.
Usage: python tools/update_data.py ZIPFILE.xlsx FARES.json
  ZIPFILE: GSA per diem ZIP code file, https://www.gsa.gov/travel/per-diem-rates/per-diem-rate-files
  FARES:   DOT Consumer Airfare Report Table 6, https://data.transportation.gov/resource/yj5y-b2ir.json
           ?year=2026&quarter=2&$limit=50000&$select=city1,city2,passengers,fare,fare_low,nsmiles
"""
import csv, json, pathlib, sys
import openpyxl
D = pathlib.Path(__file__).resolve().parent.parent / "internal/plan/data"
places = json.load(open(D / "places.json"))
zips = {a["zip"] for p in places for a in p["areas"]}
markets = {p["market"] for p in places}
# GSA leaves County blank where only its standard rate applies. places.json names
# the county for those; other ZIPs use the row that has a county.
county = {a["zip"]: a.get("county") for p in places for a in p["areas"]}
rows = []
for r in openpyxl.load_workbook(sys.argv[1], read_only=True).active.iter_rows(min_row=2, values_only=True):
    z = str(r[5])
    if z in county and bool(r[2]) != bool(county[z]):
        rows.append([z, r[2] or county[z], *r[7:20]])
found = [r[0] for r in rows]
if sorted(found) != sorted(zips):
    sys.exit(f"ZIPs missing or duplicated: missing={zips-set(found)} rows={len(found)}")
with open(D / "rates.csv", "w", newline="") as f:
    w = csv.writer(f, lineterminator="\n")
    w.writerow("zip county oct nov dec jan feb mar apr may jun jul aug sep meals".split())
    w.writerows(rows)
with open(D / "fares.csv", "w", newline="") as f:
    w = csv.writer(f, lineterminator="\n")
    w.writerow(["origin", "market", "one_way"])
    for x in json.load(open(sys.argv[2])):
        for a, b in ((x["city1"], x["city2"]), (x["city2"], x["city1"])):
            if b in markets: w.writerow([a, b, round(float(x["fare"]))])
