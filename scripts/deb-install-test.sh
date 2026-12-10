#!/bin/sh
# Run inside a Debian/Ubuntu container: install, check files and user, purge.
#   docker run --rm -v "$PWD/out:/debs:ro" -v "$PWD/scripts:/s:ro" debian:12 sh /s/deb-install-test.sh
set -eu
export DEBIAN_FRONTEND=noninteractive
for deb in /debs/*.deb; do
  pkg="$(dpkg-deb -f "$deb" Package)"
  echo "== $pkg: install"
  dpkg -i "$deb"
  test -x "/usr/bin/$pkg"
  test -f "/lib/systemd/system/$pkg.service"
  test -f "/etc/modbus-pipeline/$pkg.json"
  getent passwd "$pkg" >/dev/null
  [ "$(stat -c %a "/etc/modbus-pipeline/$pkg.json")" = 640 ]
  "/usr/bin/$pkg" -h 2>&1 | grep -q -- -config
  echo "== $pkg: config survives remove, purge cleans up"
  echo '{"marker":1}' > "/etc/modbus-pipeline/$pkg.json"
  dpkg -r "$pkg"
  grep -q marker "/etc/modbus-pipeline/$pkg.json"
  dpkg -P "$pkg"
  test ! -e "/etc/modbus-pipeline/$pkg.json"
  ! getent passwd "$pkg" >/dev/null
done
echo "deb tests passed"
