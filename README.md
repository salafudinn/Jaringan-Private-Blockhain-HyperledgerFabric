# Jaringan & Aplikasi Keamanan Blockchain (Hyperledger Fabric 3.1.5 + IPFS Private Swarm)

Repository ini berisi kode sumber, konfigurasi Docker Compose, monitoring, serta panduan lengkap (**end-to-end**) pembangunan jaringan blockchain **Hyperledger Fabric 3.1.5** multi-organisasi (**3 Organisasi, 9 Peer, Raft Orderer**) yang terintegrasi dengan **IPFS Private Swarm** (`LIBP2P_FORCE_PNET=1`) untuk penyimpanan dokumen off-chain dan deteksi manipulasi data (*tamper detection*) berbasis hash **SHA-256**.


## Struktur Repository

```text
fabric-ipfs-supplychain/
├── README.md                              # Dokumentasi & panduan lengkap end-to-end
├── .gitignore                             # Pengecualian private key, swarm.key, log, dll.
├── .env.example                           # Template variabel IP & kredensial
├── chaincode/
│   └── supplychain/                       # Smart contract Go (CCaaS)
│       ├── go.mod
│       ├── main.go
│       └── Dockerfile
├── webapp/                                # Aplikasi Web SupplyChain Ledger (Go Fiber + React + Tailwind)
│   ├── .env.example
│   ├── go.mod
│   ├── Makefile
│   ├── cmd/server/main.go
│   ├── internal/
│   └── frontend/                          # UI React + Vite + TypeScript (di-embed ke binary Go)
├── vm1-orderer-org3-monitoring/           # Konfigurasi VM1 (Orderer, CA, Org3, IPFS, Explorer, Monitoring)
│   ├── docker-compose-ca.yaml
│   ├── docker-compose-ca-org3.yaml
│   ├── docker-compose-orderer.yaml
│   ├── docker-compose-peer.yaml
│   ├── configtx.yaml
│   ├── env-org3.sh
│   ├── ipfs/
│   │   ├── docker-compose-ipfs.yaml
│   │   └── nginx.conf
│   ├── explorer/
│   │   ├── docker-compose-explorer.yaml
│   │   ├── config.json
│   │   └── connection-profile/
│   │       └── medical-network.json
│   └── monitoring/
│       ├── docker-compose-monitoring.yaml
│       ├── prometheus.yml
│       └── grafana-dashboard.json
├── vm2-org1-webapp/                       # Konfigurasi VM2 (CA Org1, 3 Peer Org1, IPFS)
│   ├── docker-compose-ca.yaml
│   ├── docker-compose-peer.yaml
│   ├── env-org1.sh
│   └── ipfs/
│       ├── docker-compose-ipfs.yaml
│       └── nginx.conf
└── vm3-org2/                              # Konfigurasi VM3 (CA Org2, 3 Peer Org2, IPFS)
    ├── docker-compose-ca.yaml
    ├── docker-compose-peer.yaml
    ├── env-org2.sh
    └── ipfs/
        ├── docker-compose-ipfs.yaml
        └── nginx.conf
```

---

## BAB 1 — Arsitektur Jaringan, Pembagian VPS, dan Pemetaan Koneksi

### 1.1 Spesifikasi & Pemetaan Node pada 3 VPS

