# InfluxDB CLI cheatsheet

Handy `influx` CLI commands. Back to the [docs index](README.md).

```text
influx bucket list -o <org>


influx auth list -o <org>



influx bucket create -n <bucket-name> -r <retention-period> -o <org>




influx auth create --read-bucket <bucket-id> --write-bucket <bucket-id> -o <org>
```
