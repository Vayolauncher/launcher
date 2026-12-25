from pathlib import Path
import json
l=json.load(open("src/data/versions.json"))
f=json.load(open("src/data/forge.json"))
r=json.load(open("src/data/rooms.json"))
q=[[x['Version'],x['Type'],x['Date'],int(x['Fabric']),f.get(x['Version'],{}).get('Build',''),int(x['Skins']),[a.split(' ')[-1] for a in r if a.startswith(x['Version']+' ')]] for x in l]
Path('website/dist/data.js').write_text('const versions='+json.dumps(q,separators=(',',':'))+';')
print(len(q),sum(x[3] for x in q),sum(x[5] for x in q))
