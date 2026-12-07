#!/bin/sh
# Downloads the public-domain source data used by cmd/mapbuild into ./mapdata.
# Natural Earth (public domain): https://www.naturalearthdata.com
# ETOPO1 global relief (NOAA, public domain), sampled via ERDDAP.
set -e
DIR="${1:-mapdata}"
mkdir -p "$DIR"
NE=https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson
for f in ne_50m_land ne_50m_lakes ne_50m_admin_0_countries ne_50m_rivers_lake_centerlines \
         ne_10m_rivers_lake_centerlines ne_10m_rivers_europe ne_50m_geography_regions_polys ne_50m_glaciated_areas; do
  [ -s "$DIR/$f.geojson" ] || curl -fsSL -o "$DIR/$f.geojson" "$NE/$f.geojson"
done
# Elevation every 5 arc-minutes (lat 75N..60S): 1621 x 4320 samples.
[ -s "$DIR/etopo.asc" ] || curl -fsSL -o "$DIR/etopo.asc" \
  "https://coastwatch.pfeg.noaa.gov/erddap/griddap/etopo180.esriAscii?altitude%5B(-60):5:(75)%5D%5B(-180):5:(179.99)%5D"
ls -la "$DIR"
