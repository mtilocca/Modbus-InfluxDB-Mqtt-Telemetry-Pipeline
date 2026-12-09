# Field notes

Scratch commands used while commissioning edge devices (network setup, `mbpoll`, systemd, Go cross-compilation). Not maintained as a guide. Back to the [docs index](README.md).

```text
telegraf --config /opt/modbus-pipeline/telegraf/telegraf.conf --test




---- IP setting ---

ip link show

sudo ip addr add 192.168.1.10/24 dev enp0s3


sudo ip link set enp0s3 up




sudo ip addr del 192.168.1.10/24 dev enp0s3



--------


mbpoll -m tcp -t 4:float -r 0 -c 10 192.168.1.5 -p 700 -1


-m tcp → use Modbus TCP

-t 4:float → read holding registers as FLOAT32

-r 0 → starting address

-c 10 → number of values (i.e. 10 DWords = 20 registers)

-p 700 → custom port

-1 → slave ID 1

------- How to start a service ------


sudo nano /etc/systemd/system/telegraf_delayed.service


sudo systemctl daemon-reload


sudo systemctl enable telegraf_delayed.service


sudo systemctl start telegraf_delayed.service



--- 
journalctl -u telegraf_delayed.service -f


sudo systemctl stop telegraf_delayed.service



disble from starting on boot 


sudo systemctl disable telegraf_delayed.service

----- golang compilation ---- 

GOOS=linux GOARCH=arm64 go build -o modbusmqtt_arm64

GOOS=linux GOARCH=amd64 go build -o modbusmqtt_amd64
```