| VM | Hostname | IP Publik | IP Privat (VPC) | Organisasi / Peran | Layanan & Port Host |
|---|---|---|---|---|---|
| **VM1** | `<HOSTNAME_VM1>` | `<IP_PUBLIK_VM1>` | `10.10.0.2` | **OrdererOrg** (`OrdererMSP`), **Org3** (`Org3MSP`), & **Monitoring Center** | `ca.orderer` (`10.10.0.2:9054`), `ca.org3` (`10.10.0.2:10054`), `orderer.example.com` (`10.10.0.2:7050`, admin `10.10.0.2:7053`), `peer0/1/2.org3.example.com` (`7051/7151/7251`, metrics `9444/9445/9446`), `couchdb0/1/2.org3` (`127.0.0.1:5984/5985/5986`), `supplychain.org3.example.com` (`9999`), `ipfs` (`4001`, `8080`), `ipfs-webui-proxy` (`0.0.0.0:5001`), Hyperledger Explorer (`0.0.0.0:8081`), Prometheus (`0.0.0.0:9090`), Grafana (`0.0.0.0:3001`) |
| **VM2** | `<HOSTNAME_VM2>` | `<IP_PUBLIK_VM2>` | `10.10.0.3` | **Org1** (`Org1MSP`) & **Application Gateway** | `ca.org1` (`10.10.0.3:7054`), `peer0/1/2.org1.example.com` (`7051/7151/7251`, metrics `9444/9445/9446`), `couchdb0/1/2.org1` (`127.0.0.1:5984/5985/5986`), `supplychain.org1.example.com` (`9999`), `ipfs` (`4001`, `8080`), `ipfs-webui-proxy` (`0.0.0.0:5001`), **Web App SupplyChain Ledger** (`0.0.0.0:3000`) |
| **VM3** | `<HOSTNAME_VM3>` | `<IP_PUBLIK_VM3>` | `10.10.0.4` | **Org2** (`Org2MSP`) | `ca.org2` (`10.10.0.4:8054`), `peer0/1/2.org2.example.com` (`7051/7151/7251`, metrics `9444/9445/9446`), `couchdb0/1/2.org2` (`127.0.0.1:5984/5985/5986`), `supplychain.org2.example.com` (`9999`), `ipfs` (`4001`, `8080`), `ipfs-webui-proxy` (`0.0.0.0:5001`) |

### 1.2 Peta Koneksi Antar-Komponen

```mermaid
flowchart TB
  Browser["Browser Pengguna / Auditor"] -->|HTTP :3000| WebApp["Web App SupplyChain (VM2 - Go Fiber)"]
  Browser -->|HTTP :8081| Explorer["Hyperledger Explorer (VM1)"]
  Browser -->|HTTP :3001| Grafana["Grafana (VM1)"]
  Browser -->|HTTP :9090| Prom["Prometheus (VM1)"]
  Browser -->|HTTP :5001/webui| Proxy1["Nginx IPFS Proxy :5001 (VM1/VM2/VM3)"]

  WebApp -->|gRPC TLS 10.10.0.3:7051| Peer0Org1["peer0.org1.example.com (VM2)"]
  WebApp -->|HTTP 127.0.0.1:5001 /api/v0| Proxy2["Nginx IPFS Proxy -> IPFS Kubo (VM2)"]

  Peer0Org1 <-->|Private P2P/Gossip & Orderer 10.10.0.2:7050| Orderer["orderer.example.com (VM1 - Raft)"]
  Peer0Org2["peer0.org2.example.com (VM3)"] <-->|VPC 10.10.0.2:7050 TLS| Orderer
  Peer0Org3["peer0.org3.example.com (VM1)"] <-->|Docker DNS fabric_net TLS| Orderer

  Peer0Org1 <-->|gRPC CCaaS :9999| CC1["supplychain.org1 (VM2)"]
  Peer0Org2 <-->|gRPC CCaaS :9999| CC2["supplychain.org2 (VM3)"]
  Peer0Org3 <-->|gRPC CCaaS :9999| CC3["supplychain.org3 (VM1)"]

  IPFS1["IPFS VM1 (10.10.0.2:4001)"] <-->|PSK swarm.key| IPFS2["IPFS VM2 (10.10.0.3:4001)"]
  IPFS2 <-->|PSK swarm.key| IPFS3["IPFS VM3 (10.10.0.4:4001)"]
  IPFS1 <-->|PSK swarm.key| IPFS3

  Explorer -->|fabric_net & VPC grpcs :7051/:7151/:7251| Peer0Org1
  Explorer -->|fabric_net & VPC grpcs| Peer0Org2
  Explorer -->|fabric_net Docker DNS| Peer0Org3
  Prom -->|HTTP :9444/:9445/:9446 /metrics| Peer0Org1
  Grafana -->|HTTP http://prometheus:9090| Prom
```

