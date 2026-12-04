const express = require('express');
const multer = require('multer');
const crypto = require('crypto');
const fs = require('fs');
const path = require('path');
const grpc = require('@grpc/grpc-js');
const { connect, signers, hash } = require('@hyperledger/fabric-gateway');

const app = express();
const upload = multer({ storage: multer.memoryStorage(), limits: { fileSize: 10 * 1024 * 1024 } });
app.use(express.json());
app.use(express.static(path.join(__dirname, 'public')));

const ORG1_PATH = '/root/blockchain/organizations/peerOrganizations/org1.example.com';
const TLS_CERT = `${ORG1_PATH}/peers/peer0.org1.example.com/tls/ca.crt`;
const CERT_PATH = `${ORG1_PATH}/users/User1@org1.example.com/msp/signcerts/cert.pem`;
const KEY_DIR = `${ORG1_PATH}/users/User1@org1.example.com/msp/keystore`;

let contract;

async function initFabric() {
  const tlsRootCert = fs.readFileSync(TLS_CERT);
  const client = new grpc.Client('10.10.0.3:7051', grpc.credentials.createSsl(tlsRootCert), {
    'grpc.ssl_target_name_override': 'peer0.org1.example.com',
  });
  const credentials = fs.readFileSync(CERT_PATH);
  const keyFiles = fs.readdirSync(KEY_DIR);
  const privateKeyPem = fs.readFileSync(path.join(KEY_DIR, keyFiles[0]));
  const privateKey = crypto.createPrivateKey(privateKeyPem);

  const gateway = connect({
    client,
    identity: { mspId: 'Org1MSP', credentials },
    signer: signers.newPrivateKeySigner(privateKey),
    hash: hash.sha256,
  });
  const network = gateway.getNetwork('medicalchannel');
  contract = network.getContract('supplychain');
  console.log('Connected to Fabric Gateway (medicalchannel / supplychain)');
}

async function uploadToIPFS(file) {
  if (!file) return { ipfsCid: '', docHash: '' };
  const docHash = crypto.createHash('sha256').update(file.buffer).digest('hex');
  const form = new FormData();
  form.append('file', new Blob([file.buffer]), file.originalname || 'document');
  const res = await fetch('http://127.0.0.1:5001/api/v0/add?pin=true', { method: 'POST', body: form });
  if (!res.ok) throw new Error(`IPFS upload failed: ${res.status}`);
  const data = await res.json();
  return { ipfsCid: data.Hash, docHash };
}

app.get('/api/items', async (req, res) => {
  try {
    const bytes = await contract.evaluateTransaction('GetAllItems');
    res.json(JSON.parse(Buffer.from(bytes).toString('utf8') || '[]'));
  } catch (e) { res.status(500).json({ error: e.message }); }
});

app.get('/api/items/:id', async (req, res) => {
  try {
    const bytes = await contract.evaluateTransaction('ReadItem', req.params.id);
    res.json(JSON.parse(Buffer.from(bytes).toString('utf8')));
  } catch (e) { res.status(500).json({ error: e.message }); }
});

app.get('/api/items/:id/history', async (req, res) => {
  try {
    const bytes = await contract.evaluateTransaction('GetItemHistory', req.params.id);
    res.json(JSON.parse(Buffer.from(bytes).toString('utf8') || '[]'));
  } catch (e) { res.status(500).json({ error: e.message }); }
});

app.post('/api/items', upload.single('file'), async (req, res) => {
  try {
    const { itemId, name, sku, quantity, unit, origin } = req.body;
    const { ipfsCid, docHash } = await uploadToIPFS(req.file);
    await contract.submitTransaction('CreateItem', itemId, name, sku, String(quantity), unit, origin, ipfsCid, docHash);
    res.json({ ok: true, itemId, ipfsCid, docHash });
  } catch (e) { res.status(500).json({ error: e.message }); }
});

app.post('/api/items/:id/transfer', upload.single('file'), async (req, res) => {
  try {
    const { newOwnerOrg, newLocation } = req.body;
    const { ipfsCid, docHash } = await uploadToIPFS(req.file);
    await contract.submitTransaction('TransferItem', req.params.id, newOwnerOrg, newLocation, ipfsCid, docHash);
    res.json({ ok: true, ipfsCid, docHash });
  } catch (e) { res.status(500).json({ error: e.message }); }
});

app.post('/api/items/:id/status', upload.single('file'), async (req, res) => {
  try {
    const { status, location } = req.body;
    const { ipfsCid, docHash } = await uploadToIPFS(req.file);
    await contract.submitTransaction('UpdateStatus', req.params.id, status, location || '', ipfsCid, docHash);
    res.json({ ok: true, ipfsCid, docHash });
  } catch (e) { res.status(500).json({ error: e.message }); }
});

app.post('/api/items/:id/verify', upload.single('file'), async (req, res) => {
  try {
    const bytes = await contract.evaluateTransaction('ReadItem', req.params.id);
    const item = JSON.parse(Buffer.from(bytes).toString('utf8'));
    const uploadedHash = req.file ? crypto.createHash('sha256').update(req.file.buffer).digest('hex') : null;

    let ipfsHash = null;
    if (item.ipfsCid && (item.ipfsCid.startsWith('Qm') || item.ipfsCid.startsWith('bafy'))) {
      try {
        const r = await fetch(`http://127.0.0.1:5001/api/v0/cat?arg=${encodeURIComponent(item.ipfsCid)}`, { method: 'POST' });
        if (r.ok) {
          const buf = Buffer.from(await r.arrayBuffer());
          ipfsHash = crypto.createHash('sha256').update(buf).digest('hex');
        }
      } catch (_) {}
    }

    const hasOnChainHash = Boolean(item.docHash && item.docHash.length === 64);
    const fileMatch = uploadedHash && hasOnChainHash ? uploadedHash === item.docHash : null;
    const ipfsMatch = ipfsHash && hasOnChainHash ? ipfsHash === item.docHash : null;

    res.json({
      itemId: item.itemId,
      name: item.name,
      blockchainDocHash: item.docHash || '',
      blockchainIpfsCid: item.ipfsCid || '',
      uploadedHash,
      ipfsHash,
      hasOnChainHash,
      fileMatch,
      ipfsMatch,
      valid: fileMatch !== null ? Boolean(fileMatch && (ipfsMatch === null || ipfsMatch)) : Boolean(ipfsMatch),
    });
  } catch (e) { res.status(500).json({ error: e.message }); }
});

app.get('/api/ipfs/:cid', async (req, res) => {
  try {
    const r = await fetch(`http://127.0.0.1:5001/api/v0/cat?arg=${encodeURIComponent(req.params.cid)}`, { method: 'POST' });
    if (!r.ok) return res.status(404).send('Not found on IPFS');
    const buf = Buffer.from(await r.arrayBuffer());
    const sha256 = crypto.createHash('sha256').update(buf).digest('hex');
    res.setHeader('X-Content-SHA256', sha256);
    res.send(buf);
  } catch (e) { res.status(500).send(e.message); }
});

initFabric().then(() => {
  app.listen(3000, '0.0.0.0', () => console.log('SupplyChain Web App listening on :3000'));
}).catch(err => { console.error(err); process.exit(1); });

