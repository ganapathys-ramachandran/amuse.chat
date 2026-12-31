"""Build cities.tsv from GeoNames (CC BY 4.0). Needs: pip install openpyxl scipy numpy.
Usage: python tools/update_cities.py DIR GSA_ZIPFILE.xlsx
DIR holds, from https://download.geonames.org/export/ :
  dump/cities15000.zip (as cities.zip), dump/countryInfo.txt (as countries.txt),
  dump/admin1CodesASCII.txt (as admin1.txt), dump/admin2Codes.txt (as admin2.txt),
  zip/allCountries.zip (as postal.zip)
Also writes us_rates.csv: GSA rates for the ZIP codes used by US cities.
"""
import collections, csv, io, pathlib, sys, zipfile
import numpy as np, openpyxl
from scipy.spatial import cKDTree
src = pathlib.Path(sys.argv[1]); D = pathlib.Path(__file__).resolve().parent.parent / "internal/plan/data"
def tsv(path, member=None):
    f = io.TextIOWrapper(zipfile.ZipFile(path).open(member), "utf-8") if member else open(path, encoding="utf-8")
    for line in f:
        if not line.startswith("#"): yield line.rstrip("\n").split("\t")
def xyz(lat, lon):
    a, b = np.radians(np.array(lat, float)), np.radians(np.array(lon, float))
    return 6371 * np.c_[np.cos(a)*np.cos(b), np.cos(a)*np.sin(b), np.sin(a)]
country = {r[0]: r[4] for r in tsv(src/"countries.txt") if len(r) > 4}
a1 = {r[0]: r[1] for r in tsv(src/"admin1.txt")}; a2 = {r[0]: r[1] for r in tsv(src/"admin2.txt")}
gsa = {}
for r in openpyxl.load_workbook(sys.argv[2], read_only=True).active.iter_rows(min_row=2, values_only=True):
    z = str(r[5])
    if z not in gsa or r[2]: gsa[z] = (r[2] or "", *r[7:20])
cities = collections.defaultdict(list)
for r in tsv(src/"cities.zip", "cities15000.txt"):
    if r[7] not in ("PPLH", "PPLQ", "PPLW"): cities[r[8]].append(r)
post = collections.defaultdict(list)
for r in tsv(src/"postal.zip", "allCountries.txt"):
    if r[0] in cities and r[9] and r[10] and (r[0] != "US" or r[1] in gsa): post[r[0]].append((r[1], r[9], r[10]))
out, used = [], set()
for cc, cs in cities.items():
    show, rate = [""] * len(cs), [""] * len(cs)
    if post[cc]:
        shared = collections.defaultdict(set)
        for p in post[cc]: shared[p[1:]].add(p[0])
        dist, at = cKDTree(xyz([p[1] for p in post[cc]], [p[2] for p in post[cc]])).query(xyz([c[4] for c in cs], [c[5] for c in cs]))
        for k, (d, i) in enumerate(zip(dist, at)):
            p = post[cc][i]
            # Show a code only if it is close and no other code has the same coordinates.
            if d <= 2 and len(shared[p[1:]]) == 1: show[k] = p[0]
            if cc == "US" and d <= 10: rate[k] = p[0]; used.add(p[0])
    for c, z, rz in zip(cs, show, rate):
        out.append([c[0], c[1], c[2], a1.get(f"{cc}.{c[10]}", ""), a2.get(f"{cc}.{c[10]}.{c[11]}", ""), cc, country[cc], f"{float(c[4]):.4f}", f"{float(c[5]):.4f}", c[14], z, rz])
out.sort(key=lambda r: (-int(r[9]), int(r[0])))
with open(D/"cities.tsv", "w", encoding="utf-8", newline="\n") as f:
    for r in out: f.write("\t".join(r) + "\n")
with open(D/"us_rates.csv", "w", newline="") as f:
    w = csv.writer(f, lineterminator="\n"); w.writerow("zip county oct nov dec jan feb mar apr may jun jul aug sep meals".split())
    w.writerows([z, *gsa[z]] for z in sorted(used))
print(len(out), "places", len({r[5] for r in out}), "countries", sum(1 for r in out if r[10]), "with postal codes")
