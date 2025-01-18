# wsync-server

## Build
```go
go build
```

## Run

Make sure the firewall port `25582` is open

```shell
cp wsync /usr/local/bin
cp wsync.service /etc/systemd/system
systemctl enable wsync.service
systemctl start wsync.service
```
