"""Regenerate web/districts.json with Python 3 and shapely 2."""
import json
import urllib.request
from shapely.geometry import shape

# NYC Department of City Planning, 2020 Neighborhood Tabulation Areas
url = "https://data.cityofnewyork.us/resource/9nt8-h7nd.geojson?$limit=500"
data = json.load(urllib.request.urlopen(url, timeout=40))
districts = []
for feature in data["features"]:
    area = shape(feature["geometry"])
    point = area.representative_point()
    paths = []
    for polygon in area.geoms:
        if polygon.area < .000003:
            continue
        outline = polygon.simplify(.00055).exterior
        paths.append("M" + " ".join(f"{round((x+74)*7600)},{round((41-y)*10000)}"
                                    for x,y in outline.coords) + "Z")
    props = feature["properties"]
    districts.append(dict(name=props["ntaname"], borough=props["boroname"],
                          lng=round(point.x,5), lat=round(point.y,5),
                          park=props["ntatype"]=="9", path="".join(paths)))
with open("web/districts.json","w") as output:
    print("[" + ",\n".join(json.dumps(d) for d in districts) + "]", file=output)