### 1.3 Identitas & Versi Perangkat Lunak

- **Domain & Channel:** `example.com` · Channel: `medicalchannel` · Chaincode: `supplychain` versi `1.0`
- **Versi Core:** Ubuntu `24.04 LTS` · Docker Engine `27.5.1` · Docker Compose `v2.32.4` · Go `1.23.6` · Node.js `v20.20.2` · Hyperledger Fabric `3.1.5` · Fabric CA `1.5.17` · CouchDB `3.4.2` · IPFS Kubo `v0.32.1` (`ipfs-webui v4.4.0`)

---

## BAB 2 — Instalasi Perangkat Lunak, Batas Resource, CA, CouchDB, dan IPFS Private Swarm

> [!IMPORTANT]
> - Seluruh perintah dijalankan sebagai user **`root`** dengan direktori kerja utama **`/root/blockchain`** (dan direktori binary Fabric **`/root/fabric`**).
> - Kestabilan memori dijaga menggunakan batas `mem_limit` Docker pada setiap kontainer dan rotasi log permanen (`10m × 3`).

### Langkah 2.1 — Sinkronisasi Jam Sistem (`chrony`)
Jalankan di **`VM1`, `VM2`, `VM3`**:

```bash
apt-get update
apt-get install -y chrony
systemctl stop systemd-timesyncd || true
systemctl disable systemd-timesyncd || true
systemctl enable --now chrony
chronyc waitsync 8 0.5 8 2
timedatectl show -p NTPSynchronized --value
```

### Langkah 2.2 — Instalasi Paket Sistem Dasar
Jalankan di **`VM1`, `VM2`, `VM3`**:

```bash
apt-get install -y acl apt-transport-https ca-certificates curl gnupg \
  software-properties-common git jq tree dos2unix unzip tar gzip \
  build-essential python3 python3-pip python3-cryptography python3-yaml
```

### Langkah 2.3 — Instalasi Docker Engine `27.5.1`, Compose `v2.32.4`, dan Rotasi Log
Jalankan di **`VM1`, `VM2`, `VM3`**:

```bash
apt-get remove -y docker.io docker-doc docker-compose docker-compose-v2 podman-docker containerd runc || true
install -m 0755 -d /etc/apt/keyrings
curl -fsSL --retry 5 --retry-delay 3 -o /etc/apt/keyrings/docker.asc https://download.docker.com/linux/ubuntu/gpg
chmod a+r /etc/apt/keyrings/docker.asc
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu noble stable" > /etc/apt/sources.list.d/docker.list
apt-get update
apt-get install -y \
  docker-ce=5:27.5.1-1~ubuntu.24.04~noble \
  docker-ce-cli=5:27.5.1-1~ubuntu.24.04~noble \
  containerd.io=1.7.25-1 \
  docker-compose-plugin=2.32.4-1~ubuntu.24.04~noble
apt-mark hold docker-ce docker-ce-cli containerd.io docker-compose-plugin

cat << 'EOF' > /etc/docker/daemon.json
{
  "log-driver": "json-file",
  "log-opts": {
    "max-size": "10m",
    "max-file": "3"
  }
}
EOF
systemctl enable --now docker
systemctl restart docker

cat << 'EOF' > /etc/systemd/journald.conf
[Journal]
SystemMaxUse=100M
EOF
systemctl restart systemd-journald
```

### Langkah 2.4 — Instalasi Go `1.23.6` dan Node.js `v20.20.2`
Jalankan di **`VM1`, `VM2`, `VM3`**:

