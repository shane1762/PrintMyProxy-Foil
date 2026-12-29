"""Select a stable release without downgrading the post-2.4.8 starting point."""
import json, os, re, subprocess
def api(path):
    return json.loads(subprocess.check_output(['gh','api','repos/'+path]))
def version(tag):
    if not re.fullmatch(r'v\d+\.\d+\.\d+',tag): raise ValueError('Unknown release format')
    return tuple(map(int, tag[1:].split('.')))
def choose(tag, previous, sha):
    if version(tag)<version(previous): raise ValueError('Downgrade refused')
    if tag=='v2.4.8': return '30c9876e3ea982c9a22f7f86f0883b0ab21eff5b'
    if not re.fullmatch('[a-f0-9]{40}',sha): raise ValueError('Invalid revision')
    return sha
if __name__=='__main__':
    repo=os.environ['GITHUB_REPOSITORY']
    upstream='alex-taxiera/proxy-print'
    tag=api(upstream+'/releases/latest')['tag_name']
    version(tag)
    releases=api(repo+'/releases?per_page=100')
    latest=next((r for r in releases if not r['draft'] and not r['prerelease']),None)
    prior='v2.4.8'
    if latest:
        prior, oldsha, oldhead=latest['tag_name'].split('-')[1:4]
    sha=choose(tag,prior,api(upstream+'/commits/'+tag)['sha'])
    head=os.environ['GITHUB_SHA']
    if latest and prior==tag and sha!=oldsha: raise ValueError('Release tag moved')
    needed=not latest or prior!=tag or oldhead!=head or os.environ['GITHUB_EVENT_NAME']=='workflow_dispatch'
    with open(os.environ['GITHUB_OUTPUT'],'a') as f:
        print('sha='+sha,'tag='+tag,'needed='+str(needed).lower(),sep='\n',file=f)
