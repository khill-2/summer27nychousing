"""Regenerate compact planning data with Python 3 and Shapely 2.
Inputs: NYC DCP 2020 NTA GeoJSON (9nt8-h7nd) and MTA gtfs_subway.zip.
"""
import csv
import io
import json
import sys
import zipfile
from collections import defaultdict
from pathlib import Path

from shapely.geometry import Point, shape
from shapely.ops import unary_union

out = Path("internal/commute")
with open(sys.argv[1]) as f:
    features = json.load(f)["features"]
land = unary_union([shape(x["geometry"]) for x in features
                    if x["properties"]["boroname"] == "Manhattan"])
rings = [[[round(x, 6), round(y, 6)] for x,y in polygon.exterior.coords]
         for polygon in land.simplify(.00005).geoms]
(out / "boundary.json").write_text(json.dumps(rings, separators=(",", ":"))+"\n")
feed = zipfile.ZipFile(sys.argv[2])


def rows(name):
    with feed.open(name+".txt") as file:
        yield from csv.DictReader(io.TextIOWrapper(file, encoding="utf-8-sig"))


def seconds(value):
    h,m,s = map(int,value.split(":"))
    return (h-9)*3600+m*60+s


weekday = {r["service_id"] for r in rows("calendar")
           if all(r[d]=="1" for d in ("monday","tuesday","wednesday","thursday","friday"))}
lines = {r["trip_id"]:r["route_id"] for r in rows("trips") if r["service_id"] in weekday}
stops = {}
parent = {}
for r in rows("stops"):
    location = Point(float(r["stop_lon"]),float(r["stop_lat"]))
    if not land.covers(location):
        continue
    parent[r["stop_id"]] = r["parent_station"] or r["stop_id"]
    if r["location_type"]=="1":
        stops[r["stop_id"]] = dict(Name=r["stop_name"],Lat=location.y,Lng=location.x)
trips = defaultdict(list)
for r in rows("stop_times"):
    key = r["trip_id"]
    if key in lines and r["stop_id"] in parent and -3600<=seconds(r["arrival_time"])<=0:
        trips[key].append(dict(ID=parent[r["stop_id"]],A=seconds(r["arrival_time"]),
                               D=seconds(r["departure_time"])))
transfers = defaultdict(dict)
for r in rows("transfers"):
    a,b = r["from_stop_id"],r["to_stop_id"]
    if a in stops and b in stops and r["transfer_type"]=="2":
        transfers[a][b] = int(r["min_transfer_time"])
data = dict(Stops=stops,Transfers=transfers,
            Trips=[dict(Line=lines[k],Calls=v) for k,v in trips.items() if len(v)>1])
assert len(stops)>100 and len(data['Trips'])>100
print(len(stops),len(data['Trips']),next(rows("feed_info")))
import gzip
(out/"subway.json.gz").write_bytes(gzip.compress(json.dumps(data,separators=(",",":")).encode(),mtime=0))