```bash
curl -fsSL --retry 5 --retry-delay 3 -o /tmp/go1.23.6.tgz https://go.dev/dl/go1.23.6.linux-amd64.tar.gz
rm -rf /usr/local/go
tar -C /usr/local --no-same-owner -xzf /tmp/go1.23.6.tgz
rm -f /tmp/go1.23.6.tgz

curl -fsSL --retry 5 --retry-delay 3 https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.3/install.sh | bash
export NVM_DIR="/root/.nvm"
. "$NVM_DIR/nvm.sh"
nvm install 20.20.2
nvm alias default 20.20.2
nvm use 20.20.2
```

### Langkah 2.5 — Unduh Binary Hyperledger Fabric `3.1.5` & CA `1.5.17` serta Tarik Image Docker
Jalankan di **`VM1`, `VM2`, `VM3`**:

```bash
mkdir -p /root/fabric /root/go /root/blockchain
curl -fsSL --retry 5 --retry-delay 3 -o /root/fabric/install-fabric-3.1.5.sh \
  https://raw.githubusercontent.com/hyperledger/fabric/v3.1.5/scripts/install-fabric.sh
chmod 0755 /root/fabric/install-fabric-3.1.5.sh
cd /root/fabric
./install-fabric-3.1.5.sh --fabric-version 3.1.5 --ca-version 1.5.17 binary
rm -rf /root/fabric/fabric-samples

cat << 'EOF' >> /root/.bashrc
export NVM_DIR="/root/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && . "$NVM_DIR/nvm.sh"
export PATH="/root/fabric/bin:/usr/local/go/bin:/root/go/bin:$PATH"
export FABRIC_CFG_PATH=/root/fabric/config
export GOROOT=/usr/local/go
export GOPATH=/root/go
EOF
source /root/.bashrc

docker pull hyperledger/fabric-ca:1.5.17
docker pull hyperledger/fabric-peer:3.1.5
docker pull couchdb:3.4.2
docker pull ipfs/kubo:v0.32.1
docker pull alpine:3.20
docker pull nginx:alpine
```

Tambahan khusus di **`VM1`**:
```bash
docker pull hyperledger/fabric-orderer:3.1.5
docker pull ghcr.io/hyperledger-labs/explorer:latest
docker pull ghcr.io/hyperledger-labs/explorer-db:latest
docker pull prom/prometheus:latest
docker pull grafana/grafana:latest
```

### Langkah 2.6 — Pengaturan Firewall UFW & Akses SSH Antar-VM

- **Di `VM1`:** `ufw allow from 10.10.0.0/24`, `ufw allow 5001/tcp`, `8081/tcp`, `9090/tcp`, `3001/tcp`
- **Di `VM2`:** `ufw allow from 10.10.0.0/24`, `ufw allow 3000/tcp`, `5001/tcp`
- **Di `VM3`:** `ufw allow from 10.10.0.0/24`, `ufw allow 5001/tcp`

Siapkan SSH key (`ssh-keygen -t ed25519`) agar `VM1` ↔ `VM2` ↔ `VM3` dapat melakukan `scp` file sertifikat publik dan genesis block.

### Langkah 2.7 — Menyalakan 4 Server Fabric CA
Salin file `docker-compose-ca.yaml` (dan `docker-compose-ca-org3.yaml` di VM1) dari direktori masing-masing VM pada repo ini ke `/root/blockchain/ca/` (dan `/root/blockchain/ca-org3/`), lalu jalankan:
```bash
docker compose -f docker-compose-ca.yaml up -d
```

### Langkah 2.8 — Menyalakan 9 CouchDB
Salin `docker-compose-peer.yaml` dari folder `vm1-*`, `vm2-*`, atau `vm3-*` ke `/root/blockchain/docker-compose-peer.yaml` di masing-masing VM, lalu nyalakan layanan CouchDB terlebih dahulu:
- **VM1:** `docker compose -f docker-compose-peer.yaml up -d couchdb0.org3 couchdb1.org3 couchdb2.org3`
- **VM2:** `docker compose -f docker-compose-peer.yaml up -d couchdb0.org1 couchdb1.org1 couchdb2.org1`
- **VM3:** `docker compose -f docker-compose-peer.yaml up -d couchdb0.org2 couchdb1.org2 couchdb2.org2`

