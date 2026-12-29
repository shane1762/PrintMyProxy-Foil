import {readFileSync,writeFileSync} from 'node:fs'
import {createHash,createPrivateKey,sign,verify} from 'node:crypto'
const Build=Number(process.env.GITHUB_RUN_ID)
if (!Number.isSafeInteger(Build)||Build<=120) throw Error('Invalid build')
const key=createPrivateKey({key:Buffer.from(process.env.FOIL_KEY,'base64'),format:'der',type:'pkcs8'})
const pub=JSON.parse(readFileSync('win/channel.json')).Key
const SHA256=createHash('sha256').update(readFileSync('out/PrintMyProxy-Foil.exe')).digest('hex')
const payload=Buffer.from('PMP-Foil-win64/'+Build+'/'+SHA256)
const signature=sign(null,payload,key)
if (!verify(null,payload,{key:Buffer.concat([Buffer.from('302a300506032b6570032100','hex'),Buffer.from(pub,'base64')]),format:'der',type:'spki'},signature)) throw Error('Wrong update key')
const Version='1.8.1'
const Upstream=process.env.UPSTREAM_VERSION
if(!/^v\d+\.\d+\.\d+$/.test(Upstream)) throw Error('Missing upstream version')
const Notes=readFileSync('RELEASE.md','utf8').trim()
const Details=sign(null,Buffer.from([Build,SHA256,Version,Upstream,Notes].join('\n')),key).toString('base64')
writeFileSync('out/foil.json',JSON.stringify({Build,SHA256,Signature:signature.toString('base64'),Version,Upstream,Notes,Details}))