### Langkah 2.9 — Membangun IPFS Kubo `v0.32.1` Private Swarm + WebUI Proxy (`:5001`)
1. Di **VM1**, generate `swarm.key` lalu kirim ke **VM2** & **VM3**:
```bash
mkdir -p /root/blockchain/ipfs/data /root/blockchain/ipfs/export
printf "/key/swarm/psk/1.0.0/\n/base16/\n$(openssl rand -hex 32)\n" > /root/blockchain/ipfs/swarm.key
chmod 644 /root/blockchain/ipfs/swarm.key

ssh root@10.10.0.3 "mkdir -p /root/blockchain/ipfs/data /root/blockchain/ipfs/export"
ssh root@10.10.0.4 "mkdir -p /root/blockchain/ipfs/data /root/blockchain/ipfs/export"
scp /root/blockchain/ipfs/swarm.key root@10.10.0.3:/root/blockchain/ipfs/swarm.key
scp /root/blockchain/ipfs/swarm.key root@10.10.0.4:/root/blockchain/ipfs/swarm.key
```
2. Salin `ipfs/nginx.conf` dan `ipfs/docker-compose-ipfs.yaml` dari repo ini ke `/root/blockchain/ipfs/` di ketiga VM, lalu jalankan `docker compose -f docker-compose-ipfs.yaml up -d`.
3. Impor `ipfs-webui v4.4.0` dan atur header CORS di tiap VM:
```bash
docker exec ipfs ipfs id --format='<id>'

URL=$(curl -sL "https://api.github.com/repos/ipfs/ipfs-webui/releases/tags/v4.4.0" | grep "browser_download_url.*\.car" | cut -d '"' -f 4 | head -n 1)
curl -fL "$URL" -o /tmp/webui-v4.4.0.car
docker cp /tmp/webui-v4.4.0.car ipfs:/tmp/webui-v4.4.0.car
docker exec ipfs ipfs dag import --pin-roots /tmp/webui-v4.4.0.car
docker exec ipfs rm -f /tmp/webui-v4.4.0.car
rm -f /tmp/webui-v4.4.0.car

docker exec ipfs ipfs config --json API.HTTPHeaders.Access-Control-Allow-Origin '["*"]'
docker exec ipfs ipfs config --json API.HTTPHeaders.Access-Control-Allow-Methods '["GET","POST","PUT","DELETE","OPTIONS","HEAD"]'
docker exec ipfs ipfs config --json API.HTTPHeaders.Access-Control-Allow-Headers '["Authorization","Content-Type","Range","X-Requested-With","X-Stream-Output","X-Chunked-Output"]'
docker exec ipfs ipfs config --json API.HTTPHeaders.Access-Control-Expose-Headers '["Location","Ipfs-Hash","X-Stream-Output","X-Chunked-Output","X-Content-Length"]'
```
4. Atur routing (`dhtserver` di VM1, `dht` di VM2 & VM3), `Addresses.Announce`, serta `bootstrap add` menggunakan PeerID masing-masing VM (`<PEER_ID_IPFS_VM1>`, `<PEER_ID_IPFS_VM2>`, `<PEER_ID_IPFS_VM3>`), lalu `docker restart ipfs`.

---

## BAB 3 — Hostname, Sertifikat CA, Channel, Orderer, 9 Peer, Chaincode, Web App, Explorer & Monitoring

### Langkah 3.1 — Mapping Hostname ke IP Privat VPC (`/etc/hosts`)
Jalankan di **`VM1`, `VM2`, `VM3`**:
```bash
cat << 'EOF' >> /etc/hosts
# BEGIN FABRIC HOSTS
10.10.0.2 orderer.example.com ca.orderer.example.com ca.org3.example.com peer0.org3.example.com peer1.org3.example.com peer2.org3.example.com
10.10.0.3 ca.org1.example.com peer0.org1.example.com peer1.org1.example.com peer2.org1.example.com
10.10.0.4 ca.org2.example.com peer0.org2.example.com peer1.org2.example.com peer2.org2.example.com
# END FABRIC HOSTS
EOF
```

### Langkah 3.2 — Registrasi & Enroll Identitas Sertifikat melalui Fabric CA
- **VM1 (`ca-orderer:9054`):** Enroll `admin`, register & enroll `orderer` (MSP + TLS) serta `ordereradmin` (`--id.type admin`).
- **VM2 (`ca-org1:7054`):** Enroll `admin`, register & enroll `peer0/1/2` Org1, `org1admin` (`--id.type admin`), dan `user1` (`--id.type client`).
- **VM3 (`ca-org2:8054`):** Enroll `admin`, register & enroll `peer0/1/2` Org2, `org2admin` (`--id.type admin`), dan `user1` (`--id.type client`).
- **VM1 (`ca-org3:10054`):** Enroll `admin`, register & enroll `peer0/1/2` Org3, `org3admin` (`--id.type admin`), dan `user1` (`--id.type client`).

> [!CAUTION]
> **Aturan Keamanan Kunci Privat:** Jangan pernah menyalin folder `msp/` secara utuh antar-VM karena berisi `keystore/*_sk`. Kirim hanya sertifikat publik (`cacerts/`, `tlscacerts/`, `config.yaml`, `tls/ca.crt`).

### Langkah 3.3 — Genesis Block `medicalchannel.block` (VM1)
Salin `vm1-orderer-org3-monitoring/configtx.yaml` ke `/root/blockchain/configtx.yaml`, lalu generate genesis block dan distribusikan `medicalchannel.block` serta `orderer-tls/ca.crt` ke VM2 dan VM3:
```bash
cd /root/blockchain
export FABRIC_CFG_PATH=/root/blockchain
configtxgen -profile MedicalGenesis -outputBlock /root/blockchain/channel-artifacts/medicalchannel.block -channelID medicalchannel
```

### Langkah 3.4 — Menjalankan Orderer & Join Channel (`osnadmin`) (VM1)
Salin `vm1-orderer-org3-monitoring/docker-compose-orderer.yaml` ke `/root/blockchain/`, jalankan `docker compose -f docker-compose-orderer.yaml up -d`, hubungkan ke `fabric_net`, lalu jalankan `osnadmin channel join --channelID medicalchannel ...`.

### Langkah 3.5 — Menyalakan 9 Peer & Join `medicalchannel`
Salin `env-org1.sh` (VM2), `env-org2.sh` (VM3), `env-org3.sh` (VM1) ke `/root/blockchain/`, jalankan `docker compose -f docker-compose-peer.yaml up -d`, lalu lakukan `peer channel join -b /root/blockchain/channel-artifacts/medicalchannel.block` pada masing-masing `peer0`, `peer1`, dan `peer2` di ketiga VM.

### Langkah 3.6 — Build & Deploy Chaincode CCaaS `supplychain`
Kode sumber berada pada folder [`chaincode/supplychain/`](chaincode/supplychain/).
1. Build binary statis & Docker image `supplychain-ccaas:1.0` di VM2, lalu salin ke VM1 dan VM3.
2. Buat `metadata.json` (`type: ccaas`) dan `connection.json` per organisasi, install ke 9 peer, jalankan 3 kontainer `supplychain.org{1,2,3}.example.com`, lalu `approveformyorg` dari tiap org dan `commit` definisi chaincode ke `medicalchannel`.

### Langkah 3.7 — Menjalankan Web App SupplyChain Ledger (VM2)
Kode sumber berada pada folder [`webapp/`](webapp/) (backend **Go Fiber** + UI **React/Vite/Tailwind** yang ter-embed dalam satu binary).
Salin ke `/root/blockchain/webapp` di VM2, salin `.env.example` menjadi `.env` dengan `APP_MODE=fabric` dan path sertifikat Org1, lalu build & jalankan:
```bash
cd /root/blockchain/webapp
cp .env.example .env
# Edit .env: set APP_MODE=fabric serta path sertifikat Fabric/IPFS bila berbeda
go build -o supplychain-webapp ./cmd/server
./supplychain-webapp
```
*(Opsional: jika mengubah kode UI di `webapp/frontend/`, jalankan `npm install && npm run build` di dalam `webapp/frontend/` sebelum `go build`.)*

### Langkah 3.8 — Memasang Hyperledger Explorer (VM1)
Konfigurasi berada pada folder [`vm1-orderer-org3-monitoring/explorer/`](vm1-orderer-org3-monitoring/explorer/).
1. Register & enroll identitas `explorer1` dari `ca-org1:7054`.
2. Ganti placeholder `<KEYSTORE_SK_FILE>` pada `connection-profile/medical-network.json` dengan nama file `*_sk` hasil enroll `explorer1`.
3. Ekstrak `FabricGateway.js` dari image `ghcr.io/hyperledger-labs/explorer:latest` dan patch bagian `queryInstantiatedChaincodes` untuk kompatibilitas Fabric 3.x (menghapus pemanggilan `lscc`), lalu jalankan `docker compose -f docker-compose-explorer.yaml up -d`.

### Langkah 3.9 — Memasang Prometheus & Grafana Monitoring (VM1)
Konfigurasi dan JSON dashboard berada pada folder [`vm1-orderer-org3-monitoring/monitoring/`](vm1-orderer-org3-monitoring/monitoring/).
1. Jalankan `docker compose -f docker-compose-monitoring.yaml up -d` dan hubungkan container `prometheus` ke network `fabric_net`.
2. Tambahkan data source Prometheus di Grafana (`http://prometheus:9090`), lalu impor [`grafana-dashboard.json`](vm1-orderer-org3-monitoring/monitoring/grafana-dashboard.json).

---

## BAB 4 — Pengujian Keamanan & Verifikasi Akhir

### 4.1 Uji Validasi & Deteksi Perubahan Data (*Tamper Detection*)
1. Buka `http://<IP_PUBLIK_VM2>:3000/`, registrasikan item baru dengan melampirkan dokumen. Server menghitung **SHA-256 (`docHash`)**, meng-upload file ke **IPFS** (`ipfsCid`), dan menyimpan keduanya ke ledger.
2. **Uji File Asli (`VALID`):** Upload file asli pada modal **Verify** → menghasilkan status **`VALID — Data Asli`**.
3. **Uji Perubahan Data 1 Byte (`TAMPERED`):** Ubah 1 karakter/titik pada file, lalu upload ke modal **Verify** → menghasilkan peringatan **`TERDETEKSI PERUBAHAN DATA (TAMPERED)`**.

### 4.2 Checklist URL Layanan

| No | Layanan / Komponen | VM | URL Akses |
|---|---|---|---|
| 1 | **Web App SupplyChain Ledger** | `VM2` | `http://<IP_PUBLIK_VM2>:3000/` |
| 2 | **Hyperledger Explorer** | `VM1` | `http://<IP_PUBLIK_VM1>:8081/` |
| 3 | **Prometheus Targets** | `VM1` | `http://<IP_PUBLIK_VM1>:9090/targets` |
| 4 | **Grafana Monitoring** | `VM1` | `http://<IP_PUBLIK_VM1>:3001/` |
| 5 | **IPFS WebUI** | `VM1/2/3` | `http://<IP_PUBLIK_VM1/2/3>:5001/webui` |

